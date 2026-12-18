package tracker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

const raffleEventLimit = 50

type toolRaffle struct {
	ID            int       `json:"id"`
	Token         string    `json:"token"`
	Title         string    `json:"title"`
	WinnerCount   int       `json:"winnerCount"`
	OnlyCheckedIn bool      `json:"onlyCheckedIn"`
	SingleEntry   bool      `json:"singleEntry"`
	CreatedAt     time.Time `json:"createdAt"`
	EventCount    int       `json:"eventCount"`
	// Public raffles were made without login: everyone with the link can see and run them.
	Public bool `json:"public"`
}

// toolRaffleLive is the part of a raffle that changes while people use it, which the website polls.
type toolRaffleLive struct {
	Winners        []models.Winner      `json:"winners"`
	PastWinners    []models.Winner      `json:"pastWinners"`
	BlockedMembers []models.Member      `json:"blockedMembers"`
	Users          []models.DiscordUser `json:"users"`
	// CanBlock is true for the owner, who can block winners from all their raffles.
	CanBlock bool `json:"canBlock"`
}

type toolRaffleDetail struct {
	toolRaffle
	toolRaffleLive
	Events []models.Event `json:"events"`
}

type toolRaffleCreate struct {
	Title         string   `json:"title"`
	Events        string   `json:"events"`
	EventIDs      []string `json:"eventIds"`
	WinnerCount   int      `json:"winnerCount"`
	OnlyCheckedIn bool     `json:"onlyCheckedIn"`
	SingleEntry   bool     `json:"singleEntry"`
}

type toolRaffleSettings struct {
	Title         string `json:"title"`
	WinnerCount   int    `json:"winnerCount"`
	OnlyCheckedIn bool   `json:"onlyCheckedIn"`
	SingleEntry   bool   `json:"singleEntry"`
}

type toolEventsChange struct {
	Events   string   `json:"events"`
	EventIDs []string `json:"eventIds"`
}

func newToolRaffle(raffle database.Raffle) toolRaffle {
	return toolRaffle{
		ID:            raffle.ID,
		Token:         raffle.Token,
		Title:         raffle.Title,
		WinnerCount:   raffle.WinnerCount,
		OnlyCheckedIn: raffle.OnlyCheckedIn,
		SingleEntry:   raffle.SingleEntry,
		CreatedAt:     raffle.CreatedAt,
		EventCount:    len(raffle.Events),
		Public:        raffle.UserID == "",
	}
}

func cleanRaffleTitle(title string) (string, string) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "Name is required"
	}
	if len([]rune(title)) > 200 {
		return "", "Name must be 200 characters or fewer"
	}
	return title, ""
}

// WebRaffles lists the raffles of the user and the ones shared with them. Logged-out visitors have none.
func (h *handler) WebRaffles(w http.ResponseWriter, r *http.Request) {
	session := auth.GetSession(r)
	if session.UserID == "" {
		writeJSON(w, http.StatusOK, []toolRaffle{})
		return
	}
	raffles, err := h.DB.GetRafflesByUserID(r.Context(), session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to get raffles", err)
		return
	}
	out := make([]toolRaffle, len(raffles))
	for i, raffle := range raffles {
		out[i] = newToolRaffle(raffle)
	}
	writeJSON(w, http.StatusOK, out)
}

// WebCreateRaffle creates a raffle and draws its first winners. Without login it has no owner and is public by its link.
func (h *handler) WebCreateRaffle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req toolRaffleCreate
	if !decodeJSON(w, r, &req) {
		return
	}

	title, titleErr := cleanRaffleTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	if req.WinnerCount < 1 {
		writeError(w, http.StatusBadRequest, "Number of winners must be at least 1")
		return
	}
	pasted, all := toolsEventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	// Like before, only pasted links count against the limit; club pages can pick any number of events.
	if len(pasted) > raffleEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of events to %d, got %d", raffleEventLimit, len(pasted)))
		return
	}

	eventIDs, err := h.toolsResolveEventIDs(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to fetch events for raffle", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to fetch events: "+err.Error())
		return
	}

	session := auth.GetSession(r)
	raffle := database.Raffle{
		UserID:        session.UserID,
		Title:         title,
		Events:        eventIDs,
		WinnerCount:   req.WinnerCount,
		OnlyCheckedIn: req.OnlyCheckedIn,
		SingleEntry:   req.SingleEntry,
	}

	winners, err := h.raffleWinners(ctx, raffle, nil)
	if err != nil {
		writeServerError(w, r, "Failed to run raffle", err)
		return
	}
	raffle, err = h.insertRaffle(ctx, raffle)
	if err != nil {
		writeServerError(w, r, "Failed to create raffle", err)
		return
	}
	if session.UserID != "" {
		if err = h.DB.AddRaffleUser(ctx, raffle.ID, session.UserID); err != nil {
			writeServerError(w, r, "Failed to create raffle", err)
			return
		}
	}
	if err = h.processRaffleWinners(ctx, raffle.ID, winners, true); err != nil {
		writeServerError(w, r, "Failed to save raffle winners", err)
		return
	}

	raffle.CreatedAt = time.Now()
	writeJSON(w, http.StatusCreated, newToolRaffle(raffle))
}

