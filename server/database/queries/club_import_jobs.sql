-- name: GetClubImportJobs :many
-- club_import_job_club_id references clubs, so every job has its club. Leaves out club_import_job_state: it can be many
-- megabytes per job, and only the importer needs it.
SELECT club_import_job_id,
       club_import_job_club_id,
       club_import_job_created_at,
       club_import_job_completed_at,
       club_import_job_last_tried_at,
       club_import_job_status,
       club_import_job_error,
       club_name,
       club_avatar_url
FROM club_import_jobs
JOIN clubs ON club_import_job_club_id = club_id
ORDER BY club_import_job_created_at DESC;

-- name: GetNextPendingClubImportJob :one
SELECT *
FROM club_import_jobs
WHERE club_import_job_status = 'pending'
ORDER BY club_import_job_last_tried_at , club_import_job_created_at
LIMIT 1;

-- name: InsertClubImportJob :one
INSERT INTO club_import_jobs (club_import_job_club_id, club_import_job_created_at, club_import_job_completed_at, club_import_job_last_tried_at, club_import_job_status, club_import_job_state, club_import_job_error)
VALUES ($1, now(), $2, $3, $4, $5, $6)
RETURNING club_import_job_id;

-- name: RetryClubImportJob :execrows
-- Queues a failed job again. It starts over with an empty state, because the state of a failed job can be the reason it
-- failed, or miss events. Changes nothing if the job isn't failed.
UPDATE club_import_jobs
SET club_import_job_status = 'pending',
    club_import_job_state = '{}',
    club_import_job_error = ''
WHERE club_import_job_id = $1
AND club_import_job_status = 'failed';

-- name: UpdateClubImportJob :exec
UPDATE club_import_jobs
SET club_import_job_club_id = $2,
    club_import_job_created_at = $3,
    club_import_job_completed_at = $4,
    club_import_job_last_tried_at = $5,
    club_import_job_status = $6,
    club_import_job_state = $7,
    club_import_job_error = $8
WHERE club_import_job_id = $1;
