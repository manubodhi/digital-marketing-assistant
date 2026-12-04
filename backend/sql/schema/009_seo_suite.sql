-- Milestone 9: SEO Optimization Suite (Keywords & AI Articles)
CREATE TABLE IF NOT EXISTS seo_keywords (
    id UUID PRIMARY KEY,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    seed_topic VARCHAR(255) NOT NULL,
    keyword VARCHAR(255) NOT NULL,
    search_intent VARCHAR(64) NOT NULL DEFAULT 'informational' CHECK (search_intent IN ('informational', 'commercial', 'transactional', 'navigational')),
    search_volume_est INTEGER NOT NULL DEFAULT 0,
    difficulty_score INTEGER NOT NULL DEFAULT 50,
    is_tracked BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_seo_keywords_ws_kw ON seo_keywords (workspace_id, LOWER(keyword));
CREATE INDEX IF NOT EXISTS idx_seo_keywords_ws_created ON seo_keywords (workspace_id, created_at DESC);

CREATE TABLE IF NOT EXISTS seo_articles (
    id UUID PRIMARY KEY,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    target_keyword VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    meta_description VARCHAR(320) NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL,
    seo_score INTEGER NOT NULL DEFAULT 0,
    checklist JSONB NOT NULL DEFAULT '[]'::jsonb,
    status VARCHAR(32) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'ready', 'published')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seo_articles_ws_created ON seo_articles (workspace_id, created_at DESC);
