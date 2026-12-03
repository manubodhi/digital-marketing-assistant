-- name: CreateUser :one
INSERT INTO users (
    id, email, password_hash, full_name, is_email_verified
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE LOWER(email) = LOWER($1) LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 LIMIT 1;

-- name: VerifyUserEmail :exec
UPDATE users
SET is_email_verified = TRUE, updated_at = NOW()
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2, updated_at = NOW()
WHERE id = $1;

-- name: CreateRefreshTokenFamily :one
INSERT INTO refresh_token_families (
    id, user_id, device_name, ip_address, user_agent
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
    id, family_id, user_id, token_hash, parent_token_id, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetRefreshTokenWithFamilyByHash :one
SELECT
    rt.id,
    rt.family_id,
    rt.user_id,
    rt.token_hash,
    rt.parent_token_id,
    rt.is_consumed,
    rt.consumed_at,
    rt.expires_at,
    rt.created_at,
    rtf.is_revoked AS family_is_revoked,
    rtf.revoked_at AS family_revoked_at
FROM refresh_tokens rt
JOIN refresh_token_families rtf ON rt.family_id = rtf.id
WHERE rt.token_hash = $1
LIMIT 1;

-- name: ConsumeRefreshToken :execrows
UPDATE refresh_tokens
SET is_consumed = TRUE, consumed_at = NOW()
WHERE id = $1 AND is_consumed = FALSE;

-- name: RevokeRefreshTokenFamily :exec
UPDATE refresh_token_families
SET is_revoked = TRUE, revoked_at = NOW(), updated_at = NOW()
WHERE id = $1 AND is_revoked = FALSE;

-- name: RevokeAllUserTokenFamilies :exec
UPDATE refresh_token_families
SET is_revoked = TRUE, revoked_at = NOW(), updated_at = NOW()
WHERE user_id = $1 AND is_revoked = FALSE;

-- name: CreateAuthVerificationToken :one
INSERT INTO auth_verification_tokens (
    id, user_id, token_hash, token_type, expires_at
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: ConsumeAuthVerificationToken :one
UPDATE auth_verification_tokens
SET consumed_at = NOW()
WHERE token_hash = $1
  AND token_type = $2
  AND consumed_at IS NULL
  AND expires_at > NOW()
RETURNING *;

-- name: InvalidateUserVerificationTokens :exec
UPDATE auth_verification_tokens
SET consumed_at = NOW()
WHERE user_id = $1
  AND token_type = $2
  AND consumed_at IS NULL;

-- name: SetUserPendingTOTPSecret :exec
UPDATE users
SET totp_secret_enc = $2, totp_enabled = FALSE, updated_at = NOW()
WHERE id = $1;

-- name: EnableUserTOTP :exec
UPDATE users
SET totp_enabled = TRUE, updated_at = NOW()
WHERE id = $1 AND totp_secret_enc IS NOT NULL;

-- name: DisableUserTOTP :exec
UPDATE users
SET totp_enabled = FALSE, totp_secret_enc = NULL, updated_at = NOW()
WHERE id = $1;

-- name: CreateBackupCode :exec
INSERT INTO user_totp_backup_codes (
    id, user_id, code_hash
) VALUES (
    $1, $2, $3
);

-- name: DeleteUserBackupCodes :exec
DELETE FROM user_totp_backup_codes
WHERE user_id = $1;

-- name: ConsumeUserBackupCode :one
UPDATE user_totp_backup_codes
SET used_at = NOW()
WHERE user_id = $1
  AND code_hash = $2
  AND used_at IS NULL
RETURNING id;

-- name: CountUnusedBackupCodes :one
SELECT COUNT(*) FROM user_totp_backup_codes
WHERE user_id = $1 AND used_at IS NULL;

-- name: CreateOAuthUser :one
INSERT INTO users (
    id, email, full_name, is_email_verified
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: MarkUserEmailVerified :exec
UPDATE users
SET is_email_verified = TRUE, updated_at = NOW()
WHERE id = $1 AND is_email_verified = FALSE;

-- name: GetUserIdentityByProviderUID :one
SELECT * FROM user_identities
WHERE provider = $1 AND provider_user_id = $2
LIMIT 1;

-- name: ListUserIdentitiesByUserID :many
SELECT id, user_id, provider, provider_user_id, provider_email, created_at, updated_at
FROM user_identities
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: CreateUserIdentity :one
INSERT INTO user_identities (
    id, user_id, provider, provider_user_id, provider_email
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: DeleteUserIdentityByProvider :execrows
DELETE FROM user_identities
WHERE user_id = $1 AND provider = $2;

-- name: CountUserIdentitiesByUserID :one
SELECT COUNT(*) FROM user_identities
WHERE user_id = $1;
