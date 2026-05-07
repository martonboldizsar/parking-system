# Parking System

Production-oriented parking management platform with:

- Go API (auth, sites, gates, sessions, bookings, invitations, audit)
- SvelteKit 5 multi-page admin console
- PostgreSQL persistence
- UniFi Access integration modes (`noop` for local simulation, `native` for real hardware)

## Contents

- Overview
- Architecture
- Tech Stack
- Prerequisites
- Quick Start (2-3 minutes)
- Frontend Admin Console
- Configuration
- Makefile Commands
- API Usage Guide
- API Endpoint Reference
- Local Testing Without Hardware
- Production Notes
- Troubleshooting
- Project Structure

## Overview

This project manages vehicle access and parking lifecycle end-to-end:

- Register sites and gates
- Open/close parking sessions
- Pre-authorize visitors with invitations
- Schedule bookings
- Trigger gate commands
- Record a complete audit trail

The system is designed so you can fully test workflows without hardware in `noop` mode.

## Architecture

```text
Browser (Admin UI :5173)
        |
        v
SvelteKit server actions
        |
        v
Go API (:8080) <------> UniFi Access Adapter (noop | native)
        |
        v
PostgreSQL (:5432)
```

## Tech Stack

- Backend: Go 1.25, chi, JWT, pgx/v5
- Frontend: SvelteKit 5, Tailwind CSS, Bun
- Database: PostgreSQL 16
- Dev orchestration: Docker Compose + Makefile

## Prerequisites

- Docker with Compose v2 (`docker compose`)
- Go 1.25+ (only for local Go checks/build)
- Bun (only if running frontend outside Docker)

## Quick Start (2-3 minutes)

```bash
git clone <repo-url>
cd parking-system
make build
make seed
```

Then open:

- Frontend: http://localhost:5173
- API: http://localhost:8080
- Health: http://localhost:8080/health

Default admin login:

- Email: admin@example.com
- Password: password

## Frontend Admin Console

The frontend is a multi-page app with server-side actions and auth-protected routes.

| Route | Purpose |
|---|---|
| `/login` | Authenticate admin/operator |
| `/dashboard` | KPIs + recent sessions/invitations/audit |
| `/sessions` | Session table, filters, manual end-session action |
| `/bookings` | Booking table, search + filters, cancel action |
| `/invitations` | Invitation table, search + filters, create + revoke |
| `/sites` | Site and gate management, unlock gate, LPR simulation |
| `/audit` | Audit log with filter/search and payload inspection |

### Filters And Search

- Sessions: status, site, entry-date range
- Bookings: free-text search (spot/vehicle), status, site, start-date range
- Invitations: free-text search (plate/name/email), status, site
- Audit: free-text search, entity type, event type

### Auth Behavior

- Unauthenticated access redirects to `/login`
- Login sets secure HTTP-only cookie `parking_token`
- `POST /logout` clears cookie and redirects to `/login`

## Configuration

Configuration is environment-variable driven. Local defaults are in [docker-compose.yml](docker-compose.yml).

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | API listen port |
| `DATABASE_URL` | `postgres://parking:parking@db:5432/parking?sslmode=disable` | Postgres connection string |
| `JWT_SECRET` | `change-me-in-production` | JWT signing secret (must change in production) |
| `JWT_EXPIRY` | `24h` | Token lifetime |
| `INTEGRATION_MODE` | `noop` | `noop` or `native` |
| `LOG_LEVEL` | `info` | Logging level |
| `READ_TIMEOUT` | `30s` | HTTP read timeout |
| `WRITE_TIMEOUT` | `30s` | HTTP write timeout |
| `STALE_SESSION_AGE` | `24h` | Max age before stale session handling |
| `UNIFI_URL` | unset | Required in native mode |
| `UNIFI_API_TOKEN` | unset | Required in native mode |
| `API_BASE_URL` | `http://app:8080` in compose | Frontend server-side API target |

## Makefile Commands

Primary developer commands from [Makefile](Makefile):

```bash
make build              # docker compose up -d --build
make up                 # docker compose up -d
make down               # docker compose down
make reset              # docker compose down -v (wipes DB volume)

make logs               # all service logs
make logs-api           # API logs
make logs-frontend      # frontend logs
make logs-db            # database logs

make rebuild-api        # rebuild API service image
make rebuild-frontend   # rebuild frontend service image

make ps                 # container status
make seed               # insert default admin user (idempotent by email)

make go-build           # go build ./...
make go-vet             # go vet ./...
```

## API Usage Guide

