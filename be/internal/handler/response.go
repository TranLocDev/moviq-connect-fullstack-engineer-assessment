package handler

import (
	"time"

	"seats/internal/model"
)

type eventResponse struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"starts_at"`
	Capacity   int       `json:"capacity"`
	Confirmed  int       `json:"confirmed"`
	Waitlisted int       `json:"waitlisted"`
	SeatsLeft  int       `json:"seats_left"`
}

func toEvent(s model.EventStats) eventResponse {
	return eventResponse{
		ID:         s.ID,
		Title:      s.Title,
		StartsAt:   s.StartsAt.UTC(),
		Capacity:   s.Capacity,
		Confirmed:  s.Confirmed,
		Waitlisted: s.Waitlisted,
		SeatsLeft:  s.SeatsLeft(),
	}
}

type eventSummary struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
}

func toEventSummary(e model.Event) eventSummary {
	return eventSummary{ID: e.ID, Title: e.Title, StartsAt: e.StartsAt.UTC()}
}

type registrationResponse struct {
	Name     string       `json:"name"`
	Status   model.Status `json:"status"`
	Position int          `json:"position,omitempty"`
	Event    eventSummary `json:"event"`
}

type verifyResponse struct {
	Status     model.Status `json:"status"`
	Position   int          `json:"position,omitempty"`
	TrackToken string       `json:"track_token"`
	Event      eventSummary `json:"event"`
}

type attendee struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Email      string       `json:"email"`
	Status     model.Status `json:"status"`
	Position   int          `json:"position,omitempty"`
	QueuedAt   *time.Time   `json:"queued_at"`
	PromotedAt *time.Time   `json:"promoted_at,omitempty"`
}

type adminEventResponse struct {
	eventResponse
	Pending   int        `json:"pending"`
	Attendees []attendee `json:"attendees"`
}

func toAdminEvent(stats model.EventStats, regs []model.Registration) adminEventResponse {
	out := adminEventResponse{eventResponse: toEvent(stats), Pending: stats.Pending, Attendees: make([]attendee, 0, len(regs))}
	position := 0
	for _, r := range regs {
		a := attendee{ID: r.ID, Name: r.Name, Email: r.Email, Status: r.Status, QueuedAt: utc(r.QueuedAt), PromotedAt: utc(r.PromotedAt)}
		if r.Status == model.StatusWaitlisted {
			position++
			a.Position = position
		}
		out.Attendees = append(out.Attendees, a)
	}
	return out
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
