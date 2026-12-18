-- +goose Up
-- Waitlist order must follow the order in which places were given out (under the event lock).
-- queued_at can tie, so a sequence value taken under the lock decides the order.
CREATE SEQUENCE registrations_queue_seq;
ALTER TABLE registrations ADD COLUMN queue_seq bigint;
DROP INDEX registrations_event_status_queue_idx;
CREATE INDEX registrations_event_status_seq_idx ON registrations (event_id, status, queue_seq);

-- +goose Down
DROP INDEX registrations_event_status_seq_idx;
CREATE INDEX registrations_event_status_queue_idx ON registrations (event_id, status, queued_at, id);
ALTER TABLE registrations DROP COLUMN queue_seq;
DROP SEQUENCE registrations_queue_seq;
