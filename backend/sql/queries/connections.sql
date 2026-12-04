-- name: ListSocialAccountsByWorkspace :many
SELECT *
FROM social_accounts
WHERE workspace_id = $1
ORDER BY connected_at DESC;

-- name: GetSocialAccountByID :one
SELECT *
FROM social_accounts
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: GetSocialAccountByWorkspacePlatform :one
SELECT *
FROM social_accounts
WHERE workspace_id = $1 AND platform = $2
ORDER BY connected_at DESC
LIMIT 1;

-- name: UpsertSocialAccount :one
INSERT INTO social_accounts (
    id,
    workspace_id,
    platform,
    account_id,
    account_name,
    access_token_enc,
    refresh_token_enc,
    token_expires_at,
    status,
    last_refreshed_at,
    metadata
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), $10)
ON CONFLICT (workspace_id, platform, account_id) DO UPDATE
SET account_name = EXCLUDED.account_name,
    access_token_enc = EXCLUDED.access_token_enc,
    refresh_token_enc = COALESCE(NULLIF(EXCLUDED.refresh_token_enc, ''), social_accounts.refresh_token_enc),
    token_expires_at = EXCLUDED.token_expires_at,
    status = EXCLUDED.status,
    last_refreshed_at = NOW(),
    metadata = EXCLUDED.metadata
RETURNING *;

-- name: RefreshSocialAccountToken :one
UPDATE social_accounts
SET access_token_enc = $3,
    refresh_token_enc = COALESCE(NULLIF($4, ''), refresh_token_enc),
    token_expires_at = $5,
    status = 'connected',
    last_refreshed_at = NOW()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteSocialAccount :execrows
DELETE FROM social_accounts
WHERE id = $1 AND workspace_id = $2;
