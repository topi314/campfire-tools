package tracker

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"
	"golang.org/x/sync/errgroup"

	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/web/models"
)

const (
	checklistEventLimit = 50
	checklistTitleLimit = 200
)

type ChecklistPerson struct {
	Member         models.Member
	SearchDisplay  string
	SearchUsername string
	Received       bool
	ReceivedAtUnix int64
	ReceivedAt     time.Time
	HasReceivedAt  bool
	Marker         models.DiscordUser
	HasMarker      bool
	CheckIns       int
}

func checklistIsPublic(checklist database.Checklist) bool {
	return !checklist.CreatedBy.Valid || checklist.CreatedBy.String == ""
}

func (h *handler) checklistEventModels(ctx context.Context, eventIDs []string) []models.Event {
	events := make([]models.Event, 0, len(eventIDs))
	for _, eventID := range eventIDs {
		dbEvent, err := h.DB.GetEvent(ctx, eventID)
		if err != nil {
			events = append(events, models.Event{
				ID:   eventID,
				Name: eventID,
				URL:  "/event/" + eventID,
			})
			continue
		}
		event := models.NewEvent(dbEvent.Event, 32, "")
		event.URL = "/event/" + event.ID
		events = append(events, event)
	}
	return events
}

func (h *handler) syncChecklistPeople(ctx context.Context, checklist database.Checklist) string {
	if err := h.refreshChecklistEvents(ctx, checklist); err != nil {
		slog.ErrorContext(ctx, "Failed to refresh checklist people", slog.Int("checklist_id", checklist.ID), slog.Any("err", err))
		return "Failed to update people from events"
	}
	return ""
}

func (h *handler) refreshChecklistEvents(ctx context.Context, checklist database.Checklist) error {
	if len(checklist.Events) == 0 {
		return nil
	}

	eg, egCtx := errgroup.WithContext(ctx)
	for _, eventID := range checklist.Events {
		eg.Go(func() error {
			if _, err := h.fetchEvent(egCtx, eventID); err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", eventID, err)
			}
			return nil
		})
	}
	return eg.Wait()
}

func (h *handler) resolveChecklistEventIDs(ctx context.Context, raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	eg, egCtx := errgroup.WithContext(ctx)
	var mu sync.Mutex
	var ids []string
	for _, event := range raw {
		eg.Go(func() error {
			eventID, err := h.fetchEventID(egCtx, event)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", event, err)
			}
			mu.Lock()
			ids = append(ids, eventID)
			mu.Unlock()
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return uniqueStrings(ids), nil
}

func (h *handler) insertChecklist(ctx context.Context, checklist database.Checklist) (int, error) {
	if checklist.Events == nil {
		checklist.Events = pq.StringArray{}
	}

	var lastErr error
	for range 3 {
		token, err := newChecklistToken()
		if err != nil {
			return 0, err
		}
		checklist.Token = token
		id, err := h.DB.InsertChecklist(ctx, checklist)
		if err == nil {
			return id, nil
		}
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			lastErr = err
			continue
		}
		return 0, err
	}
	if lastErr == nil {
		lastErr = errors.New("failed to create checklist")
	}
	return 0, lastErr
}

func checklistPersonFromRow(row database.ChecklistEntryRow) ChecklistPerson {
	member := models.NewImportedMember(database.Member{
		ID:          row.MemberID,
		Username:    row.Username,
		DisplayName: row.DisplayName,
		AvatarURL:   row.AvatarURL,
	}, 32)
	person := ChecklistPerson{
		Member:         member,
		SearchDisplay:  strings.ToLower(member.DisplayName),
		SearchUsername: strings.ToLower(member.Username),
		Received:       row.Received,
		CheckIns:       row.CheckIns,
	}
	if row.ReceivedAt.Valid {
		person.HasReceivedAt = true
		person.ReceivedAt = row.ReceivedAt.Time
		person.ReceivedAtUnix = row.ReceivedAt.Time.Unix()
	}
	if row.MarkerID.Valid {
		person.HasMarker = true
		person.Marker = models.NewDiscordUser(database.DiscordUser{
			ID:          row.MarkerID.String,
			Username:    row.MarkerUsername.String,
			DisplayName: row.MarkerDisplayName.String,
			AvatarURL:   row.MarkerAvatarURL.String,
		})
	}
	return person
}

func cleanChecklistTitle(title string) (string, string) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "Name is required"
	}
	if len([]rune(title)) > checklistTitleLimit {
		return "", fmt.Sprintf("Name must be %d characters or fewer", checklistTitleLimit)
	}
	return title, ""
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func newChecklistToken() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(buf), nil
}

func checklistPathID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("checklist_id"))
	return id
}

func (h *handler) checklistByPath(ctx context.Context, r *http.Request) (*database.Checklist, error) {
	value := strings.TrimSpace(r.PathValue("checklist_id"))
	if value == "" {
		return nil, sql.ErrNoRows
	}
	if _, err := strconv.Atoi(value); err == nil {
		return h.DB.GetChecklistByID(ctx, checklistPathID(r))
	}
	return h.DB.GetChecklistByToken(ctx, value)
}
