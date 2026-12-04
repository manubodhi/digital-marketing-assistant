-- name: ListLeadsByWorkspace :many
SELECT *
FROM leads
WHERE workspace_id = $1
  AND ($2::text = '' OR status = $2)
  AND ($3::text = '' OR source = $3)
  AND (
    $4::text = ''
    OR full_name ILIKE '%' || $4 || '%'
    OR email ILIKE '%' || $4 || '%'
    OR phone ILIKE '%' || $4 || '%'
  )
ORDER BY created_at DESC;

-- name: GetLeadByID :one
SELECT *
FROM leads
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: GetLeadByExternalID :one
SELECT *
FROM leads
WHERE workspace_id = $1 AND source = $2 AND external_lead_id = $3
LIMIT 1;

-- name: CreateLead :one
INSERT INTO leads (
    id,
    workspace_id,
    campaign_id,
    source,
    external_lead_id,
    full_name,
    email,
    phone,
    status,
    notes,
    raw_payload
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateLead :one
UPDATE leads
SET status = COALESCE(NULLIF($3::text, ''), status),
    notes = CASE WHEN $4::boolean THEN $5 ELSE notes END,
    updated_at = NOW()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteLead :execrows
DELETE FROM leads
WHERE id = $1 AND workspace_id = $2;

-- name: ListLeadActivities :many
SELECT *
FROM lead_activities
WHERE lead_id = $1 AND workspace_id = $2
ORDER BY created_at DESC;

-- name: CreateLeadActivity :one
INSERT INTO lead_activities (
    id,
    lead_id,
    workspace_id,
    activity_type,
    description,
    metadata
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetWhatsAppAutoReply :one
SELECT *
FROM whatsapp_auto_replies
WHERE workspace_id = $1
LIMIT 1;

-- name: UpsertWhatsAppAutoReply :one
INSERT INTO whatsapp_auto_replies (
    id,
    workspace_id,
    is_enabled,
    trigger_source,
    greeting_template,
    notify_phone
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (workspace_id) DO UPDATE
SET is_enabled = EXCLUDED.is_enabled,
    trigger_source = EXCLUDED.trigger_source,
    greeting_template = EXCLUDED.greeting_template,
    notify_phone = EXCLUDED.notify_phone,
    updated_at = NOW()
RETURNING *;

-- name: FindConnectedSocialAccountByPlatformAccountID :one
SELECT *
FROM social_accounts
WHERE platform = $1 AND account_id = $2 AND status = 'connected'
ORDER BY connected_at DESC
LIMIT 1;

-- name: CreateWebhookEvent :one
INSERT INTO webhook_events (
    id,
    workspace_id,
    provider,
    event_type,
    external_event_id,
    status,
    payload,
    error_message,
    processed_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetWebhookEventByExternalID :one
SELECT *
FROM webhook_events
WHERE provider = $1 AND external_event_id = $2
LIMIT 1;
