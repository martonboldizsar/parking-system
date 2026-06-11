# Parking System

Production-oriented parking management platform with:

- Go API (auth, sites, gates, sessions, bookings, invitations, people/vehicles, audit)
- SvelteKit multi-page admin console
- PostgreSQL persistence
- Multi-site UniFi Access integration with per-site controller config (managed in the UI)
- Integration modes: `noop` for local simulation, `native` for real hardware
- Automatic barrier control on LPR plate reads (access policy + `/lpr` monitor)

## Contents

- Overview
- Architecture
- Tech Stack
- Prerequisites
- Quick Start (2-3 minutes)
- Current Workflow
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

- Register multiple sites and gates
- Configure UniFi Access per site (multi-controller), managed from the admin UI
- Manage users and their registered vehicles/license plates
- Open/close parking sessions
- Pre-authorize visitors with invitations
- Schedule bookings
- Trigger gate commands manually
- Automatically open the barrier on LPR plate reads when access is allowed
- Monitor live LPR outcomes (opened / denied / open failed)
- Record a complete audit trail

The system is designed so you can fully test workflows without hardware in `noop` mode. UniFi controllers are configured **per site in the database** (via the admin UI), so a single deployment can serve many sites each with their own controller.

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

If `make seed` fails on first run, wait for the DB healthcheck to settle, then run `make seed` again.

Then open:

- Frontend: http://localhost:5173
- API: http://localhost:8080
- Health: http://localhost:8080/health

**Test Users** (all use password: `password`):

| Email | Role | Permissions |
|---|---|---|
| `admin@example.com` | Admin | Full access to all sites |
| `manager1@example.com` | SiteManager | Manages Downtown Parking |
| `manager2@example.com` | SiteManager | Manages Airport Parking |
| `manager3@example.com` | SiteManager | Manages Downtown + Harbor |
| `manager4@example.com` | SiteManager | No assigned sites (empty-state checks) |
| `operator1@example.com` | Operator | Authorized for Downtown only |
| `operator2@example.com` | Operator | Authorized for Airport + Harbor |
| `operator3@example.com` | Operator | No authorized sites (empty-state checks) |
| `user1@example.com` | User | Authorized for Downtown |
| `user2@example.com` | User | Authorized for Airport |
| `user3@example.com` | User | Authorized for Downtown + Airport + Harbor |
| `user4@example.com` | User | No authorized sites (empty-state checks) |
| `visitor@example.com` | Visitor | Accept invitations, park during booking window |
| `visitor2@example.com` | Visitor | Invitation edge cases (expired/revoked) |

## Current Workflow

Use this flow for day-to-day local development:

1. Start services: `make build`
2. Seed deterministic fixtures: `make seed`
3. Run backend tests after API/service changes: `go test ./...`
4. Run frontend checks after UI/server-action changes: `cd frontend && npm run check`
5. Use role accounts to validate permissions and data visibility behavior

## Frontend Admin Console

The frontend is a multi-page app with server-side actions and auth-protected routes.

| Route | Purpose |
|---|---|
| `/login` | Authenticate any seeded role account |
| `/dashboard` | KPIs + recent sessions/invitations/audit |
| `/sessions` | Session table, filters, manual end-session action (site must be selected first) |
| `/bookings` | Booking table, slot-status inspector, search + filters, cancel action (site must be selected first) |
| `/invitations` | Invitation table, search + filters, create + revoke (site must be selected first) |
| `/people` | User/vehicle management + people activity view (admin and site_manager only), filters + CSV export |
| `/sites` | Site and gate management, per-site UniFi config (admin), unlock gate, LPR simulation (admins/operators only) |
| `/audit` | Audit log with filter/search and payload inspection |
| `/lpr` | LPR monitor timeline showing opened/denied/open_failed outcomes |
| `/logout` | Clears auth cookie and returns to login |

## User Roles & Authorization

The system supports 5 role types with distinct permissions:

### Admin
- Full access to all sites, gates, bookings, and invitations
- Can create and manage other users
- Can grant site manager roles to users
- Can view all audit events
- **Login**: `admin@example.com / password`

