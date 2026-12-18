package seed

import (
	"context"
	"crypto/rand"
	"time"

	"seats/internal/model"
	"seats/internal/store"
)

type guest struct {
	name, email string
}

type event struct {
	title    string
	in       time.Duration
	capacity int
	guests   []guest
}

var events = []event{
	{
		title:    "Go Hanoi Meetup",
		in:       7 * 24 * time.Hour,
		capacity: 3,
		guests: []guest{
			{"An Nguyen", "an@example.com"},
			{"Binh Tran", "binh@example.com"},
			{"Chi Le", "chi@example.com"},
			{"Dung Pham", "dung@example.com"},
			{"Hoa Vu", "hoa@example.com"},
		},
	},
	{
		title:    "Intro to Postgres Workshop",
		in:       14 * 24 * time.Hour,
		capacity: 20,
		guests: []guest{
			{"Khanh Do", "khanh@example.com"},
			{"Linh Bui", "linh@example.com"},
		},
	},
}

func Run(ctx context.Context, st *store.Store, now time.Time) error {
	count, err := st.CountEvents(ctx)
	if err != nil || count > 0 {
		return err
	}
	return st.InTx(ctx, func(q *store.Queries) error {
		for _, e := range events {
			ev, err := q.CreateEvent(ctx, e.title, now.Add(e.in), e.capacity)
			if err != nil {
				return err
			}
			for i, g := range e.guests {
				reg, err := q.InsertPending(ctx, ev.ID, g.name, g.email, randomHash(), now)
				if err != nil {
					return err
				}
				status := model.StatusWaitlisted
				if i < e.capacity {
					status = model.StatusConfirmed
				}
				if _, err := q.Queue(ctx, reg.ID, status, randomHash(), now); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func randomHash() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
}
