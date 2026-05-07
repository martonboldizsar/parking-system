-- 001_init.sql
-- Initial schema for the parking management system.

-- Extensions
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- ──────────────────────────────────────────
-- Users
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id            UUID        PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    role          TEXT        NOT NULL DEFAULT 'operator',
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ──────────────────────────────────────────
-- Sites
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS sites (
    id          UUID        PRIMARY KEY,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ──────────────────────────────────────────
-- Gates
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS gates (
    id              UUID        PRIMARY KEY,
    site_id         UUID        NOT NULL REFERENCES sites(id),
    name            TEXT        NOT NULL,
    unifi_device_id TEXT        NOT NULL DEFAULT '',
    unifi_door_id   TEXT        NOT NULL DEFAULT '',
    direction       TEXT        NOT NULL DEFAULT 'both',
    status          TEXT        NOT NULL DEFAULT 'unknown',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gates_site_id ON gates(site_id);

-- ──────────────────────────────────────────
-- Vehicles
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS vehicles (
    id            UUID        PRIMARY KEY,
    license_plate TEXT        NOT NULL UNIQUE,
    owner_id      UUID        REFERENCES users(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vehicles_plate ON vehicles(license_plate);

-- ──────────────────────────────────────────
-- Invitations
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS invitations (
    id            UUID        PRIMARY KEY,
    site_id       UUID        NOT NULL REFERENCES sites(id),
    inviter_id    UUID        NOT NULL REFERENCES users(id),
    visitor_name  TEXT        NOT NULL,
    visitor_email TEXT        NOT NULL,
    license_plate TEXT        NOT NULL,
    valid_from    TIMESTAMPTZ NOT NULL,
    valid_until   TIMESTAMPTZ NOT NULL,
    token         TEXT        NOT NULL UNIQUE,
    status        TEXT        NOT NULL DEFAULT 'pending',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invitations_site_plate ON invitations(site_id, license_plate);
CREATE INDEX IF NOT EXISTS idx_invitations_token      ON invitations(token);

-- ──────────────────────────────────────────
-- Bookings
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS bookings (
    id            UUID        PRIMARY KEY,
    site_id       UUID        NOT NULL REFERENCES sites(id),
    vehicle_id    UUID        NOT NULL REFERENCES vehicles(id),
    spot_label    TEXT        NOT NULL DEFAULT '',
    start_at      TIMESTAMPTZ NOT NULL,
    end_at        TIMESTAMPTZ NOT NULL,
    status        TEXT        NOT NULL DEFAULT 'confirmed',
    invitation_id UUID        REFERENCES invitations(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- Prevent overlapping confirmed bookings for the same vehicle.
    EXCLUDE USING gist (
        vehicle_id WITH =,
        tstzrange(start_at, end_at, '[)') WITH &&
    ) WHERE (status = 'confirmed')
);

CREATE INDEX IF NOT EXISTS idx_bookings_vehicle_status ON bookings(vehicle_id, status);
CREATE INDEX IF NOT EXISTS idx_bookings_site_id        ON bookings(site_id);

-- ──────────────────────────────────────────
-- Parking sessions
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS parking_sessions (
    id              UUID        PRIMARY KEY,
    site_id         UUID        NOT NULL REFERENCES sites(id),
    entry_gate_id   UUID        NOT NULL REFERENCES gates(id),
    exit_gate_id    UUID        REFERENCES gates(id),
    vehicle_id      UUID        NOT NULL REFERENCES vehicles(id),
    booking_id      UUID        REFERENCES bookings(id),
    invitation_id   UUID        REFERENCES invitations(id),
    entry_at        TIMESTAMPTZ NOT NULL,
    exit_at         TIMESTAMPTZ,
    status          TEXT        NOT NULL DEFAULT 'active',
    source          TEXT        NOT NULL DEFAULT 'manual',
    idempotency_key TEXT        NOT NULL UNIQUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Enforce at most one active session per vehicle.
CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_vehicle_active
    ON parking_sessions(vehicle_id)
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_sessions_site_id   ON parking_sessions(site_id);
CREATE INDEX IF NOT EXISTS idx_sessions_entry_at  ON parking_sessions(entry_at DESC);

-- ──────────────────────────────────────────
-- Gate actions
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS gate_actions (
    id             UUID        PRIMARY KEY,
    gate_id        UUID        NOT NULL REFERENCES gates(id),
    command        TEXT        NOT NULL,
    reason         TEXT        NOT NULL DEFAULT '',
    operator_id    UUID        REFERENCES users(id),
    correlation_id UUID        NOT NULL,
    status         TEXT        NOT NULL DEFAULT 'pending',
    attempt_count  INT         NOT NULL DEFAULT 0,
    last_error     TEXT        NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gate_actions_gate_id ON gate_actions(gate_id);

-- ──────────────────────────────────────────
-- Audit events (append-only)
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS audit_events (
    id             UUID        PRIMARY KEY,
    entity_type    TEXT        NOT NULL,
    entity_id      UUID        NOT NULL,
    event_type     TEXT        NOT NULL,
    actor_id       UUID,
    actor_type     TEXT        NOT NULL,
    payload        JSONB       NOT NULL DEFAULT '{}',
    occurred_at    TIMESTAMPTZ NOT NULL,
    source_system  TEXT        NOT NULL,
    correlation_id UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_entity       ON audit_events(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_occurred_at  ON audit_events(occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_correlation  ON audit_events(correlation_id) WHERE correlation_id IS NOT NULL;

-- ──────────────────────────────────────────
-- Migration tracking
-- ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    INT         PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
