# Seats

A small event signup app. Organizers create events with limited capacity, attendees sign up. When an event is full, new attendees join a waitlist. When someone cancels, the first person on the waitlist is promoted automatically.

## Stack

| Part | Tech | Folder |
|------|------|--------|
| Frontend | Next.js (App Router, TypeScript, Tailwind) | `fe/` |
| Backend | Go (`net/http`) | `be/` |

## Project structure

```
be/                         Go API
├── cmd/server/main.go      entrypoint
├── internal/
│   ├── config/             đọc config từ env
│   ├── handler/            HTTP handlers, routes
│   ├── middleware/         CORS, auth, logging, recover
│   ├── auth/               HMAC token cho admin
│   ├── service/            nghiệp vụ (đăng ký, xác nhận, hủy, promote)
│   ├── store/              truy cập Postgres, transaction
│   ├── model/              struct domain
│   └── mailer/             interface Mailer, bản SMTP
├── migrations/             SQL migration (goose + embed)
└── .env.example

fe/                         Next.js App Router
├── src/
│   ├── app/                routes (page.tsx, layout.tsx)
│   ├── components/ui/      component dùng lại
│   ├── hooks/              custom hooks
│   ├── lib/                API client, helpers
│   └── types/              kiểu dữ liệu dùng chung
├── public/                 static assets
└── .env.example
```

## Features (scope)

- [ ] **Create an event**: title, date and time, capacity
- [ ] **Event page**: details, seats left, attendee list, waitlist
- [ ] **Sign up**: name and email. Confirmed if there is room, otherwise waitlisted with their position shown
- [ ] **Cancel**: an attendee cancels their spot, and the first person on the waitlist is promoted

## Setup and run

> TODO: one-command run (`docker compose up`), plus seed data.

Run locally for now:

```bash
# Database (Postgres 17 on :5432, creates `seats` and `seats_test`)
docker compose -f docker-compose.local.yml up -d

# Backend (http://localhost:8080). Migrations run on startup.
cd be
cp .env.example .env   # then set AUTH_SECRET (32+ bytes)
go run ./cmd/server

# Frontend (http://localhost:3000)
cd fe
npm install
npm run dev
```

## Assumptions

> TODO

## Key decisions and trade-offs

> TODO

## Tests

> TODO: which tests, and why these ones.

## Not done / next steps

> TODO

## Time spent

> TODO (limit: about 3 hours)

## AI usage notes

> TODO: 2–3 moments where I rejected, corrected or changed what the AI produced, and what I checked myself.

## Part 1 answers

> TODO, or link to a separate file.
