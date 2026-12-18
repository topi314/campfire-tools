package webapi

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const (
	wrappedMusicPath = "/api/web/wrapped/music/"
)

// wrappedGallery is what the Wrapped page shows: the saved Wrappeds and the clubs one can be made for.
type wrappedGallery struct {
	Clubs []ClubWithEvents `json:"clubs"`
	Saved []savedWrapped   `json:"saved"`
}

// savedWrapped is a saved Wrapped in the gallery.
type savedWrapped struct {
	ClubID    string    `json:"clubId"`
	ClubName  string    `json:"clubName"`
	AvatarURL string    `json:"avatarUrl"`
	Year      int       `json:"year"`
	Version   int       `json:"version"`
	SavedAt   time.Time `json:"savedAt"`
	PosterURL string    `json:"posterUrl"`
	SavedBy   string    `json:"savedBy"`
}

// wrappedInfo tells which years a club has and what is saved for one of them.
type wrappedInfo struct {
	Club  Club          `json:"club"`
	Year  int           `json:"year"`
	Years []int         `json:"years"`
	Saved *WrappedSaved `json:"saved"`
}

// wrappedDataResponse are the numbers of a Wrapped, with the years to pick from and what is saved for the year.
type wrappedDataResponse struct {
	WrappedData
	Years []int `json:"years"`
}

func (h *handler) listWrapped(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	clubs, err := h.userClubs(ctx, session.UserID, "")
	if err != nil {
		writeServerError(w, r, "Failed to fetch clubs", err)
		return
	}
	// Without events there is nothing to look back at.
	clubs = slices.DeleteFunc(clubs, func(c ClubWithEvents) bool { return c.Events == 0 })

	saved, err := h.DB.GetSavedWrappeds(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to fetch saved Wrappeds", err)
		return
	}
	cards := make([]savedWrapped, 0, len(saved))
	for _, s := range saved {
		card := savedWrapped{
			ClubID:    s.ID,
			ClubName:  s.Name,
			AvatarURL: server.ImageURL(s.AvatarURL, wrappedAvatarSize),
			Year:      s.Year,
			Version:   s.Version,
			SavedAt:   s.SavedAt,
			PosterURL: wrappedPosterURL(dbsqlc.GetSavedWrappedRow(s)),
		}
		if s.SavedByName != nil {
			card.SavedBy = *s.SavedByName
		}
		cards = append(cards, card)
	}

	writeJSON(w, http.StatusOK, wrappedGallery{Clubs: clubs, Saved: cards})
}

func wrappedPosterURL(saved dbsqlc.GetSavedWrappedRow) string {
	if !saved.HasPoster {
		return ""
	}
	return fmt.Sprintf("/api/web/clubs/%s/wrapped/poster?year=%d&v=%d", url.PathEscape(saved.ID), saved.Year, saved.Version)
}

// wrappedYear reads the year from the query, the current one when there is none. It answers the request itself and
// returns false when it is invalid.
func wrappedYear(w http.ResponseWriter, r *http.Request, optional bool) (int, bool) {
	now := time.Now().UTC()
	raw := r.URL.Query().Get("year")
	if raw == "" && optional {
		return now.Year(), true
	}
	year, err := strconv.Atoi(raw)
	if err != nil || year <= 2000 || year > now.Year()+1 {
		writeError(w, http.StatusBadRequest, "Invalid year")
		return 0, false
	}
	return year, true
}

// loadWrappedClub fetches the club of the request. It answers the request itself and returns false when that fails.
func (h *handler) loadWrappedClub(w http.ResponseWriter, r *http.Request) (*database.ClubWithCreator, bool) {
	club, err := h.DB.GetClub(r.Context(), r.PathValue("club_id"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Club not found")
		return nil, false
	}
	if err != nil {
		writeServerError(w, r, "Failed to fetch the club", err)
		return nil, false
	}
	return club, true
}

// wrappedYears returns the years of a club with events and year, newest first.
func (h *handler) wrappedYears(r *http.Request, clubID string, year int) ([]int, error) {
	years, err := h.DB.GetClubEventYears(r.Context(), clubID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(years, year) {
		years = append(years, year)
	}
	slices.Sort(years)
	slices.Reverse(years)
	return years, nil
}

// loadSavedWrapped returns what is saved for the club and year, nil when nothing is.
func (h *handler) loadSavedWrapped(r *http.Request, clubID string, year int, userID string) (*WrappedSaved, error) {
	s, err := h.DB.GetSavedWrapped(r.Context(), dbsqlc.GetSavedWrappedParams{Club: clubID, Year: year})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return newWrappedSaved(s, userID), nil
}

func (h *handler) getWrappedInfo(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	year, ok := wrappedYear(w, r, true)
	if !ok {
		return
	}
	club, ok := h.loadWrappedClub(w, r)
	if !ok {
		return
	}

	years, err := h.wrappedYears(r, club.Club.ID, year)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the years of the club", err)
		return
	}
	saved, err := h.loadSavedWrapped(r, club.Club.ID, year, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}

	writeJSON(w, http.StatusOK, wrappedInfo{
		Club:  NewClub(*club),
		Year:  year,
		Years: years,
		Saved: saved,
	})
}

// getWrappedData returns the numbers of a Wrapped, without the members in the exclude parameters. With
// only_ca=true it only counts events by Community Ambassadors.
func (h *handler) getWrappedData(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	year, ok := wrappedYear(w, r, true)
	if !ok {
		return
	}
	excluded := r.URL.Query()["exclude"]
	if len(excluded) > wrappedMaxExcluded {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("At most %d trainers can be left out", wrappedMaxExcluded))
		return
	}
	club, ok := h.loadWrappedClub(w, r)
	if !ok {
		return
	}

	data, err := h.wrappedData(r.Context(), *club, year, r.URL.Query().Get("only_ca") == "true", excluded)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the club's numbers", err)
		return
	}
	if data.Saved, err = h.loadSavedWrapped(r, club.Club.ID, year, session.UserID); err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	years, err := h.wrappedYears(r, club.Club.ID, year)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the years of the club", err)
		return
	}

	writeJSON(w, http.StatusOK, wrappedDataResponse{WrappedData: data, Years: years})
}