### Site Manager
- Chief of assigned site(s) only
- Can view and manage their assigned sites' capacity and gates
- Can create bookings for their sites
- Can manage site-level authorizations
- Can view sessions and bookings for their sites
- Cannot access `/audit`
- Cannot use LPR simulation UI field
- **Login**: `manager1@example.com / password`, `manager2@example.com / password`, `manager3@example.com / password`, `manager4@example.com / password`

### Operator
- Gatekeeper role
- Can unlock gates
- Can end active parking sessions
- Can inspect slot status (`free / all`, chosen spots state) on bookings page
- Can view authorized sessions/sites only
- Cannot create bookings
- Cannot create invitations
- Cannot manage sites or users
- **Login**: `operator1@example.com / password`, `operator2@example.com / password`, `operator3@example.com / password`

### User
- Basic user with personal vehicle
- Can book parking at authorized sites only
- Can view own bookings and active sessions
- Can invite visitors to their bookings
- Cannot access other users' data or sites they're not authorized for
- **Login**: `user1@example.com / password`, `user2@example.com / password`, `user3@example.com / password`, `user4@example.com / password`

### Visitor
- Accept invitations only
- Can only park during the booking window they were invited for
- Cannot create bookings or access sites independently
- Read-only access to their invitation and booking details
- **Login**: `visitor@example.com / password`, `visitor2@example.com / password`

### Data Visibility Rules

- Non-admin roles see license plates as primary vehicle identity.
- Admin sees both vehicle ID and license plate in relevant rows.
- Sensitive insider identifiers are admin-only in UI and CSV exports.
  - Includes session IDs, booking IDs, invitation IDs/tokens, user IDs (where applicable), and UniFi gate identifiers.
- API responses are role-aware for sensitive fields.
  - Non-admin invitation payloads redact token values.
  - Non-admin gate payloads redact UniFi identifiers.
  - Non-admin people payloads redact internal linkage IDs.
- Site-scoped pages (`/bookings`, `/sessions`, `/invitations`) do not load table data until a site dropdown option is selected.
- Slot metrics inspector stays empty until a metrics site is selected.

### Filters And Search

- Sessions: status, site, entry-date range
- Bookings: free-text search (spot/license plate), status, site, start-date range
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
| `UNIFI_URL` | unset | Optional global/default UniFi controller URL (native mode) |
| `UNIFI_API_TOKEN` | unset | Optional global/default UniFi token (native mode) |
| `UNIFI_API_BASE_URL` | unset | Optional API base override |
| `UNIFI_WS_URL` | unset | Optional websocket URL override |
| `UNIFI_UNLOCK_URL_TEMPLATE` | unset | Optional unlock route template (`%s` = door id) |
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
make seed               # create test users and sites for all 5 roles

