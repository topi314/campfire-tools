package database

// The values of club_import_jobs.club_import_job_status.
const (
	ClubImportJobStatusPending   = "pending"
	ClubImportJobStatusCompleted = "completed"
	ClubImportJobStatusFailed    = "failed"
)

// ClubImportJobState is the progress of a club import job, stored as JSON in club_import_jobs.club_import_job_state.
type ClubImportJobState struct {
	Events       []EventState `json:"events"`
	EventCursor  *string      `json:"event_cursor"`
	Members      []Member     `json:"members"`
	MemberCursor *string      `json:"member_cursor"`
}

type EventState struct {
	Event   Event       `json:"event"`
	Creator Member      `json:"creator"`
	RSVPs   []EventRSVP `json:"rsvps"`
}
