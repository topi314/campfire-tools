package tracker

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
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

// The routes of Wrapped all start with /api/web/clubs/{club_id}/wrapped/, so they never clash with other club routes.
func (h *handler) wrappedWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/web/wrapped", h.WebWrappedGallery)
	mux.HandleFunc("GET /api/web/wrapped/music/{name}", h.WebWrappedMusic)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/info", h.WebClubWrappedInfo)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/data", h.WebClubWrappedData)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/member/{member_id}", h.WebClubWrappedMember)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/poster", h.WebClubWrappedPoster)
	mux.HandleFunc("GET /api/web/clubs/{club_id}/wrapped/saved", h.WebClubWrappedSaved)
	mux.HandleFunc("PUT /api/web/clubs/{club_id}/wrapped/saved", h.WebClubWrappedSave)
	mux.HandleFunc("DELETE /api/web/clubs/{club_id}/wrapped/saved", h.WebClubWrappedDelete)
}

const (
	legacyWrappedMusicPath = "/tracker/wrapped/music/"
	webWrappedMusicPath    = "/api/web/wrapped/music/"
)

// WebWrappedGallery is what the Wrapped page shows: the saved Wrappeds and the clubs one can be made for.
type WebWrappedGallery struct {
	Clubs []models.ClubWithEvents `json:"clubs"`
	Saved []WebSavedWrapped       `json:"saved"`
}

// WebSavedWrapped is a saved Wrapped in the gallery.
type WebSavedWrapped struct {
	ClubID    string    `json:"clubId"`
	ClubName  string    `json:"clubName"`
	AvatarURL string    `json:"avatarUrl"`
	Year      int       `json:"year"`
	Version   int64     `json:"version"`
	SavedAt   time.Time `json:"savedAt"`
	PosterURL string    `json:"posterUrl"`
	SavedBy   string    `json:"savedBy"`
}

// WebWrappedInfo tells which years a club has and what is saved for one of them.
type WebWrappedInfo struct {
	Club  models.Club   `json:"club"`
	Year  int           `json:"year"`
	Years []int         `json:"years"`
	Saved *WrappedSaved `json:"saved"`
}

// WebWrappedData are the numbers of a Wrapped, with the years to pick from and what is saved for the year.
type WebWrappedData struct {
	WrappedData
	Years []int `json:"years"`
}

func (h *handler) WebWrappedGallery(w http.ResponseWriter, r *http.Request) {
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
	clubs = slices.DeleteFunc(clubs, func(c models.ClubWithEvents) bool { return c.Events == 0 })

	saved, err := h.DB.GetSavedWrappeds(ctx)
	if err != nil {
		writeServerError(w, r, "Failed to fetch saved Wrappeds", err)
		return
	}
	cards := make([]WebSavedWrapped, 0, len(saved))
	for _, s := range saved {
		card := WebSavedWrapped{
			ClubID:    s.ClubID,
			ClubName:  s.ClubName,
			AvatarURL: models.ImageURL(s.ClubAvatarURL, wrappedAvatarSize),
			Year:      s.Year,
			Version:   s.Version,
			SavedAt:   s.SavedAt,
			PosterURL: webWrappedPosterURL(s),
		}
		if s.SavedByName != nil {
			card.SavedBy = *s.SavedByName
		}
		cards = append(cards, card)
	}

	writeJSON(w, http.StatusOK, WebWrappedGallery{Clubs: clubs, Saved: cards})
}

func webWrappedPosterURL(saved database.SavedWrapped) string {
	if !saved.HasPoster {
		return ""
	}
	return fmt.Sprintf("/api/web/clubs/%s/wrapped/poster?year=%d&v=%d", url.PathEscape(saved.ClubID), saved.Year, saved.Version)
}

