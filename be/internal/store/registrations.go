package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"seats/internal/model"
)

const regCols = `id, event_id, name, email, status, verify_expires_at, queued_at, queue_seq, promoted_at, cancelled_at, created_at`

func scanReg(row pgx.Row) (model.Registration, error) {
	var r model.Registration
	var status string
	err := row.Scan(&r.ID, &r.EventID, &r.Name, &r.Email, &status,
		&r.VerifyExpiresAt, &r.QueuedAt, &r.QueueSeq, &r.PromotedAt, &r.CancelledAt, &r.CreatedAt)
	r.Status = model.Status(status)
	return r, mapErr(err)
}

func collectRegs(rows pgx.Rows, err error) ([]model.Registration, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Registration, error) {
		return scanReg(row)
	})
}

func (q *Queries) GetRegistration(ctx context.Context, id string) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `SELECT `+regCols+` FROM registrations WHERE id = $1`, id))
}

func (q *Queries) GetByVerifyHash(ctx context.Context, hash []byte) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `SELECT `+regCols+` FROM registrations WHERE verify_token_hash = $1`, hash))
}

func (q *Queries) GetByTrackHash(ctx context.Context, hash []byte) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `SELECT `+regCols+` FROM registrations WHERE track_token_hash = $1`, hash))
}

func (q *Queries) FindActiveByEmail(ctx context.Context, eventID, email string) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `
SELECT `+regCols+` FROM registrations
WHERE event_id = $1 AND lower(email) = lower($2)
  AND status IN ('pending', 'confirmed', 'waitlisted')`, eventID, email))
}

func (q *Queries) ExpirePending(ctx context.Context, eventID string, now time.Time) error {
	_, err := q.db.Exec(ctx, `
UPDATE registrations SET status = 'cancelled', cancelled_at = $2
WHERE event_id = $1 AND status = 'pending' AND verify_expires_at <= $2`, eventID, now)
	return err
}

func (q *Queries) InsertPending(ctx context.Context, eventID, name, email string, verifyHash []byte, expiresAt time.Time) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `
INSERT INTO registrations (event_id, name, email, status, verify_token_hash, verify_expires_at)
VALUES ($1, $2, $3, 'pending', $4, $5)
RETURNING `+regCols, eventID, name, email, verifyHash, expiresAt))
}

func (q *Queries) RenewVerifyToken(ctx context.Context, id string, verifyHash []byte, expiresAt time.Time) error {
	_, err := q.db.Exec(ctx, `
UPDATE registrations SET verify_token_hash = $2, verify_expires_at = $3 WHERE id = $1`, id, verifyHash, expiresAt)
	return err
}

func (q *Queries) Queue(ctx context.Context, id string, status model.Status, trackHash []byte, now time.Time) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `
UPDATE registrations
SET status = $2, track_token_hash = $3, queued_at = $4, verify_token_hash = NULL,
    queue_seq = nextval('registrations_queue_seq')
WHERE id = $1
RETURNING `+regCols, id, string(status), trackHash, now))
}

func (q *Queries) Cancel(ctx context.Context, id string, now time.Time) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `
UPDATE registrations SET status = 'cancelled', cancelled_at = $2
WHERE id = $1
RETURNING `+regCols, id, now))
}

func (q *Queries) Promote(ctx context.Context, id string, now time.Time) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `
UPDATE registrations SET status = 'confirmed', promoted_at = $2
WHERE id = $1
RETURNING `+regCols, id, now))
}

func (q *Queries) CountConfirmed(ctx context.Context, eventID string) (int, error) {
	var n int
	err := q.db.QueryRow(ctx, `
SELECT count(*) FROM registrations WHERE event_id = $1 AND status = 'confirmed'`, eventID).Scan(&n)
	return n, err
}

func (q *Queries) FirstWaitlisted(ctx context.Context, eventID string) (model.Registration, error) {
	return scanReg(q.db.QueryRow(ctx, `
SELECT `+regCols+` FROM registrations
WHERE event_id = $1 AND status = 'waitlisted'
ORDER BY queue_seq
LIMIT 1`, eventID))
}

func (q *Queries) WaitlistPosition(ctx context.Context, r model.Registration) (int, error) {
	var n int
	err := q.db.QueryRow(ctx, `
SELECT count(*) + 1 FROM registrations
WHERE event_id = $1 AND status = 'waitlisted' AND queue_seq < $2`,
		r.EventID, r.QueueSeq).Scan(&n)
	return n, err
}

func (q *Queries) ListActive(ctx context.Context, eventID string) ([]model.Registration, error) {
	return collectRegs(q.db.Query(ctx, `
SELECT `+regCols+` FROM registrations
WHERE event_id = $1 AND status IN ('confirmed', 'waitlisted')
ORDER BY status, queue_seq`, eventID))
}
