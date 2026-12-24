package webapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/topi314/campfire-tools/server"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/database"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

// Regex matching urls like: https://campfire.onelink.me/ with query parameters
var clubURLRegex = regexp.MustCompile(`https://campfire\.onelink\.me/[a-zA-Z0-9]+(?:\?[^ ]*)?`)

type clubImportJob struct {
	ID          int         `json:"id"`
	Club        clubSummary `json:"club"`
	CreatedAt   time.Time   `json:"createdAt"`
	CompletedAt time.Time   `json:"completedAt"`
	LastTriedAt time.Time   `json:"lastTriedAt"`
	Status      string      `json:"status"`
	// Error is only sent to admins, since it can hold internals.
	Error string `json:"error,omitempty"`
}

// listClubImports lists the club import jobs, newest first.
func (h *handler) listClubImports(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}

	jobs, err := h.DB.GetClubImportJobs(r.Context())
	if err != nil {
		writeServerError(w, r, "Failed to load the import jobs", err)
		return
	}

	result := make([]clubImportJob, len(jobs))
	for i, job := range jobs {
		result[i] = clubImportJob{
			ID: job.ID,
			Club: clubSummary{
				ID:        job.ClubID,
				Name:      job.Name,
				AvatarURL: server.ImageURL(job.AvatarURL, 32),
			},
			CreatedAt:   job.CreatedAt,
			CompletedAt: job.CompletedAt,
			LastTriedAt: job.LastTriedAt,
			Status:      job.Status,
		}
		if session.Admin {
			result[i].Error = job.Error
		}
	}
	writeJSON(w, http.StatusOK, result)
}

// retryClubImport queues a failed import job again, from the start.
func (h *handler) retryClubImport(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	jobID, err := strconv.ParseInt(r.PathValue("job_id"), 10, 32)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid import job ID")
		return
	}

	retried, err := h.DB.RetryClubImportJob(r.Context(), int(jobID))
	if err != nil {
		writeServerError(w, r, "Failed to retry the import", err)
		return
	}
	if retried == 0 {
		writeError(w, http.StatusConflict, "Only failed imports can be retried.")
		return
	}
	slog.InfoContext(r.Context(), "Club import retried", slog.Int64("job_id", jobID), slog.String("user_id", session.UserID))

	w.WriteHeader(http.StatusNoContent)
}

type importClubRequest struct {
	Club string `json:"club"`
}

// importClub stores a club from its invite link or ID, and starts a job that imports its events and members.
func (h *handler) importClub(w http.ResponseWriter, r *http.Request) {
	session, ok := requireUser(w, r)
	if !ok {
		return
	}
	var body importClubRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := context.WithoutCancel(r.Context())

	var clubURL, possibleID string
	for _, line := range strings.Fields(body.Club) {
		if match := clubURLRegex.FindString(line); match != "" {
			if clubURL != "" || possibleID != "" {
				writeError(w, http.StatusBadRequest, "Paste only one club link or ID.")
				return
			}
			clubURL = match
			continue
		}
		if strings.Count(line, "-") == 4 {
			if clubURL != "" || possibleID != "" {
				writeError(w, http.StatusBadRequest, "Paste only one club link or ID.")
				return
			}
			possibleID = line
		}
	}

	clubID := possibleID
	if clubURL != "" {
		resolved, err := campfire.ResolveClubID(clubURL)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Could not read the club link: %s", err))
			return
		}
		clubID = resolved
	}
	if clubID == "" {
		writeError(w, http.StatusBadRequest, "That doesn't look like a club link or ID.")
		return
	}

	club, err := h.Campfire.GetClub(ctx, clubID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to get club", slog.String("club_id", clubID), slog.Any("err", err))
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Campfire didn't send the club: %s", err))
		return
	}
	if club.ID == "" {
		writeError(w, http.StatusNotFound, "Campfire doesn't know this club.")
		return
	}

	if err = h.DB.InsertMembers(ctx, []database.Member{{
		ID:          club.Creator.ID,
		Username:    club.Creator.Username,
		DisplayName: club.Creator.DisplayName,
		AvatarURL:   club.Creator.AvatarURL,
		RawJSON:     club.Creator.Raw,
	}}); err != nil {
		writeServerError(w, r, "Failed to save the club creator", err)
		return
	}
	if err = h.DB.InsertClubs(ctx, []database.Club{{
		ID:                           club.ID,
		Name:                         club.Name,
		AvatarURL:                    club.AvatarURL,
		CreatorID:                    club.Creator.ID,
		CreatedByCommunityAmbassador: club.CreatedByCommunityAmbassador,
		RawJSON:                      club.Raw,
	}}); err != nil {
		writeServerError(w, r, "Failed to save the club", err)
		return
	}
	state, err := json.Marshal(database.ClubImportJobState{})
	if err != nil {
		writeServerError(w, r, "Failed to start the import", err)
		return
	}
	jobID, err := h.DB.InsertClubImportJob(ctx, dbsqlc.InsertClubImportJobParams{
		ClubID: club.ID,
		Status: database.ClubImportJobStatusPending,
		State:  state,
	})
	if err != nil {
		writeServerError(w, r, "Failed to start the import", err)
		return
	}
	slog.InfoContext(ctx, "Club import started", slog.String("club_id", club.ID), slog.String("user_id", session.UserID))

	writeJSON(w, http.StatusOK, clubImportJob{
		ID:        jobID,
		Club:      clubSummary{ID: club.ID, Name: club.Name, AvatarURL: server.ImageURL(club.AvatarURL, 32)},
		CreatedAt: time.Now(),
		Status:    database.ClubImportJobStatusPending,
	})
}
