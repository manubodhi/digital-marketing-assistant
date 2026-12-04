package seo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ai"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type mockRepo struct {
	keywords map[string]db.SeoKeyword
	articles map[uuid.UUID]db.SeoArticle
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		keywords: make(map[string]db.SeoKeyword),
		articles: make(map[uuid.UUID]db.SeoArticle),
	}
}

func (m *mockRepo) ListKeywords(_ context.Context, workspaceID uuid.UUID) ([]db.SeoKeyword, error) {
	var out []db.SeoKeyword
	for _, k := range m.keywords {
		if uuid.UUID(k.WorkspaceID.Bytes) == workspaceID {
			out = append(out, k)
		}
	}
	return out, nil
}

func (m *mockRepo) UpsertKeyword(_ context.Context, params db.UpsertSEOKeywordParams) (*db.SeoKeyword, error) {
	key := uuid.UUID(params.WorkspaceID.Bytes).String() + ":" + strings.ToLower(params.Keyword)
	row := db.SeoKeyword{
		ID:              params.ID,
		WorkspaceID:     params.WorkspaceID,
		SeedTopic:       params.SeedTopic,
		Keyword:         params.Keyword,
		SearchIntent:    params.SearchIntent,
		SearchVolumeEst: params.SearchVolumeEst,
		DifficultyScore: params.DifficultyScore,
		IsTracked:       params.IsTracked,
		CreatedAt:       pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.keywords[key] = row
	return &row, nil
}

func (m *mockRepo) DeleteKeyword(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	for k, v := range m.keywords {
		if uuid.UUID(v.ID.Bytes) == id && uuid.UUID(v.WorkspaceID.Bytes) == workspaceID {
			delete(m.keywords, k)
			return 1, nil
		}
	}
	return 0, nil
}

func (m *mockRepo) ListArticles(_ context.Context, workspaceID uuid.UUID) ([]db.SeoArticle, error) {
	var out []db.SeoArticle
	for _, a := range m.articles {
		if uuid.UUID(a.WorkspaceID.Bytes) == workspaceID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *mockRepo) GetArticleByID(_ context.Context, id, workspaceID uuid.UUID) (*db.SeoArticle, error) {
	a, ok := m.articles[id]
	if !ok || uuid.UUID(a.WorkspaceID.Bytes) != workspaceID {
		return nil, ErrArticleNotFound
	}
	return &a, nil
}

func (m *mockRepo) CreateArticle(_ context.Context, params db.CreateSEOArticleParams) (*db.SeoArticle, error) {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	row := db.SeoArticle{
		ID:              params.ID,
		WorkspaceID:     params.WorkspaceID,
		TargetKeyword:   params.TargetKeyword,
		Title:           params.Title,
		Slug:            params.Slug,
		MetaDescription: params.MetaDescription,
		ContentMarkdown: params.ContentMarkdown,
		SeoScore:        params.SeoScore,
		Checklist:       params.Checklist,
		Status:          params.Status,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	m.articles[uuid.UUID(params.ID.Bytes)] = row
	return &row, nil
}

func (m *mockRepo) UpdateArticle(_ context.Context, params db.UpdateSEOArticleParams) (*db.SeoArticle, error) {
	id := uuid.UUID(params.ID.Bytes)
	a, ok := m.articles[id]
	if !ok || uuid.UUID(a.WorkspaceID.Bytes) != uuid.UUID(params.WorkspaceID.Bytes) {
		return nil, ErrArticleNotFound
	}
	a.TargetKeyword = params.TargetKeyword
	a.Title = params.Title
	a.Slug = params.Slug
	a.MetaDescription = params.MetaDescription
	a.ContentMarkdown = params.ContentMarkdown
	a.SeoScore = params.SeoScore
	a.Checklist = params.Checklist
	a.Status = params.Status
	a.UpdatedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.articles[id] = a
	return &a, nil
}

func (m *mockRepo) DeleteArticle(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	a, ok := m.articles[id]
	if !ok || uuid.UUID(a.WorkspaceID.Bytes) != workspaceID {
		return 0, nil
	}
	delete(m.articles, id)
	return 1, nil
}

func TestScoutKeywords(t *testing.T) {
	svc := NewService(newMockRepo(), nil, nil)
	wsID := uuid.New()

	kws, err := svc.ScoutKeywords(context.Background(), wsID, ScoutKeywordsInput{SeedTopic: "email marketing"})
	if err != nil {
		t.Fatalf("ScoutKeywords failed: %v", err)
	}
	if len(kws) < 5 {
		t.Fatalf("expected at least 5 keyword ideas, got %d", len(kws))
	}

	listed, err := svc.ListKeywords(context.Background(), wsID)
	if err != nil || len(listed) != len(kws) {
		t.Fatalf("expected %d listed keywords, got %d (%v)", len(kws), len(listed), err)
	}
}

func TestGenerateAndRescoreArticle(t *testing.T) {
	svc := NewService(newMockRepo(), nil, &ai.MockGenerator{})
	wsID := uuid.New()

	art, err := svc.GenerateArticle(context.Background(), wsID, GenerateArticleInput{
		TargetKeyword: "whatsapp marketing",
		Topic:         "automated customer followups",
	})
	if err != nil {
		t.Fatalf("GenerateArticle failed: %v", err)
	}
	if art.SEOScore < 60 {
		t.Fatalf("expected generated article SEO score >= 60, got %d", art.SEOScore)
	}
	if len(art.Checklist) != 8 {
		t.Fatalf("expected 8 checklist items, got %d", len(art.Checklist))
	}

	// Editing to a short empty body should lower the score
	artID, _ := uuid.Parse(art.ID)
	updated, err := svc.UpdateArticle(context.Background(), wsID, artID, UpdateArticleInput{
		TargetKeyword:   "whatsapp marketing",
		Title:           "Short",
		Slug:            "short",
		MetaDescription: "Too short",
		ContentMarkdown: "Minimal content.",
		Status:          "ready",
	})
	if err != nil {
		t.Fatalf("UpdateArticle failed: %v", err)
	}
	if updated.SEOScore >= art.SEOScore {
		t.Fatalf("expected lower SEO score after stripping content, got %d vs %d", updated.SEOScore, art.SEOScore)
	}

	// Cross-tenant isolation check
	if _, err := svc.GetArticle(context.Background(), uuid.New(), artID); !errors.Is(err, ErrArticleNotFound) {
		t.Fatalf("expected ErrArticleNotFound for other workspace, got %v", err)
	}
}
