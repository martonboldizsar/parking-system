-- 002_site_slots_and_authorizations.sql
-- Adds slot capacity per site and user-to-site authorization mapping.

ALTER TABLE sites
    ADD COLUMN IF NOT EXISTS total_slots INT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS site_authorizations (
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    site_id    UUID        NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, site_id)
);

CREATE INDEX IF NOT EXISTS idx_site_authorizations_site_id ON site_authorizations(site_id);
