package tracker

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/database"
)

const (
	// wrappedMaxProjectSize leaves room for about 70 photos, which the browser scales down before.
	wrappedMaxProjectSize = 25 << 20
	wrappedMaxPosterSize  = 1 << 20
	wrappedMaxExcluded    = 100
	wrappedPosterPrefix   = "data:image/jpeg;base64,"
)

// WrappedSaved describes the Wrapped that is saved for a club and year.
type WrappedSaved struct {
	Version int64     `json:"version"`
	SavedAt time.Time `json:"savedAt"`
	SavedBy string    `json:"savedBy"`
	// Mine is whether the current user saved it.
	Mine bool `json:"mine"`
}

func newWrappedSaved(saved database.SavedWrapped, userID string) *WrappedSaved {
	s := &WrappedSaved{
		Version: saved.Version,
		SavedAt: saved.SavedAt,
		SavedBy: "someone",
		Mine:    saved.SavedBy != nil && *saved.SavedBy == userID,
	}
	if saved.SavedByName != nil {
		s.SavedBy = *saved.SavedByName
	}
	return s
}

// wrappedYear reads the year from the query. It answers the request itself and returns false when it is invalid.
func wrappedYear(w http.ResponseWriter, r *http.Request) (int, bool) {
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year <= 2000 || year > time.Now().UTC().Year()+1 {
		http.Error(w, "Invalid year", http.StatusBadRequest)
		return 0, false
	}
	return year, true
}

func wrappedError(w http.ResponseWriter, r *http.Request, message string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	slog.ErrorContext(r.Context(), message, slog.String("club_id", r.PathValue("club_id")), slog.Any("err", err))
	http.Error(w, message, http.StatusInternalServerError)
}

func writeWrappedJSON(w http.ResponseWriter, r *http.Request, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.ErrorContext(r.Context(), "Failed to write wrapped JSON", slog.Any("err", err))
	}
}

// TrackerClubWrappedData returns the numbers of a Wrapped as JSON, without the members in the exclude parameters.
// With only_ca=true it only counts events by Community Ambassadors.
func (h *handler) TrackerClubWrappedData(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	year, ok := wrappedYear(w, r)
	if !ok {
		return
	}

	club, err := h.DB.GetClub(ctx, r.PathValue("club_id"))
	if err != nil {
		wrappedError(w, r, "Failed to fetch club", err)
		return
	}
	excluded := r.URL.Query()["exclude"]
	if len(excluded) > wrappedMaxExcluded {
		http.Error(w, fmt.Sprintf("At most %d trainers can be left out", wrappedMaxExcluded), http.StatusBadRequest)
		return
	}
	data, err := h.wrappedData(ctx, *club, year, r.URL.Query().Get("only_ca") == "true", excluded)
	if err != nil {
		wrappedError(w, r, "Failed to fetch the club's numbers", err)
		return
	}
	writeWrappedJSON(w, r, data)
}

// TrackerClubWrappedSaved returns the project that is saved for the club and year.
func (h *handler) TrackerClubWrappedSaved(w http.ResponseWriter, r *http.Request) {
	year, ok := wrappedYear(w, r)
	if !ok {
		return
	}

	project, err := h.DB.GetSavedWrappedProject(r.Context(), r.PathValue("club_id"), year)
	if err != nil {
		wrappedError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, project)
}

// TrackerClubWrappedPoster returns the title picture of the saved Wrapped.
func (h *handler) TrackerClubWrappedPoster(w http.ResponseWriter, r *http.Request) {
	year, ok := wrappedYear(w, r)
	if !ok {
		return
	}

	poster, err := h.DB.GetSavedWrappedPoster(r.Context(), r.PathValue("club_id"), year)
	if err != nil {
		wrappedError(w, r, "Failed to fetch the picture", err)
		return
	}
	// The URL contains the version, so it never changes.
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(poster)
}

// TrackerClubWrappedSave saves a project for the club and year. There is only one, so it replaces the last one.
// Everybody with access to the tracker may save, the page asks users to only do it for their own club.
func (h *handler) TrackerClubWrappedSave(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	clubID := r.PathValue("club_id")
	session := auth.GetSession(r)
	year, ok := wrappedYear(w, r)
	if !ok {
		return
	}
	var version int64
	if v := r.URL.Query().Get("version"); v != "" {
		var err error
		if version, err = strconv.ParseInt(v, 10, 64); err != nil {
			http.Error(w, "Invalid version", http.StatusBadRequest)
			return
		}
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, wrappedMaxProjectSize))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "This Wrapped is too large. Remove some photos and try again.", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Failed to read the Wrapped", http.StatusBadRequest)
		return
	}
	poster, err := parseWrappedProject(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err = h.DB.GetClub(ctx, clubID); err != nil {
		wrappedError(w, r, "Failed to fetch club", err)
		return
	}
	replaced, err := h.DB.SaveWrapped(ctx, clubID, year, version, string(body), poster, session.UserID)
	if err != nil {
		wrappedError(w, r, "Failed to save the Wrapped", err)
		return
	}
	saved, err := h.DB.GetSavedWrapped(ctx, clubID, year)
	if err != nil {
		wrappedError(w, r, "Failed to fetch the saved Wrapped", err)
		return
	}
	if !replaced {
		// Tell the page about the other version, so it can ask what to do.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
	}
	writeWrappedJSON(w, r, newWrappedSaved(*saved, session.UserID))
}

// TrackerClubWrappedDelete removes the saved Wrapped of the club and year.
func (h *handler) TrackerClubWrappedDelete(w http.ResponseWriter, r *http.Request) {
	year, ok := wrappedYear(w, r)
	if !ok {
		return
	}

	if err := h.DB.DeleteSavedWrapped(r.Context(), r.PathValue("club_id"), year); err != nil {
		wrappedError(w, r, "Failed to remove the saved Wrapped", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseWrappedProject checks that body is an exported project and returns its title picture, nil without one.
func parseWrappedProject(body []byte) ([]byte, error) {
	var parsed struct {
		Type    string                     `json:"type"`
		Project map[string]json.RawMessage `json:"project"`
		Poster  string                     `json:"poster"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.Type != "campfire-wrapped" || len(parsed.Project) == 0 {
		return nil, errors.New("this is not a Wrapped project")
	}
	if parsed.Poster == "" {
		return nil, nil
	}

	encoded, ok := strings.CutPrefix(parsed.Poster, wrappedPosterPrefix)
	if !ok {
		return nil, errors.New("the title picture is not a JPEG")
	}
	poster, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || http.DetectContentType(poster) != "image/jpeg" {
		return nil, errors.New("the title picture is not a JPEG")
	}
	if len(poster) > wrappedMaxPosterSize {
		return nil, errors.New("the title picture is too large")
	}
	return poster, nil
}

func wrappedPosterURL(saved database.SavedWrapped) string {
	if !saved.HasPoster {
		return ""
	}
	return fmt.Sprintf("/tracker/club/%s/wrapped/poster?year=%d&v=%d", url.PathEscape(saved.ClubID), saved.Year, saved.Version)
}
