// Package model holds the domain types shared by store, service and handler.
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

// EventStats is an event with its registration counts.
type EventStats struct {
	Event
	Confirmed  int
	Waitlisted int
	Pending    int // waiting for email confirmation, not expired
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
	QueuedAt        *time.Time // when the email was confirmed
	QueueSeq        *int64     // place in the queue, set under the event lock; orders the waitlist
	PromotedAt      *time.Time
	CancelledAt     *time.Time
	CreatedAt       time.Time
}
