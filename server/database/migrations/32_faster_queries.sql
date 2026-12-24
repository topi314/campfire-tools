-- The events and RSVPs of a member, for the member pages. Without it, every
-- lookup by member read all of event_rsvps.
CREATE INDEX IF NOT EXISTS event_rsvps_member_id_status_idx ON event_rsvps (event_rsvp_member_id, event_rsvp_status);

-- The events the event updater still has to update, see GetNextUpdateEvent. Only a few thousand events are not
-- finished, so the index stays small, and the updater doesn't read all events every few seconds.
CREATE INDEX IF NOT EXISTS events_next_update_idx ON events (event_last_auto_imported_at, event_end_time)
    WHERE event_finished = FALSE AND event_unavailable_at IS NULL;

-- The events without their raw JSON. The JSON is a few kilobytes per event and only needed to rebuild a Campfire
-- event, so lists and stats read events from here. A new column of events has to be added here as well.
CREATE VIEW event_summaries AS
SELECT event_id,
       event_name,
       event_details,
       event_address,
       event_location,
       event_creator_id,
       event_cover_photo_url,
       event_time,
       event_end_time,
       event_discord_interested,
       event_created_by_community_ambassador,
       event_campfire_live_event_id,
       event_campfire_live_event_name,
       event_club_id,
       event_imported_at,
       event_finished,
       event_last_auto_imported_at,
       event_category,
       event_unavailable_at
FROM events;
