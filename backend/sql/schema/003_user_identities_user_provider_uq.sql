-- Ensure at most one linked identity per (user_id, provider) pair
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'uq_user_provider'
          AND conrelid = 'user_identities'::regclass
    ) THEN
        ALTER TABLE user_identities
            ADD CONSTRAINT uq_user_provider UNIQUE (user_id, provider);
    END IF;
END $$;
