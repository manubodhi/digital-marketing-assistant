-- name: CreateCampaign :one
INSERT INTO campaigns (
    id,
    workspace_id,
    channel,
    external_campaign_id,
    campaign_name,
    daily_budget,
    status,
    objective,
    creative_id,
    social_account_id,
    targeting,
    metrics
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING *;

-- name: GetCampaignByID :one
SELECT *
FROM campaigns
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: ListCampaignsByWorkspace :many
SELECT *
FROM campaigns
WHERE workspace_id = $1
ORDER BY created_at DESC;

-- name: UpdateCampaignLaunch :one
UPDATE campaigns
SET external_campaign_id = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: UpdateCampaignStatus :one
UPDATE campaigns
SET status = $3,
    updated_at = NOW()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteCampaign :execrows
DELETE FROM campaigns
WHERE id = $1 AND workspace_id = $2;
