package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"seats/internal/mailer"
	"seats/internal/model"
	"seats/internal/store"
)

type RegisterInput struct {
	Name  string
	Email string
}

func validateRegistration(in RegisterInput) (name, email string, err error) {
	name = strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 100 {
		return "", "", &ValidationError{"name", "must be 1 to 100 characters"}
	}
	email = strings.TrimSpace(in.Email)
	addr, perr := mail.ParseAddress(email)
	if perr != nil || addr.Address != email || len(email) > 254 {
		return "", "", &ValidationError{"email", "must be a valid email address"}
	}
	return name, email, nil
}

// Register creates a pending registration and emails a confirmation link.
// It holds no seat until the email is confirmed. The caller always shows the same
// "check your email" message, so this never reveals whether the email was already registered.
func (s *Service) Register(ctx context.Context, eventID string, in RegisterInput) error {
	name, email, err := validateRegistration(in)
	if err != nil {
		return err
	}

	var msgs []mailer.Message
	err = s.store.InTx(ctx, func(q *store.Queries) error {
		ev, err := q.LockEvent(ctx, eventID)
		if err != nil {
			return err
		}
		now := s.now()
		if !ev.StartsAt.After(now) {
			return ErrEventStarted
		}
		if err := q.ExpirePending(ctx, ev.ID, now); err != nil {
			return err
		}

		existing, err := q.FindActiveByEmail(ctx, ev.ID, email)
		switch {
		case err == nil && existing.Status == model.StatusPending:
			// Not confirmed yet: send a fresh link, the old one stops working.
			token, hash := newToken()
			if err := q.RenewVerifyToken(ctx, existing.ID, hash, now.Add(verifyTTL)); err != nil {
				return err
			}
			msgs = append(msgs, s.confirmEmail(ev, existing.Name, existing.Email, token))
		case err == nil:
			// Already confirmed or waitlisted: nothing to do.
		case errors.Is(err, store.ErrNotFound):
			token, hash := newToken()
			if _, err := q.InsertPending(ctx, ev.ID, name, email, hash, now.Add(verifyTTL)); err != nil {
				return err
			}
			msgs = append(msgs, s.confirmEmail(ev, name, email, token))
		default:
			return err
		}
		return nil
	})
	if err != nil {
		return mapErr(err)
	}
	s.send(ctx, msgs)
	return nil
}

type VerifyResult struct {
	Registration model.Registration
	Event        model.Event
	Position     int    // waitlist position, 0 when confirmed
	TrackToken   string // secret for the tracking page /r/{token}
}

// Verify confirms the email and gives the registration its place: a seat if one is
// free, otherwise the end of the waitlist. Order is by confirmation time.
func (s *Service) Verify(ctx context.Context, token string) (VerifyResult, error) {
	hash := hashToken(token)
	reg, err := s.store.GetByVerifyHash(ctx, hash)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return VerifyResult{}, ErrTokenInvalid
		}
		return VerifyResult{}, err
	}

	var res VerifyResult
	var msgs []mailer.Message
	err = s.store.InTx(ctx, func(q *store.Queries) error {
		ev, err := q.LockEvent(ctx, reg.EventID)
		if err != nil {
			return err
		}
		// Read again under the lock: a concurrent call may have used this token.
		reg, err := q.GetByVerifyHash(ctx, hash)
		if err != nil {
			return err
		}
		now := s.now()
		if reg.VerifyExpiresAt == nil || !reg.VerifyExpiresAt.After(now) {
			return ErrTokenExpired
		}
		if reg.Status != model.StatusPending {
			return ErrTokenInvalid
		}
		if !ev.StartsAt.After(now) {
			return ErrEventStarted
		}

		confirmed, err := q.CountConfirmed(ctx, ev.ID)
		if err != nil {
			return err
		}
		status := model.StatusWaitlisted
		if confirmed < ev.Capacity {
			status = model.StatusConfirmed
		}
		track, trackHash := newToken()
		reg, err = q.Queue(ctx, reg.ID, status, trackHash, now)
		if err != nil {
			return err
		}
		pos := 0
		if status == model.StatusWaitlisted {
			if pos, err = q.WaitlistPosition(ctx, reg); err != nil {
				return err
			}
		}
		res = VerifyResult{Registration: reg, Event: ev, Position: pos, TrackToken: track}
		msgs = append(msgs, s.queuedEmail(ev, reg, pos, track))
		return nil
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return VerifyResult{}, ErrTokenInvalid
		}
		return VerifyResult{}, err
	}
	s.send(ctx, msgs)
	return res, nil
}

