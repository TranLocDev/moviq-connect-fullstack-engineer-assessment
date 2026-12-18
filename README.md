# Seats

A small event signup app. Organizers create events with limited capacity, attendees sign up. When an event is full, new attendees join a waitlist. When someone cancels, the first person on the waitlist is promoted automatically.

## Stack

| Part | Tech | Folder |
|------|------|--------|
| Frontend | Next.js 16 (App Router, TypeScript, Tailwind 4) | `fe/` |
| Backend | Go 1.25 (`net/http`, pgx, goose) | `be/` |
| Database | PostgreSQL 17 | `docker-compose.local.yml` |
| Email | SMTP (Gmail, or Mailpit locally) | |

Production: FE at `https://moviq.locloc.vn`, API at `https://api.moviq.locloc.vn`.

## Features

- [x] **Create an event** (organizer): title, date and time, capacity
- [x] **Event page**: details, seats left, confirmed count, waitlist count
- [x] **Sign up**: name and email. A confirmation email is sent; after confirming, the guest is confirmed if there is room, otherwise waitlisted with their position shown
- [x] **Cancel**: from a private tracking link, the guest cancels (after typing their email). If they held a seat, the first person on the waitlist is promoted and emailed
- [x] **Organizer area**: password sign in, attendee and waitlist lists with emails, cancel anyone, delete an event (attendees are emailed)

### Pages

| Route | Who | What |
|---|---|---|
| `/` | guest | Upcoming events |
| `/events/[id]` | guest | Event details and signup form |
| `/verify/[token]` | guest | Confirms the email, then redirects to the tracking page |
| `/r/[token]` | guest | Status, waitlist position, cancel form |
| `/admin/login` | organizer | Sign in |
| `/admin` | organizer | Events |
| `/admin/events/new` | organizer | Create an event |
| `/admin/events/[id]` | organizer | Attendees, waitlist, cancel, delete |

### API

| Method | Path | Auth |
|---|---|---|
| GET | `/health` | |
| GET | `/events` | |
| GET | `/events/{id}` | |
| POST | `/events/{id}/registrations` | |
| POST | `/verify/{token}` | |
| GET | `/registrations/{token}` | |
| POST | `/registrations/{token}/cancel` | |
| POST | `/admin/login` | |
| POST | `/admin/events` | Bearer |
| GET | `/admin/events/{id}` | Bearer |
| DELETE | `/admin/events/{id}` | Bearer |
| POST | `/admin/registrations/{id}/cancel` | Bearer |

Errors always look like `{"error": {"code": "...", "message": "..."}}`.

## Project structure

```
be/
├── cmd/server/          entrypoint: config, DB, migrations, seed, HTTP server
├── internal/
│   ├── config/          env config, fails fast on missing values
│   ├── handler/         routes, JSON in/out, error mapping, admin auth check
│   ├── middleware/      CORS, request log, panic recovery
│   ├── auth/            HMAC-signed admin token
│   ├── service/         business rules: register, verify, cancel, promote
│   ├── store/           Postgres queries and transactions
│   ├── mailer/          SMTP sender and in-memory fake
│   ├── model/           domain types
│   └── seed/            demo data
└── migrations/          SQL migrations, embedded and run on startup

fe/src/
├── app/                 routes (guest pages, admin under admin/)
├── components/          feature components; ui/ for buttons, fields, cards
├── hooks/               useAsync for client-side admin data
├── lib/                 API client, admin session, formatting
└── types/               API types
```

## Setup and run

Requirements: Docker, Go 1.25+, Node 20+.

```bash
# 1. Database (Postgres 17 on :5432, creates `seats` and `seats_test`)
docker compose -f docker-compose.local.yml up -d

# 2. Backend (http://localhost:8080). Migrations run and demo data is seeded on startup.
cd be
cp .env.example .env    # set AUTH_SECRET (32+ chars) and ADMIN_PASSWORD
go run ./cmd/server

# 3. Frontend (http://localhost:3000)
cd fe
cp .env.example .env.local
npm install
npm run dev
```

Organizer area: http://localhost:3000/admin, password from `ADMIN_PASSWORD`.

### Email

Signup needs email: the confirmation link is the only way to get a place.

- **Catch emails locally** (no account needed): `docker run -d -p 1025:1025 -p 8025:8025 axllent/mailpit`, keep the defaults in `.env.example`, read emails at http://localhost:8025.
- **Send real emails with Gmail**: turn on 2-Step Verification, create an App Password at https://myaccount.google.com/apppasswords, then in `be/.env`:

  ```
  SMTP_HOST=smtp.gmail.com
  SMTP_PORT=587
  SMTP_USERNAME=you@gmail.com
  SMTP_PASSWORD=<16-char app password>
  SMTP_FROM="Seats <you@gmail.com>"
  ```

