package database

import (
	"context"
	"fmt"

	"github.com/topi314/campfire-tools/internal/eventcategory"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// InsertEvents creates or updates the events in one transaction, see dbsqlc.Queries.UpsertEvent.
func (d *Database) InsertEvents(ctx context.Context, events []Event) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		return insertEvents(ctx, q, events)
	})
}

// ImportEvent writes an event with its members and RSVPs in one transaction,
// so an event is never stored as finished without the RSVPs that came with it.
func (d *Database) ImportEvent(ctx context.Context, event Event, members []Member, rsvps []EventRSVP) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		if err := insertMembers(ctx, q, members); err != nil {
			return err
		}
		if err := insertEvents(ctx, q, []Event{event}); err != nil {
			return err
		}
		return insertEventRSVPs(ctx, q, rsvps)
	})
}

func insertEvents(ctx context.Context, q *dbsqlc.Queries, events []Event) error {
	for _, event := range events {
		if err := q.UpsertEvent(ctx, dbsqlc.UpsertEventParams{
			ID:                           event.ID,
			Name:                         event.Name,
			Details:                      event.Details,
			Address:                      event.Address,
			Location:                     event.Location,
			CreatorID:                    event.CreatorID,
			CoverPhotoURL:                event.CoverPhotoURL,
			Time:                         event.Time,
			EndTime:                      event.EndTime,
			Finished:                     event.Finished,
			DiscordInterested:            event.DiscordInterested,
			CreatedByCommunityAmbassador: event.CreatedByCommunityAmbassador,
			CampfireLiveEventID:          event.CampfireLiveEventID,
			CampfireLiveEventName:        event.CampfireLiveEventName,
			Category:                     event.Category,
			ClubID:                       event.ClubID,
			RawJSON:                      event.RawJSON,
		}); err != nil {
			return fmt.Errorf("failed to update event: %w", err)
		}
	}
	return nil
}

// outdatedEventCategories returns the live events whose events are stored with a category that isn't right anymore.
func (d *Database) outdatedEventCategories(ctx context.Context) ([]dbsqlc.GetLiveEventCategoryCountsRow, error) {
	counts, err := d.Queries.GetLiveEventCategoryCounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get outdated event categories: %w", err)
	}

	var outdated []dbsqlc.GetLiveEventCategoryCountsRow
	for _, c := range counts {
		if eventcategory.Correct(c.Category, c.CampfireLiveEventName) != c.Category {
			outdated = append(outdated, c)
		}
	}
	return outdated, nil
}

// CountOutdatedEventCategories returns how many events FixEventCategories would change.
func (d *Database) CountOutdatedEventCategories(ctx context.Context) (int, error) {
	outdated, err := d.outdatedEventCategories(ctx)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, o := range outdated {
		count += o.Events
	}
	return count, nil
}

// FixEventCategories corrects the stored categories, see eventcategory.Correct, and returns how many events it changed.
func (d *Database) FixEventCategories(ctx context.Context) (int, error) {
	outdated, err := d.outdatedEventCategories(ctx)
	if err != nil {
		return 0, err
	}
	if len(outdated) == 0 {
		return 0, nil
	}

	var params dbsqlc.ReplaceEventCategoriesParams
	for _, o := range outdated {
		params.Before = append(params.Before, o.Category)
		params.Names = append(params.Names, o.CampfireLiveEventName)
		params.After = append(params.After, eventcategory.Correct(o.Category, o.CampfireLiveEventName))
	}

	updated, err := d.Queries.ReplaceEventCategories(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("failed to fix event categories: %w", err)
	}

	return int(updated), nil
}

// GetClubEventCategories returns the categories of the events of a club, sorted by eventcategory.Sort.
func (d *Database) GetClubEventCategories(ctx context.Context, clubID string) ([]string, error) {
	categories, err := d.Queries.ListClubEventCategories(ctx, clubID)
	if err != nil {
		return nil, fmt.Errorf("failed to get club event categories: %w", err)
	}

	return eventcategory.Sort(categories), nil
}
