-- name: CreateWorkspace :one
INSERT INTO workspaces (
    id, name, slug
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetWorkspaceByID :one
SELECT * FROM workspaces
WHERE id = $1 LIMIT 1;

-- name: GetWorkspaceBySlug :one
SELECT * FROM workspaces
WHERE slug = $1 LIMIT 1;

-- name: AddWorkspaceMember :one
INSERT INTO workspace_members (
    workspace_id, user_id, role
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: ListUserWorkspaces :many
SELECT w.id, w.name, w.slug, wm.role, w.created_at
FROM workspaces w
JOIN workspace_members wm ON w.id = wm.workspace_id
WHERE wm.user_id = $1
ORDER BY w.created_at DESC;

-- name: GetWorkspaceMembership :one
SELECT * FROM workspace_members
WHERE workspace_id = $1 AND user_id = $2 LIMIT 1;

-- name: GetWorkspaceMembershipByEmail :one
SELECT wm.workspace_id, wm.user_id, wm.role, wm.joined_at
FROM workspace_members wm
JOIN users u ON u.id = wm.user_id
WHERE wm.workspace_id = $1 AND LOWER(u.email) = LOWER($2)
LIMIT 1;

-- name: ListWorkspaceMembers :many
SELECT u.id AS user_id, u.email, u.full_name, wm.role, wm.joined_at
FROM workspace_members wm
JOIN users u ON u.id = wm.user_id
WHERE wm.workspace_id = $1
ORDER BY
    CASE wm.role
        WHEN 'owner' THEN 1
        WHEN 'admin' THEN 2
        ELSE 3
    END,
    wm.joined_at ASC;

-- name: UpdateWorkspaceMemberRole :one
UPDATE workspace_members
SET role = $3
WHERE workspace_id = $1 AND user_id = $2
RETURNING *;

-- name: RemoveWorkspaceMember :execrows
DELETE FROM workspace_members
WHERE workspace_id = $1 AND user_id = $2;

-- name: CreateWorkspaceInvitation :one
INSERT INTO workspace_invitations (
    id, workspace_id, email, role, token_hash, invited_by, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: InvalidatePendingWorkspaceInvitations :exec
UPDATE workspace_invitations
SET revoked_at = NOW()
WHERE workspace_id = $1
  AND LOWER(email) = LOWER($2)
  AND accepted_at IS NULL
  AND revoked_at IS NULL;

-- name: ListPendingWorkspaceInvitations :many
SELECT id, workspace_id, email, role, invited_by, expires_at, created_at
FROM workspace_invitations
WHERE workspace_id = $1
  AND accepted_at IS NULL
  AND revoked_at IS NULL
  AND expires_at > NOW()
ORDER BY created_at DESC;

-- name: RevokeWorkspaceInvitation :execrows
UPDATE workspace_invitations
SET revoked_at = NOW()
WHERE id = $1
  AND workspace_id = $2
  AND accepted_at IS NULL
  AND revoked_at IS NULL;

-- name: ConsumeWorkspaceInvitation :one
UPDATE workspace_invitations
SET accepted_at = NOW()
WHERE token_hash = $1
  AND accepted_at IS NULL
  AND revoked_at IS NULL
  AND expires_at > NOW()
RETURNING *;

-- name: GetUserEmailByID :one
SELECT email FROM users
WHERE id = $1 LIMIT 1;
