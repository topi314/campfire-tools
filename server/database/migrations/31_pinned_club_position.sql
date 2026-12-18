-- People order their pinned clubs themselves. Existing pins keep the order they were pinned in.
ALTER TABLE discord_user_pinned_clubs
    ADD COLUMN discord_user_pinned_club_position INT NOT NULL DEFAULT 0;

UPDATE discord_user_pinned_clubs p
SET discord_user_pinned_club_position = o.position
FROM (SELECT discord_user_pinned_club_user_id,
             discord_user_pinned_club_club_id,
             ROW_NUMBER() OVER (PARTITION BY discord_user_pinned_club_user_id ORDER BY discord_user_pinned_club_pinned_at) AS position
      FROM discord_user_pinned_clubs) o
WHERE p.discord_user_pinned_club_user_id = o.discord_user_pinned_club_user_id
  AND p.discord_user_pinned_club_club_id = o.discord_user_pinned_club_club_id;
