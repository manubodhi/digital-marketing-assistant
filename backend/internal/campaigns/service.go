package campaigns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/connections"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/creative"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ads"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

var (
	ErrInvalidChannel    = errors.New("channel must be meta, google, or whatsapp")
	ErrInvalidObjective  = errors.New("invalid campaign objective for selected channel")
	ErrCampaignNameReq   = errors.New("campaignName is required and must be at most 255 characters")
	ErrInvalidBudget     = errors.New("dailyBudget must be greater than 0 and at most 1000000")
	ErrInvalidCreative   = errors.New("referenced creative not found in workspace")
	ErrInvalidAccount    = errors.New("referenced social/ad account not found in workspace")
	ErrCampaignNotFound  = errors.New("campaign not found in workspace")
	ErrInvalidTransition = errors.New("campaign status transition is not permitted")
	ErrAdsUnavailable    = errors.New("paid ads launcher is disabled or unavailable")
)

type MetricsDTO struct {
	Spend       float64 `json:"spend"`
	Impressions int64   `json:"impressions"`
	Clicks      int64   `json:"clicks"`
	Leads       int64   `json:"leads"`
}

type CampaignDTO struct {
	ID                 string        `json:"id"`
	WorkspaceID        uuid.UUID     `json:"workspaceId"`
	Channel            string        `json:"channel"`
	Objective          string        `json:"objective"`
	ExternalCampaignID string        `json:"externalCampaignId,omitempty"`
	CampaignName       string        `json:"campaignName"`
	DailyBudget        float64       `json:"dailyBudget"`
	Status             string        `json:"status"`
	CreativeID         string        `json:"creativeId,omitempty"`
	SocialAccountID    string        `json:"socialAccountId,omitempty"`
	Targeting          ads.Targeting `json:"targeting"`
	Metrics            MetricsDTO    `json:"metrics"`
	CreatedAt          string        `json:"createdAt"`
	UpdatedAt          string        `json:"updatedAt"`
}

type CreateCampaignInput struct {
	Channel         string        `json:"channel"`
	Objective       string        `json:"objective"`
	CampaignName    string        `json:"campaignName"`
	DailyBudget     float64       `json:"dailyBudget"`
	CreativeID      string        `json:"creativeId"`
	SocialAccountID string        `json:"socialAccountId"`
	Targeting       ads.Targeting `json:"targeting"`
	LaunchNow       bool          `json:"launchNow"`
}

type Service struct {
	repo         Repository
	creativeRepo creative.Repository
	connService  *connections.Service
	launcher     ads.Launcher
}

func NewService(
	repo Repository,
	creativeRepo creative.Repository,
	connService *connections.Service,
	launcher ads.Launcher,
) *Service {
	return &Service{
		repo:         repo,
		creativeRepo: creativeRepo,
		connService:  connService,
		launcher:     launcher,
	}
}

