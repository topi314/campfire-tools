-- name: SaveClubMemberCount :exec
-- Keeps the member count of the stored club as the one of today. Clubs that came with an event have no count.
INSERT INTO club_member_counts (club_member_count_club_id, club_member_count_day, club_member_count_members)
SELECT club_id, (now() AT TIME ZONE 'UTC')::date, (club_raw_json -> 'members' ->> 'totalCount')::int
FROM clubs
WHERE club_id = $1
  AND jsonb_typeof(club_raw_json -> 'members' -> 'totalCount') = 'number'
  AND club_raw_json -> 'members' -> 'totalCount' > '0'::jsonb
ON CONFLICT (club_member_count_club_id, club_member_count_day) DO UPDATE SET
    club_member_count_members = EXCLUDED.club_member_count_members;

-- name: GetClubMemberCounts :many
SELECT to_char(club_member_count_day, 'YYYY-MM-DD')::text AS day, club_member_count_members AS members
FROM club_member_counts
WHERE club_member_count_club_id = $1
ORDER BY club_member_count_day;
