package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"seats/internal/mailer"
	"seats/internal/model"
	"seats/internal/store"
)

type CreateEventInput struct {
	Title    string
	StartsAt time.Time
	Capacity int
}

func (s *Service) CreateEvent(ctx context.Context, in CreateEventInput) (model.Event, error) {
	title := strings.TrimSpace(in.Title)
	if n := utf8.RuneCountInString(title); n < 1 || n > 200 {
		return model.Event{}, &ValidationError{"title", "must be 1 to 200 characters"}
	}
	if !in.StartsAt.After(s.now()) {
		return model.Event{}, &ValidationError{"starts_at", "must be in the future"}
	}
	if in.Capacity < 1 || in.Capacity > 10000 {
		return model.Event{}, &ValidationError{"capacity", "must be between 1 and 10000"}
	}
	return s.store.CreateEvent(ctx, title, in.StartsAt.UTC(), in.Capacity)
}

func (s *Service) ListEvents(ctx context.Context) ([]model.EventStats, error) {
	return s.store.ListUpcomingEvents(ctx, s.now())
}

func (s *Service) GetEvent(ctx context.Context, id string) (model.EventStats, error) {
	ev, err := s.store.GetEventStats(ctx, id, s.now())
	return ev, mapErr(err)
}

func (s *Service) DeleteEvent(ctx context.Context, id string) error {
	var msgs []mailer.Message
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		ev, err := q.LockEvent(ctx, id)
		if err != nil {
			return err
		}
		active, err := q.ListActive(ctx, id)
		if err != nil {
			return err
		}
		if err := q.DeleteEvent(ctx, id); err != nil {
			return err
		}
		if ev.StartsAt.After(s.now()) {
			for _, r := range active {
				msgs = append(msgs, s.eventCancelledEmail(ev, r))
			}
		}
		return nil
	})
	if err != nil {
		return mapErr(err)
	}
	s.send(ctx, msgs)
	return nil
}

type AdminEventView struct {
	Stats         model.EventStats
	Registrations []model.Registration
}

func (s *Service) GetEventAdmin(ctx context.Context, id string) (AdminEventView, error) {
	stats, err := s.GetEvent(ctx, id)
	if err != nil {
		return AdminEventView{}, err
	}
	regs, err := s.store.ListActive(ctx, id)
	if err != nil {
		return AdminEventView{}, err
	}
	return AdminEventView{Stats: stats, Registrations: regs}, nil
}
