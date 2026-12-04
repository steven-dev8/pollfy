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
- Cross-origin browser requests are rejected unless their exact origin is explicitly allowed through CORS_ALLOWED_ORIGINS. CORS is disabled by default.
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

### Multiple Choices

Set `allow_multiple_choices: true` when creating a text or schedule poll to allow selecting more than one option in a single vote. The default is `false`, including existing polls. This is independent of `allow_multiple`, which allows repeated submissions from the same browser.

Send a vote with `{"option_ids":["option-id-1","option-id-2"]}`. At least one unique option from the poll is required. Existing clients can continue sending `{"option_id":"option-id"}`; do not send both fields. Vote responses and editable previous votes include `option_ids`; `option_id` is included only for a single selection.

Editing replaces the entire selection atomically. Results `total` counts submissions, while each option counts submissions that selected it, so option percentages may sum to more than 100%.

Migration `00003` preserves existing votes. Stop the old API before applying it because vote storage changes. Downgrading is rejected while multi-selection votes exist to prevent data loss.

The creation form exposes this setting. Public voting uses checkboxes for multiple choices and radio buttons for single-choice polls. Editable votes restore all selections when the page is reloaded.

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

---

## Production: Azure VM + Cloudflare Pages

Production uses **only PostgreSQL 18, the Go API and Caddy** on the VM. The Vue application is built separately on Cloudflare Pages. Use `compose.prod.yml` as a standalone file, not as an override of `compose.yaml`; development remains unchanged.

### Prepare the VM

Use Ubuntu Server 24.04 LTS with Docker Engine and the Compose v2 plugin. Verify the 2 GB swap is enabled with `swapon --show`. Keep SSH restricted to your administration IP in Azure's network security group. Allow inbound **TCP 80 and 443** for Caddy; do not open 5432 or 8080. Docker-published ports also require appropriate Azure NSG rules; do not rely on UFW alone.

Point the API hostname's DNS A record to the VM's public address. Publish an AAAA record only if IPv6 reaches the VM. Initially use DNS-only mode if the DNS zone is managed by Cloudflare. Allow outbound DNS and HTTPS for ACME certificate issuance and renewal. Caddy obtains certificates automatically and redirects HTTP to HTTPS. No certificate files or private keys need to be supplied manually.

```bash
cp .env.prod.example .env.prod
chmod 600 .env.prod
openssl rand -hex 32
# Edit .env.prod before continuing.
```

| Variable | Production value |
| --- | --- |
| `API_DOMAIN` | Public API hostname, without scheme, port or path |
| `ACME_EMAIL` | Certificate renewal contact email |
| `CORS_ALLOWED_ORIGINS` | Exact HTTPS frontend origin(s), comma-separated; no trailing slash or wildcard |
| `POSTGRES_DB`, `POSTGRES_USER` | Database and database owner, default `pollfy` |
| `POSTGRES_PASSWORD` | Strong generated password, never the development default |
| `DATABASE_URL` | `postgres://<user>:<URL-encoded-password>@db:5432/<database>?sslmode=disable` |
| `PROXY_SUBNET` | An unused private IPv4 CIDR for Docker; check existing Docker/VNet/VPN ranges before selecting it |
| `COOKIE_SAME_SITE` | `lax` by default; `none` only for cross-site HTTPS deployments |
| `API_IMAGE` | Local or registry image tag, default `pollfy-api:production` |

Use the same database, user and password in `DATABASE_URL` and the PostgreSQL variables. A hex-generated password needs no URL encoding. Database credentials initialize an empty volume only; changing the environment file does not rotate an existing database password.

Only Caddy publishes ports. The API and PostgreSQL have no host ports and use internal Docker networks. Caddy and the API are the only services on the isolated proxy subnet; that subnet is the API's explicit proxy trust boundary. Keep other containers off it. Docker assigns service addresses dynamically. Caddy overwrites incoming forwarded IP headers and retains the public Host header. No deployment hostname or VM address is hardcoded.

Define this shell helper for the commands below:

```bash
dc() { docker compose --env-file .env.prod -f compose.prod.yml "$@"; }
dc config --quiet
dc build api
dc up -d --wait --wait-timeout 180
dc ps
dc logs --tail=100 api caddy
```

After DNS propagation, verify `http://<API_DOMAIN>/healthz` redirects to HTTPS and `https://<API_DOMAIN>/healthz` returns `200`. Never use `curl -k` to verify a production certificate. Certificate issuance cannot complete without the real hostname, reachable DNS and open ports 80/443.

The API applies migrations before listening. PostgreSQL health checks readiness, the API checks database connectivity and Caddy checks its local admin endpoint; Caddy additionally probes API readiness before proxying. `unless-stopped` restarts exited containers, but Docker does not automatically restart a process merely because its health status becomes unhealthy. Monitor `dc ps` and resource usage.

### Memory Budget