make go-build           # go build ./...
make go-vet             # go vet ./...
```

### API Integration Tests

Run API integration tests with:

```bash
go test ./internal/api -run Test -v
```

Current integration coverage includes:

- site authorization grant/list flow and slot-metrics access checks
- role-based forbidden checks for audit, capacity update, and site authorization management
- gate creation role boundaries and site-manager site-assignment enforcement
- booking/session response and filter behavior for user owner scoping
- invitation list filter behavior for user owned-by-actor and visitor email-only scoping
- UniFi sync snapshot export/import endpoint behavior with admin-only access checks
- dev LPR simulation role checks (`operator` allowed, `user` forbidden)
- people vehicle plate update endpoint checks (role and request validation)

### Seed Script Details

The `make seed` command creates deterministic fixtures for broad manual QA coverage:

- **14 test users** across all roles (all password: `password`):
  - admin: `admin@example.com`
  - site managers: `manager1@example.com`, `manager2@example.com`, `manager3@example.com`, `manager4@example.com`
  - operators: `operator1@example.com`, `operator2@example.com`, `operator3@example.com`
  - users: `user1@example.com`, `user2@example.com`, `user3@example.com`, `user4@example.com`
  - visitors: `visitor@example.com`, `visitor2@example.com`
- **4 test sites** with different capacities:
  - Downtown Parking (20 slots)
  - Airport Parking (50 slots)
  - Harbor Parking (12 slots)
  - Empty Lot (0 slots, intentionally sparse)
- **Role-to-site combinations** for manual permission testing:
  - Single-site and multi-site manager assignments
  - Single-site and multi-site user/operator authorizations
  - Explicitly unassigned manager/operator/user accounts
  - Visitor accounts with no site authorizations
- **State coverage for frontend pages**:
  - Gates in `online`, `offline`, and `unknown` status
  - Invitations in `pending`, `accepted`, `expired`, and `revoked`
  - Invitation time windows that are active, future, and expired
  - Bookings in `confirmed`, `cancelled`, `completed`, and `no_show`
  - Booking edge cases (invitation-linked booking, empty spot label)
  - Sessions in `active` and `completed` with `booking`, `manual`, and `lpr` sources
  - Audit events across multiple entities and event types
- **Rerunnable seed cleanup**: removes previous seed-only test artifacts and recreates fresh deterministic fixtures

### Frontend Manual Test Matrix

Use these accounts (password: `password`) to quickly validate redirects and role restrictions in the UI.

| Login | Role | Expected landing behavior | Key pages to test | Should be blocked from |
|---|---|---|---|---|
| `admin@example.com` | admin | Stays on `/dashboard` | Dashboard, Sites (create/update capacity), Audit, Bookings, Sessions, Invitations | None (full access) |
| `manager1@example.com` | site_manager | Redirected from `/dashboard` to `/sites` | Sites/Gates for assigned site, Bookings, Invitations | Audit, admin user creation, managing unassigned sites |
| `manager2@example.com` | site_manager | Redirected from `/dashboard` to `/sites` | Sites/Gates for assigned site, Bookings, Invitations | Audit, admin-only actions |
| `manager3@example.com` | site_manager | Redirected from `/dashboard` to `/sites` | Multi-site manager behavior (Downtown + Harbor), Bookings, Invitations | Audit, admin-only actions |
| `operator1@example.com` | operator | Redirected from `/dashboard` to `/sessions` | Sessions, gate unlock on authorized site, Bookings slot-status inspector | Create booking, create invitation, admin/site-manager actions |
| `operator2@example.com` | operator | Redirected from `/dashboard` to `/sessions` | Sessions + unlock across authorized sites, Bookings slot-status inspector | Create booking, create invitation, admin/site-manager actions |
| `user1@example.com` | user | Redirected from `/dashboard` to `/bookings` | Own bookings list, invitations (inviter + visitor email visibility), sessions by owned vehicles | Audit, site/gate management, unauthorized sites |
| `user2@example.com` | user | Redirected from `/dashboard` to `/bookings` | Own bookings/sessions + site-scoped data | Audit, site/gate management, unauthorized sites |
| `user3@example.com` | user | Redirected from `/dashboard` to `/bookings` | Multi-site authorized user behavior across bookings/sessions/invitations | Audit, site/gate management |
| `visitor@example.com` | visitor | Redirected to `/invitations` | Invitations acceptance/visibility flow | Bookings create, invitations create/revoke, sessions/bookings management |
| `visitor2@example.com` | visitor | Redirected to `/invitations` | Invitation statuses (expired/revoked visibility) | All management actions |

Quick checks after `make seed`:

1. Verify role-based redirects by visiting `/dashboard` after login with each role.
2. Verify operator cannot create bookings/invitations but can inspect Slot Status and unlock gates.
3. Verify user accounts only see their own bookings/sessions and invitation ownership scope.
4. Verify invitation status filters show pending/accepted/expired/revoked seed records.
5. Verify booking/session status filters show confirmed/cancelled/completed/no_show and active/completed.
6. Verify empty-state accounts (`manager4`, `operator3`, `user4`) load blank dropdown-driven pages without data leaks.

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
  -H "Authorization: Bearer $TOKEN" \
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

**Authorization Model:** All endpoints except public ones require a valid JWT token (sent as `Authorization: Bearer {token}`). Role-based access control is enforced:
- Admin endpoints return 403 Forbidden if actor lacks Admin role
- Operator endpoints (gates/unlock) require Operator or Admin role
- Site-specific endpoints filter data by actor's role and authorization level
- Visitor role is restricted from booking/gate operations

### Public

- `GET /health`
- `POST /api/v1/auth/login`
- `GET /api/v1/invitations/accept/{token}`

### Authenticated

- Sites:
  - `GET /api/v1/sites`
  - `POST /api/v1/sites`
  - `GET /api/v1/sites/{id}`
  - `GET /api/v1/sites/{id}/slot-metrics`
  - `PUT /api/v1/sites/{id}/capacity`
  - `GET /api/v1/sites/{id}/unifi-config`
  - `PUT /api/v1/sites/{id}/unifi-config`
  - `GET /api/v1/sites/{id}/authorizations`
  - `POST /api/v1/sites/{id}/authorizations`
  - `DELETE /api/v1/sites/{id}/authorizations/{user_id}`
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
- People:
  - `GET /api/v1/people`
  - `POST /api/v1/people/users/{user_id}/vehicles`
  - `PATCH /api/v1/people/vehicles/{vehicle_id}/license-plate`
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
- UniFi Sync:
  - `GET /api/v1/unifi/sync/export`
  - `POST /api/v1/unifi/sync/import`
- Dev Simulation (noop only, still authenticated):
  - `POST /api/v1/dev/simulate/lpr`

### Admin-only

- `POST /api/v1/auth/users`

## Local Testing Without Hardware

Use `noop` mode (default). Practical flow:

1. Start stack: `make build`
2. Seed users and sites: `make seed`
3. Create site + gate
4. Simulate entry via `/api/v1/dev/simulate/lpr`
5. Simulate exit for same plate and gate
6. Inspect sessions and audit in `/sessions` and `/audit`

### Role-Specific Testing

**Admin Testing:**
- Login as `admin@example.com`
- Create new sites, gates, users
- Access all booking/session/audit data
- Manage capacity and site authorizations

**Site Manager Testing:**
- Login as `manager1@example.com` (manages Downtown Parking)
- Verify you only see Downtown Parking in sites list
- Create bookings only for Downtown Parking
- Attempt to access Airport Parking—should be forbidden

**Operator Testing:**
- Login as `operator1@example.com` or `operator2@example.com`
- Unlock gates via UI or API
- End active sessions
- Inspect slot status (free/all + chosen spots state) on Bookings page
- Cannot create bookings or invitations

**User Testing:**
- Login as `user1@example.com`
- Can book at Downtown Parking (pre-authorized)
- Cannot access Airport Parking
- Can invite visitors to own bookings

**Unassigned Empty-State Testing:**
- Login as `manager4@example.com`, `operator3@example.com`, and `user4@example.com`
- Verify site dropdowns start empty and no table content loads before selecting a site
- Verify these accounts cannot access unauthorized site-scoped data

**Visitor Testing:**
- Accept an invitation token (ask user1 to generate)
- Parking is allowed only during booking window
- Cannot create new bookings or access sites independently

Postman collection:

- [docs/postman/parking-system.postman_collection.json](docs/postman/parking-system.postman_collection.json)

## Native Mode With Real UniFi Hardware

Use this mode when testing against a real UniFi Access hub + devices. Set `INTEGRATION_MODE=native` and configure controllers per site (see below).

### Configuring UniFi Per Site (primary, multi-site)

UniFi credentials are configured **per site** and stored in the database. This is the primary mechanism in the multi-site model — you do not need any global UniFi env vars.

1. Log in as an admin.
2. Go to `/sites`, select the site, and open **Site UniFi Configuration**.
3. Fill in the fields for that site's controller:
   - **UniFi URL** — the controller/hub URL (e.g. `https://192.168.7.1:12445`)
   - **UniFi API Base URL** — optional REST API base override (e.g. `https://192.168.7.1:12445/api/v1/developer`)
   - **UniFi WS URL** — optional websocket subscribe URL (e.g. `wss://192.168.7.1:12445/api/v1/developer/devices/notifications`)
   - **UniFi Unlock URL Template** — optional unlock route template; use `%s` for the door ID
   - **UniFi API Token** — the controller's access token (write-only; the API only reports whether a token is set)
