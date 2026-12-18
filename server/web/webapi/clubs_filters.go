package webapi

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/internal/xquery"
	"github.com/topi314/campfire-tools/internal/xtime"
)

func (h *handler) getEventCreators(ctx context.Context, clubID string) ([]Member, error) {
	members, err := h.DB.GetClubEventCreators(ctx, clubID)
	if err != nil {
		return nil, err
	}

	eventCreators := make([]Member, len(members))
	for i, m := range members {
		eventCreators[i] = NewMember(m, clubID, 32)
	}
	return eventCreators, nil
}

// eventsFilter is the filter above the stats, events and members of a club.
type eventsFilter struct {
	From     time.Time
	To       time.Time
	OnlyCA   bool
	Creator  string
	Category string
}

func parseEventsFilter(query url.Values) eventsFilter {
	to := xquery.ParseTime(query, "to", time.Time{})
	if !to.IsZero() {
		to = to.Add(time.Hour*23 + time.Minute*59 + time.Second*59) // End of the day
	}
	return eventsFilter{
		From:     xquery.ParseTime(query, "from", time.Time{}),
		To:       to,
		OnlyCA:   xquery.ParseBool(query, "ca", false),
		Creator:  query.Get("creator"),
		Category: query.Get("category"),
	}
}

type quarterOption struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	From  string `json:"from"`
	To    string `json:"to"`
}

type categoryOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type eventsFilterOptions struct {
	Quarters   []quarterOption  `json:"quarters"`
	Creators   []Member         `json:"creators"`
	Categories []categoryOption `json:"categories"`
}

func listQuarters() []quarterOption {
	quarters := xtime.GetQuarters()
	result := make([]quarterOption, len(quarters))
	for i, quarter := range quarters {
		from, to := xtime.GetRangeFromQuarter(quarter.Value)
		result[i] = quarterOption{
			Name:  quarter.Name,
			Value: quarter.Value,
			From:  from.Format(time.DateOnly),
			To:    to.Format(time.DateOnly),
		}
	}
	return result
}

func newCategoryOptions(categories []string) []categoryOption {
	options := make([]categoryOption, len(categories))
	for i, category := range categories {
		options[i] = categoryOption{Value: category, Label: eventcategory.Format(category)}
	}
	return options
}

// WebClubFilters has the choices of the events filter of a club.
func (h *handler) getClubFilters(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	club, ok := h.clubFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	creators, err := h.getEventCreators(ctx, club.Club.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the event creators", err)
		return
	}
	categories, err := h.DB.GetClubEventCategories(ctx, club.Club.ID)
	if err != nil {
		writeServerError(w, r, "Failed to load the event categories", err)
		return
	}
	if creators == nil {
		creators = []Member{}
	}

	writeJSON(w, http.StatusOK, eventsFilterOptions{
		Quarters:   listQuarters(),
		Creators:   creators,
		Categories: newCategoryOptions(categories),
	})
}
