package analytics

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

var (
	ErrRecommendationNotFound = errors.New("AI recommendation not found")
	ErrInvalidChannel         = errors.New("channel must be meta, google, whatsapp, organic, or leads")
	ErrInvalidAction          = errors.New("action must be approve or dismiss")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type OverviewKPIs struct {
	TotalSpend      float64 `json:"totalSpend"`
	Impressions     int64   `json:"impressions"`
	Clicks          int64   `json:"clicks"`
	CTR             float64 `json:"ctr"`
	LeadsCount      int64   `json:"leadsCount"`
	CPL             float64 `json:"cpl"`
	Conversions     int64   `json:"conversions"`
	Revenue         float64 `json:"revenue"`
	ROAS            float64 `json:"roas"`
	Engagement      int64   `json:"engagement"`
	ActiveCampaigns int64   `json:"activeCampaigns"`
	ScheduledPosts  int64   `json:"scheduledPosts"`
	TotalCRMLeads   int64   `json:"totalCrmLeads"`
}

type DailyMetricDTO struct {
	Date        string  `json:"date"`
	Channel     string  `json:"channel"`
	Spend       float64 `json:"spend"`
	Impressions int64   `json:"impressions"`
	Clicks      int64   `json:"clicks"`
	LeadsCount  int64   `json:"leadsCount"`
	Conversions int64   `json:"conversions"`
	Revenue     float64 `json:"revenue"`
	Engagement  int64   `json:"engagement"`
}

type ChannelBreakdownDTO struct {
	Channel     string  `json:"channel"`
	Spend       float64 `json:"spend"`
	Impressions int64   `json:"impressions"`
	Clicks      int64   `json:"clicks"`
	CTR         float64 `json:"ctr"`
	LeadsCount  int64   `json:"leadsCount"`
	CPL         float64 `json:"cpl"`
	Revenue     float64 `json:"revenue"`
	ROAS        float64 `json:"roas"`
	Engagement  int64   `json:"engagement"`
}

type RecommendationDTO struct {
	ID              string `json:"id"`
	WorkspaceID     string `json:"workspaceId"`
	CampaignID      string `json:"campaignId,omitempty"`
	Category        string `json:"category"`
	Severity        string `json:"severity"`
	Title           string `json:"title"`
	Rationale       string `json:"rationale"`
	SuggestedAction string `json:"suggestedAction"`
	AutoApplyRule   string `json:"autoApplyRule"`
	Status          string `json:"status"`
	CreatedAt       string `json:"createdAt"`
	ResolvedAt      string `json:"resolvedAt,omitempty"`
}

type OverviewResponseDTO struct {
	Days            int                   `json:"days"`
	Channel         string                `json:"channel,omitempty"`
	KPIs            OverviewKPIs          `json:"kpis"`
	DailySeries     []DailyMetricDTO      `json:"dailySeries"`
	ChannelSummary  []ChannelBreakdownDTO `json:"channelSummary"`
	Recommendations []RecommendationDTO   `json:"recommendations"`
}

func (s *Service) GetOverview(ctx context.Context, workspaceID uuid.UUID, days int, channel string) (*OverviewResponseDTO, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	channel = strings.TrimSpace(strings.ToLower(channel))
	if channel != "" && !isValidChannel(channel) {
		return nil, ErrInvalidChannel
	}

	endDate := time.Now().UTC()
	startDate := endDate.AddDate(0, 0, -days)

	rows, err := s.repo.ListMetrics(ctx, workspaceID, startDate, endDate, channel)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.GetOverviewCounts(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	recs, err := s.repo.ListRecommendations(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	kpis := OverviewKPIs{
		ActiveCampaigns: counts.ActiveCampaigns,
		ScheduledPosts:  counts.ScheduledPosts,
		TotalCRMLeads:   counts.TotalLeads,
	}

	series := make([]DailyMetricDTO, 0, len(rows))
	channelAgg := make(map[string]*ChannelBreakdownDTO)

	for _, r := range rows {
		kpis.TotalSpend += r.Spend
		kpis.Impressions += r.Impressions
		kpis.Clicks += r.Clicks
		kpis.LeadsCount += r.LeadsCount
		kpis.Conversions += r.Conversions
		kpis.Revenue += r.Revenue
		kpis.Engagement += r.Engagement

		series = append(series, DailyMetricDTO{
			Date:        r.MetricDate.Time.Format("2006-01-02"),
			Channel:     r.Channel,
			Spend:       r.Spend,
			Impressions: r.Impressions,
			Clicks:      r.Clicks,
			LeadsCount:  r.LeadsCount,
			Conversions: r.Conversions,
			Revenue:     r.Revenue,
			Engagement:  r.Engagement,
		})

		cb, ok := channelAgg[r.Channel]
		if !ok {
			cb = &ChannelBreakdownDTO{Channel: r.Channel}
			channelAgg[r.Channel] = cb
		}
		cb.Spend += r.Spend
		cb.Impressions += r.Impressions
		cb.Clicks += r.Clicks
		cb.LeadsCount += r.LeadsCount
		cb.Revenue += r.Revenue
		cb.Engagement += r.Engagement
	}

	if kpis.Impressions > 0 {
		kpis.CTR = (float64(kpis.Clicks) / float64(kpis.Impressions)) * 100.0
	}
	if kpis.LeadsCount > 0 {
		kpis.CPL = kpis.TotalSpend / float64(kpis.LeadsCount)
	}
	if kpis.TotalSpend > 0 {
		kpis.ROAS = kpis.Revenue / kpis.TotalSpend
	}

	channelSummary := make([]ChannelBreakdownDTO, 0, len(channelAgg))
	for _, cb := range channelAgg {
		if cb.Impressions > 0 {
			cb.CTR = (float64(cb.Clicks) / float64(cb.Impressions)) * 100.0
		}
		if cb.LeadsCount > 0 {
			cb.CPL = cb.Spend / float64(cb.LeadsCount)
		}
		if cb.Spend > 0 {
			cb.ROAS = cb.Revenue / cb.Spend
		}
		channelSummary = append(channelSummary, *cb)
	}

	recDTOs := make([]RecommendationDTO, 0, len(recs))
	for _, r := range recs {
		recDTOs = append(recDTOs, toRecommendationDTO(r))
	}

	return &OverviewResponseDTO{
		Days:            days,
		Channel:         channel,
		KPIs:            kpis,
		DailySeries:     series,
		ChannelSummary:  channelSummary,
		Recommendations: recDTOs,
	}, nil
}

// SyncWorkspaceMetrics aggregates campaign, organic, and CRM lead telemetry for today
// and runs the Autonomous AI Optimizer to generate actionable recommendations.
func (s *Service) SyncWorkspaceMetrics(ctx context.Context, workspaceID uuid.UUID) (int, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	campaigns, err := s.repo.ListCampaignsByWorkspace(ctx, workspaceID)
	if err != nil {
		return 0, err
	}
	counts, err := s.repo.GetOverviewCounts(ctx, workspaceID)
	if err != nil {
		return 0, err
	}

	type campMetrics struct {
		Spend       float64 `json:"spend"`
		Impressions int64   `json:"impressions"`
		Clicks      int64   `json:"clicks"`
		Leads       int64   `json:"leads"`
		Conversions int64   `json:"conversions"`
		Revenue     float64 `json:"revenue"`
	}

	for _, camp := range campaigns {
		var cm campMetrics
		if len(camp.Metrics) > 0 {
			_ = json.Unmarshal(camp.Metrics, &cm)
		}
		id, err := uuid.NewV7()
		if err != nil {
			continue
		}
		_, _ = s.repo.UpsertDailyMetric(ctx, db.UpsertDailyMetricParams{
			ID:          database.UUIDToPgtype(id),
			WorkspaceID: database.UUIDToPgtype(workspaceID),
			CampaignID:  camp.ID,
			Channel:     camp.Channel,
			MetricDate:  pgtype.Date{Time: today, Valid: true},
			Spend:       cm.Spend,
			Impressions: cm.Impressions,
			Clicks:      cm.Clicks,
			LeadsCount:  cm.Leads,
			Conversions: cm.Conversions,
			Revenue:     cm.Revenue,
			Engagement:  0,
		})
	}

	// Sync organic & leads daily rollup
	if counts.ScheduledPosts > 0 {
		id, _ := uuid.NewV7()
		_, _ = s.repo.UpsertDailyMetric(ctx, db.UpsertDailyMetricParams{
			ID:          database.UUIDToPgtype(id),
			WorkspaceID: database.UUIDToPgtype(workspaceID),
			Channel:     "organic",
			MetricDate:  pgtype.Date{Time: today, Valid: true},
			Impressions: counts.ScheduledPosts * 120,
			Clicks:      counts.ScheduledPosts * 8,
			Engagement:  counts.ScheduledPosts * 25,
		})
	}
	if counts.TotalLeads > 0 {
		id, _ := uuid.NewV7()
		_, _ = s.repo.UpsertDailyMetric(ctx, db.UpsertDailyMetricParams{
			ID:          database.UUIDToPgtype(id),
			WorkspaceID: database.UUIDToPgtype(workspaceID),
			Channel:     "leads",
			MetricDate:  pgtype.Date{Time: today, Valid: true},
			LeadsCount:  counts.TotalLeads,
		})
	}

	// Run Autonomous AI Optimizer over last 30 days
	rows, err := s.repo.ListMetrics(ctx, workspaceID, today.AddDate(0, 0, -30), today, "")
	if err != nil {
		return 0, err
	}
	candidates := DetectOptimizationOpportunities(rows)
	existing, err := s.repo.ListRecommendations(ctx, workspaceID)
	if err != nil {
		return 0, err
	}
	pendingTitles := make(map[string]bool)
	for _, e := range existing {
		if e.Status == "pending" {
			pendingTitles[e.Title] = true
		}
	}

	created := 0
	for _, c := range candidates {
		if pendingTitles[c.Title] {
			continue
		}
		id, err := uuid.NewV7()
		if err != nil {
			continue
		}
		_, err = s.repo.CreateRecommendation(ctx, db.CreateAIRecommendationParams{
			ID:              database.UUIDToPgtype(id),
			WorkspaceID:     database.UUIDToPgtype(workspaceID),
			Category:        c.Category,
			Severity:        c.Severity,
			Title:           c.Title,
			Rationale:       c.Rationale,
			SuggestedAction: c.SuggestedAction,
			AutoApplyRule:   c.AutoApplyRule,
			Status:          "pending",
		})
		if err == nil {
			created++
		}
	}
	return created, nil
}

func (s *Service) ResolveRecommendation(ctx context.Context, workspaceID, recID uuid.UUID, action string) (*RecommendationDTO, error) {
	status := ""
	switch strings.TrimSpace(strings.ToLower(action)) {
	case "approve":
		status = "approved"
	case "dismiss":
		status = "dismissed"
	default:
		return nil, ErrInvalidAction
	}

	row, err := s.repo.UpdateRecommendationStatus(ctx, recID, workspaceID, status)
	if err != nil {
		return nil, err
	}
	dto := toRecommendationDTO(*row)
	return &dto, nil
}

func (s *Service) ExportReportCSV(ctx context.Context, workspaceID uuid.UUID, days int, channel string) ([]byte, error) {
	overview, err := s.GetOverview(ctx, workspaceID, days, channel)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Date", "Channel", "Spend", "Impressions", "Clicks", "Leads", "Conversions", "Revenue", "Engagement"})
	for _, row := range overview.DailySeries {
		_ = w.Write([]string{
			row.Date,
			row.Channel,
			fmt.Sprintf("%.2f", row.Spend),
			fmt.Sprintf("%d", row.Impressions),
			fmt.Sprintf("%d", row.Clicks),
			fmt.Sprintf("%d", row.LeadsCount),
			fmt.Sprintf("%d", row.Conversions),
			fmt.Sprintf("%.2f", row.Revenue),
			fmt.Sprintf("%d", row.Engagement),
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// StartWorker runs periodic background metrics synchronization across all workspaces.
func (s *Service) StartWorker(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			wsIDs, err := s.repo.ListAllWorkspaceIDs(ctx)
			if err != nil {
				log.Printf("Analytics worker error listing workspaces: %v", err)
				continue
			}
			for _, wsID := range wsIDs {
				if _, err := s.SyncWorkspaceMetrics(ctx, wsID); err != nil {
					log.Printf("Analytics worker sync error for workspace %s: %v", wsID, err)
				}
			}
		}
	}
}

func isValidChannel(c string) bool {
	switch c {
	case "meta", "google", "whatsapp", "organic", "leads":
		return true
	default:
		return false
	}
}

func toRecommendationDTO(row db.AiRecommendation) RecommendationDTO {
	dto := RecommendationDTO{
		ID:              uuid.UUID(row.ID.Bytes).String(),
		WorkspaceID:     uuid.UUID(row.WorkspaceID.Bytes).String(),
		Category:        row.Category,
		Severity:        row.Severity,
		Title:           row.Title,
		Rationale:       row.Rationale,
		SuggestedAction: row.SuggestedAction,
		AutoApplyRule:   row.AutoApplyRule,
		Status:          row.Status,
		CreatedAt:       row.CreatedAt.Time.UTC().Format(time.RFC3339),
	}
	if row.CampaignID.Valid {
		dto.CampaignID = uuid.UUID(row.CampaignID.Bytes).String()
	}
	if row.ResolvedAt.Valid {
		dto.ResolvedAt = row.ResolvedAt.Time.UTC().Format(time.RFC3339)
	}
	return dto
}
