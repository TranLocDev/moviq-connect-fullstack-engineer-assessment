package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"seats/internal/model"
)

const eventCols = `id, title, starts_at, capacity, created_at`

func scanEvent(row pgx.Row) (model.Event, error) {
	var e model.Event
	err := row.Scan(&e.ID, &e.Title, &e.StartsAt, &e.Capacity, &e.CreatedAt)
	return e, mapErr(err)
}

func (q *Queries) CreateEvent(ctx context.Context, title string, startsAt time.Time, capacity int) (model.Event, error) {
	return scanEvent(q.db.QueryRow(ctx,
		`INSERT INTO events (title, starts_at, capacity) VALUES ($1, $2, $3) RETURNING `+eventCols,
		title, startsAt, capacity))
}

func (q *Queries) GetEvent(ctx context.Context, id string) (model.Event, error) {
	return scanEvent(q.db.QueryRow(ctx, `SELECT `+eventCols+` FROM events WHERE id = $1`, id))
}

// LockEvent locks the event row until the transaction ends. Every change to seats goes through it.
func (q *Queries) LockEvent(ctx context.Context, id string) (model.Event, error) {
	return scanEvent(q.db.QueryRow(ctx, `SELECT `+eventCols+` FROM events WHERE id = $1 FOR UPDATE`, id))
}

func (q *Queries) DeleteEvent(ctx context.Context, id string) error {
	tag, err := q.db.Exec(ctx, `DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// $1 is "now", used to leave out expired pending registrations.
const statsSelect = `
SELECT e.id, e.title, e.starts_at, e.capacity, e.created_at,
       count(r.id) FILTER (WHERE r.status = 'confirmed'),
       count(r.id) FILTER (WHERE r.status = 'waitlisted'),
       count(r.id) FILTER (WHERE r.status = 'pending' AND r.verify_expires_at > $1)
FROM events e
LEFT JOIN registrations r ON r.event_id = e.id`

func scanStats(row pgx.Row) (model.EventStats, error) {
	var s model.EventStats
	err := row.Scan(&s.ID, &s.Title, &s.StartsAt, &s.Capacity, &s.CreatedAt,
		&s.Confirmed, &s.Waitlisted, &s.Pending)
	return s, mapErr(err)
}

func (q *Queries) ListUpcomingEvents(ctx context.Context, now time.Time) ([]model.EventStats, error) {
	rows, err := q.db.Query(ctx, statsSelect+`
WHERE e.starts_at > $1
GROUP BY e.id
ORDER BY e.starts_at, e.id`, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.EventStats, error) {
		return scanStats(row)
	})
}

func (q *Queries) GetEventStats(ctx context.Context, id string, now time.Time) (model.EventStats, error) {
	return scanStats(q.db.QueryRow(ctx, statsSelect+`
WHERE e.id = $2
GROUP BY e.id`, now, id))
}
