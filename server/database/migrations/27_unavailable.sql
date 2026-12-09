-- Events and clubs Campfire no longer returns. Auto import skips them until a later successful import clears the mark.
ALTER TABLE events
    ADD COLUMN event_unavailable_at TIMESTAMPTZ;

ALTER TABLE clubs
    ADD COLUMN club_unavailable_at TIMESTAMPTZ;