| Service | RAM limit | RAM + swap limit | Settings |
| --- | --- | --- | --- |
| PostgreSQL | 384 MiB | 768 MiB | 64 MiB shared buffers, 2 MiB work memory, 20 connections, one autovacuum worker |
| API | 128 MiB | 256 MiB | 80 MiB Go memory target, four pooled database connections, two Go CPU workers |
| Caddy | 96 MiB | 192 MiB | 64 MiB Go memory target, two Go CPU workers |

The 608 MiB total container RAM ceiling leaves space for Ubuntu and Docker within 1 GB. Go targets are soft GC targets, not total process guarantees. PostgreSQL work memory applies per operation. Swap is a safety margin, not extra throughput. These are initial limits for light workloads, not a capacity guarantee; check `docker stats`, free disk space and OOM events after deployment. Logs rotate at 5 MiB with three files per service.

The Go build uses two CPU workers and serial package compilation. On a busy 1 GB VM, build the same runtime image on another machine/CI for the VM's architecture, push/load it, set `API_IMAGE`, then run `dc up -d --no-build --wait`. Avoid frontend builds on the VM.

### Cloudflare Pages

Set the Pages root directory to `frontend`, build command to `npm ci && npm run build`, output directory to `dist`, and Node.js to version 24. Set the public build-time variable `VITE_API_ORIGIN=https://<API_DOMAIN>` without `/api`. Rebuild Pages after changing it. The supplied `_redirects` keeps Vue routes working on direct navigation.

Set `CORS_ALLOWED_ORIGINS` to the exact deployed frontend origin. The API allows credentialed GET/POST and OPTIONS preflight with `Content-Type` and `Authorization`. It never reflects arbitrary origins or enables `*`. Recreate the API after changing its environment. Do not allow arbitrary preview deployment origins on the production API.

**Recommended:** use HTTPS custom subdomains of the same registrable domain for Pages and the API, with `COOKIE_SAME_SITE=lax`. These are different origins but the same site. The client sends cookies with `credentials: include`.

Using a `pages.dev` frontend and an unrelated API domain requires `COOKIE_SAME_SITE=none`; Secure and HttpOnly remain enabled. Browser third-party-cookie restrictions can still prevent voting or remembering votes. CORS cannot bypass that restriction: use same-site custom domains to preserve browser-based voting reliably. [Browser cookie restrictions](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS#third-party_cookies).

### Update

Back up the database before updating. Keep the previous application image/commit and a matching database dump for rollback. Do not assume an older binary supports a newer database schema.

```bash
# Run the backup procedure below first.
git pull --ff-only
dc build api
dc up -d --wait --wait-timeout 180
dc ps
```

Review image versions before `dc pull db caddy`, then recreate those services in a maintenance window. PostgreSQL **major** upgrades require a dedicated migration; never mount the PostgreSQL 18 volume directly into another major version. Updating only Caddy configuration can use `dc exec caddy caddy reload --config /etc/caddy/Caddyfile`; changed environment variables require container recreation.

### Backup

Run from the repository root with the `dc` helper defined. The custom-format dump is transactionally consistent and can be taken while the API is running.

```bash
umask 077
mkdir -p backups
backup_file="backups/pollfy-$(date -u +%Y%m%dT%H%M%SZ).dump"
dc exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom --no-owner --no-privileges' > "$backup_file"
test -s "$backup_file"
dc exec -T db pg_restore --list < "$backup_file" > /dev/null
```

Only retain the file if the dump command succeeds. Verify restores periodically into a separate database. Keep encrypted copies outside the VM and apply a retention policy; `pg_restore --list` checks the archive index, not a full restore. Protect `.env.prod` separately. Dumps contain poll data and voter names where enabled.

PostgreSQL data persists at `/var/lib/postgresql` in `postgres_data`, matching PostgreSQL 18's image layout. Caddy persists certificate material in `caddy_data` and configuration in `caddy_config`. Keep these volumes across redeployments; protect certificate private keys when backing up volumes. Do not copy a running PostgreSQL data directory as a substitute for a database backup.

### Restore

**This replaces the configured database.** Select and verify the dump first. Stop the API and proxy to prevent writes during restoration. The commands assume the dedicated application database, not the PostgreSQL maintenance databases.

```bash
backup_file="backups/REPLACE_WITH_BACKUP.dump"
dc stop caddy api
dc up -d --wait db
dc exec -T db sh -c 'dropdb --if-exists -U "$POSTGRES_USER" -- "$POSTGRES_DB" && createdb -U "$POSTGRES_USER" -- "$POSTGRES_DB"'
dc exec -T db sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges --single-transaction --exit-on-error' < "$backup_file"
# Only after a successful restore, using an application image compatible with the dump:
dc up -d --no-build --wait --wait-timeout 180 api caddy
dc ps
```

If a command fails, leave the API stopped and resolve the failure before continuing. Starting the API applies any migrations newer than the restored dump. Verify an existing poll and its results after restoration. `dc down` preserves all volumes; **do not use `dc down -v`** on production data.
