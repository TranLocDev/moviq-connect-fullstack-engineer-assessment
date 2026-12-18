package service_test

// Integration tests against a real Postgres (the seats_test DB from docker-compose.local.yml).
// The risky parts are transactions and locks, so the DB is not mocked.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"seats/internal/mailer"
	"seats/internal/model"
	"seats/internal/service"
	"seats/internal/store"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://seats:seats@localhost:5432/seats_test?sslmode=disable"
	}
	ctx := context.Background()
	pool, err := store.Open(ctx, url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration tests skipped, no test DB: %v\n", err)
	} else {
		if err := store.Migrate(ctx, pool); err != nil {
			fmt.Fprintf(os.Stderr, "migrate test DB: %v\n", err)
			os.Exit(1)
		}
		testPool = pool
	}
	code := m.Run()
	if pool != nil {
		pool.Close()
	}
	os.Exit(code)
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.t = c.t.Add(d) }

type env struct {
	t     *testing.T
	ctx   context.Context
	svc   *service.Service
	st    *store.Store
	mail  *mailer.Fake
	clock *clock
}

func setup(t *testing.T) *env {
	t.Helper()
	if testPool == nil {
		t.Skip("no test database")
	}
	ctx := context.Background()
	if _, err := testPool.Exec(ctx, `TRUNCATE registrations, events`); err != nil {
		t.Fatal(err)
	}
	c := &clock{t: time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)}
	fake := &mailer.Fake{}
	st := store.New(testPool)
	svc := service.New(st, fake, service.Options{BaseURL: "http://app.test", Now: c.Now})
	return &env{t: t, ctx: ctx, svc: svc, st: st, mail: fake, clock: c}
}