### Seed data

With `SEED=true` and an empty database, the backend creates two events: "Go Hanoi Meetup" (full, 3 confirmed and 2 on the waitlist) and "Intro to Postgres Workshop" (seats left). Seeded guests use `@example.com` addresses.

## Tests

```bash
cd be
go test ./...
```

The service tests run against the real `seats_test` database from the compose file (set `TEST_DATABASE_URL` to use another). If the database is not reachable they are skipped with a message.

| # | Test | Why |
|---|---|---|
| T1 | Free seat, confirm email → confirmed | Main path |
| T2 | Full event → waitlisted with the right position | Main path |
| T3 | Confirmed guest cancels → head of the waitlist is promoted, others move up | The core rule of the brief |
| T4 | Waitlisted guest cancels → nobody is promoted | Easy mistake in cancel logic |
| T5 | 20 guests confirm at once for the last seat → exactly one gets it | Race condition, the hardest bug to see |
| T6 | Same email twice (any case) → one registration; register again after cancelling works | Data integrity |
| T7 | Cancel with the wrong email → 403; cancelling twice promotes nobody extra | Security and idempotency |
| T8 | Expired or used confirmation link → error, no seat | Security |
| T9 | Admin routes with no token, a forged token or an expired token → 401 | Security |

Also covered: a pending signup holds no seat, nothing changes after the event starts, deleting an event emails the attendees, input validation.

The database is not mocked: the risky part is the transactions and row locks. Removing the `FOR UPDATE` lock makes T5 fail (8 of 20 guests got the last seat in one run).

The frontend has no automated tests. Every flow was checked by hand in the browser: signup, email link, tracking page, wrong and right email on cancel, organizer sign in, cancel with promotion, create and delete event, sign out.

## Assumptions

- One organizer account is enough; its password comes from `ADMIN_PASSWORD`.
- An event must be in the future when created. Signups, confirmations and cancellations are refused once it has started.
- A signup holds no seat until the email is confirmed. Places are given in order of confirmation, not of form submission.
- One active registration per email per event (case-insensitive). Signing up again while pending sends a new link; after cancelling, signing up again goes to the back of the line.
- The public event page shows counts, not names. The brief asks for an attendee list: names and emails are shown in the organizer area only, to keep guests' details private.
- Capacity cannot be changed after creation. The organizer can delete the event.
- Deleting an event is a hard delete. People who held a place get an email.
- The signup response is always "check your email", so nobody can find out which emails are registered.
- Dates are stored in UTC and shown in the browser's time zone.

## Key decisions and trade-offs

- **Email confirmation before a place is given.** Stops people from taking seats with someone else's email, at the cost of an extra step and an SMTP dependency.
- **Secret links instead of guest accounts.** The tracking link `/r/{token}` is the guest's key; the cancel form also asks for the email as a second check. Tokens are 32 random bytes; only their SHA-256 is stored.
- **Confirmation is a POST from the page, not a GET link to the API.** Email link scanners send GET requests and would otherwise confirm on the guest's behalf.
- **Row lock on the event.** Register, confirm, cancel and delete all run in a transaction that starts with `SELECT ... FOR UPDATE` on the event, so capacity can never be exceeded and promotion happens in the same transaction as the cancel.
- **`queue_seq` orders the waitlist.** It is taken from a sequence while the lock is held. Ordering by `(queued_at, id)` was the first design; T5 showed that two guests confirming in the same instant were ordered by random UUID, so the wrong person could be promoted.
- **Emails are sent after commit, best effort.** A failed send is logged and does not undo the signup. An outbox would make delivery reliable (see below).
- **Admin auth is a stateless HMAC token** (12 hours) sent as a Bearer header and kept in `sessionStorage`. FE and API live on different domains, where cross-site cookies are often blocked.
- **Guest pages render on the server; organizer pages fetch on the client**, because the organizer token only exists in the browser.
- **Promotion email has no tracking link.** Only the token hash is stored, so the old link cannot be re-sent; a new token would break the link in the earlier email. The email points to that earlier link instead.

## Not done / next steps

- Rate limiting and CAPTCHA on signup (each signup sends an email).
- Outbox for emails: today an email can be lost if SMTP fails after commit.
- Sending email in the background: with Gmail a signup request waits about 4 seconds for SMTP.
- Frontend tests (component tests, Playwright end-to-end).
- Editing events and changing capacity; past events in the organizer list (only upcoming events are listed).
- Multiple organizers and per-event permissions.
- Docker images, CI and `docker compose up` for the whole stack.

## Time spent

> TODO

## AI usage notes

> TODO: 2–3 moments where I rejected, corrected or changed what the AI produced, and what I checked myself.

## Part 1 answers

See [ANSWERS.md](ANSWERS.md).