// webRaffle loads the raffle of the path and checks access like the old pages: raffles without owner are public, others
// are for the owner and the users who opened the share link. Missing and forbidden raffles both answer 404.
func (h *handler) webRaffle(w http.ResponseWriter, r *http.Request) (*database.Raffle, bool) {
	_, raffle, err := h.getAuthorizedRaffle(r.Context(), r, r.PathValue("token"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Raffle not found")
			return nil, false
		}
		writeServerError(w, r, "Failed to get raffle", err)
		return nil, false
	}
	return raffle, true
}

func (h *handler) raffleLive(ctx context.Context, r *http.Request, raffle *database.Raffle) (toolRaffleLive, error) {
	rows, err := h.DB.GetRaffleWinners(ctx, raffle.ID)
	if err != nil {
		return toolRaffleLive{}, err
	}
	winners, _, past := splitRaffleWinners(rows, "", raffle.Token)
	// The website shows winners on big cards.
	for _, list := range [][]models.Winner{winners, past} {
		for i := range list {
			list[i].AvatarURL = toolsImageSize(list[i].AvatarURL, 128)
		}
	}

	var blocked []models.Member
	if raffle.UserID != "" {
		members, err := h.DB.GetDiscordUserRaffleBlockedMembers(ctx, raffle.UserID)
		if err != nil {
			return toolRaffleLive{}, err
		}
		blocked = make([]models.Member, len(members))
		for i, member := range members {
			blocked[i] = models.NewImportedMember(member, 64)
		}
	}

	access, err := h.DB.GetRaffleUsers(ctx, raffle.ID)
	if err != nil {
		return toolRaffleLive{}, err
	}
	users := make([]models.DiscordUser, len(access))
	for i, user := range access {
		users[i] = models.NewDiscordUser(user)
	}

	return toolRaffleLive{
		Winners:        toolsNonNil(winners),
		PastWinners:    toolsNonNil(past),
		BlockedMembers: toolsNonNil(blocked),
		Users:          users,
		CanBlock:       raffleCanBlock(r, raffle),
	}, nil
}

func (h *handler) writeRaffleDetail(w http.ResponseWriter, r *http.Request, raffle *database.Raffle) {
	ctx := r.Context()
	live, err := h.raffleLive(ctx, r, raffle)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle winners", err)
		return
	}
	events, err := h.fetchRaffleRenderEvents(ctx, "", raffle.Events)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle events", err)
		return
	}
	writeJSON(w, http.StatusOK, toolRaffleDetail{
		toolRaffle:     newToolRaffle(*raffle),
		toolRaffleLive: live,
		Events:         toolsNonNil(events),
	})
}

func (h *handler) writeRaffleLive(w http.ResponseWriter, r *http.Request, raffle *database.Raffle) {
	live, err := h.raffleLive(r.Context(), r, raffle)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle winners", err)
		return
	}
	writeJSON(w, http.StatusOK, live)
}

// reloadRaffle reads the raffle again after a change.
func (h *handler) reloadRaffle(w http.ResponseWriter, r *http.Request, raffle *database.Raffle) (*database.Raffle, bool) {
	updated, err := h.DB.GetRaffleByToken(r.Context(), raffle.Token)
	if err != nil {
		writeServerError(w, r, "Failed to get raffle", err)
		return nil, false
	}
	return updated, true
}

