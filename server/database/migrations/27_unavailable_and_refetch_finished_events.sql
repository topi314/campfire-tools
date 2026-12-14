-- Events and clubs Campfire no longer returns. Auto import skips them until a later successful import clears the mark.
ALTER TABLE events
    ADD COLUMN event_unavailable_at TIMESTAMPTZ;

ALTER TABLE clubs
    ADD COLUMN club_unavailable_at TIMESTAMPTZ;

-- Events marked finished without an import after they ended (for example by opening the raffle page)
-- may be missing their final members and RSVPs. Let the event updater fetch them once more.
UPDATE events
SET event_finished = FALSE
WHERE event_finished
  AND event_imported_at < event_end_time;
