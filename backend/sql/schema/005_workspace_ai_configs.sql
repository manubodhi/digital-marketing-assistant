-- Milestone 5 (TASK-5.6): Per-workspace encrypted BYOK AI provider configuration.
CREATE TABLE IF NOT EXISTS workspace_ai_configs (
    workspace_id UUID PRIMARY KEY REFERENCES workspaces(id) ON DELETE CASCADE,
    provider VARCHAR(50) NOT NULL CHECK (provider IN ('gemini', 'ideogram')),
    api_key_enc TEXT NOT NULL,
    key_hint VARCHAR(16) NOT NULL DEFAULT '',
    copy_model VARCHAR(100) NOT NULL DEFAULT '',
    image_model VARCHAR(100) NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