func (h *handler) WebRaffle(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

func (h *handler) WebRaffleWinners(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

func (h *handler) WebUpdateRaffle(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	var req toolRaffleSettings
	if !decodeJSON(w, r, &req) {
		return
	}
	title, titleErr := cleanRaffleTitle(req.Title)
	if titleErr != "" {
		writeError(w, http.StatusBadRequest, titleErr)
		return
	}
	if req.WinnerCount < 1 {
		writeError(w, http.StatusBadRequest, "Number of winners must be at least 1")
		return
	}
	if err := h.DB.UpdateRaffleSettings(r.Context(), raffle.ID, title, req.WinnerCount, req.OnlyCheckedIn, req.SingleEntry); err != nil {
		writeServerError(w, r, "Failed to save the raffle", err)
		return
	}
	if raffle, ok = h.reloadRaffle(w, r, raffle); !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

// WebRerunRaffle draws new winners. Confirmed winners stay as past winners, the others are replaced.
func (h *handler) WebRerunRaffle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	if err := h.DB.RunRaffleDraw(ctx, raffle.ID, func(existing []database.RaffleWinnerWithMember) ([]string, error) {
		winners, err := h.raffleWinners(ctx, *raffle, existing)
		if err != nil {
			return nil, err
		}
		if len(winners) > 0 {
			members := make([]database.Member, 0, len(winners))
			for _, winner := range winners {
				members = append(members, database.Member{
					ID:          winner.ID,
					Username:    winner.Username,
					DisplayName: winner.DisplayName,
					AvatarURL:   winner.AvatarURL,
					RawJSON:     winner.Raw,
				})
			}
			if err = h.DB.InsertMembers(ctx, members); err != nil {
				return nil, err
			}
		}
		memberIDs := make([]string, 0, len(winners))
		for _, winner := range winners {
			memberIDs = append(memberIDs, winner.ID)
		}
		return memberIDs, nil
	}); err != nil {
		writeServerError(w, r, "Failed to run the raffle again", err)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

// WebJoinRaffle gives the logged-in user access to a raffle through its share link.
func (h *handler) WebJoinRaffle(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	raffle, err := h.DB.GetRaffleByToken(ctx, strings.TrimSpace(r.PathValue("token")))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Raffle not found")
			return
		}
		writeServerError(w, r, "Failed to get raffle", err)
		return
	}
	if err = h.DB.AddRaffleUser(ctx, raffle.ID, session.UserID); err != nil {
		writeServerError(w, r, "Failed to open the raffle", err)
		return
	}
	writeJSON(w, http.StatusOK, newToolRaffle(*raffle))
}

func (h *handler) WebAddRaffleEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	var req toolEventsChange
	if !decodeJSON(w, r, &req) {
		return
	}
	_, all := toolsEventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	if len(all) > raffleEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of events to add to %d, got %d", raffleEventLimit, len(all)))
		return
	}
	eventIDs, err := h.toolsResolveEventIDs(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to fetch events for raffle", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to fetch events: "+err.Error())
		return
	}
	if count := countUniqueEventIDs(raffle.Events, eventIDs); count > raffleEventLimit {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("A raffle can't have more than %d events, it would have %d", raffleEventLimit, count))
		return
	}
	if err = h.DB.AppendRaffleEvents(ctx, raffle.ID, eventIDs); err != nil {
		writeServerError(w, r, "Failed to add events", err)
		return
	}
	if raffle, ok = h.reloadRaffle(w, r, raffle); !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

func (h *handler) WebRemoveRaffleEvents(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	var req toolEventsChange
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.EventIDs) == 0 {
		writeError(w, http.StatusBadRequest, "Pick at least one event to remove")
		return
	}
	if err := h.DB.RemoveRaffleEvents(r.Context(), raffle.ID, req.EventIDs); err != nil {
		writeServerError(w, r, "Failed to remove events", err)
		return
	}
	if raffle, ok = h.reloadRaffle(w, r, raffle); !ok {
		return
	}
	h.writeRaffleDetail(w, r, raffle)
}

// WebConfirmRaffleWinner marks a winner as confirmed. When someone else was faster, it answers 409 with who did it.
func (h *handler) WebConfirmRaffleWinner(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))
	updated, err := h.DB.ConfirmRaffleWinner(ctx, raffle.ID, memberID, auth.GetSession(r).UserID)
	if err != nil {
		writeServerError(w, r, "Failed to confirm the winner", err)
		return
	}
	if !updated {
		notice := h.raffleConfirmNotice(ctx, raffle.ID, memberID)
		message := notice.Person + " is no longer a current winner"
		if !notice.Gone {
			message = notice.Person + " was already confirmed"
			if notice.Marker != "" {
				message += " by " + notice.Marker
			}
		}
		writeError(w, http.StatusConflict, message)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

func (h *handler) WebUnconfirmRaffleWinner(w http.ResponseWriter, r *http.Request) {
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	if _, err := h.DB.UnconfirmRaffleWinner(r.Context(), raffle.ID, strings.TrimSpace(r.PathValue("member_id"))); err != nil {
		writeServerError(w, r, "Failed to unmark the winner", err)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

func (h *handler) WebRaffleBlock(w http.ResponseWriter, r *http.Request) {
	h.webRaffleBlock(w, r, true)
}

func (h *handler) WebRaffleUnblock(w http.ResponseWriter, r *http.Request) {
	h.webRaffleBlock(w, r, false)
}

// webRaffleBlock blocks or unblocks a member from all raffles of the owner. Blocking also removes them as a current
// winner of this raffle.
func (h *handler) webRaffleBlock(w http.ResponseWriter, r *http.Request, block bool) {
	ctx := r.Context()
	raffle, ok := h.webRaffle(w, r)
	if !ok {
		return
	}
	if !raffleCanBlock(r, raffle) {
		writeError(w, http.StatusForbidden, "Only the owner of the raffle can change the block list")
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))
	if memberID == "" {
		writeError(w, http.StatusBadRequest, "Member ID is required")
		return
	}

	if block {
		if _, err := h.DB.GetMember(ctx, memberID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusNotFound, "Member not found")
				return
			}
			writeServerError(w, r, "Failed to block the member", err)
			return
		}
		if err := h.DB.AddDiscordUserRaffleBlockedMember(ctx, raffle.UserID, memberID); err != nil {
			writeServerError(w, r, "Failed to block the member", err)
			return
		}
		if err := h.DB.DeleteCurrentRaffleWinner(ctx, raffle.ID, memberID); err != nil {
			writeServerError(w, r, "Failed to block the member", err)
			return
		}
	} else if err := h.DB.RemoveDiscordUserRaffleBlockedMember(ctx, raffle.UserID, memberID); err != nil {
		writeServerError(w, r, "Failed to unblock the member", err)
		return
	}
	h.writeRaffleLive(w, r, raffle)
}

