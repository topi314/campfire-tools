package webapi

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/campfire"
)

const (
	FieldUserID                            = "user_id"
	FieldUsername                          = "username"
	FieldDisplayName                       = "display_name"
	FieldRSVPStatus                        = "rsvp_status"
	FieldEventID                           = "event_id"
	FieldEventName                         = "event_name"
	FieldEventURL                          = "event_url"
	FieldEventTime                         = "event_time"
	FieldEventClubID                       = "event_club_id"
	FieldEventCreatorUserID                = "event_creator_user_id"
	FieldEventCreatorUsername              = "event_creator_username"
	FieldEventCreatorDisplayName           = "event_creator_display_name"
	FieldEventDiscordInterested            = "event_discord_interested"
	FieldEventCreatedByCommunityAmbassador = "event_created_by_community_ambassador"
	FieldEventCampfireLiveEventID          = "event_campfire_live_event_id"
	FieldEventCampfireLiveEventName        = "event_campfire_live_event_name"
)

var defaultFields = []string{
	FieldUserID,
	FieldUsername,
	FieldDisplayName,
	FieldRSVPStatus,
	FieldEventID,
	FieldEventName,
}

func getRecords(event campfire.Event, includeMissingMembers bool, fields []string) [][]string {
	var records [][]string
	for _, rsvpStatus := range event.RSVPStatuses {
		member, ok := campfire.FindMember(rsvpStatus.UserID, event)
		if !ok && !includeMissingMembers {
			continue
		}
		var record []string
		for _, field := range fields {
			switch field {
			case FieldUserID:
				record = append(record, rsvpStatus.UserID)
			case FieldUsername:
				record = append(record, member.Username)
			case FieldDisplayName:
				record = append(record, member.DisplayName)
			case FieldRSVPStatus:
				record = append(record, rsvpStatus.RSVPStatus)
			case FieldEventID:
				record = append(record, event.ID)
			case FieldEventName:
				record = append(record, event.Name)
			case FieldEventURL:
				record = append(record, server.EventURL(event.ID))
			case FieldEventTime:
				record = append(record, event.EventTime.Format(time.RFC3339))
			case FieldEventClubID:
				record = append(record, event.ClubID)
			case FieldEventCreatorUserID:
				record = append(record, event.Creator.ID)
			case FieldEventCreatorUsername:
				record = append(record, event.Creator.Username)
			case FieldEventCreatorDisplayName:
				record = append(record, event.Creator.DisplayName)
			case FieldEventDiscordInterested:
				record = append(record, strconv.Itoa(event.DiscordInterested))
			case FieldEventCreatedByCommunityAmbassador:
				record = append(record, strconv.FormatBool(event.CreatedByCommunityAmbassador))
			case FieldEventCampfireLiveEventID:
				record = append(record, event.CampfireLiveEventID)
			case FieldEventCampfireLiveEventName:
				record = append(record, event.CampfireLiveEvent.EventName)
			}
		}

		records = append(records, record)
	}
	return records
}

type Records struct {
	name    string
	records [][]string
}

func (h *handler) exportRecords(ctx context.Context, w http.ResponseWriter, allRecords []Records, combineCSVs bool) {
	if combineCSVs || len(allRecords) == 1 {
		records := allRecords[0]
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.csv", records.name))
		if err := csv.NewWriter(w).WriteAll(records.records); err != nil {
			slog.ErrorContext(ctx, "Failed to write CSV records", slog.Any("err", err))
			return
		}
		slog.InfoContext(ctx, "Export completed successfully", slog.Int("records", len(records.records)))
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.zip", exportName()))
	zw := zip.NewWriter(w)
	for _, records := range allRecords {
		filename := fmt.Sprintf("%s.csv", records.name)
		f, err := zw.Create(filename)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to create zip entry", slog.String("filename", filename), slog.Any("err", err))
			return
		}

		if err = csv.NewWriter(f).WriteAll(records.records); err != nil {
			slog.ErrorContext(ctx, "Failed to write CSV records", slog.String("filename", filename), slog.Any("err", err))
			return
		}
	}
	if err := zw.Close(); err != nil {
		slog.ErrorContext(ctx, "Failed to close zip writer", slog.Any("err", err.Error()))
		return
	}

	slog.InfoContext(ctx, "Export completed successfully", slog.Int("files", len(allRecords)))
}

