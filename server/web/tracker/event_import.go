package tracker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/topi314/campfire-tools/internal/tsync"
	"github.com/topi314/campfire-tools/server/campfire"
)

func (h *handler) importAllEvents(ctx context.Context, eventIDs []string) error {
	var (
		events []campfire.Event
		mu     sync.Mutex
	)

	var eg tsync.ErrorGroup
	for _, eventID := range eventIDs {
		eg.Go(func() error {
			event, err := h.fetchEvent(ctx, eventID)
			if err != nil {
				return fmt.Errorf("failed to fetch event %q: %w", eventID, err)
			}
			if event.ID == "" {
				return nil
			}

			mu.Lock()
			events = append(events, *event)
			mu.Unlock()

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return fmt.Errorf("failed to fetch events: %w", err)
	}

	if len(events) == 0 {
		return errors.New("no valid events to import")
	}

	slog.InfoContext(ctx, "Fetched all events", slog.Int("count", len(events)))

	return h.bulkProcessEvents(ctx, events)
}