func (s *Service) List(ctx context.Context, workspaceID uuid.UUID) ([]CampaignDTO, error) {
	rows, err := s.repo.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list campaigns: %w", err)
	}
	out := make([]CampaignDTO, 0, len(rows))
	for i := range rows {
		out = append(out, *mapCampaignDTO(&rows[i]))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, workspaceID uuid.UUID, input CreateCampaignInput) (*CampaignDTO, error) {
	channel := strings.ToLower(strings.TrimSpace(input.Channel))
	if channel != "meta" && channel != "google" && channel != "whatsapp" {
		return nil, ErrInvalidChannel
	}

	objective, ok := normalizeObjective(channel, input.Objective)
	if !ok {
		return nil, ErrInvalidObjective
	}

	name := strings.TrimSpace(input.CampaignName)
	if name == "" || len(name) > 255 {
		return nil, ErrCampaignNameReq
	}

	if input.DailyBudget <= 0 || input.DailyBudget > 1_000_000 {
		return nil, ErrInvalidBudget
	}

	var creativePg pgtype.UUID
	if rawCR := strings.TrimSpace(input.CreativeID); rawCR != "" {
		cid, err := uuid.Parse(rawCR)
		if err != nil {
			return nil, ErrInvalidCreative
		}
		if s.creativeRepo != nil {
			if _, err := s.creativeRepo.GetByID(ctx, cid, workspaceID); err != nil {
				return nil, ErrInvalidCreative
			}
		}
		creativePg = database.UUIDToPgtype(cid)
	}

	var accountPg pgtype.UUID
	if rawAcc := strings.TrimSpace(input.SocialAccountID); rawAcc != "" {
		aid, err := uuid.Parse(rawAcc)
		if err != nil {
			return nil, ErrInvalidAccount
		}
		if s.connService != nil {
			if _, _, err := s.connService.ResolveDecryptedCredentials(ctx, workspaceID, &aid, connectionPlatformForChannel(channel)); err != nil {
				return nil, ErrInvalidAccount
			}
		}
		accountPg = database.UUIDToPgtype(aid)
	}

	var budgetNum pgtype.Numeric
	if err := budgetNum.Scan(fmt.Sprintf("%.2f", input.DailyBudget)); err != nil {
		return nil, ErrInvalidBudget
	}

	targetingJSON, _ := json.Marshal(input.Targeting)
	defaultMetrics := []byte(`{"spend":0,"impressions":0,"clicks":0,"leads":0}`)

	campID, err := uuid.NewV7()
	if err != nil {
		campID = uuid.New()
	}

	row, err := s.repo.Create(ctx, db.CreateCampaignParams{
		ID:                 database.UUIDToPgtype(campID),
		WorkspaceID:        database.UUIDToPgtype(workspaceID),
		Channel:            channel,
		ExternalCampaignID: database.TextToPgtype(""),
		CampaignName:       name,
		DailyBudget:        budgetNum,
		Status:             "draft",
		Objective:          objective,
		CreativeID:         creativePg,
		SocialAccountID:    accountPg,
		Targeting:          targetingJSON,
		Metrics:            defaultMetrics,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create campaign: %w", err)
	}

	if input.LaunchNow {
		return s.Launch(ctx, workspaceID, campID)
	}
	return mapCampaignDTO(row), nil
}

func (s *Service) Launch(ctx context.Context, workspaceID, campaignID uuid.UUID) (*CampaignDTO, error) {
	if s.launcher == nil {
		return nil, ErrAdsUnavailable
	}
	row, err := s.repo.GetByID(ctx, campaignID, workspaceID)
	if err != nil {
		return nil, err
	}
	if row.Status != "draft" && row.Status != "paused" {
		return nil, ErrInvalidTransition
	}

	var targeting ads.Targeting
	if len(row.Targeting) > 0 {
		_ = json.Unmarshal(row.Targeting, &targeting)
	}
	budget := numericToFloat(row.DailyBudget)
	accID, tok := s.resolveChannelCreds(ctx, workspaceID, row.SocialAccountID, row.Channel)

	extID, err := s.launcher.LaunchCampaign(ctx, ads.LaunchRequest{
		Channel:      row.Channel,
		Objective:    row.Objective,
		CampaignName: row.CampaignName,
		DailyBudget:  budget,
		AccountID:    accID,
		AccessToken:  tok,
		Targeting:    targeting,
	})
	if err != nil {
		return nil, err
	}

	updated, err := s.repo.UpdateLaunch(ctx, campaignID, workspaceID, extID, "active")
	if err != nil {
		return nil, err
	}
	return mapCampaignDTO(updated), nil
}

func (s *Service) Pause(ctx context.Context, workspaceID, campaignID uuid.UUID) (*CampaignDTO, error) {
	return s.changeStatus(ctx, workspaceID, campaignID, "active", "paused")
}

func (s *Service) Resume(ctx context.Context, workspaceID, campaignID uuid.UUID) (*CampaignDTO, error) {
	return s.changeStatus(ctx, workspaceID, campaignID, "paused", "active")
}

func (s *Service) Delete(ctx context.Context, workspaceID, campaignID uuid.UUID) error {
	rows, err := s.repo.Delete(ctx, campaignID, workspaceID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrCampaignNotFound
	}
	return nil
}

func (s *Service) changeStatus(ctx context.Context, workspaceID, campaignID uuid.UUID, requiredCurrent, nextStatus string) (*CampaignDTO, error) {
	row, err := s.repo.GetByID(ctx, campaignID, workspaceID)
	if err != nil {
		return nil, err
	}
	if row.Status != requiredCurrent {
		return nil, ErrInvalidTransition
	}
	if s.launcher != nil && row.ExternalCampaignID.Valid && row.ExternalCampaignID.String != "" {
		accID, tok := s.resolveChannelCreds(ctx, workspaceID, row.SocialAccountID, row.Channel)
		if err := s.launcher.SetCampaignStatus(ctx, ads.StatusRequest{
			Channel:            row.Channel,
			ExternalCampaignID: row.ExternalCampaignID.String,
			AccountID:          accID,
			AccessToken:        tok,
			Status:             nextStatus,
		}); err != nil {
			return nil, err
		}
	}
	updated, err := s.repo.UpdateStatus(ctx, campaignID, workspaceID, nextStatus)
	if err != nil {
		return nil, err
	}
	return mapCampaignDTO(updated), nil
}

func (s *Service) resolveChannelCreds(ctx context.Context, workspaceID uuid.UUID, accountPg pgtype.UUID, channel string) (string, string) {
	if s.connService != nil {
		var ptr *uuid.UUID
		if accountPg.Valid {
			a := database.PgtypeToUUID(accountPg)
			ptr = &a
		}
		if acc, tok, err := s.connService.ResolveDecryptedCredentials(ctx, workspaceID, ptr, connectionPlatformForChannel(channel)); err == nil {
			return acc, tok
		}
	}
	return "mock-ad-account", "mock-ad-token"
}

func connectionPlatformForChannel(channel string) string {
	switch channel {
	case "google":
		return "google_ads"
	case "whatsapp":
		return "whatsapp"
	default:
		return "meta"
	}
}

func normalizeObjective(channel, raw string) (string, bool) {
	obj := strings.ToLower(strings.TrimSpace(raw))
	switch channel {
	case "meta":
		if obj == "" {
			return "traffic", true
		}
		return obj, obj == "traffic" || obj == "lead_gen"
	case "google":
		if obj == "" {
			return "search", true
		}
		return obj, obj == "search" || obj == "pmax"
	case "whatsapp":
		if obj == "" {
			return "click_to_whatsapp", true
		}
		return obj, obj == "click_to_whatsapp"
	default:
		return "", false
	}
}

func numericToFloat(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f8, err := n.Float64Value()
	if err != nil || !f8.Valid {
		return 0
	}
	return f8.Float64
}

func mapCampaignDTO(row *db.Campaign) *CampaignDTO {
	var targeting ads.Targeting
	if len(row.Targeting) > 0 {
		_ = json.Unmarshal(row.Targeting, &targeting)
	}
	var metrics MetricsDTO
	if len(row.Metrics) > 0 {
		_ = json.Unmarshal(row.Metrics, &metrics)
	}
	creativeID := ""
	if row.CreativeID.Valid {
		creativeID = database.PgtypeToUUID(row.CreativeID).String()
	}
	socialID := ""
	if row.SocialAccountID.Valid {
		socialID = database.PgtypeToUUID(row.SocialAccountID).String()
	}
	createdAt := ""
	if row.CreatedAt.Valid {
		createdAt = row.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	updatedAt := ""
	if row.UpdatedAt.Valid {
		updatedAt = row.UpdatedAt.Time.UTC().Format(time.RFC3339)
	}

	return &CampaignDTO{
		ID:                 database.PgtypeToUUID(row.ID).String(),
		WorkspaceID:        database.PgtypeToUUID(row.WorkspaceID),
		Channel:            row.Channel,
		Objective:          row.Objective,
		ExternalCampaignID: row.ExternalCampaignID.String,
		CampaignName:       row.CampaignName,
		DailyBudget:        numericToFloat(row.DailyBudget),
		Status:             row.Status,
		CreativeID:         creativeID,
		SocialAccountID:    socialID,
		Targeting:          targeting,
		Metrics:            metrics,
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
	}
}
