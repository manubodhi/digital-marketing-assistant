-- name: ListMetricsByWorkspaceRange :many
SELECT *
FROM campaign_metrics_daily
WHERE workspace_id = $1
  AND metric_date >= $2
  AND metric_date <= $3
  AND ($4::text = '' OR channel = $4)
ORDER BY metric_date ASC, channel ASC;

-- name: UpsertDailyMetric :one
INSERT INTO campaign_metrics_daily (
    id,
    workspace_id,
    campaign_id,
    channel,
    metric_date,
    spend,
    impressions,
    clicks,
    leads_count,
    conversions,
    revenue,
    engagement
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (workspace_id, channel, metric_date, COALESCE(campaign_id, '00000000-0000-0000-0000-000000000000'::uuid)) DO UPDATE
SET spend = EXCLUDED.spend,
    impressions = EXCLUDED.impressions,
    clicks = EXCLUDED.clicks,
    leads_count = EXCLUDED.leads_count,
    conversions = EXCLUDED.conversions,
    revenue = EXCLUDED.revenue,
    engagement = EXCLUDED.engagement
RETURNING *;

-- name: GetWorkspaceOverviewCounts :one
SELECT
    (SELECT COUNT(*) FROM campaigns c WHERE c.workspace_id = $1 AND c.status = 'active') AS active_campaigns,
    (SELECT COUNT(*) FROM scheduled_posts sp WHERE sp.workspace_id = $1 AND sp.status IN ('scheduled', 'published')) AS scheduled_posts,
    (SELECT COUNT(*) FROM leads l WHERE l.workspace_id = $1) AS total_leads;

-- name: ListAllWorkspaceIDs :many
SELECT id
FROM workspaces
ORDER BY created_at ASC;

-- name: ListAIRecommendationsByWorkspace :many
SELECT *
FROM ai_recommendations
WHERE workspace_id = $1
ORDER BY
    CASE WHEN status = 'pending' THEN 0 ELSE 1 END,
    created_at DESC;

-- name: GetAIRecommendationByID :one
SELECT *
FROM ai_recommendations
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: CreateAIRecommendation :one
INSERT INTO ai_recommendations (
    id,
    workspace_id,
    campaign_id,
    category,
    severity,
    title,
    rationale,
    suggested_action,
    auto_apply_rule,
    status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateAIRecommendationStatus :one
UPDATE ai_recommendations
SET status = $3,
    resolved_at = NOW()
WHERE id = $1 AND workspace_id = $2
RETURNING *;
