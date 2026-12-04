package analytics

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type Repository interface {
	ListMetrics(ctx context.Context, workspaceID uuid.UUID, startDate, endDate time.Time, channel string) ([]db.CampaignMetricsDaily, error)
	UpsertDailyMetric(ctx context.Context, params db.UpsertDailyMetricParams) (*db.CampaignMetricsDaily, error)
	GetOverviewCounts(ctx context.Context, workspaceID uuid.UUID) (db.GetWorkspaceOverviewCountsRow, error)
	ListAllWorkspaceIDs(ctx context.Context) ([]uuid.UUID, error)
	ListCampaignsByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.Campaign, error)
	ListRecommendations(ctx context.Context, workspaceID uuid.UUID) ([]db.AiRecommendation, error)
	GetRecommendationByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.AiRecommendation, error)
	CreateRecommendation(ctx context.Context, params db.CreateAIRecommendationParams) (*db.AiRecommendation, error)
	UpdateRecommendationStatus(ctx context.Context, id, workspaceID uuid.UUID, status string) (*db.AiRecommendation, error)
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{q: db.New(pool)}
}

func (r *pgRepository) ListMetrics(ctx context.Context, workspaceID uuid.UUID, startDate, endDate time.Time, channel string) ([]db.CampaignMetricsDaily, error) {
	return r.q.ListMetricsByWorkspaceRange(ctx, db.ListMetricsByWorkspaceRangeParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		MetricDate:  pgtype.Date{Time: startDate, Valid: true},
		MetricDate_2: pgtype.Date{Time: endDate, Valid: true},
		Column4:     channel,
	})
}

func (r *pgRepository) UpsertDailyMetric(ctx context.Context, params db.UpsertDailyMetricParams) (*db.CampaignMetricsDaily, error) {
	row, err := r.q.UpsertDailyMetric(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetOverviewCounts(ctx context.Context, workspaceID uuid.UUID) (db.GetWorkspaceOverviewCountsRow, error) {
	return r.q.GetWorkspaceOverviewCounts(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) ListAllWorkspaceIDs(ctx context.Context) ([]uuid.UUID, error) {
	pgIDs, err := r.q.ListAllWorkspaceIDs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, 0, len(pgIDs))
	for _, id := range pgIDs {
		out = append(out, uuid.UUID(id.Bytes))
	}
	return out, nil
}

func (r *pgRepository) ListCampaignsByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.Campaign, error) {
	return r.q.ListCampaignsByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) ListRecommendations(ctx context.Context, workspaceID uuid.UUID) ([]db.AiRecommendation, error) {
	return r.q.ListAIRecommendationsByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) GetRecommendationByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.AiRecommendation, error) {
	row, err := r.q.GetAIRecommendationByID(ctx, db.GetAIRecommendationByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecommendationNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) CreateRecommendation(ctx context.Context, params db.CreateAIRecommendationParams) (*db.AiRecommendation, error) {
	row, err := r.q.CreateAIRecommendation(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) UpdateRecommendationStatus(ctx context.Context, id, workspaceID uuid.UUID, status string) (*db.AiRecommendation, error) {
	row, err := r.q.UpdateAIRecommendationStatus(ctx, db.UpdateAIRecommendationStatusParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Status:      status,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecommendationNotFound
		}
		return nil, err
	}
	return &row, nil
}