4. Save. The backend hot-reloads the active provider set every ~20s, so new/updated site controllers connect without a restart.

The backend fans in events from every configured site controller and routes each event to the matching gate by `unifi_door_id`.

The same equivalent config can be set/read via API: `GET /api/v1/sites/{id}/unifi-config` and `PUT /api/v1/sites/{id}/unifi-config`.

### Optional Global Fallback (single-controller)

For a single-controller deployment you may instead set global UniFi env vars (`UNIFI_URL`, `UNIFI_API_TOKEN`, and the optional overrides below). These act as a default/fallback controller and are **not required** when using per-site config. Leave them blank to rely entirely on per-site configuration.

Important notes:

- The backend connects to the UniFi Access **hub/controller URL**, not directly to camera/intercom IPs.
- Some UniFi Access firmware exposes the developer API on a dedicated port (for example `:12445`) instead of the legacy `/proxy/access/api/v2` path on `:443`.
- Gate matching is done by `unifi_door_id` from incoming events.
  - For LPR events, if `door_id` is present it is used.
  - If `door_id` is missing, `device_id` is used as fallback.
- This app listens to UniFi via websocket event stream (no UniFi webhook setup required).

### LPR Access Policy (Current Behavior)

On entry LPR events, the backend evaluates access and only opens the barrier when allowed:

