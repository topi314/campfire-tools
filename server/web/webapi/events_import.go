package webapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/topi314/campfire-tools/internal/xerrors"
)

const maxImportEvents = 50

type importEventsRequest struct {
	Events string `json:"events"`
}

type importEventsResult struct {
	Imported int      `json:"imported"`
	Warnings []string `json:"warnings"`
}

// WebImportEvents imports events by their links or IDs, separated by spaces, commas or lines.
func (h *handler) importEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	var body importEventsRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := context.WithoutCancel(r.Context())

	events := strings.FieldsFunc(body.Events, func(r rune) bool {
		return r == ',' || r == '\n' || r == ' ' || r == '\r' || r == ';' || r == '\t'
	})
	if len(events) == 0 {
		writeError(w, http.StatusBadRequest, "Paste at least one event link or ID.")
		return
	}

	warnings := []string{}
	if len(events) > maxImportEvents {
		warnings = append(warnings, fmt.Sprintf("Only the first %d of %d events were imported.", maxImportEvents, len(events)))
		events = events[:maxImportEvents]
	}

	if err := h.ImportEvents(ctx, events); err != nil {
		var messages []string
		for _, err := range xerrors.Unwrap(err) {
			if err != nil {
				messages = append(messages, err.Error())
				slog.ErrorContext(ctx, "Failed to import event", slog.Any("err", err))
			}
		}
		writeError(w, http.StatusBadRequest, strings.Join(messages, "\n"))
		return
	}

	writeJSON(w, http.StatusOK, importEventsResult{Imported: len(events), Warnings: warnings})
}