// getWrappedMember returns the member of the year stats for one trainer.
func (h *handler) getWrappedMember(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	ctx := r.Context()
	clubID := r.PathValue("club_id")
	memberID := r.PathValue("member_id")

	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 2000 || year > 9999 {
		writeError(w, http.StatusBadRequest, "Invalid year")
		return
	}
	from := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)

	member, err := h.DB.GetMember(ctx, memberID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Trainer not found")
		return
	}
	if err != nil {
		writeServerError(w, r, "Failed to fetch the trainer", err)
		return
	}
	rsvps, err := h.DB.GetClubWrappedMemberRSVPs(ctx, dbsqlc.GetClubWrappedMemberRSVPsParams{Member: memberID, Club: clubID, EndTime: from.AddDate(1, 0, 0)})
	if err != nil {
		writeServerError(w, r, "Failed to fetch the trainer's stats", err)
		return
	}

	stats := buildWrappedMember(*member, rsvps, from, time.Now().UTC(), r.URL.Query().Get("only_ca") == "true")
	if stats.CheckIns == 0 {
		writeError(w, http.StatusNotFound, "This trainer has no check-ins at this club in that year")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// getSavedWrapped returns the project that is saved for the club and year, as it was saved.
func (h *handler) getSavedWrapped(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	year, ok := wrappedYear(w, r, false)
	if !ok {
		return
	}

	project, err := h.DB.GetSavedWrappedProject(r.Context(), dbsqlc.GetSavedWrappedProjectParams{Club: r.PathValue("club_id"), Year: year})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Nothing is saved for this year")
		return
	}
	if err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, project)
}

// getWrappedPoster returns the title picture of the saved Wrapped.
func (h *handler) getWrappedPoster(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	year, ok := wrappedYear(w, r, false)
	if !ok {
		return
	}

	poster, err := h.DB.GetSavedWrappedPoster(r.Context(), dbsqlc.GetSavedWrappedPosterParams{Club: r.PathValue("club_id"), Year: year})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "There is no picture")
		return
	}
	if err != nil {
		writeServerError(w, r, "Failed to fetch the picture", err)
		return
	}
	// The URL contains the version, so it never changes.
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(poster)
}

// saveWrapped saves a project for the club and year. There is only one, so it replaces the last one, but only
// when the version query is the one that is saved now (0 for none). Otherwise it answers 409 with what is saved.
// Everybody with access to the tracker may save, the page asks users to only do it for their own club.
func (h *handler) saveWrapped(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := r.PathValue("club_id")
	year, ok := wrappedYear(w, r, false)
	if !ok {
		return
	}
	var version int
	if v := r.URL.Query().Get("version"); v != "" {
		var err error
		if version, err = strconv.Atoi(v); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid version")
			return
		}
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, wrappedMaxProjectSize))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "This Wrapped is too large. Remove some photos and try again.")
			return
		}
		writeError(w, http.StatusBadRequest, "Failed to read the Wrapped")
		return
	}
	poster, err := parseWrappedProject(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if _, ok = h.loadWrappedClub(w, r); !ok {
		return
	}
	replaced, err := h.DB.SaveWrapped(ctx, dbsqlc.SaveWrappedParams{
		Club:        clubID,
		Year:        year,
		Project:     string(body),
		Poster:      poster,
		SavedBy:     session.UserID,
		SeenVersion: version,
	})
	if err != nil {
		writeServerError(w, r, "Failed to save the Wrapped", err)
		return
	}
	saved, err := h.DB.GetSavedWrapped(ctx, dbsqlc.GetSavedWrappedParams{Club: clubID, Year: year})
	if err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	status := http.StatusOK
	if replaced == 0 {
		// Tell the page about the other version, so it can ask what to do.
		status = http.StatusConflict
	}
	writeJSON(w, status, newWrappedSaved(saved, session.UserID))
}

// deleteWrapped removes the saved Wrapped of the club and year.
func (h *handler) deleteWrapped(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	year, ok := wrappedYear(w, r, false)
	if !ok {
		return
	}

	if err := h.DB.DeleteSavedWrapped(r.Context(), dbsqlc.DeleteSavedWrappedParams{Club: r.PathValue("club_id"), Year: year}); err != nil {
		writeServerError(w, r, "Failed to remove the saved Wrapped", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getWrappedMusic serves an audio file from the configured music folder. Only names from the folder listing are
// served, so a request can never leave the folder.
func (h *handler) getWrappedMusic(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	name := r.PathValue("name")
	dir := h.Cfg.Wrapped.MusicDir
	if dir == "" || !slices.Contains(h.wrappedMusicFiles(), name) {
		writeError(w, http.StatusNotFound, "Track not found")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, filepath.Join(dir, name))
}
