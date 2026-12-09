-- Migration 000139: per-knowledge-base style-profile prompt and title.
ALTER TABLE knowledge_bases ADD COLUMN IF NOT EXISTS style_profile_config JSONB;
