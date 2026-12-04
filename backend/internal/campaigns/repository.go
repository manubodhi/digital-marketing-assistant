package campaigns

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type Repository interface {
	Create(ctx context.Context, params db.CreateCampaignParams) (*db.Campaign, error)
	GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.Campaign, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.Campaign, error)
	UpdateLaunch(ctx context.Context, id, workspaceID uuid.UUID, externalID, status string) (*db.Campaign, error)
	UpdateStatus(ctx context.Context, id, workspaceID uuid.UUID, status string) (*db.Campaign, error)
	Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{q: db.New(pool)}
}

func (r *pgRepository) Create(ctx context.Context, params db.CreateCampaignParams) (*db.Campaign, error) {
	row, err := r.q.CreateCampaign(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.Campaign, error) {
	row, err := r.q.GetCampaignByID(ctx, db.GetCampaignByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCampaignNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.Campaign, error) {
	return r.q.ListCampaignsByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) UpdateLaunch(ctx context.Context, id, workspaceID uuid.UUID, externalID, status string) (*db.Campaign, error) {
	row, err := r.q.UpdateCampaignLaunch(ctx, db.UpdateCampaignLaunchParams{
		ID:                 database.UUIDToPgtype(id),
		WorkspaceID:        database.UUIDToPgtype(workspaceID),
		ExternalCampaignID: database.TextToPgtype(externalID),
		Status:             status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCampaignNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) UpdateStatus(ctx context.Context, id, workspaceID uuid.UUID, status string) (*db.Campaign, error) {
	row, err := r.q.UpdateCampaignStatus(ctx, db.UpdateCampaignStatusParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Status:      status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCampaignNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.DeleteCampaign(ctx, db.DeleteCampaignParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}
