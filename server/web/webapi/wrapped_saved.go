package webapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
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
	Version int       `json:"version"`
	SavedAt time.Time `json:"savedAt"`
	SavedBy string    `json:"savedBy"`
	// Mine is whether the current user saved it.
	Mine bool `json:"mine"`
}

func newWrappedSaved(saved dbsqlc.GetSavedWrappedRow, userID string) *WrappedSaved {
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
