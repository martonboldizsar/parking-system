-- 004_site_unifi_config.sql
-- Per-site UniFi controller settings for multi-site deployments.

ALTER TABLE sites
    ADD COLUMN IF NOT EXISTS unifi_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS unifi_api_token TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS unifi_api_base_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS unifi_ws_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS unifi_unlock_url_template TEXT NOT NULL DEFAULT '';
