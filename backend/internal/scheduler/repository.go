package scheduler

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
	Create(ctx context.Context, params db.CreateScheduledPostParams) (*db.ScheduledPost, error)
	GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.ScheduledPost, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.ScheduledPost, error)
	ListDue(ctx context.Context, limit int32) ([]db.ScheduledPost, error)
	UpdateSchedule(ctx context.Context, params db.UpdateScheduledPostScheduleParams) (*db.ScheduledPost, error)
	MarkPublishing(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
	MarkPublished(ctx context.Context, id, workspaceID uuid.UUID, externalPostID string) (*db.ScheduledPost, error)
	MarkRetryOrFailed(ctx context.Context, id, workspaceID uuid.UUID, status string, retryCount int32, nextRetryAt pgtype.Timestamptz, errorLog string) (*db.ScheduledPost, error)
	Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{q: db.New(pool)}
}

func (r *pgRepository) Create(ctx context.Context, params db.CreateScheduledPostParams) (*db.ScheduledPost, error) {
	row, err := r.q.CreateScheduledPost(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) GetByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.ScheduledPost, error) {
	row, err := r.q.GetScheduledPostByID(ctx, db.GetScheduledPostByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]db.ScheduledPost, error) {
	return r.q.ListScheduledPostsByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) ListDue(ctx context.Context, limit int32) ([]db.ScheduledPost, error) {
	return r.q.ListDueScheduledPosts(ctx, limit)
}

func (r *pgRepository) UpdateSchedule(ctx context.Context, params db.UpdateScheduledPostScheduleParams) (*db.ScheduledPost, error) {
	row, err := r.q.UpdateScheduledPostSchedule(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPostNotEditable
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) MarkPublishing(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.MarkScheduledPostPublishing(ctx, db.MarkScheduledPostPublishingParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}

func (r *pgRepository) MarkPublished(ctx context.Context, id, workspaceID uuid.UUID, externalPostID string) (*db.ScheduledPost, error) {
	row, err := r.q.MarkScheduledPostPublished(ctx, db.MarkScheduledPostPublishedParams{
		ID:             database.UUIDToPgtype(id),
		WorkspaceID:    database.UUIDToPgtype(workspaceID),
		ExternalPostID: database.TextToPgtype(externalPostID),
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) MarkRetryOrFailed(
	ctx context.Context,
	id, workspaceID uuid.UUID,
	status string,
	retryCount int32,
	nextRetryAt pgtype.Timestamptz,
	errorLog string,
) (*db.ScheduledPost, error) {
	row, err := r.q.MarkScheduledPostRetryOrFailed(ctx, db.MarkScheduledPostRetryOrFailedParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Status:      status,
		RetryCount:  retryCount,
		NextRetryAt: nextRetryAt,
		ErrorLog:    database.TextToPgtype(errorLog),
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) Delete(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.DeleteScheduledPost(ctx, db.DeleteScheduledPostParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}