type toolBlockedMember struct {
	models.Member
	ImportedAt time.Time `json:"importedAt"`
	// Blocked is set in search results for members who are already on the list.
	Blocked bool `json:"blocked"`
}

type toolBlockSearch struct {
	Members []toolBlockedMember `json:"members"`
	// Limited is true when there were more results than shown.
	Limited bool `json:"limited"`
}

func (h *handler) raffleBlocklist(ctx context.Context, userID string) ([]toolBlockedMember, error) {
	blocked, err := h.DB.GetDiscordUserRaffleBlockedMembers(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]toolBlockedMember, len(blocked))
	for i, member := range blocked {
		out[i] = toolBlockedMember{Member: models.NewImportedMember(member, 64), ImportedAt: member.ImportedAt, Blocked: true}
	}
	return out, nil
}

func (h *handler) writeRaffleBlocklist(w http.ResponseWriter, r *http.Request, userID string) {
	list, err := h.raffleBlocklist(r.Context(), userID)
	if err != nil {
		writeServerError(w, r, "Failed to get blocked members", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// WebRaffleBlocklist lists the members the user blocked from all their raffles.
func (h *handler) WebRaffleBlocklist(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	h.writeRaffleBlocklist(w, r, session.UserID)
}

// WebRaffleBlocklistSearch finds members to block by username, display name or id.
func (h *handler) WebRaffleBlocklistSearch(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(query)) < 2 {
		writeJSON(w, http.StatusOK, toolBlockSearch{Members: []toolBlockedMember{}})
		return
	}

	members, err := h.DB.SearchMembers(ctx, query, raffleBlockedSearchLimit)
	if err != nil {
		writeServerError(w, r, "Failed to search members", err)
		return
	}
	blockedIDs, err := h.DB.GetDiscordUserRaffleBlockedMemberIDs(ctx, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to get blocked members", err)
		return
	}
	blocked := make(map[string]bool, len(blockedIDs))
	for _, id := range blockedIDs {
		blocked[id] = true
	}

	out := make([]toolBlockedMember, len(members))
	for i, member := range members {
		out[i] = toolBlockedMember{Member: models.NewImportedMember(member, 64), ImportedAt: member.ImportedAt, Blocked: blocked[member.ID]}
	}
	writeJSON(w, http.StatusOK, toolBlockSearch{Members: out, Limited: len(members) >= raffleBlockedSearchLimit})
}

func (h *handler) WebRaffleBlocklistAdd(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var req struct {
		MemberID string `json:"memberId"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	memberID := strings.TrimSpace(req.MemberID)
	if memberID == "" {
		writeError(w, http.StatusBadRequest, "Member ID is required")
		return
	}
	if _, err := h.DB.GetMember(ctx, memberID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Member not found")
			return
		}
		writeServerError(w, r, "Failed to block the member", err)
		return
	}
	if err := h.DB.AddDiscordUserRaffleBlockedMember(ctx, session.UserID, memberID); err != nil {
		writeServerError(w, r, "Failed to block the member", err)
		return
	}
	h.writeRaffleBlocklist(w, r, session.UserID)
}

func (h *handler) WebRaffleBlocklistRemove(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	memberID := strings.TrimSpace(r.PathValue("member_id"))
	if err := h.DB.RemoveDiscordUserRaffleBlockedMember(r.Context(), session.UserID, memberID); err != nil {
		writeServerError(w, r, "Failed to unblock the member", err)
		return
	}
	h.writeRaffleBlocklist(w, r, session.UserID)
}

// toolsImageSize asks for another size of one of our /images URLs.
func toolsImageSize(imageURL string, size int) string {
	if imageURL == "" {
		return ""
	}
	base, _, _ := strings.Cut(imageURL, "?")
	return fmt.Sprintf("%s?size=%d", base, size)
}