func (e *env) createEvent(capacity int) model.Event {
	e.t.Helper()
	ev, err := e.svc.CreateEvent(e.ctx, service.CreateEventInput{
		Title: "Go meetup", StartsAt: e.clock.Now().Add(7 * 24 * time.Hour), Capacity: capacity,
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return ev
}

var verifyLink = regexp.MustCompile(`/verify/([A-Za-z0-9_-]+)`)

// register signs up and returns the token from the confirmation email.
func (e *env) register(ev model.Event, email string) string {
	e.t.Helper()
	if err := e.svc.Register(e.ctx, ev.ID, service.RegisterInput{Name: "Guest", Email: email}); err != nil {
		e.t.Fatalf("register %s: %v", email, err)
	}
	msgs := e.mail.Messages()
	for i := len(msgs) - 1; i >= 0; i-- {
		if m := verifyLink.FindStringSubmatch(msgs[i].Body); m != nil && strings.EqualFold(msgs[i].To, email) {
			return m[1]
		}
	}
	e.t.Fatalf("no confirmation email for %s", email)
	return ""
}

// signup registers and confirms the email.
func (e *env) signup(ev model.Event, email string) service.VerifyResult {
	e.t.Helper()
	res, err := e.svc.Verify(e.ctx, e.register(ev, email))
	if err != nil {
		e.t.Fatalf("verify %s: %v", email, err)
	}
	return res
}

func (e *env) view(track string) service.RegistrationView {
	e.t.Helper()
	v, err := e.svc.GetRegistration(e.ctx, track)
	if err != nil {
		e.t.Fatal(err)
	}
	return v
}

func (e *env) countRows(eventID string) int {
	e.t.Helper()
	var n int
	if err := testPool.QueryRow(e.ctx, `SELECT count(*) FROM registrations WHERE event_id = $1`, eventID).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func wantStatus(t *testing.T, v service.RegistrationView, status model.Status, position int) {
	t.Helper()
	if v.Registration.Status != status || v.Position != position {
		t.Fatalf("%s: got %s #%d, want %s #%d", v.Registration.Email, v.Registration.Status, v.Position, status, position)
	}
}

// T1
func TestVerifyWithFreeSeatConfirms(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(2)

	res := e.signup(ev, "a@x.com")

	if res.Registration.Status != model.StatusConfirmed || res.Position != 0 {
		t.Fatalf("got %s #%d, want confirmed", res.Registration.Status, res.Position)
	}
	stats, _ := e.svc.GetEvent(e.ctx, ev.ID)
	if stats.Confirmed != 1 || stats.SeatsLeft() != 1 {
		t.Fatalf("stats: confirmed=%d seatsLeft=%d", stats.Confirmed, stats.SeatsLeft())
	}
}

// Registering alone holds no seat.
func TestPendingHoldsNoSeat(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(1)

	tokenA := e.register(ev, "a@x.com")
	b := e.signup(ev, "b@x.com") // B confirms first
	a, err := e.svc.Verify(e.ctx, tokenA)
	if err != nil {
		t.Fatal(err)
	}

	if b.Registration.Status != model.StatusConfirmed {
		t.Fatalf("b: got %s, want confirmed", b.Registration.Status)
	}
	if a.Registration.Status != model.StatusWaitlisted || a.Position != 1 {
		t.Fatalf("a: got %s #%d, want waitlisted #1", a.Registration.Status, a.Position)
	}
}

// T2
func TestFullEventGoesToWaitlistInOrder(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(1)

	e.signup(ev, "a@x.com")
	b := e.signup(ev, "b@x.com")
	c := e.signup(ev, "c@x.com")

	wantStatus(t, e.view(b.TrackToken), model.StatusWaitlisted, 1)
	wantStatus(t, e.view(c.TrackToken), model.StatusWaitlisted, 2)
}

// T3
func TestConfirmedCancelPromotesHeadOfWaitlist(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(1)
	a := e.signup(ev, "a@x.com")
	b := e.signup(ev, "b@x.com")
	c := e.signup(ev, "c@x.com")

	res, err := e.svc.Cancel(e.ctx, a.TrackToken, "a@x.com")
	if err != nil {
		t.Fatal(err)
	}

	if res.Promoted == nil || res.Promoted.Email != "b@x.com" {
		t.Fatalf("promoted: got %+v, want b@x.com", res.Promoted)
	}
	wantStatus(t, e.view(a.TrackToken), model.StatusCancelled, 0)
	wantStatus(t, e.view(b.TrackToken), model.StatusConfirmed, 0)
	wantStatus(t, e.view(c.TrackToken), model.StatusWaitlisted, 1)

	last := e.mail.Messages()[len(e.mail.Messages())-1]
	if last.To != "b@x.com" || last.Subject != "A seat opened up: Go meetup" {
		t.Fatalf("last email: %s %q", last.To, last.Subject)
	}
}

// T4
func TestWaitlistedCancelPromotesNobody(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(1)
	a := e.signup(ev, "a@x.com")
	b := e.signup(ev, "b@x.com")
	c := e.signup(ev, "c@x.com")

	res, err := e.svc.Cancel(e.ctx, b.TrackToken, "b@x.com")
	if err != nil {
		t.Fatal(err)
	}

	if res.Promoted != nil {
		t.Fatalf("promoted %s, want nobody", res.Promoted.Email)
	}
	wantStatus(t, e.view(a.TrackToken), model.StatusConfirmed, 0)
	wantStatus(t, e.view(c.TrackToken), model.StatusWaitlisted, 1)
}

// T5
func TestConcurrentVerifyNeverOverbooks(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(3)
	e.signup(ev, "a@x.com")
	e.signup(ev, "b@x.com") // one seat left

	const n = 20
	tokens := make([]string, n)
	for i := range tokens {
		tokens[i] = e.register(ev, fmt.Sprintf("g%d@x.com", i))
	}

	results := make([]service.VerifyResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range tokens {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i], errs[i] = e.svc.Verify(e.ctx, tokens[i])
		}()
	}
	close(start)
	wg.Wait()

	confirmed := 0
	positions := map[int]bool{}
	for i, r := range results {
		if errs[i] != nil {
			t.Fatalf("verify %d: %v", i, errs[i])
		}
		switch r.Registration.Status {
		case model.StatusConfirmed:
			confirmed++
		case model.StatusWaitlisted:
			positions[r.Position] = true
		}
	}
	if confirmed != 1 {
		t.Fatalf("confirmed %d of %d racers, want exactly 1", confirmed, n)
	}
	for p := 1; p <= n-1; p++ {
		if !positions[p] {
			t.Fatalf("waitlist positions %v, missing #%d", positions, p)
		}
	}
	stats, _ := e.svc.GetEvent(e.ctx, ev.ID)
	if stats.Confirmed != 3 || stats.Waitlisted != n-1 {
		t.Fatalf("stats: confirmed=%d waitlisted=%d", stats.Confirmed, stats.Waitlisted)
	}
}

// T6
func TestDuplicateEmailAndRegisterAgain(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(5)

	first := e.register(ev, "a@x.com")
	second := e.register(ev, "A@X.com") // same email, other case: resend, no new row
	if got := e.countRows(ev.ID); got != 1 {
		t.Fatalf("rows after duplicate: %d, want 1", got)
	}
	if _, err := e.svc.Verify(e.ctx, first); !errors.Is(err, service.ErrTokenInvalid) {
		t.Fatalf("old link: got %v, want ErrTokenInvalid", err)
	}
	res, err := e.svc.Verify(e.ctx, second)
	if err != nil {
		t.Fatal(err)
	}

	sent := len(e.mail.Messages())
	if err := e.svc.Register(e.ctx, ev.ID, service.RegisterInput{Name: "A", Email: "a@x.com"}); err != nil {
		t.Fatal(err)
	}
	if e.countRows(ev.ID) != 1 || len(e.mail.Messages()) != sent {
		t.Fatal("registering again while confirmed must change nothing")
	}

	if _, err := e.svc.Cancel(e.ctx, res.TrackToken, "a@x.com"); err != nil {
		t.Fatal(err)
	}
	again := e.signup(ev, "a@x.com")
	if again.Registration.Status != model.StatusConfirmed || e.countRows(ev.ID) != 2 {
		t.Fatalf("re-register after cancel: %s, rows=%d", again.Registration.Status, e.countRows(ev.ID))
	}
}

// T7
func TestCancelChecksEmailAndIsIdempotent(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(1)
	a := e.signup(ev, "a@x.com")
	e.signup(ev, "b@x.com")
	c := e.signup(ev, "c@x.com")

	if _, err := e.svc.Cancel(e.ctx, a.TrackToken, "wrong@x.com"); !errors.Is(err, service.ErrEmailMismatch) {
		t.Fatalf("wrong email: got %v, want ErrEmailMismatch", err)
	}
	wantStatus(t, e.view(a.TrackToken), model.StatusConfirmed, 0)

	if _, err := e.svc.Cancel(e.ctx, a.TrackToken, " A@X.COM "); err != nil {
		t.Fatal(err)
	}
	res, err := e.svc.Cancel(e.ctx, a.TrackToken, "a@x.com")
	if err != nil {
		t.Fatalf("second cancel: %v", err)
	}
	if res.Promoted != nil {
		t.Fatalf("second cancel promoted %s", res.Promoted.Email)
	}
	wantStatus(t, e.view(c.TrackToken), model.StatusWaitlisted, 1)
}

// T8
func TestVerifyExpiredOrUsedToken(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(5)

	expired := e.register(ev, "a@x.com")
	e.clock.Advance(25 * time.Hour)
	if _, err := e.svc.Verify(e.ctx, expired); !errors.Is(err, service.ErrTokenExpired) {
		t.Fatalf("expired: got %v, want ErrTokenExpired", err)
	}

	used := e.register(ev, "b@x.com")
	if _, err := e.svc.Verify(e.ctx, used); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Verify(e.ctx, used); !errors.Is(err, service.ErrTokenInvalid) {
		t.Fatalf("used: got %v, want ErrTokenInvalid", err)
	}
	if _, err := e.svc.Verify(e.ctx, "garbage"); !errors.Is(err, service.ErrTokenInvalid) {
		t.Fatalf("garbage: got %v, want ErrTokenInvalid", err)
	}

	stats, _ := e.svc.GetEvent(e.ctx, ev.ID)
	if stats.Confirmed != 1 {
		t.Fatalf("confirmed=%d, want 1 (expired link must not take a seat)", stats.Confirmed)
	}
}

func TestNoChangesAfterEventStarts(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(5)
	a := e.signup(ev, "a@x.com")
	pending := e.register(ev, "b@x.com")

	e.clock.Advance(8 * 24 * time.Hour)

	if err := e.svc.Register(e.ctx, ev.ID, service.RegisterInput{Name: "C", Email: "c@x.com"}); !errors.Is(err, service.ErrEventStarted) {
		t.Fatalf("register: got %v", err)
	}
	if _, err := e.svc.Cancel(e.ctx, a.TrackToken, "a@x.com"); !errors.Is(err, service.ErrEventStarted) {
		t.Fatalf("cancel: got %v", err)
	}
	_ = pending // its 24h link has expired by now as well
}

func TestDeleteEventEmailsActivePeople(t *testing.T) {
	e := setup(t)
	ev := e.createEvent(1)
	e.signup(ev, "a@x.com")
	e.signup(ev, "b@x.com")
	before := len(e.mail.Messages())

	if err := e.svc.DeleteEvent(e.ctx, ev.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.GetEvent(e.ctx, ev.ID); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("get after delete: %v", err)
	}
	if e.countRows(ev.ID) != 0 {
		t.Fatal("registrations not deleted")
	}
	if sent := len(e.mail.Messages()) - before; sent != 2 {
		t.Fatalf("cancellation emails: %d, want 2", sent)
	}
}

func TestValidation(t *testing.T) {
	e := setup(t)
	future := e.clock.Now().Add(time.Hour)
	bad := []service.CreateEventInput{
		{Title: "  ", StartsAt: future, Capacity: 1},
		{Title: "x", StartsAt: e.clock.Now().Add(-time.Minute), Capacity: 1},
		{Title: "x", StartsAt: future, Capacity: 0},
		{Title: "x", StartsAt: future, Capacity: 10001},
	}
	for _, in := range bad {
		var ve *service.ValidationError
		if _, err := e.svc.CreateEvent(e.ctx, in); !errors.As(err, &ve) {
			t.Errorf("CreateEvent(%+v): got %v, want ValidationError", in, err)
		}
	}

	ev := e.createEvent(1)
	for _, in := range []service.RegisterInput{
		{Name: "", Email: "a@x.com"},
		{Name: "A", Email: "not-an-email"},
		{Name: "A", Email: "A <a@x.com>"},
	} {
		var ve *service.ValidationError
		if err := e.svc.Register(e.ctx, ev.ID, in); !errors.As(err, &ve) {
			t.Errorf("Register(%+v): got %v, want ValidationError", in, err)
		}
	}
	if err := e.svc.Register(e.ctx, "not-a-uuid", service.RegisterInput{Name: "A", Email: "a@x.com"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("unknown event: got %v, want ErrNotFound", err)
	}
}
