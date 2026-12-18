package tracker

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

// toolWebRoutes are the raffles, checklists, the CSV export and the event lookup. Raffles, the export and the lookup
// work without login; checklists, the raffle block list and the club-scoped tools need it.
func (h *handler) toolWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/web/raffles", h.WebRaffles)
	mux.HandleFunc("POST /api/web/raffles", h.WebCreateRaffle)
	mux.HandleFunc("GET /api/web/raffles/{token}", h.WebRaffle)
	mux.HandleFunc("PATCH /api/web/raffles/{token}", h.WebUpdateRaffle)
	mux.HandleFunc("GET /api/web/raffles/{token}/winners", h.WebRaffleWinners)
	mux.HandleFunc("POST /api/web/raffles/{token}/draw", h.WebRerunRaffle)
	mux.HandleFunc("POST /api/web/raffles/{token}/join", h.WebJoinRaffle)
	mux.HandleFunc("POST /api/web/raffles/{token}/events", h.WebAddRaffleEvents)
	mux.HandleFunc("POST /api/web/raffles/{token}/events/remove", h.WebRemoveRaffleEvents)
	mux.HandleFunc("POST /api/web/raffles/{token}/winners/{member_id}/confirm", h.WebConfirmRaffleWinner)
	mux.HandleFunc("POST /api/web/raffles/{token}/winners/{member_id}/unconfirm", h.WebUnconfirmRaffleWinner)
	mux.HandleFunc("POST /api/web/raffles/{token}/block/{member_id}", h.WebRaffleBlock)
	mux.HandleFunc("POST /api/web/raffles/{token}/unblock/{member_id}", h.WebRaffleUnblock)

	mux.HandleFunc("GET /api/web/raffle-blocklist", h.WebRaffleBlocklist)
	mux.HandleFunc("GET /api/web/raffle-blocklist/search", h.WebRaffleBlocklistSearch)
	mux.HandleFunc("POST /api/web/raffle-blocklist", h.WebRaffleBlocklistAdd)
	mux.HandleFunc("DELETE /api/web/raffle-blocklist/{member_id}", h.WebRaffleBlocklistRemove)

	mux.HandleFunc("GET /api/web/checklists", h.WebChecklists)
	mux.HandleFunc("POST /api/web/checklists", h.WebCreateChecklist)
	mux.HandleFunc("GET /api/web/checklists/{checklist_id}", h.WebChecklist)
	mux.HandleFunc("PATCH /api/web/checklists/{checklist_id}", h.WebUpdateChecklist)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/join", h.WebJoinChecklist)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/entries/{member_id}", h.WebChecklistToggle)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/events", h.WebAddChecklistEvents)
	mux.HandleFunc("POST /api/web/checklists/{checklist_id}/events/remove", h.WebRemoveChecklistEvents)

	mux.HandleFunc("POST /api/web/export", h.WebExport)
	mux.HandleFunc("GET /api/web/lookup", h.WebLookupEvent)
	mux.HandleFunc("GET /api/web/lookup/{event_id}", h.WebLookupEvent)

	mux.HandleFunc("GET /api/web/tools/clubs/{club_id}/events", h.WebToolClubEvents)
	mux.HandleFunc("POST /api/web/tools/clubs/{club_id}/export", h.WebClubExport)
}

// toolsEventInputs splits the pasted event links (one per line) and appends the picked event ids.
func toolsEventInputs(text string, ids []string) (pasted []string, all []string) {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			pasted = append(pasted, line)
		}
	}
	all = append(all, pasted...)
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			all = append(all, id)
		}
	}
	return pasted, all
}

// toolsResolveEventIDs turns event links and ids into Campfire event ids.
func (h *handler) toolsResolveEventIDs(ctx context.Context, events []string) ([]string, error) {
	eg, egCtx := errgroup.WithContext(ctx)
	var ids []string
	var mu sync.Mutex
	for _, event := range events {
		eg.Go(func() error {
			eventID, err := h.fetchEventID(egCtx, event)
			if err != nil {
				return fmt.Errorf("failed to fetch event id %q: %w", event, err)
			}
			mu.Lock()
			defer mu.Unlock()
			ids = append(ids, eventID)
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return ids, nil
}

// toolsNonNil keeps empty lists as [] in JSON, so the website doesn't have to check for null.
func toolsNonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
