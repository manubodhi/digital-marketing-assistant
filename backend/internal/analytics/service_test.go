package analytics

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type mockRepo struct {
	metrics   []db.CampaignMetricsDaily
	campaigns []db.Campaign
	recs      map[uuid.UUID]db.AiRecommendation
	counts    db.GetWorkspaceOverviewCountsRow
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		recs: make(map[uuid.UUID]db.AiRecommendation),
	}
}

func (m *mockRepo) ListMetrics(_ context.Context, workspaceID uuid.UUID, _, _ time.Time, channel string) ([]db.CampaignMetricsDaily, error) {
	var out []db.CampaignMetricsDaily
	for _, r := range m.metrics {
		if uuid.UUID(r.WorkspaceID.Bytes) != workspaceID {
			continue
		}
		if channel != "" && r.Channel != channel {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func (m *mockRepo) UpsertDailyMetric(_ context.Context, params db.UpsertDailyMetricParams) (*db.CampaignMetricsDaily, error) {
	row := db.CampaignMetricsDaily{
		ID:          params.ID,
		WorkspaceID: params.WorkspaceID,
		CampaignID:  params.CampaignID,
		Channel:     params.Channel,
		MetricDate:  params.MetricDate,
		Spend:       params.Spend,
		Impressions: params.Impressions,
		Clicks:      params.Clicks,
		LeadsCount:  params.LeadsCount,
		Conversions: params.Conversions,
		Revenue:     params.Revenue,
		Engagement:  params.Engagement,
	}
	m.metrics = append(m.metrics, row)
	return &row, nil
}

func (m *mockRepo) GetOverviewCounts(_ context.Context, _ uuid.UUID) (db.GetWorkspaceOverviewCountsRow, error) {
	return m.counts, nil
}

func (m *mockRepo) ListAllWorkspaceIDs(_ context.Context) ([]uuid.UUID, error) {
	return nil, nil
}

func (m *mockRepo) ListCampaignsByWorkspace(_ context.Context, _ uuid.UUID) ([]db.Campaign, error) {
	return m.campaigns, nil
}

func (m *mockRepo) ListRecommendations(_ context.Context, workspaceID uuid.UUID) ([]db.AiRecommendation, error) {
	var out []db.AiRecommendation
	for _, r := range m.recs {
		if uuid.UUID(r.WorkspaceID.Bytes) == workspaceID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *mockRepo) GetRecommendationByID(_ context.Context, id, workspaceID uuid.UUID) (*db.AiRecommendation, error) {
	r, ok := m.recs[id]
	if !ok || uuid.UUID(r.WorkspaceID.Bytes) != workspaceID {
		return nil, ErrRecommendationNotFound
	}
	return &r, nil
}

func (m *mockRepo) CreateRecommendation(_ context.Context, params db.CreateAIRecommendationParams) (*db.AiRecommendation, error) {
	row := db.AiRecommendation{
		ID:              params.ID,
		WorkspaceID:     params.WorkspaceID,
		CampaignID:      params.CampaignID,
		Category:        params.Category,
		Severity:        params.Severity,
		Title:           params.Title,
		Rationale:       params.Rationale,
		SuggestedAction: params.SuggestedAction,
		AutoApplyRule:   params.AutoApplyRule,
		Status:          params.Status,
		CreatedAt:       pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.recs[uuid.UUID(params.ID.Bytes)] = row
	return &row, nil
}

func (m *mockRepo) UpdateRecommendationStatus(_ context.Context, id, workspaceID uuid.UUID, status string) (*db.AiRecommendation, error) {
	r, ok := m.recs[id]
	if !ok || uuid.UUID(r.WorkspaceID.Bytes) != workspaceID {
		return nil, ErrRecommendationNotFound
	}
	r.Status = status
	r.ResolvedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.recs[id] = r
	return &r, nil
}

func TestSyncAndOverviewKPIsAndOptimizer(t *testing.T) {
	repo := newMockRepo()
	wsID := uuid.New()
	repo.counts = db.GetWorkspaceOverviewCountsRow{
		ActiveCampaigns: 2,
		ScheduledPosts:  4,
		TotalLeads:      10,
	}
	repo.campaigns = []db.Campaign{
		{
			ID:          database.UUIDToPgtype(uuid.New()),
			WorkspaceID: database.UUIDToPgtype(wsID),
			Channel:     "meta",
			Metrics:     []byte(`{"spend":100,"impressions":5000,"clicks":20,"leads":0,"conversions":0,"revenue":0}`),
		},
		{
			ID:          database.UUIDToPgtype(uuid.New()),
			WorkspaceID: database.UUIDToPgtype(wsID),
			Channel:     "google",
			Metrics:     []byte(`{"spend":50,"impressions":1000,"clicks":50,"leads":5,"conversions":3,"revenue":200}`),
		},
	}

	svc := NewService(repo)
	created, err := svc.SyncWorkspaceMetrics(context.Background(), wsID)
	if err != nil {
		t.Fatalf("SyncWorkspaceMetrics failed: %v", err)
	}
	if created < 3 {
		t.Fatalf("expected at least 3 AI recommendations (fatigue, anomaly, scale, organic), got %d", created)
	}

	overview, err := svc.GetOverview(context.Background(), wsID, 30, "")
	if err != nil {
		t.Fatalf("GetOverview failed: %v", err)
	}
	if overview.KPIs.TotalSpend != 150 {
		t.Fatalf("expected totalSpend=150, got %.2f", overview.KPIs.TotalSpend)
	}
	if overview.KPIs.ActiveCampaigns != 2 || overview.KPIs.TotalCRMLeads != 10 {
		t.Fatalf("unexpected overview counts: %+v", overview.KPIs)
	}

	// Approve a recommendation
	recID, _ := uuid.Parse(overview.Recommendations[0].ID)
	resolved, err := svc.ResolveRecommendation(context.Background(), wsID, recID, "approve")
	if err != nil || resolved.Status != "approved" {
		t.Fatalf("expected approved status, got %+v (%v)", resolved, err)
	}

	// Cross-tenant isolation check
	if _, err := svc.ResolveRecommendation(context.Background(), uuid.New(), recID, "dismiss"); !errors.Is(err, ErrRecommendationNotFound) {
		t.Fatalf("expected ErrRecommendationNotFound for other workspace, got %v", err)
	}

	// CSV export
	csvBytes, err := svc.ExportReportCSV(context.Background(), wsID, 30, "")
	if err != nil || !strings.Contains(string(csvBytes), "meta") {
		t.Fatalf("unexpected CSV export: %v", err)
	}
}
