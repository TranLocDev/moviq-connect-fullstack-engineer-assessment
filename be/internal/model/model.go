package model

import "time"

type Status string

const (
	StatusPending    Status = "pending"
	StatusConfirmed  Status = "confirmed"
	StatusWaitlisted Status = "waitlisted"
	StatusCancelled  Status = "cancelled"
)

type Event struct {
	ID        string
	Title     string
	StartsAt  time.Time
	Capacity  int
	CreatedAt time.Time
}

type EventStats struct {
	Event
	Confirmed  int
	Waitlisted int
	Pending    int
}

func (s EventStats) SeatsLeft() int {
	return max(0, s.Capacity-s.Confirmed)
}

type Registration struct {
	ID              string
	EventID         string
	Name            string
	Email           string
	Status          Status
	VerifyExpiresAt *time.Time
	QueuedAt        *time.Time
	QueueSeq        *int64
	PromotedAt      *time.Time
	CancelledAt     *time.Time
	CreatedAt       time.Time
}
