package connections

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type Repository interface {
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.SocialAccount, error)
	GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.SocialAccount, error)
	GetByWorkspacePlatform(ctx context.Context, workspaceID uuid.UUID, platform string) (*db.SocialAccount, error)
	Upsert(ctx context.Context, params db.UpsertSocialAccountParams) (*db.SocialAccount, error)
	RefreshToken(ctx context.Context, id, workspaceID uuid.UUID, accessEnc, refreshEnc string, expiresAt pgtype.Timestamptz) (*db.SocialAccount, error)
	Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{q: db.New(pool)}
}

func (r *pgRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.SocialAccount, error) {
	return r.q.ListSocialAccountsByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.SocialAccount, error) {
	row, err := r.q.GetSocialAccountByID(ctx, db.GetSocialAccountByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConnectionNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetByWorkspacePlatform(ctx context.Context, workspaceID uuid.UUID, platform string) (*db.SocialAccount, error) {
	row, err := r.q.GetSocialAccountByWorkspacePlatform(ctx, db.GetSocialAccountByWorkspacePlatformParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Platform:    platform,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConnectionNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) Upsert(ctx context.Context, params db.UpsertSocialAccountParams) (*db.SocialAccount, error) {
	row, err := r.q.UpsertSocialAccount(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) RefreshToken(ctx context.Context, id, workspaceID uuid.UUID, accessEnc, refreshEnc string, expiresAt pgtype.Timestamptz) (*db.SocialAccount, error) {
	row, err := r.q.RefreshSocialAccountToken(ctx, db.RefreshSocialAccountTokenParams{
		ID:             database.UUIDToPgtype(id),
		WorkspaceID:    database.UUIDToPgtype(workspaceID),
		AccessTokenEnc: accessEnc,
		Column4:        refreshEnc,
		TokenExpiresAt: expiresAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConnectionNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.DeleteSocialAccount(ctx, db.DeleteSocialAccountParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}
