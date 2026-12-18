-- GetSavedWrappeds returns what is saved for all clubs, without the content, the newest first.
-- name: GetSavedWrappeds :many
SELECT clubs.club_id,
       clubs.club_name,
       clubs.club_avatar_url,
       club_wrapped_year                 AS year,
       club_wrapped_version              AS version,
       club_wrapped_saved_at             AS saved_at,
       (club_wrapped_poster IS NOT NULL)::bool AS has_poster,
       club_wrapped_saved_by             AS saved_by,
       discord_users.discord_user_display_name AS saved_by_name
FROM club_wrapped
JOIN clubs ON clubs.club_id = club_wrapped_club_id
LEFT JOIN discord_users ON discord_users.discord_user_id = club_wrapped_saved_by
ORDER BY club_wrapped_saved_at DESC;

-- GetSavedWrapped returns what is saved for the club and year, without the content. No row when nothing is saved.
-- name: GetSavedWrapped :one
SELECT clubs.club_id,
       clubs.club_name,
       clubs.club_avatar_url,
       club_wrapped_year                 AS year,
       club_wrapped_version              AS version,
       club_wrapped_saved_at             AS saved_at,
       (club_wrapped_poster IS NOT NULL)::bool AS has_poster,
       club_wrapped_saved_by             AS saved_by,
       discord_users.discord_user_display_name AS saved_by_name
FROM club_wrapped
JOIN clubs ON clubs.club_id = club_wrapped_club_id
LEFT JOIN discord_users ON discord_users.discord_user_id = club_wrapped_saved_by
WHERE club_wrapped_club_id = sqlc.arg(club) AND club_wrapped_year = sqlc.arg(year);

-- GetSavedWrappedProject returns the saved project as JSON.
-- name: GetSavedWrappedProject :one
SELECT club_wrapped_project
FROM club_wrapped
WHERE club_wrapped_club_id = sqlc.arg(club) AND club_wrapped_year = sqlc.arg(year);

-- GetSavedWrappedPoster returns the title picture as JPEG.
-- name: GetSavedWrappedPoster :one
SELECT club_wrapped_poster
FROM club_wrapped
WHERE club_wrapped_club_id = sqlc.arg(club) AND club_wrapped_year = sqlc.arg(year) AND club_wrapped_poster IS NOT NULL;

-- SaveWrapped saves the project for the club and year. It replaces the saved one only when that still has the
-- version the user has seen, which is 0 for none. Otherwise it changes no row.
-- name: SaveWrapped :execrows
INSERT INTO club_wrapped (club_wrapped_club_id, club_wrapped_year, club_wrapped_project, club_wrapped_poster, club_wrapped_saved_by)
VALUES (sqlc.arg(club), sqlc.arg(year), sqlc.arg(project), sqlc.arg(poster), sqlc.arg(saved_by)::text)
ON CONFLICT (club_wrapped_club_id, club_wrapped_year) DO UPDATE
SET club_wrapped_version = DEFAULT,
    club_wrapped_project = EXCLUDED.club_wrapped_project,
    club_wrapped_poster = EXCLUDED.club_wrapped_poster,
    club_wrapped_saved_by = EXCLUDED.club_wrapped_saved_by,
    club_wrapped_saved_at = now()
WHERE club_wrapped.club_wrapped_version = sqlc.arg(seen_version);

-- name: DeleteSavedWrapped :exec
DELETE FROM club_wrapped
WHERE club_wrapped_club_id = sqlc.arg(club) AND club_wrapped_year = sqlc.arg(year);
