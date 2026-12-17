package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/topi314/campfire-tools/server/campfire"
)

const (
	// Pauses of the event resync, so it doesn't hammer Campfire or use up the tokens.
	resyncClubPause  = 5 * time.Second
	resyncEventPause = 2 * time.Second
	resyncClubTime   = 5 * time.Minute
	resyncEventTime  = 2 * time.Minute
)

var ErrResyncRunning = errors.New("an event resync is already running")

// EventResyncStatus is the progress of the last event resync.
type EventResyncStatus struct {
	Running     bool
	Stopping    bool
	StartedAt   time.Time
	FinishedAt  time.Time
	Clubs       int
	ClubsDone   int
	CurrentClub string
	// Checked is how many events Campfire listed, Missing how many of them weren't stored.
	Checked   int
	Missing   int
	Imported  int
	Failed    int
	LastError string
}

type eventResync struct {
	mu     sync.Mutex
	status EventResyncStatus
	cancel context.CancelFunc
}

// EventResyncStatus returns the progress of the running or last event resync.
func (s *Server) EventResyncStatus() EventResyncStatus {
	s.resync.mu.Lock()
	defer s.resync.mu.Unlock()
	return s.resync.status
}

// StartEventResync checks every available club with auto import on in the background, one after another,
// and imports each of its past and upcoming events that isn't stored yet.
func (s *Server) StartEventResync() error {
	s.resync.mu.Lock()
	defer s.resync.mu.Unlock()

	if s.resync.status.Running {
		return ErrResyncRunning
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.resync.cancel = cancel
	s.resync.status = EventResyncStatus{
		Running:   true,
		StartedAt: time.Now(),
	}

	go s.runEventResync(ctx)
	return nil
}

// StopEventResync stops the running event resync after the request in flight.
func (s *Server) StopEventResync() {
	s.resync.mu.Lock()
	defer s.resync.mu.Unlock()

	if s.resync.status.Running && s.resync.cancel != nil {
		s.resync.status.Stopping = true
		s.resync.cancel()
	}
}

func (s *Server) updateResync(update func(status *EventResyncStatus)) {
	s.resync.mu.Lock()
	defer s.resync.mu.Unlock()
	update(&s.resync.status)
}

func (s *Server) runEventResync(ctx context.Context) {
	defer func() {
		s.updateResync(func(status *EventResyncStatus) {
			status.Running = false
			status.Stopping = false
			status.CurrentClub = ""
			status.FinishedAt = time.Now()
		})
		s.resync.mu.Lock()
		s.resync.cancel()
		s.resync.mu.Unlock()
	}()

	clubs, err := s.DB.GetAutoImportClubRefs(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to get clubs for event resync", slog.Any("err", err))
		s.updateResync(func(status *EventResyncStatus) { status.LastError = err.Error() })
		return
	}
	s.updateResync(func(status *EventResyncStatus) { status.Clubs = len(clubs) })
	slog.InfoContext(ctx, "Starting event resync", slog.Int("clubs", len(clubs)))

	for i, club := range clubs {
		if i > 0 && !sleepCtx(ctx, resyncClubPause) {
			break
		}
		s.updateResync(func(status *EventResyncStatus) { status.CurrentClub = club.Name })

		if err = s.resyncClub(ctx, club.ID); err != nil {
			if ctx.Err() != nil {
				break
			}
			slog.ErrorContext(ctx, "Failed to resync club events", slog.String("club_id", club.ID), slog.Any("err", err))
			s.updateResync(func(status *EventResyncStatus) {
				status.LastError = fmt.Sprintf("%s: %s", club.Name, err)
			})
		}

		if ctx.Err() != nil {
			break
		}
		s.updateResync(func(status *EventResyncStatus) { status.ClubsDone++ })
	}

	status := s.EventResyncStatus()
	slog.InfoContext(ctx, "Event resync finished",
		slog.Int("clubs", status.ClubsDone),
		slog.Int("checked", status.Checked),
		slog.Int("imported", status.Imported),
		slog.Int("failed", status.Failed),
		slog.Bool("stopped", ctx.Err() != nil),
	)
}

// resyncClub imports every past and upcoming event of the club that isn't stored yet.
func (s *Server) resyncClub(ctx context.Context, clubID string) error {
	listCtx, cancel := context.WithTimeout(ctx, resyncClubTime)
	defer cancel()

	pastEvents, _, err := s.Campfire.GetPastEvents(listCtx, clubID, nil)
	if err != nil {
		if errors.Is(err, campfire.ErrClubNotFound) {
			slog.WarnContext(ctx, "Club no longer exists on Campfire, marking it unavailable", slog.String("club_id", clubID))
			return s.DB.MarkClubUnavailable(listCtx, clubID)
		}
		return fmt.Errorf("failed to get past events: %w", err)
	}
	_, futureEvents, err := s.Campfire.GetFutureEvents(listCtx, clubID, nil)
	if err != nil {
		return fmt.Errorf("failed to get upcoming events: %w", err)
	}

	var ids []string
	for _, event := range slices.Concat(pastEvents, futureEvents) {
		if event.ID != "" && !slices.Contains(ids, event.ID) {
			ids = append(ids, event.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	stored, err := s.DB.GetStoredEventIDs(listCtx, ids)
	if err != nil {
		return err
	}

	var missing []string
	for _, id := range ids {
		if !slices.Contains(stored, id) {
			missing = append(missing, id)
		}
	}
	s.updateResync(func(status *EventResyncStatus) {
		status.Checked += len(ids)
		status.Missing += len(missing)
	})

	for _, id := range missing {
		if !sleepCtx(ctx, resyncEventPause) {
			return ctx.Err()
		}

		slog.InfoContext(ctx, "Resync importing missing event", slog.String("club_id", clubID), slog.String("event_id", id))
		eventCtx, eventCancel := context.WithTimeout(ctx, resyncEventTime)
		err = s.importEvent(eventCtx, id)
		eventCancel()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.ErrorContext(ctx, "Resync failed to import event", slog.String("club_id", clubID), slog.String("event_id", id), slog.Any("err", err))
			s.updateResync(func(status *EventResyncStatus) {
				status.Failed++
				status.LastError = fmt.Sprintf("event %s: %s", id, err)
			})
			continue
		}
		s.updateResync(func(status *EventResyncStatus) { status.Imported++ })
	}

	return nil
}

// sleepCtx waits for d and reports false if ctx ended first.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