// webWrappedYear reads the year from the query, the current one when there is none. It answers the request itself and
// returns false when it is invalid.
func webWrappedYear(w http.ResponseWriter, r *http.Request, optional bool) (int, bool) {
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

// webWrappedClub fetches the club of the request. It answers the request itself and returns false when that fails.
func (h *handler) webWrappedClub(w http.ResponseWriter, r *http.Request) (*database.ClubWithCreator, bool) {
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

// webWrappedYears returns the years of a club with events and year, newest first.
func (h *handler) webWrappedYears(r *http.Request, clubID string, year int) ([]int, error) {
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

// webWrappedSaved returns what is saved for the club and year, nil when nothing is.
func (h *handler) webWrappedSaved(r *http.Request, clubID string, year int, userID string) (*WrappedSaved, error) {
	s, err := h.DB.GetSavedWrapped(r.Context(), clubID, year)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return newWrappedSaved(*s, userID), nil
}

func (h *handler) WebClubWrappedInfo(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	year, ok := webWrappedYear(w, r, true)
	if !ok {
		return
	}
	club, ok := h.webWrappedClub(w, r)
	if !ok {
		return
	}

	years, err := h.webWrappedYears(r, club.Club.ID, year)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the years of the club", err)
		return
	}
	saved, err := h.webWrappedSaved(r, club.Club.ID, year, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}

	writeJSON(w, http.StatusOK, WebWrappedInfo{
		Club:  models.NewClub(*club),
		Year:  year,
		Years: years,
		Saved: saved,
	})
}

// WebClubWrappedData returns the numbers of a Wrapped, without the members in the exclude parameters. With
// only_ca=true it only counts events by Community Ambassadors.
func (h *handler) WebClubWrappedData(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	year, ok := webWrappedYear(w, r, true)
	if !ok {
		return
	}
	excluded := r.URL.Query()["exclude"]
	if len(excluded) > wrappedMaxExcluded {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("At most %d trainers can be left out", wrappedMaxExcluded))
		return
	}
	club, ok := h.webWrappedClub(w, r)
	if !ok {
		return
	}

	data, err := h.wrappedData(r.Context(), *club, year, r.URL.Query().Get("only_ca") == "true", excluded)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the club's numbers", err)
		return
	}
	// Tracks of the music folder are served by the website API.
	for i, track := range data.Music {
		if name, ok := strings.CutPrefix(track.URL, legacyWrappedMusicPath); ok {
			data.Music[i].URL = webWrappedMusicPath + name
		}
	}
	if data.Saved, err = h.webWrappedSaved(r, club.Club.ID, year, session.UserID); err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	years, err := h.webWrappedYears(r, club.Club.ID, year)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the years of the club", err)
		return
	}

	writeJSON(w, http.StatusOK, WebWrappedData{WrappedData: data, Years: years})
}

// WebClubWrappedMember returns the member of the year stats for one trainer.
func (h *handler) WebClubWrappedMember(w http.ResponseWriter, r *http.Request) {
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
	rsvps, err := h.DB.GetClubWrappedMemberRSVPs(ctx, clubID, memberID, from.AddDate(1, 0, 0))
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

// WebClubWrappedSaved returns the project that is saved for the club and year, as it was saved.
func (h *handler) WebClubWrappedSaved(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	year, ok := webWrappedYear(w, r, false)
	if !ok {
		return
	}

	project, err := h.DB.GetSavedWrappedProject(r.Context(), r.PathValue("club_id"), year)
	if errors.Is(err, sql.ErrNoRows) {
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

// WebClubWrappedPoster returns the title picture of the saved Wrapped.
func (h *handler) WebClubWrappedPoster(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	year, ok := webWrappedYear(w, r, false)
	if !ok {
		return
	}

	poster, err := h.DB.GetSavedWrappedPoster(r.Context(), r.PathValue("club_id"), year)
	if errors.Is(err, sql.ErrNoRows) {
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

// WebClubWrappedSave saves a project for the club and year. There is only one, so it replaces the last one, but only
// when the version query is the one that is saved now (0 for none). Otherwise it answers 409 with what is saved.
// Everybody with access to the tracker may save, the page asks users to only do it for their own club.
func (h *handler) WebClubWrappedSave(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	clubID := r.PathValue("club_id")
	year, ok := webWrappedYear(w, r, false)
	if !ok {
		return
	}
	var version int64
	if v := r.URL.Query().Get("version"); v != "" {
		var err error
		if version, err = strconv.ParseInt(v, 10, 64); err != nil {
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

	if _, ok = h.webWrappedClub(w, r); !ok {
		return
	}
	replaced, err := h.DB.SaveWrapped(ctx, clubID, year, version, string(body), poster, session.UserID)
	if err != nil {
		writeServerError(w, r, "Failed to save the Wrapped", err)
		return
	}
	saved, err := h.DB.GetSavedWrapped(ctx, clubID, year)
	if err != nil {
		writeServerError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	status := http.StatusOK
	if !replaced {
		// Tell the page about the other version, so it can ask what to do.
		status = http.StatusConflict
	}
	writeJSON(w, status, newWrappedSaved(*saved, session.UserID))
}

// WebClubWrappedDelete removes the saved Wrapped of the club and year.
func (h *handler) WebClubWrappedDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	year, ok := webWrappedYear(w, r, false)
	if !ok {
		return
	}

	if err := h.DB.DeleteSavedWrapped(r.Context(), r.PathValue("club_id"), year); err != nil {
		writeServerError(w, r, "Failed to remove the saved Wrapped", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// WebWrappedMusic serves an audio file from the configured music folder. Only names from the folder listing are
// served, so a request can never leave the folder.
func (h *handler) WebWrappedMusic(w http.ResponseWriter, r *http.Request) {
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
