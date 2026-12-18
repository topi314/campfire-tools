package webapi

import (
	"context"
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
