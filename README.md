# Pollfy: Shared Decisions, One Link

Pollfy is a web application for collecting opinions and choosing meeting times. Create a poll, share its link, and follow the results. Participants vote without an account.

---

## Key Features

- **Text and scheduling polls:** 2–10 options, individual times or intervals, and a shared time zone.
- **Flexible voting:** anonymous or named responses, one editable vote per browser or repeated submissions.
- **Private administration:** a separate link for monitoring results and closing voting.
- **Result visibility:** results become available after voting or when the poll closes or expires.
- **Optional deadlines:** automatic expiration and manual closure.
- **Responsive interface:** Portuguese and English, light and dark themes, accessible controls and reduced motion support.
- **Abuse protection:** per-IP request limits, bounded request bodies and restricted cross-origin writes.

---

## System Architecture

| Layer | Responsibility |
| --- | --- |
| Vue application | Landing page, poll creation, public voting and administration |
| Go API | JSON endpoints, validation, voting rules and authorization |
| PostgreSQL | Polls, options, votes and transactional consistency |
| Nginx | Static frontend, security headers and same-origin API proxy |
| Docker Compose | Application services, persistent storage and readiness checks |

Goose migrations run before the API starts accepting requests. Voting and closure use database locks; unique constraints and UPSERT enforce editable votes.

---

## Tech Stack

| Component | Technology |
| --- | --- |
| Frontend | Vue 3, TypeScript, Vue Router, Vue I18n, Vite |
| Interface | Geist, Lucide, CSS animations |
| Backend | Go 1.27.4, net/http, Chi |
| Database | PostgreSQL 18, pgx, pgxpool |
| Migrations | Goose and versioned SQL |
| Infrastructure | Docker Compose, Nginx |

---

## Project Structure

```text
pollfy/
├── frontend/
│   ├── src/components/       # Shared interface components
│   ├── src/views/            # Landing, creation, voting and administration
│   ├── src/lib/              # API client, translations and formatting
│   ├── public/               # Theme bootstrap, icons and images
│   ├── nginx.conf            # Production proxy and static files
│   └── Dockerfile
├── cmd/api/                  # Configuration and startup
├── internal/
│   ├── handler/              # HTTP, cookies and request limits
│   ├── service/              # Validation and authorization
│   ├── domain/               # Entities and errors
│   └── repository/postgres/  # SQL and transactions
├── migrations/
├── compose.yaml
├── Dockerfile
└── .env.example
```

---

## How to Run

### Docker Compose

Requires Docker Engine and Docker Compose v2.

```bash
git clone --branch dev https://github.com/steven-dev8/pollfy.git
cd pollfy
cp .env.example .env
docker compose up --build
```

- Application: `http://localhost:3000`
- Local API: `http://127.0.0.1:8080`
- Readiness: `http://127.0.0.1:8080/healthz`

PostgreSQL has no published port. Its volume persists across `docker compose down`; `docker compose down -v` deletes the data.

### Local Frontend Development

Requires Node.js 22.12+ and npm.

```bash
docker compose up --build -d api
cd frontend
npm ci
npm run dev
```

Open `http://localhost:5173`. Vite proxies API requests to port 8080. Set `API_PROXY_TARGET` in `frontend/.env` for a different API address.

### Local API Development

Requires Go 1.27.4 and an accessible PostgreSQL instance.

```bash
export GOTOOLCHAIN=local
export DATABASE_URL='postgres://pollfy:pollfy_local@localhost:5432/pollfy?sslmode=disable'
go run ./cmd/api
```

### Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `APP_ENV` | `development` | `production` enables Secure cookies and requires HTTPS browser origins |
| `DATABASE_URL` | Required outside Compose | PostgreSQL connection URL |
| `HTTP_ADDR` | `:8080` | API listen address |
| `POSTGRES_PASSWORD` | `pollfy_local` | Local Compose database password |
| `PORT` | `8080` | API host port, bound to loopback |
| `FRONTEND_PORT` | `3000` | Published application port |
| `TRUSTED_PROXY_CIDRS` | Empty outside Compose | Comma-separated CIDRs allowed to supply forwarded client IPs |
| `API_PROXY_TARGET` | `http://127.0.0.1:8080` | Vite server proxy target |
| `GOTOOLCHAIN` | `local` in Docker | Use the installed Go toolchain |

For production, serve the application over HTTPS, set `APP_ENV=production` and replace the local database password. URL-encode reserved password characters in `DATABASE_URL` if configuring it separately.

