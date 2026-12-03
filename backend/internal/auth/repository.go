package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type SQLRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool, queries *db.Queries) *SQLRepository {
	return &SQLRepository{
		pool:    pool,
		queries: queries,
	}
}

func (r *SQLRepository) CreateUser(ctx context.Context, id uuid.UUID, email, passwordHash, fullName string) (*db.User, error) {
	params := db.CreateUserParams{
		ID:              database.UUIDToPgtype(id),
		Email:           email,
		PasswordHash:    database.TextToPgtype(passwordHash),
		FullName:        fullName,
		IsEmailVerified: false,
	}

	u, err := r.queries.CreateUser(ctx, params)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) GetUserByEmail(ctx context.Context, email string) (*db.User, error) {
	u, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*db.User, error) {
	u, err := r.queries.GetUserByID(ctx, database.UUIDToPgtype(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) CreateRefreshSession(
	ctx context.Context,
	familyID, tokenID, userID uuid.UUID,
	tokenHash string,
	meta SessionMetadata,
	expiresAt time.Time,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	_, err = qtx.CreateRefreshTokenFamily(ctx, db.CreateRefreshTokenFamilyParams{
		ID:         database.UUIDToPgtype(familyID),
		UserID:     database.UUIDToPgtype(userID),
		DeviceName: database.TextToPgtype(meta.DeviceName),
		IpAddress:  database.TextToPgtype(meta.IPAddress),
		UserAgent:  database.TextToPgtype(meta.UserAgent),
	})
	if err != nil {
		return err
	}

	_, err = qtx.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		ID:            database.UUIDToPgtype(tokenID),
		FamilyID:      database.UUIDToPgtype(familyID),
		UserID:        database.UUIDToPgtype(userID),
		TokenHash:     tokenHash,
		ParentTokenID: database.NullUUID(),
		ExpiresAt:     database.TimestamptzToPgtype(expiresAt),
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *SQLRepository) GetRefreshTokenWithFamilyByHash(ctx context.Context, tokenHash string) (*db.GetRefreshTokenWithFamilyByHashRow, error) {
	row, err := r.queries.GetRefreshTokenWithFamilyByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *SQLRepository) RotateRefreshToken(
	ctx context.Context,
	consumedTokenID, newTokenID, familyID, userID uuid.UUID,
	newTokenHash string,
	expiresAt time.Time,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	rows, err := qtx.ConsumeRefreshToken(ctx, database.UUIDToPgtype(consumedTokenID))
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrTokenReuseDetected
	}

	_, err = qtx.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		ID:            database.UUIDToPgtype(newTokenID),
		FamilyID:      database.UUIDToPgtype(familyID),
		UserID:        database.UUIDToPgtype(userID),
		TokenHash:     newTokenHash,
		ParentTokenID: database.UUIDToPgtype(consumedTokenID),
		ExpiresAt:     database.TimestamptzToPgtype(expiresAt),
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *SQLRepository) RevokeTokenFamily(ctx context.Context, familyID uuid.UUID) error {
	return r.queries.RevokeRefreshTokenFamily(ctx, database.UUIDToPgtype(familyID))
}

func (r *SQLRepository) IssueVerificationToken(
	ctx context.Context,
	tokenID, userID uuid.UUID,
	tokenHash, tokenType string,
	expiresAt time.Time,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	if err := qtx.InvalidateUserVerificationTokens(ctx, db.InvalidateUserVerificationTokensParams{
		UserID:    database.UUIDToPgtype(userID),
		TokenType: tokenType,
	}); err != nil {
		return err
	}

	_, err = qtx.CreateAuthVerificationToken(ctx, db.CreateAuthVerificationTokenParams{
		ID:        database.UUIDToPgtype(tokenID),
		UserID:    database.UUIDToPgtype(userID),
		TokenHash: tokenHash,
		TokenType: tokenType,
		ExpiresAt: database.TimestamptzToPgtype(expiresAt),
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *SQLRepository) CompletePasswordReset(ctx context.Context, tokenHash, newPasswordHash string) (uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	vt, err := qtx.ConsumeAuthVerificationToken(ctx, db.ConsumeAuthVerificationTokenParams{
		TokenHash: tokenHash,
		TokenType: TokenTypePasswordReset,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrVerificationTokenInvalid
		}
		return uuid.Nil, err
	}

	if err := qtx.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           vt.UserID,
		PasswordHash: database.TextToPgtype(newPasswordHash),
	}); err != nil {
		return uuid.Nil, err
	}

	if err := qtx.RevokeAllUserTokenFamilies(ctx, vt.UserID); err != nil {
		return uuid.Nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}

	return database.PgtypeToUUID(vt.UserID), nil
}

func (r *SQLRepository) CompleteEmailVerification(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	vt, err := qtx.ConsumeAuthVerificationToken(ctx, db.ConsumeAuthVerificationTokenParams{
		TokenHash: tokenHash,
		TokenType: TokenTypeEmailVerification,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrVerificationTokenInvalid
		}
		return uuid.Nil, err
	}

	if err := qtx.VerifyUserEmail(ctx, vt.UserID); err != nil {
		return uuid.Nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}

	return database.PgtypeToUUID(vt.UserID), nil
}

func (r *SQLRepository) SetPendingTOTPSecret(ctx context.Context, userID uuid.UUID, encSecret []byte) error {
	return r.queries.SetUserPendingTOTPSecret(ctx, db.SetUserPendingTOTPSecretParams{
		ID:            database.UUIDToPgtype(userID),
		TotpSecretEnc: encSecret,
	})
}

func (r *SQLRepository) EnableTOTPWithBackupCodes(ctx context.Context, userID uuid.UUID, codeIDs []uuid.UUID, codeHashes []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)
	pgUserID := database.UUIDToPgtype(userID)

	if err := qtx.EnableUserTOTP(ctx, pgUserID); err != nil {
		return err
	}
	if err := qtx.DeleteUserBackupCodes(ctx, pgUserID); err != nil {
		return err
	}
	if err := insertBackupCodes(ctx, qtx, pgUserID, codeIDs, codeHashes); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *SQLRepository) ReplaceBackupCodes(ctx context.Context, userID uuid.UUID, codeIDs []uuid.UUID, codeHashes []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)
	pgUserID := database.UUIDToPgtype(userID)

	if err := qtx.DeleteUserBackupCodes(ctx, pgUserID); err != nil {
		return err
	}
	if err := insertBackupCodes(ctx, qtx, pgUserID, codeIDs, codeHashes); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func insertBackupCodes(ctx context.Context, qtx *db.Queries, pgUserID pgtype.UUID, codeIDs []uuid.UUID, codeHashes []string) error {
	for i := range codeHashes {
		if err := qtx.CreateBackupCode(ctx, db.CreateBackupCodeParams{
			ID:       database.UUIDToPgtype(codeIDs[i]),
			UserID:   pgUserID,
			CodeHash: codeHashes[i],
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *SQLRepository) DisableTOTP(ctx context.Context, userID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)
	pgUserID := database.UUIDToPgtype(userID)

	if err := qtx.DeleteUserBackupCodes(ctx, pgUserID); err != nil {
		return err
	}
	if err := qtx.DisableUserTOTP(ctx, pgUserID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *SQLRepository) ConsumeBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (bool, error) {
	_, err := r.queries.ConsumeUserBackupCode(ctx, db.ConsumeUserBackupCodeParams{
		UserID:   database.UUIDToPgtype(userID),
		CodeHash: codeHash,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *SQLRepository) CountUnusedBackupCodes(ctx context.Context, userID uuid.UUID) (int64, error) {
	return r.queries.CountUnusedBackupCodes(ctx, database.UUIDToPgtype(userID))
}

func (r *SQLRepository) GetUserIdentityByProviderUID(ctx context.Context, provider, providerUserID string) (*db.UserIdentity, error) {
	row, err := r.queries.GetUserIdentityByProviderUID(ctx, db.GetUserIdentityByProviderUIDParams{
		Provider:       provider,
		ProviderUserID: providerUserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *SQLRepository) ListUserIdentitiesByUserID(ctx context.Context, userID uuid.UUID) ([]db.UserIdentity, error) {
	return r.queries.ListUserIdentitiesByUserID(ctx, database.UUIDToPgtype(userID))
}

func (r *SQLRepository) CreateUserIdentity(ctx context.Context, identityID, userID uuid.UUID, provider, providerUserID, providerEmail string) (*db.UserIdentity, error) {
	row, err := r.queries.CreateUserIdentity(ctx, db.CreateUserIdentityParams{
		ID:             database.UUIDToPgtype(identityID),
		UserID:         database.UUIDToPgtype(userID),
		Provider:       provider,
		ProviderUserID: providerUserID,
		ProviderEmail:  providerEmail,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrIdentityAlreadyLinked
		}
		return nil, err
	}
	return &row, nil
}

func (r *SQLRepository) CreateOAuthUserWithIdentity(
	ctx context.Context,
	userID, identityID uuid.UUID,
	email, fullName string,
	isEmailVerified bool,
	provider, providerUserID, providerEmail string,
) (*db.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)

	u, err := qtx.CreateOAuthUser(ctx, db.CreateOAuthUserParams{
		ID:              database.UUIDToPgtype(userID),
		Email:           email,
		FullName:        fullName,
		IsEmailVerified: isEmailVerified,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}

	if _, err := qtx.CreateUserIdentity(ctx, db.CreateUserIdentityParams{
		ID:             database.UUIDToPgtype(identityID),
		UserID:         u.ID,
		Provider:       provider,
		ProviderUserID: providerUserID,
		ProviderEmail:  providerEmail,
	}); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrIdentityAlreadyLinked
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) DeleteUserIdentityIfNotLast(ctx context.Context, userID uuid.UUID, provider string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := r.queries.WithTx(tx)
	pgUID := database.UUIDToPgtype(userID)

	u, err := qtx.GetUserByID(ctx, pgUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidCredentials
		}
		return err
	}

	count, err := qtx.CountUserIdentitiesByUserID(ctx, pgUID)
	if err != nil {
		return err
	}
	if !u.PasswordHash.Valid && count <= 1 {
		return ErrCannotUnlinkLastAuthMethod
	}

	rows, err := qtx.DeleteUserIdentityByProvider(ctx, db.DeleteUserIdentityByProviderParams{
		UserID:   pgUID,
		Provider: provider,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrIdentityNotFound
	}

	return tx.Commit(ctx)
}
