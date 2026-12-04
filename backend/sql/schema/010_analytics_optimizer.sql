-- Milestone 10: Unified Analytics Dashboard & Autonomous AI Optimizer
CREATE TABLE IF NOT EXISTS campaign_metrics_daily (
    id UUID PRIMARY KEY,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    campaign_id UUID REFERENCES campaigns(id) ON DELETE SET NULL,
    channel VARCHAR(32) NOT NULL CHECK (channel IN ('meta', 'google', 'whatsapp', 'organic', 'leads')),
    metric_date DATE NOT NULL,
    spend DOUBLE PRECISION NOT NULL DEFAULT 0,
    impressions BIGINT NOT NULL DEFAULT 0,
    clicks BIGINT NOT NULL DEFAULT 0,
    leads_count BIGINT NOT NULL DEFAULT 0,
    conversions BIGINT NOT NULL DEFAULT 0,
    revenue DOUBLE PRECISION NOT NULL DEFAULT 0,
    engagement BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_metrics_daily_ws_chan_date
    ON campaign_metrics_daily (
        workspace_id,
        channel,
        metric_date,
        COALESCE(campaign_id, '00000000-0000-0000-0000-000000000000'::uuid)
    );
CREATE INDEX IF NOT EXISTS idx_metrics_daily_ws_date ON campaign_metrics_daily (workspace_id, metric_date DESC);

CREATE TABLE IF NOT EXISTS ai_recommendations (
    id UUID PRIMARY KEY,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    campaign_id UUID REFERENCES campaigns(id) ON DELETE SET NULL,
    category VARCHAR(32) NOT NULL CHECK (category IN ('ad_fatigue', 'budget_reallocation', 'creative_refresh', 'cpl_anomaly', 'organic_boost')),
    severity VARCHAR(16) NOT NULL DEFAULT 'medium' CHECK (severity IN ('low', 'medium', 'high')),
    title VARCHAR(255) NOT NULL,
    rationale TEXT NOT NULL,
    suggested_action VARCHAR(255) NOT NULL,
    auto_apply_rule VARCHAR(64) NOT NULL DEFAULT 'manual',
    status VARCHAR(16) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'dismissed', 'applied')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_ai_recs_ws_status ON ai_recommendations (workspace_id, status, created_at DESC);
