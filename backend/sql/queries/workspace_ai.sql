-- name: GetWorkspaceAIConfig :one
SELECT *
FROM workspace_ai_configs
WHERE workspace_id = $1
LIMIT 1;

-- name: UpsertWorkspaceAIConfig :one
INSERT INTO workspace_ai_configs (
    workspace_id,
    provider,
    api_key_enc,
    key_hint,
    copy_model,
    image_model,
    updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, NOW())
ON CONFLICT (workspace_id) DO UPDATE
SET provider = EXCLUDED.provider,
    api_key_enc = EXCLUDED.api_key_enc,
    key_hint = EXCLUDED.key_hint,
    copy_model = EXCLUDED.copy_model,
    image_model = EXCLUDED.image_model,
    updated_at = NOW()
RETURNING *;

-- name: DeleteWorkspaceAIConfig :execrows
DELETE FROM workspace_ai_configs
WHERE workspace_id = $1;
