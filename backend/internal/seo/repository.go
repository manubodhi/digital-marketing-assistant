package seo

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
	ListKeywords(ctx context.Context, workspaceID uuid.UUID) ([]db.SeoKeyword, error)
	UpsertKeyword(ctx context.Context, params db.UpsertSEOKeywordParams) (*db.SeoKeyword, error)
	DeleteKeyword(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
	ListArticles(ctx context.Context, workspaceID uuid.UUID) ([]db.SeoArticle, error)
	GetArticleByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.SeoArticle, error)
	CreateArticle(ctx context.Context, params db.CreateSEOArticleParams) (*db.SeoArticle, error)
	UpdateArticle(ctx context.Context, params db.UpdateSEOArticleParams) (*db.SeoArticle, error)
	DeleteArticle(ctx context.Context, id, workspaceID uuid.UUID) (int64, error)
}

type pgRepository struct {
	q db.Querier
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{q: db.New(pool)}
}

func (r *pgRepository) ListKeywords(ctx context.Context, workspaceID uuid.UUID) ([]db.SeoKeyword, error) {
	return r.q.ListSEOKeywordsByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) UpsertKeyword(ctx context.Context, params db.UpsertSEOKeywordParams) (*db.SeoKeyword, error) {
	row, err := r.q.UpsertSEOKeyword(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) DeleteKeyword(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.DeleteSEOKeyword(ctx, db.DeleteSEOKeywordParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}

func (r *pgRepository) ListArticles(ctx context.Context, workspaceID uuid.UUID) ([]db.SeoArticle, error) {
	return r.q.ListSEOArticlesByWorkspace(ctx, database.UUIDToPgtype(workspaceID))
}

func (r *pgRepository) GetArticleByID(ctx context.Context, id, workspaceID uuid.UUID) (*db.SeoArticle, error) {
	row, err := r.q.GetSEOArticleByID(ctx, db.GetSEOArticleByIDParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) CreateArticle(ctx context.Context, params db.CreateSEOArticleParams) (*db.SeoArticle, error) {
	row, err := r.q.CreateSEOArticle(ctx, params)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) UpdateArticle(ctx context.Context, params db.UpdateSEOArticleParams) (*db.SeoArticle, error) {
	row, err := r.q.UpdateSEOArticle(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *pgRepository) DeleteArticle(ctx context.Context, id, workspaceID uuid.UUID) (int64, error) {
	return r.q.DeleteSEOArticle(ctx, db.DeleteSEOArticleParams{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
	})
}
