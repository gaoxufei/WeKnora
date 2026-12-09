-- Migration 000141: platform branding assets (custom logo).
--
-- Branding must be readable before authentication (login page, first
-- paint), so the bytes live in Postgres instead of the pluggable file
-- backend: the public endpoint then works identically for local, MinIO,
-- COS and TOS deployments. One row per asset kind; the logo is small
-- (the handler caps it at 2 MiB).
CREATE TABLE IF NOT EXISTS branding_assets (
    kind         VARCHAR(32) PRIMARY KEY,
    content_type VARCHAR(64) NOT NULL,
    data         BYTEA       NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
