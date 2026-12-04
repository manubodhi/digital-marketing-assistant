-- name: ListSEOKeywordsByWorkspace :many
SELECT *
FROM seo_keywords
WHERE workspace_id = $1
ORDER BY created_at DESC, difficulty_score ASC;

-- name: UpsertSEOKeyword :one
INSERT INTO seo_keywords (
    id,
    workspace_id,
    seed_topic,
    keyword,
    search_intent,
    search_volume_est,
    difficulty_score,
    is_tracked
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (workspace_id, LOWER(keyword)) DO UPDATE
SET seed_topic = EXCLUDED.seed_topic,
    search_intent = EXCLUDED.search_intent,
    search_volume_est = EXCLUDED.search_volume_est,
    difficulty_score = EXCLUDED.difficulty_score
RETURNING *;

-- name: DeleteSEOKeyword :execrows
DELETE FROM seo_keywords
WHERE id = $1 AND workspace_id = $2;

-- name: ListSEOArticlesByWorkspace :many
SELECT *
FROM seo_articles
WHERE workspace_id = $1
ORDER BY created_at DESC;

-- name: GetSEOArticleByID :one
SELECT *
FROM seo_articles
WHERE id = $1 AND workspace_id = $2
LIMIT 1;

-- name: CreateSEOArticle :one
INSERT INTO seo_articles (
    id,
    workspace_id,
    target_keyword,
    title,
    slug,
    meta_description,
    content_markdown,
    seo_score,
    checklist,
    status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateSEOArticle :one
UPDATE seo_articles
SET target_keyword = $3,
    title = $4,
    slug = $5,
    meta_description = $6,
    content_markdown = $7,
    seo_score = $8,
    checklist = $9,
    status = $10,
    updated_at = NOW()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteSEOArticle :execrows
DELETE FROM seo_articles
WHERE id = $1 AND workspace_id = $2;