1. Active booking for the plate/vehicle
2. Valid invitation for that site
3. Registered vehicle owner authorized for the site (or owner is admin/site_manager for that site)

Outcomes are visible in `/lpr` as:

- `opened`
- `denied`
- `open_failed`

Optional explicit API overrides for firmware-specific docs:

- `UNIFI_API_BASE_URL`: full URL or path to the REST API base
- `UNIFI_WS_URL`: full URL or path to the websocket subscribe endpoint base
- `UNIFI_UNLOCK_URL_TEMPLATE`: full URL or path template for unlock requests; use `%s` where the door ID should be inserted

Examples:

```bash
# Legacy proxy path on 443
UNIFI_URL="https://192.168.7.1"

# Developer API on a dedicated port
UNIFI_URL="https://192.168.7.1:12445"

# Exact contract overrides from the UniFi API docs
UNIFI_API_BASE_URL="https://192.168.7.1:12445/api/v1/developer"
UNIFI_WS_URL="wss://192.168.7.1:12445/api/v1/developer/devices/notifications"
UNIFI_UNLOCK_URL_TEMPLATE="https://192.168.7.1:12445/api/v1/developer/doors/%s/unlock"
```

Example using a hub at `192.168.0.69`:

```bash
export INTEGRATION_MODE=native
export UNIFI_URL="https://192.168.0.69"
export UNIFI_API_TOKEN="<your-unifi-access-token>"

make down
make build
make seed
```

Verify native mode is active:

```bash
make logs-api
```

Look for:

- `integration=native` during startup
- `connected to unifi access event stream`

### Mapping Entry/Exit Gates Correctly

When creating gates in your app/API, set `unifi_door_id` to the identifier emitted by your UniFi event stream for that lane (entry/exit). This may be a door ID or, on some LPR payloads, the device ID.

Practical workflow:

1. Create temporary gates for entry and exit.
2. Trigger a real read (plate/intercom/door action) at each lane.
3. Check API logs for emitted payload identifiers.
4. Update gate `unifi_door_id` values so each lane maps to the matching incoming ID.

If events are arriving but sessions are not created, the most common cause is `unifi_door_id` mismatch between incoming UniFi event payload and your stored gate rows.

If no record appears in `/lpr`, check API logs for gate mapping issues:

- `ingestor: lpr event missing unifi_door_id`
- `ingestor: gate not found for unifi_door_id`

## Production Notes

- Change `JWT_SECRET` immediately
- Use `INTEGRATION_MODE=native` and configure each site's UniFi controller in the admin UI (`/sites` > Site UniFi Configuration). Global `UNIFI_*` env vars are an optional single-controller fallback only.
- Put API and DB behind restricted network boundaries
- Use managed TLS termination/proxy in front of API and frontend
- Restrict/disable dev simulation endpoints in non-dev environments

## Troubleshooting

### Frontend cannot log in

- Confirm API is reachable from frontend container (`API_BASE_URL`)
- Check API logs: `make logs-api`
- Ensure seeded user exists: `make seed`

### Authorization Forbidden (403) Error

- Verify your user role has permission for the operation
- Site managers can only access their assigned sites
- Visitors cannot create bookings or access sites independently
- Operators cannot create bookings—only unlock gates and end sessions
- Check user's role: login as admin and inspect user data

### Cannot access expected site or booking

- Site managers: confirm you're assigned to the site (check assignment during seed)
- Users: confirm you have site authorization granted by admin or site manager
- Check role in Audit log to verify permissions were evaluated correctly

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
├── cmd/parking/
│   ├── main.go               # app entrypoint
│   └── seed/                 # test data seeding script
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