Compose uses `172.30.80.0/24` for the frontend/API proxy network and trusts only Nginx at `172.30.80.10/32`. If this subnet conflicts with another network, change the subnet, both static addresses and the trusted CIDR together. Nginx replaces incoming `X-Forwarded-For` with its observed client address. If another proxy is placed in front of Nginx, configure Nginx real-IP handling for that proxy's exact addresses; otherwise all traffic shares the upstream proxy's limit. Preserve the original Host header.

---

## Pages

| Route | Page |
| --- | --- |
| `/` | Introduction, creator and projects |
| `/create` | Create a poll |
| `/p/:id` | Vote and view available results |
| `/p/:id/admin` | Monitor and close a poll |

Save the private administration link after creating a poll. Its token is removed from the address bar and retained in session storage. The public link contains no administration credentials.

---

## Security and Limits

| Budget per IP | Limit |
| --- | --- |
| Requests | 120 per minute |
| POST requests | 30 per minute |
| Poll creation | 10 per hour |

Limits use fixed windows in each API process. IPv6 addresses in the same `/64` share a budget. Excess requests receive `429`, a JSON error and `Retry-After`. Readiness checks are excluded. The in-memory limiter holds at most 10,000 client entries and expires idle entries after one hour; IPs are not stored in PostgreSQL. Restarting the API resets its counters. Multiple API replicas require a shared limiter or equivalent controls at the edge.

- Voter cookies use HttpOnly, SameSite=Lax and Secure in production.
- Administration tokens are random; only their SHA-256 hashes are stored.
- JSON bodies are limited to 64 KiB. Unknown fields and invalid timestamps are rejected.
- SQL uses parameters. Database constraints prevent votes for another poll's option.
- Cross-origin browser POST requests are rejected. CORS is disabled.
- API responses are not cached. Production Nginx applies CSP, framing restrictions and a no-referrer policy.

Browser cookies identify voters, not people. Clearing cookies or switching browsers permits another identity. Rate limits reduce abuse but do not provide bot detection or protection against a distributed attack. Named responses become public when the poll closes or expires.

---

## API

| Method | Endpoint | Purpose |
| --- | --- | --- |
| POST | `/api/polls` | Create a poll; returns `id` and `admin_token` |
| GET | `/api/polls/{id}` | Poll details and browser voting state |
| POST | `/api/polls/{id}/votes` | Submit or replace a vote |
| GET | `/api/polls/{id}/results` | Counts and names when applicable |
| POST | `/api/polls/{id}/close` | Close voting with a Bearer token |
| GET | `/healthz` | Database readiness |

Defaults: anonymous voting, no deadline and one editable vote per browser. Schedule polls use `America/Sao_Paulo` unless another IANA time zone is supplied. Timestamps require RFC 3339 with an offset or `Z`.

### Text Poll

Requires curl and jq.

```bash
BASE=http://127.0.0.1:8080
POLL=$(curl -fsS -H 'Content-Type: application/json' \
  -d '{"question":"What should we do?","type":"text","options":[{"text":"Cinema"},{"text":"Dinner"}]}' \
  "$BASE/api/polls")
ID=$(printf '%s' "$POLL" | jq -r .id)
TOKEN=$(printf '%s' "$POLL" | jq -r .admin_token)

DETAILS=$(curl -fsS -c voter.cookies "$BASE/api/polls/$ID")
OPTION=$(printf '%s' "$DETAILS" | jq -r '.options[0].id')
curl -fsS -b voter.cookies -H 'Content-Type: application/json' \
  -d "{\"option_id\":\"$OPTION\"}" "$BASE/api/polls/$ID/votes"
curl -fsS -b voter.cookies "$BASE/api/polls/$ID/results"
curl -i -X POST -H "Authorization: Bearer $TOKEN" "$BASE/api/polls/$ID/close"
```

### Scheduling Poll

```bash
curl -fsS -H 'Content-Type: application/json' -d '{
  "question":"When should we meet?",
  "type":"schedule",
  "timezone":"America/Sao_Paulo",
  "options":[
    {"starts_at":"2030-02-01T15:00:00-03:00","ends_at":"2030-02-01T18:00:00-03:00"},
    {"starts_at":"2030-02-02T15:00:00-03:00"}
  ]
}' "$BASE/api/polls"
```

Errors return `{ "error": { "code": "…", "message": "…" } }`. Common statuses: `400` invalid input, `401` invalid admin token, `403` hidden results or rejected origin, `404` not found, `409` closed voting, `413` oversized body, `415` unsupported content type and `429` rate limit.

---

## Author

Created by [steven-dev](https://github.com/steven-dev8). [LinkedIn](https://www.linkedin.com/in/carlos-costa-952763328).
