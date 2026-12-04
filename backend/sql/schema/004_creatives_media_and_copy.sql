-- Milestone 5: Extend creatives table for posters, reels, thumbnails, and structured copy variants.
-- Idempotent across repeated server startup migrations.

ALTER TABLE creatives
    ALTER COLUMN image_url SET DEFAULT '';

ALTER TABLE creatives
    ADD COLUMN IF NOT EXISTS media_type VARCHAR(20) NOT NULL DEFAULT 'poster',
    ADD COLUMN IF NOT EXISTS video_url TEXT,
    ADD COLUMN IF NOT EXISTS thumbnail_url TEXT,
    ADD COLUMN IF NOT EXISTS copy_variants JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS preset VARCHAR(50),
    ADD COLUMN IF NOT EXISTS error_message TEXT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'creatives_media_type_check'
    ) THEN
        ALTER TABLE creatives
            ADD CONSTRAINT creatives_media_type_check
            CHECK (media_type IN ('poster', 'reel'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_creatives_workspace_created_at
    ON creatives (workspace_id, created_at DESC);
