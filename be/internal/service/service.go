// Package service holds the business rules: seats, waitlist, promotion.
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log"
	"time"

	"seats/internal/mailer"
	"seats/internal/store"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrEventStarted  = errors.New("event has already started")
	ErrTokenInvalid  = errors.New("link is invalid or already used")
	ErrTokenExpired  = errors.New("link has expired")
	ErrEmailMismatch = errors.New("email does not match this registration")
)

// ValidationError is a bad input value from the caller.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

const verifyTTL = 24 * time.Hour

type Options struct {
	BaseURL string           // FE base URL, used for links in emails
	Now     func() time.Time // defaults to time.Now; tests replace it
}

type Service struct {
	store   *store.Store
	mailer  mailer.Mailer
	baseURL string
	now     func() time.Time
}

func New(st *store.Store, m mailer.Mailer, opts Options) *Service {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	return &Service{store: st, mailer: m, baseURL: opts.BaseURL, now: func() time.Time { return now().UTC() }}
}

// send delivers emails after the transaction has committed. Best effort: failures are logged.
func (s *Service) send(ctx context.Context, msgs []mailer.Message) {
	ctx = context.WithoutCancel(ctx)
	for _, m := range msgs {
		if err := s.mailer.Send(ctx, m); err != nil {
			log.Printf("send mail %q: %v", m.Subject, err)
		}
	}
}

func mapErr(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

// newToken returns a random URL-safe token and the SHA-256 hash stored in the DB.
func newToken() (string, []byte) {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails since Go 1.24
	token := base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token)
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
