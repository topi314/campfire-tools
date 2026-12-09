-- Events marked finished without an import after they ended (for example by opening the raffle page)
-- may be missing their final members and RSVPs. Let the event updater fetch them once more.
UPDATE events
SET event_finished = FALSE
WHERE event_finished
  AND event_imported_at < event_end_time
  AND event_end_time > now() - INTERVAL '30 days';