func exportName() string {
	return fmt.Sprintf("export_%s", time.Now().Format("20060102_150405"))
}

func cleanFilename(name string) string {
	// Clean the filename to ensure it is safe for use in file systems
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "/", "")
	name = strings.ReplaceAll(name, "\\", "")
	name = strings.ReplaceAll(name, ":", "")
	name = strings.ReplaceAll(name, "*", "")
	name = strings.ReplaceAll(name, "?", "")
	name = strings.ReplaceAll(name, "\"", "")
	name = strings.ReplaceAll(name, "<", "")
	name = strings.ReplaceAll(name, ">", "")
	name = strings.ReplaceAll(name, "|", "")
	return strings.ToLower(name)
}

// exportFields are the columns the export knows, in the order the website offers them.
var exportFields = []string{
	FieldUserID,
	FieldUsername,
	FieldDisplayName,
	FieldRSVPStatus,
	FieldEventID,
	FieldEventName,
	FieldEventURL,
	FieldEventTime,
	FieldEventClubID,
	FieldEventCreatorUserID,
	FieldEventCreatorUsername,
	FieldEventCreatorDisplayName,
	FieldEventDiscordInterested,
	FieldEventCreatedByCommunityAmbassador,
	FieldEventCampfireLiveEventID,
	FieldEventCampfireLiveEventName,
}

type exportRequest struct {
	Events                string   `json:"events"`
	EventIDs              []string `json:"eventIds"`
	Fields                []string `json:"fields"`
	IncludeMissingMembers bool     `json:"includeMissingMembers"`
	Combine               bool     `json:"combine"`
}

// exportEvents answers with a CSV of the RSVPs of the events, or a ZIP with one CSV per event.
func (h *handler) exportEvents(w http.ResponseWriter, r *http.Request) {
	h.writeExport(w, r)
}

// exportClubEvents is the export of the club pages, which need login like all club pages.
func (h *handler) exportClubEvents(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireUser(w, r); !ok {
		return
	}
	h.writeExport(w, r)
}

func (h *handler) writeExport(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req exportRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	pasted, all := eventInputs(req.Events, req.EventIDs)
	if len(all) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one event")
		return
	}
	if len(pasted) > 50 {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Please limit the number of links to 50, got %d", len(pasted)))
		return
	}

	// Unknown fields would add columns without values.
	var fields []string
	for _, field := range req.Fields {
		if slices.Contains(exportFields, field) && !slices.Contains(fields, field) {
			fields = append(fields, field)
		}
	}
	if len(fields) == 0 {
		fields = defaultFields
	}

	events, err := h.FetchEventsWithMembers(ctx, all)
	if err != nil {
		slog.Log(ctx, logLevelFor(err), "Failed to get events for export", slog.Any("err", err))
		writeError(w, http.StatusBadRequest, "Failed to get the events: "+err.Error())
		return
	}

	var allRecords []Records
	if req.Combine {
		records := [][]string{fields}
		for _, event := range events {
			records = append(records, getRecords(event, req.IncludeMissingMembers, fields)...)
		}
		allRecords = append(allRecords, Records{name: exportName(), records: records})
	} else {
		for _, event := range events {
			records := [][]string{fields}
			records = append(records, getRecords(event, req.IncludeMissingMembers, fields)...)
			allRecords = append(allRecords, Records{
				name:    fmt.Sprintf("export_%s_%s", event.ID, cleanFilename(event.Name)),
				records: records,
			})
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	h.exportRecords(ctx, w, allRecords, req.Combine)
}
