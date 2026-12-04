-- name: CreateCreative :one
INSERT INTO creatives (
    id,
    workspace_id,
    prompt,
    aspect_ratio,
    media_type,
    preset,
    image_url,
    video_url,
    thumbnail_url,
    copy_caption,
    tags,
    copy_variants,
    status,
    error_message
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING *;

-- name: GetCreativeByID :one
SELECT *
FROM creatives
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: ListCreativesByWorkspace :many
SELECT *
FROM creatives
WHERE workspace_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateCreativeStatusAndAssets :one
UPDATE creatives
SET image_url = $3,
    video_url = $4,
    thumbnail_url = $5,
    copy_caption = $6,
    tags = $7,
    copy_variants = $8,
    status = $9,
    error_message = $10
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteCreative :execrows
DELETE FROM creatives
WHERE id = $1 AND workspace_id = $2;
