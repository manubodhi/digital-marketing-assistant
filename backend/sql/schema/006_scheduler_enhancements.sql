-- Milestone 6: Account Connection Hub token health & Organic Social Scheduler enhancements.
-- Idempotent across repeated server startup migrations.

ALTER TABLE social_accounts
    ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'connected',
    ADD COLUMN IF NOT EXISTS last_refreshed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE scheduled_posts
    ADD COLUMN IF NOT EXISTS social_account_id UUID REFERENCES social_accounts(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS caption_override TEXT,
    ADD COLUMN IF NOT EXISTS external_post_id VARCHAR(255),
    ADD COLUMN IF NOT EXISTS retry_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS next_retry_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_scheduled_posts_due
    ON scheduled_posts (status, scheduled_for)
    WHERE status = 'scheduled';
