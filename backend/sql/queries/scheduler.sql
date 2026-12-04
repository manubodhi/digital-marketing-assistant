-- name: CreateScheduledPost :one
INSERT INTO scheduled_posts (
    id,
    workspace_id,
    creative_id,
    social_account_id,
    platforms,
    scheduled_for,
    caption_override,
    status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetScheduledPostByID :one
SELECT *
FROM scheduled_posts
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: ListScheduledPostsByWorkspace :many
SELECT *
FROM scheduled_posts
WHERE workspace_id = $1
ORDER BY scheduled_for ASC;

-- name: ListDueScheduledPosts :many
SELECT *
FROM scheduled_posts
WHERE status = 'scheduled'
  AND scheduled_for <= NOW()
  AND (next_retry_at IS NULL OR next_retry_at <= NOW())
ORDER BY scheduled_for ASC
LIMIT $1;

-- name: UpdateScheduledPostSchedule :one
UPDATE scheduled_posts
SET scheduled_for = $3,
    caption_override = $4,
    platforms = $5
WHERE id = $1 AND workspace_id = $2 AND status = 'scheduled'
RETURNING *;

-- name: MarkScheduledPostPublishing :execrows
UPDATE scheduled_posts
SET status = 'publishing'
WHERE id = $1 AND workspace_id = $2 AND status = 'scheduled';

-- name: MarkScheduledPostPublished :one
UPDATE scheduled_posts
SET status = 'published',
    external_post_id = $3,
    published_at = NOW(),
    error_log = NULL
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: MarkScheduledPostRetryOrFailed :one
UPDATE scheduled_posts
SET status = $3,
    retry_count = $4,
    next_retry_at = $5,
    error_log = $6
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteScheduledPost :execrows
DELETE FROM scheduled_posts
WHERE id = $1 AND workspace_id = $2;
