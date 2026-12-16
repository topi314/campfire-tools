package tracker

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

// WrappedCandidate is a trainer who can be excluded, or with check-ins also picked as member of the year.
type WrappedCandidate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Username is only set when it differs from the name, to keep the list small.
	Username  string `json:"username,omitempty"`
	AvatarURL string `json:"avatarURL,omitempty"`
	CheckIns  int    `json:"checkIns"`
}

// WrappedMemberStats are one trainer's numbers for the member of the year slide.
type WrappedMemberStats struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarURL"`
	CheckIns    int    `json:"checkIns"`
	// ShowUpRate is the share of RSVPs to finished events that became a check-in, in percent.
	ShowUpRate   float64 `json:"showUpRate"`
	MonthsActive int     `json:"monthsActive"`
	// Favorite is the event type with the most check-ins, empty when none of the events have one.
	Favorite string `json:"favorite"`
	// FirstCheckIn is the trainer's first check-in at this club in any year.
	FirstCheckIn time.Time `json:"firstCheckIn"`
}

// TrackerClubWrappedMember returns the member of the year stats for one trainer as JSON.
func (h *handler) TrackerClubWrappedMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	clubID := r.PathValue("club_id")
	memberID := r.PathValue("member_id")

	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 2000 || year > 9999 {
		http.Error(w, "Invalid year", http.StatusBadRequest)
		return
	}
	from := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)

	member, err := h.DB.GetMember(ctx, memberID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Trainer not found", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch wrapped member", slog.String("member_id", memberID), slog.Any("err", err))
		http.Error(w, "Failed to fetch trainer", http.StatusInternalServerError)
		return
	}
	rsvps, err := h.DB.GetClubWrappedMemberRSVPs(ctx, clubID, memberID, from.AddDate(1, 0, 0))
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch wrapped member RSVPs", slog.String("club_id", clubID), slog.String("member_id", memberID), slog.Any("err", err))
		http.Error(w, "Failed to fetch trainer stats", http.StatusInternalServerError)
		return
	}

	stats := buildWrappedMember(*member, rsvps, from, time.Now().UTC(), r.URL.Query().Get("only_ca") == "true")
	if stats.CheckIns == 0 {
		http.Error(w, "This trainer has no check-ins at this club in that year", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err = json.NewEncoder(w).Encode(stats); err != nil {
		slog.ErrorContext(ctx, "Failed to write wrapped member stats", slog.Any("err", err))
	}
}

// buildWrappedMember sums up a trainer's RSVPs since from. rsvps has to be sorted by time and may go back further.
// onlyCA leaves out events that weren't created by a Community Ambassador, but not for since when they are around.
func buildWrappedMember(member database.Member, rsvps []database.WrappedMemberRSVP, from time.Time, now time.Time, onlyCA bool) WrappedMemberStats {
	stats := WrappedMemberStats{
		ID:          member.ID,
		DisplayName: models.GetDisplayName(member.DisplayName, member.Username),
		AvatarURL:   wrappedAvatarURL(member.AvatarURL),
	}

	var rsvpCount, noShows int
	months := map[time.Month]struct{}{}
	categories := map[string]int{}
	for _, rsvp := range rsvps {
		checkedIn := rsvp.Status == "CHECKED_IN"
		if checkedIn && stats.FirstCheckIn.IsZero() {
			stats.FirstCheckIn = rsvp.Time
		}
		if rsvp.Time.Before(from) || (onlyCA && !rsvp.ByCA) {
			continue
		}
		if rsvp.EndTime.Before(now) && (checkedIn || rsvp.Status == "ACCEPTED") {
			rsvpCount++
			if !checkedIn {
				noShows++
			}
		}
		if !checkedIn {
			continue
		}
		stats.CheckIns++
		months[rsvp.Time.Month()] = struct{}{}
		category := cmp.Or(rsvp.Category, eventcategory.FromName(rsvp.CampfireLiveEventName))
		if category != eventcategory.Other && category != eventcategory.NoEvent {
			categories[category]++
		}
	}
	stats.MonthsActive = len(months)
	if rsvpCount > 0 {
		stats.ShowUpRate = 100 - noShowRate(noShows, rsvpCount)
	}
	for category, count := range categories {
		best := categories[stats.Favorite]
		if count > best || (count == best && category < stats.Favorite) {
			stats.Favorite = category
		}
	}
	return stats
}

// wrappedCandidates lists everyone who shows up in the numbers, most check-ins first.
func wrappedCandidates(members []database.WrappedMember) []WrappedCandidate {
	candidates := []WrappedCandidate{}
	for _, m := range members {
		if m.CheckIns == 0 && m.NoShows == 0 {
			continue
		}
		candidate := WrappedCandidate{
			ID:        m.ID,
			Name:      models.GetDisplayName(m.DisplayName, m.Username),
			AvatarURL: models.ImageURL(m.AvatarURL, wrappedIconSize),
			CheckIns:  m.CheckIns,
		}
		if m.Username != candidate.Name {
			candidate.Username = m.Username
		}
		candidates = append(candidates, candidate)
	}
	slices.SortFunc(candidates, func(a, b WrappedCandidate) int {
		return cmp.Or(cmp.Compare(b.CheckIns, a.CheckIns), strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID))
	})
	return candidates
}

func wrappedAvatarURL(avatarURL string) string {
	return cmp.Or(models.ImageURL(avatarURL, wrappedAvatarSize), "/static/default_avatar.png")
}
