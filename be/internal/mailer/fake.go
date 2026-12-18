package mailer

import (
	"context"
	"sync"
)

// Fake keeps sent messages in memory. Used in tests.
type Fake struct {
	mu   sync.Mutex
	msgs []Message
}

func (f *Fake) Send(_ context.Context, msg Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.msgs = append(f.msgs, msg)
	return nil
}

func (f *Fake) Messages() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Message(nil), f.msgs...)
}
