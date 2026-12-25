-- How many members a club had on each day (UTC). Campfire only tells the current number, so it is kept with every
-- fetch of the club; the last one of a day wins.
CREATE TABLE club_member_counts
(
    club_member_count_club_id VARCHAR NOT NULL REFERENCES clubs (club_id) ON DELETE CASCADE,
    club_member_count_day     DATE    NOT NULL,
    club_member_count_members INT     NOT NULL,
    PRIMARY KEY (club_member_count_club_id, club_member_count_day)
);

-- Start with the number of the last fetch.
INSERT INTO club_member_counts (club_member_count_club_id, club_member_count_day, club_member_count_members)
SELECT club_id, club_imported_at::date, (club_raw_json -> 'members' ->> 'totalCount')::int
FROM clubs
WHERE jsonb_typeof(club_raw_json -> 'members' -> 'totalCount') = 'number'
  AND club_raw_json -> 'members' -> 'totalCount' > '0'::jsonb;
