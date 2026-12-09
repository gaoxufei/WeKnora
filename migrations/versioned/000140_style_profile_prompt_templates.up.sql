-- Migration 000140: reusable style-profile prompt templates per workspace.
CREATE TABLE IF NOT EXISTS style_profile_prompt_templates (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    name VARCHAR(100) NOT NULL,
    prompt TEXT NOT NULL,
    created_by VARCHAR(36) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_style_profile_prompt_templates_tenant_name
    ON style_profile_prompt_templates (tenant_id, name);
