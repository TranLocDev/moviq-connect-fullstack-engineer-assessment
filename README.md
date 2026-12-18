# Seats

A small app for event signup. The organizer creates events with a limited number of seats, and guests sign up. When an event is full, new guests go to the waitlist. When someone cancels, the first person on the waitlist gets the seat automatically.

- Stack: Next.js 16 + TypeScript + Tailwind (`fe/`), Go + PostgreSQL 17 (`be/`), SMTP for email
- Part 1 answers: [ANSWERS.md](ANSWERS.md)

## Run it

> **Note:** Before you run the app, please create a `.env` file in the root folder and paste in the content I sent with the email. Then both FE and BE build with all the right variable values.

```bash
docker compose up --build
```

| What             | URL                                                                           |
| ---------------- | ----------------------------------------------------------------------------- |
| App              | [http://localhost:3000](http://localhost:3000)                                |
| Organizer area   | [http://localhost:3000/admin](http://localhost:3000/admin) (password `admin`) |
| Emails (Mailpit) | [http://localhost:8025](http://localhost:8025)                                |
| API              | [http://localhost:8080](http://localhost:8080)                                |

When the app starts, it runs the migrations and adds demo data: "Go Hanoi Meetup" (full, 3 confirmed, 2 on the waitlist) and "Intro to Postgres Workshop" (still has seats). To try it, sign up for an event, open the email in Mailpit and click the link.

Without `.env`, every setting has a default value. `.env.example` lists all the variables. `APP_URL` and `API_URL` are the addresses the browser uses. `API_URL` is built into the frontend, so after you change it, run `docker compose up --build` again. To send real emails, set `SMTP_HOST/PORT/USERNAME/PASSWORD/FROM` (for example Gmail with an App Password).

To run without Docker (for development), you need Go 1.26 and Node 20+:

```bash
docker compose up -d postgres mailpit
cd be && cp .env.example .env && go run ./cmd/server
cd fe && cp .env.example .env.local && npm install && npm run dev
```

## Tests

```bash
cd be && go test ./...   # needs the Postgres from compose; skipped if not reachable
```

The seat and waitlist rules are where bugs hurt the most, because they depend on transactions and locks. So I test them with a real Postgres, not with mocks:

- Free seat: the guest is confirmed. Full event: the guest goes to the waitlist with the right position.
- A confirmed guest cancels: the first person on the waitlist gets the seat. A guest on the waitlist cancels: nobody is promoted.
- 20 guests confirm at the same time for the last seat: only one gets it. When I removed `FOR UPDATE`, 8 of 20 got the seat in one run.
- Same email twice (any case), wrong email, cancel twice, expired or used link.
- Admin routes reject a missing, fake or expired token.

I checked the frontend flows by hand. There are no automated FE tests.

## Assumptions

- There is one organizer with a password. Guests don't have accounts.
- A guest only gets a place after they confirm their email (the link works for 24h). The order follows the confirm time. This is my one extra feature, because without it anyone can take seats with another person's email.
- One email can have only one active registration per event (not case-sensitive). After cancelling, the guest can sign up again at the end of the line.
- The public event page only shows counts. Only the organizer can see names and emails.
- Guests manage their place from a private link in the email. To cancel, they also enter their email.
- Events must be in the future. After an event starts, nothing can change. Capacity can't change after creation. When an event is deleted, everyone who had a place gets an email.
- Times are saved in UTC and shown in the browser's time zone.

## Key decisions and trade-offs

- Every write (signup, confirm, cancel, delete) locks the event row with `SELECT ... FOR UPDATE`. It is simple and correct. Writes for one event run one by one, which is fine at this scale.
- Cancel and promotion run in one transaction, so a seat is never lost or given to two people.
- The waitlist order uses a sequence (`queue_seq`) instead of a timestamp. With a timestamp, two confirms at the same moment were ordered by random UUID.
- Links use random tokens, and the database only saves their SHA-256. If the database leaks, the links still don't work.
- The email link opens a page, and the page sends a POST to confirm. I didn't use a GET link to the API, because email scanners open links and would confirm for the guest.
- Emails are sent after the commit. If sending fails, the app writes a log and keeps the signup. This is simpler than an outbox, but an email can be lost.
- Admin login gives a signed token (12h) in the Bearer header, with no session on the server. FE and API run on different origins, and browsers often block third-party cookies.
- I use plain `net/http` and SQL, with no ORM or framework. There are few dependencies and you can see every query.

## Not done / next steps

- Rate limit or CAPTCHA on signup (each signup sends an email).
- An outbox and background sending for emails (with Gmail, a signup waits about 4s for SMTP).
- Playwright tests for the signup, confirm and cancel flow.
- Edit an event or add seats (and promote from the waitlist), a list of past events, and CI.

## Time spent

About **X hours** (backend ~X h, frontend ~X h, README and checks ~X h).

## AI usage notes

I used Claude Code for most of the code. I worked in small steps and reviewed every diff.

1. **Capacity check without a lock.** The first version counted the confirmed guests and then inserted, so two requests could both see a free seat. I asked for a lock on the event row and wrote the test with 20 confirms at the same time. Then I removed the lock once to make sure the test really fails.
2. **Waitlist ordered by `(queued_at, id)`.** It looked fine, but the concurrency test showed that guests who confirmed at the same moment were ordered by random UUID, so the wrong person could get the seat. I changed it to a sequence that is taken while the lock is held.
3. **Confirm link as `GET /verify/{token}` on the API.** I didn't accept it, because email link scanners would confirm guests by themselves. I changed it to a page that sends a POST.

Things I didn't trust and checked myself: the cancel and promote logic line by line, how tokens are handled (only the hash is saved, the password compare is constant-time), CORS, email header injection, and that the API never shows whether an email is already registered.