### 1) Get Auth Token

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password"}' | jq -r '.token')
```

### 2) Create Site

```bash
SITE_ID=$(curl -s -X POST http://localhost:8080/api/v1/sites \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"HQ Parking","description":"Main location"}' | jq -r '.ID')
```

### 3) Create Gate

```bash
GATE_ID=$(curl -s -X POST http://localhost:8080/api/v1/gates \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"site_id":"'"$SITE_ID"'","name":"Entry A","unifi_door_id":"door-entry-01","direction":"entry"}' | jq -r '.ID')
```

### 4) Simulate LPR Event (noop mode)

```bash
curl -s -X POST http://localhost:8080/api/v1/dev/simulate/lpr \
  -H "Content-Type: application/json" \
  -d '{"license_plate":"ABC-123","direction":"entry","unifi_door_id":"door-entry-01"}'
```

### 5) Verify Session

```bash
curl -s http://localhost:8080/api/v1/sessions \
  -H "Authorization: Bearer $TOKEN" | jq
```

## API Endpoint Reference

All responses are JSON. Error shape:

```json
{ "error": "message" }
```

### Public

- `GET /health`
- `POST /api/v1/auth/login`
- `GET /api/v1/invitations/accept/{token}`
- `POST /api/v1/dev/simulate/lpr` (registered only when simulator/noop adapter is enabled)

### Authenticated

- Sites:
  - `GET /api/v1/sites`
  - `POST /api/v1/sites`
  - `GET /api/v1/sites/{id}`
- Gates:
  - `GET /api/v1/gates?site_id={id}`
  - `POST /api/v1/gates`
  - `GET /api/v1/gates/{id}`
  - `POST /api/v1/gates/{id}/unlock`
- Sessions:
  - `GET /api/v1/sessions`
  - `POST /api/v1/sessions`
  - `GET /api/v1/sessions/{id}`
  - `PATCH /api/v1/sessions/{id}/end`
- Bookings:
  - `GET /api/v1/bookings`
  - `POST /api/v1/bookings`
  - `GET /api/v1/bookings/{id}`
  - `DELETE /api/v1/bookings/{id}`
- Invitations:
  - `GET /api/v1/invitations`
  - `POST /api/v1/invitations`
  - `GET /api/v1/invitations/{id}`
  - `DELETE /api/v1/invitations/{id}`
- Audit:
  - `GET /api/v1/audit`

### Admin-only

- `POST /api/v1/auth/users`

## Local Testing Without Hardware

Use `noop` mode (default). Practical flow:

1. Start stack: `make build`
2. Seed user: `make seed`
3. Create site + gate
4. Simulate entry via `/api/v1/dev/simulate/lpr`
5. Simulate exit for same plate and gate
6. Inspect sessions and audit in `/sessions` and `/audit`

Postman collection:

- [docs/postman/parking-system.postman_collection.json](docs/postman/parking-system.postman_collection.json)

## Production Notes

- Change `JWT_SECRET` immediately
- Use `INTEGRATION_MODE=native` with valid `UNIFI_URL` and `UNIFI_API_TOKEN`
- Put API and DB behind restricted network boundaries
- Use managed TLS termination/proxy in front of API and frontend
- Restrict/disable dev simulation endpoints in non-dev environments

## Troubleshooting

### Frontend cannot log in

- Confirm API is reachable from frontend container (`API_BASE_URL`)
- Check API logs: `make logs-api`
- Ensure seeded user exists: `make seed`

### LPR simulation accepted but no session created

- Ensure `unifi_door_id` exactly matches an existing gate row
- Confirm gate belongs to expected site
- Inspect API and audit logs for gate lookup failures

### Stale or inconsistent local data

- Reset local DB volume: `make reset`
- Recreate and reseed: `make build && make seed`

### Build issues in frontend

- Rebuild frontend container: `make rebuild-frontend`
- Local Bun build check: `cd frontend && bun run build`

## Project Structure

```text
.
├── cmd/parking/              # app entrypoint
├── internal/
│   ├── api/                  # HTTP routes and handlers
│   ├── config/               # env config loading
│   ├── domain/               # core domain types/errors
│   ├── event/                # event contracts
│   ├── repository/           # persistence interfaces + postgres impl
│   ├── service/              # business logic
│   ├── unifi/                # native/noop UniFi adapters
│   └── worker/               # background workers
├── pkg/                      # shared packages
├── frontend/
│   ├── src/lib/              # frontend api/utils helpers
│   └── src/routes/           # login + app pages (dashboard/sessions/bookings/invitations/sites/audit)
├── docs/postman/             # API collection
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── go.mod
```

---

If you are evaluating this project quickly, start with:

1. [Makefile](Makefile)
2. [docker-compose.yml](docker-compose.yml)
3. [cmd/parking/main.go](cmd/parking/main.go)
4. [frontend/src/routes/(app)/dashboard/+page.svelte](frontend/src/routes/(app)/dashboard/+page.svelte)
