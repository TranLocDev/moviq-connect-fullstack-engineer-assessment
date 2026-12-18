-- +goose Up
CREATE TABLE events (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title      text NOT NULL,
    starts_at  timestamptz NOT NULL,
    capacity   int NOT NULL CHECK (capacity BETWEEN 1 AND 10000),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE registrations (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id          uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    name              text NOT NULL,
    email             text NOT NULL,
    status            text NOT NULL CHECK (status IN ('pending', 'confirmed', 'waitlisted', 'cancelled')),
    verify_token_hash bytea UNIQUE,
    verify_expires_at timestamptz,
    track_token_hash  bytea UNIQUE,
    queued_at         timestamptz,
    promoted_at       timestamptz,
    cancelled_at      timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now()
);

-- One active registration per email per event (case-insensitive).
CREATE UNIQUE INDEX registrations_active_email_uniq
    ON registrations (event_id, lower(email))
    WHERE status IN ('pending', 'confirmed', 'waitlisted');

-- Counting seats and ordering the waitlist.
CREATE INDEX registrations_event_status_queue_idx
    ON registrations (event_id, status, queued_at, id);

-- +goose Down
DROP TABLE registrations;
DROP TABLE events;
