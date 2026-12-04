package campaigns

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/creative"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ads"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type mockCampRepo struct {
	mu    sync.Mutex
	items map[uuid.UUID]db.Campaign
}

func newMockCampRepo() *mockCampRepo {
	return &mockCampRepo{items: make(map[uuid.UUID]db.Campaign)}
}

func (m *mockCampRepo) Create(_ context.Context, p db.CreateCampaignParams) (*db.Campaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := database.PgtypeToUUID(p.ID)
	row := db.Campaign{
		ID:                 p.ID,
		WorkspaceID:        p.WorkspaceID,
		Channel:            p.Channel,
		ExternalCampaignID: p.ExternalCampaignID,
		CampaignName:       p.CampaignName,
		DailyBudget:        p.DailyBudget,
		Status:             p.Status,
		Objective:          p.Objective,
		CreativeID:         p.CreativeID,
		SocialAccountID:    p.SocialAccountID,
		Targeting:          p.Targeting,
		Metrics:            p.Metrics,
		CreatedAt:          pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		UpdatedAt:          pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.items[id] = row
	return &row, nil
}

func (m *mockCampRepo) GetByID(_ context.Context, id, workspaceID uuid.UUID) (*db.Campaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrCampaignNotFound
	}
	return &row, nil
}

func (m *mockCampRepo) ListByWorkspace(_ context.Context, workspaceID uuid.UUID) ([]db.Campaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []db.Campaign
	for _, r := range m.items {
		if database.PgtypeToUUID(r.WorkspaceID) == workspaceID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *mockCampRepo) UpdateLaunch(_ context.Context, id, workspaceID uuid.UUID, externalID, status string) (*db.Campaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrCampaignNotFound
	}
	row.ExternalCampaignID = database.TextToPgtype(externalID)
	row.Status = status
	m.items[id] = row
	return &row, nil
}

func (m *mockCampRepo) UpdateStatus(_ context.Context, id, workspaceID uuid.UUID, status string) (*db.Campaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrCampaignNotFound
	}
	row.Status = status
	m.items[id] = row
	return &row, nil
}

func (m *mockCampRepo) Delete(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return 0, nil
	}
	delete(m.items, id)
	return 1, nil
}

type mockCreativeRepo struct {
	items map[uuid.UUID]db.Creative
}

func (m *mockCreativeRepo) Create(context.Context, db.CreateCreativeParams) (*db.Creative, error) {
	return nil, nil
}
func (m *mockCreativeRepo) GetByID(_ context.Context, id, wsID uuid.UUID) (*db.Creative, error) {
	c, ok := m.items[id]
	if !ok || database.PgtypeToUUID(c.WorkspaceID) != wsID {
		return nil, creative.ErrCreativeNotFound
	}
	return &c, nil
}
func (m *mockCreativeRepo) ListByWorkspace(context.Context, uuid.UUID, int32, int32) ([]db.Creative, error) {
	return nil, nil
}
func (m *mockCreativeRepo) UpdateStatusAndAssets(context.Context, db.UpdateCreativeStatusAndAssetsParams) (*db.Creative, error) {
	return nil, nil
}
func (m *mockCreativeRepo) Delete(context.Context, uuid.UUID, uuid.UUID) (int64, error) {
	return 0, nil
}
func (m *mockCreativeRepo) GetAIConfig(context.Context, uuid.UUID) (*db.WorkspaceAiConfig, error) {
	return nil, nil
}
func (m *mockCreativeRepo) UpsertAIConfig(context.Context, db.UpsertWorkspaceAIConfigParams) (*db.WorkspaceAiConfig, error) {
	return nil, nil
}
func (m *mockCreativeRepo) DeleteAIConfig(context.Context, uuid.UUID) error {
	return nil
}

func TestCampaignsService_CreateLaunchPauseResumeAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	ws1 := uuid.New()
	ws2 := uuid.New()
	crID := uuid.New()

	crRepo := &mockCreativeRepo{
		items: map[uuid.UUID]db.Creative{
			crID: {ID: database.UUIDToPgtype(crID), WorkspaceID: database.UUIDToPgtype(ws1), Status: "ready"},
		},
	}
	svc := NewService(newMockCampRepo(), crRepo, nil, &ads.MockLauncher{})

	// Cross-tenant creative reference must fail
	if _, err := svc.Create(ctx, ws2, CreateCampaignInput{
		Channel:      "meta",
		Objective:    "lead_gen",
		CampaignName: "Steal creative",
		DailyBudget:  50,
		CreativeID:   crID.String(),
	}); !errors.Is(err, ErrInvalidCreative) {
		t.Fatalf("expected ErrInvalidCreative, got %v", err)
	}

	// Create and launch WhatsApp campaign
	camp, err := svc.Create(ctx, ws1, CreateCampaignInput{
		Channel:      "whatsapp",
		Objective:    "click_to_whatsapp",
		CampaignName: "Diwali WhatsApp Funnel",
		DailyBudget:  35.50,
		CreativeID:   crID.String(),
		Targeting: ads.Targeting{
			Locations:        []string{"India"},
			AgeMin:           21,
			AgeMax:           45,
			WhatsAppGreeting: "Hi! Interested in the Diwali 25% off drop?",
		},
		LaunchNow: true,
	})
	if err != nil {
		t.Fatalf("Create+Launch failed: %v", err)
	}
	if camp.Status != "active" || camp.ExternalCampaignID == "" {
		t.Fatalf("expected active campaign with external ID, got %+v", camp)
	}

	cid, _ := uuid.Parse(camp.ID)
	paused, err := svc.Pause(ctx, ws1, cid)
	if err != nil || paused.Status != "paused" {
		t.Fatalf("Pause failed: %+v err=%v", paused, err)
	}

	resumed, err := svc.Resume(ctx, ws1, cid)
	if err != nil || resumed.Status != "active" {
		t.Fatalf("Resume failed: %+v err=%v", resumed, err)
	}

	// Cross-tenant pause/delete rejected
	if _, err := svc.Pause(ctx, ws2, cid); !errors.Is(err, ErrCampaignNotFound) {
		t.Fatalf("expected ErrCampaignNotFound for ws2 Pause, got %v", err)
	}
	if err := svc.Delete(ctx, ws2, cid); !errors.Is(err, ErrCampaignNotFound) {
		t.Fatalf("expected ErrCampaignNotFound for ws2 Delete, got %v", err)
	}
}
