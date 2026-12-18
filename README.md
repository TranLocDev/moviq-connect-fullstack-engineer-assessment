# Seats

A small event signup app. Organizers create events with a capacity, guests sign up. When an event is full, new guests join a waitlist; when someone cancels, the first person on the waitlist gets the seat automatically.

- Stack: Next.js 16 + TypeScript + Tailwind (`fe/`), Go + PostgreSQL 17 (`be/`), SMTP for email
- Part 1 answers: [ANSWERS.md](ANSWERS.md)

## Run it

```bash
docker compose up --build
```

| What             | URL                                                                           |
| ---------------- | ----------------------------------------------------------------------------- |
| App              | [http://localhost:3000](http://localhost:3000)                                |
| Organizer area   | [http://localhost:3000/admin](http://localhost:3000/admin) (password `admin`) |
| Emails (Mailpit) | [http://localhost:8025](http://localhost:8025)                                |
| API              | [http://localhost:8080](http://localhost:8080)                                |

Migrations run and demo data is seeded on startup: "Go Hanoi Meetup" (full, 3 confirmed, 2 waitlisted) and "Intro to Postgres Workshop" (seats left). To try the flow: sign up on an event, open the email in Mailpit, click the link.

Every setting has a default. To change one, `cp .env.example .env` and edit it. `APP_URL` and `API_URL` are the addresses the browser uses; `API_URL` is built into the frontend, so run `docker compose up --build` again after changing it. To send real emails, set `SMTP_HOST/PORT/USERNAME/PASSWORD/FROM` (e.g. Gmail with an App Password).

Run without Docker (for development), with Go 1.26 and Node 20+:

```bash
docker compose up -d postgres mailpit
cd be && cp .env.example .env && go run ./cmd/server
cd fe && cp .env.example .env.local && npm install && npm run dev
```

## Tests

```bash
cd be && go test ./...   # needs the Postgres from compose; skipped if not reachable
```

The seat and waitlist rules carry the real risk (transactions and locks), so they are tested against a real Postgres, not mocks:

- Free seat → confirmed; full event → waitlisted with the right position.
- Confirmed guest cancels → first on the waitlist is promoted; a waitlisted guest cancelling promotes nobody.
- 20 concurrent confirms for the last seat → exactly one wins (without `FOR UPDATE`, 8 of 20 won in one run).
- Duplicate email (any case), wrong email, double cancel, expired or reused link.
- Admin routes reject a missing, forged or expired token.

Frontend flows were checked by hand; no automated FE tests.

## Assumptions

- One password-protected organizer; no guest accounts.
- **A seat is given only after the guest confirms their email** (24h link), ordered by confirmation time. This is the extra feature: it stops people taking seats with someone else's email.
- One active registration per email per event (case-insensitive); after cancelling you rejoin at the back.
- The public page shows counts only; names and emails are visible to the organizer.
- Guests manage their place from a private email link; cancelling also asks for their email.
- Events must be in the future and are frozen once started. Capacity is fixed; deleting an event emails everyone affected.
- Times are stored in UTC and shown in the browser's time zone.

## Key decisions and trade-offs

- **Row lock on the event** (`SELECT ... FOR UPDATE`) in every write. Simple and correct; serialises writes per event, fine at this scale.
- **Cancel + promotion in one transaction**, so a seat is never lost or given twice.
- **Waitlist ordered by a sequence**, not a timestamp (same-instant confirms were ordered by random UUID).
- **Only the SHA-256 of link tokens is stored**: a leaked database leaks no working links.
- **Confirmation is a POST from the page**, not a GET link, so email scanners cannot confirm for the guest.
- **Emails sent after commit, best effort**: simpler than an outbox, at the risk of a lost email.
- **Stateless signed admin token** (12h, Bearer header): FE and API are on different origins.
- **Plain `net/http` + SQL**, no ORM: few dependencies, every query visible.

## Not done / next steps

- Rate limiting or CAPTCHA on signup.
- Outbox + background email sending (Gmail SMTP adds ~4s to a signup).
- Playwright tests for signup → confirm → cancel.
- Edit events / grow capacity (promote from waitlist), past events list, CI.

## Time spent

About **X hours** (backend ~X h, frontend ~X h, README and checks ~X h).

## AI usage notes

Claude Code wrote most of the code in small steps; I reviewed every diff.

1. **Capacity check without a lock.** It counted confirmed guests then inserted, so two requests could both take the last seat. I required an event row lock and wrote the 20-concurrent test, then removed the lock once to prove the test fails.
2. **Waitlist ordered by `(queued_at, id)`.** The concurrency test showed same-instant confirms ordered by random UUID. Replaced with a sequence taken under the lock.
3. **Confirmation as `GET /verify/{token}` on the API.** Rejected: link scanners would confirm guests automatically. Changed to a page that sends a POST.

Checked myself: cancel/promote logic line by line, token handling (hash only, constant-time password compare), CORS, email header injection, and that the API never reveals whether an email is registered.
