package creative

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type Repository interface {
	Create(ctx context.Context, params db.CreateCreativeParams) (*db.Creative, error)
	GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.Creative, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID, limit, offset int32) ([]db.Creative, error)
	UpdateStatusAndAssets(ctx context.Context, params db.UpdateCreativeStatusAndAssetsParams) (*db.Creative, error)
	Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
	GetAIConfig(ctx context.Context, workspaceID uuid.UUID) (*db.WorkspaceAiConfig, error)
	UpsertAIConfig(ctx context.Context, params db.UpsertWorkspaceAIConfigParams) (*db.WorkspaceAiConfig, error)
	DeleteAIConfig(ctx context.Context, workspaceID uuid.UUID) error
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{
		q: db.New(pool),
	}
}

func (r *pgRepository) Create(ctx context.Context, params db.CreateCreativeParams) (*db.Creative, error) {
	row, err := r.q.CreateCreative(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.Creative, error) {
	row, err := r.q.GetCreativeByID(ctx, db.GetCreativeByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCreativeNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID, limit, offset int32) ([]db.Creative, error) {
	return r.q.ListCreativesByWorkspace(ctx, db.ListCreativesByWorkspaceParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Limit:       limit,
		Offset:      offset,
	})
}

func (r *pgRepository) UpdateStatusAndAssets(ctx context.Context, params db.UpdateCreativeStatusAndAssetsParams) (*db.Creative, error) {
	row, err := r.q.UpdateCreativeStatusAndAssets(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCreativeNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	rows, err := r.q.DeleteCreative(ctx, db.DeleteCreativeParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return 0, ErrCreativeInUse
		}
		return 0, err
	}
	return rows, nil
}

func (r *pgRepository) GetAIConfig(ctx context.Context, workspaceID uuid.UUID) (*db.WorkspaceAiConfig, error) {
	row, err := r.q.GetWorkspaceAIConfig(ctx, database.UUIDToPgtype(workspaceID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) UpsertAIConfig(ctx context.Context, params db.UpsertWorkspaceAIConfigParams) (*db.WorkspaceAiConfig, error) {
	row, err := r.q.UpsertWorkspaceAIConfig(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) DeleteAIConfig(ctx context.Context, workspaceID uuid.UUID) error {
	_, err := r.q.DeleteWorkspaceAIConfig(ctx, database.UUIDToPgtype(workspaceID))
	return err
}