type RegistrationView struct {
	Registration model.Registration
	Event        model.Event
	Position     int // waitlist position, 0 when not waitlisted
}

// GetRegistration loads a registration by its tracking token.
func (s *Service) GetRegistration(ctx context.Context, token string) (RegistrationView, error) {
	reg, err := s.store.GetByTrackHash(ctx, hashToken(token))
	if err != nil {
		return RegistrationView{}, mapErr(err)
	}
	ev, err := s.store.GetEvent(ctx, reg.EventID)
	if err != nil {
		return RegistrationView{}, mapErr(err)
	}
	view := RegistrationView{Registration: reg, Event: ev}
	if reg.Status == model.StatusWaitlisted {
		if view.Position, err = s.store.WaitlistPosition(ctx, reg); err != nil {
			return RegistrationView{}, err
		}
	}
	return view, nil
}

type CancelResult struct {
	Registration model.Registration
	Promoted     *model.Registration // who got the freed seat, if anyone
}

// Cancel is the guest flow: the tracking token plus the email used to sign up.
func (s *Service) Cancel(ctx context.Context, token, email string) (CancelResult, error) {
	reg, err := s.store.GetByTrackHash(ctx, hashToken(token))
	if err != nil {
		return CancelResult{}, mapErr(err)
	}
	email = strings.TrimSpace(email)
	return s.cancel(ctx, reg.ID, func(r model.Registration) error {
		if !strings.EqualFold(email, r.Email) {
			return ErrEmailMismatch
		}
		return nil
	})
}

// AdminCancel cancels any registration by ID.
func (s *Service) AdminCancel(ctx context.Context, registrationID string) (CancelResult, error) {
	return s.cancel(ctx, registrationID, nil)
}

// cancel frees the place. If it was a confirmed seat, the head of the waitlist is
// promoted in the same transaction. Cancelling twice is not an error.
func (s *Service) cancel(ctx context.Context, regID string, check func(model.Registration) error) (CancelResult, error) {
	var res CancelResult
	var msgs []mailer.Message
	err := s.store.InTx(ctx, func(q *store.Queries) error {
		reg, err := q.GetRegistration(ctx, regID)
		if err != nil {
			return err
		}
		ev, err := q.LockEvent(ctx, reg.EventID)
		if err != nil {
			return err
		}
		if reg, err = q.GetRegistration(ctx, regID); err != nil { // fresh read under the lock
			return err
		}
		if check != nil {
			if err := check(reg); err != nil {
				return err
			}
		}
		if reg.Status == model.StatusCancelled {
			res.Registration = reg
			return nil
		}
		now := s.now()
		if !ev.StartsAt.After(now) {
			return ErrEventStarted
		}

		wasConfirmed := reg.Status == model.StatusConfirmed
		if res.Registration, err = q.Cancel(ctx, reg.ID, now); err != nil {
			return err
		}
		if !wasConfirmed {
			return nil
		}
		next, err := q.FirstWaitlisted(ctx, ev.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		promoted, err := q.Promote(ctx, next.ID, now)
		if err != nil {
			return err
		}
		res.Promoted = &promoted
		msgs = append(msgs, s.promotedEmail(ev, promoted))
		return nil
	})
	if err != nil {
		return CancelResult{}, mapErr(err)
	}
	s.send(ctx, msgs)
	return res, nil
}
