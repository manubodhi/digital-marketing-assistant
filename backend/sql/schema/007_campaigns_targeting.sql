-- Milestone 7: Multi-Channel Paid Ad Launcher objective, creative/account links, and targeting JSONB.
ALTER TABLE campaigns
    ADD COLUMN IF NOT EXISTS objective VARCHAR(64) NOT NULL DEFAULT 'traffic',
    ADD COLUMN IF NOT EXISTS creative_id UUID REFERENCES creatives(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS social_account_id UUID REFERENCES social_accounts(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS targeting JSONB NOT NULL DEFAULT '{}'::jsonb;
