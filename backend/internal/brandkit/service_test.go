package brandkit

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
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/storage"
)

type mockStore struct {
	lastKey string
	lastCT  string
}

func (m *mockStore) Put(_ context.Context, key, contentType string, _ []byte) (string, error) {
	m.lastKey = key
	m.lastCT = contentType
	return "https://cdn.example.com/" + key, nil
}

func (m *mockStore) Get(_ context.Context, _ string) ([]byte, error) {
	return nil, storage.ErrObjectNotFound
}

func (m *mockStore) Delete(_ context.Context, _ string) error {
	return nil
}

type mockBrandKitRepo struct {
	kits map[uuid.UUID]*db.BrandKit
}

func newMockBrandKitRepo() *mockBrandKitRepo {
	return &mockBrandKitRepo{kits: make(map[uuid.UUID]*db.BrandKit)}
}

func (m *mockBrandKitRepo) GetByWorkspaceID(_ context.Context, workspaceID uuid.UUID) (*db.BrandKit, error) {
	k, ok := m.kits[workspaceID]
	if !ok {
		return nil, nil
	}
	return k, nil
}

func (m *mockBrandKitRepo) Upsert(
	_ context.Context,
	id, workspaceID uuid.UUID,
	brandName, industry string,
	colorsJSON []byte,
	logoURL *string,
	brandVoice string,
	fontsJSON []byte,
) (*db.BrandKit, error) {
	existing := m.kits[workspaceID]
	resolvedLogo := database.TextToPgtype("")
	if logoURL != nil {
		resolvedLogo = database.TextToPgtype(*logoURL)
	} else if existing != nil {
		resolvedLogo = existing.LogoUrl
	}

	kit := &db.BrandKit{
		ID:          database.UUIDToPgtype(id),
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		BrandName:   brandName,
		Industry:    industry,
		Colors:      colorsJSON,
		LogoUrl:     resolvedLogo,
		BrandVoice:  brandVoice,
		Fonts:       fontsJSON,
		CreatedAt:   pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		UpdatedAt:   pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.kits[workspaceID] = kit
	return kit, nil
}

func (m *mockBrandKitRepo) UpdateLogo(_ context.Context, workspaceID uuid.UUID, logoURL string) error {
	if existing, ok := m.kits[workspaceID]; ok {
		existing.LogoUrl = database.TextToPgtype(logoURL)
	}
	return nil
}

func TestBrandKitService_GetDefaultAndUpsertValidation(t *testing.T) {
	repo := newMockBrandKitRepo()
	store := &mockStore{}
	svc := NewService(repo, store, 5*1024*1024)
	ctx := context.Background()
	wsID, _ := uuid.NewV7()

	// 1. Default unconfigured workspace returns safe template
	initial, err := svc.Get(ctx, wsID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if initial.IsConfigured || initial.Colors.Primary != "#6366f1" || initial.Fonts.Heading != "Inter" {
		t.Fatalf("unexpected default brand kit: %+v", initial)
	}

	// 2. Rejects empty brand name, invalid hex color, and javascript logo URL
	if _, err := svc.Upsert(ctx, wsID, UpsertInput{BrandName: "   "}); !errors.Is(err, ErrBrandNameRequired) {
		t.Fatalf("expected ErrBrandNameRequired, got %v", err)
	}
	if _, err := svc.Upsert(ctx, wsID, UpsertInput{
		BrandName: "Acme",
		Colors:    ColorsDTO{Primary: "red"},
	}); !errors.Is(err, ErrInvalidHexColor) {
		t.Fatalf("expected ErrInvalidHexColor, got %v", err)
	}
	badLogo := "javascript:alert(1)"
	if _, err := svc.Upsert(ctx, wsID, UpsertInput{
		BrandName: "Acme",
		LogoURL:   &badLogo,
	}); !errors.Is(err, ErrInvalidLogoURL) {
		t.Fatalf("expected ErrInvalidLogoURL, got %v", err)
	}

	// 3. Valid Upsert persists cleanly and preserves tenant boundary
	logo := "https://cdn.example.com/logo.png"
	saved, err := svc.Upsert(ctx, wsID, UpsertInput{
		BrandName:  "Acme Studio",
		Industry:   "Retail",
		Colors:     ColorsDTO{Primary: "#112233", Secondary: "#445566", Accent: "#ff9900"},
		LogoURL:    &logo,
		BrandVoice: "Bold",
		Fonts:      FontsDTO{Heading: "Outfit", Body: "Inter"},
	})
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	if !saved.IsConfigured || saved.BrandName != "Acme Studio" || saved.Colors.Primary != "#112233" || saved.LogoURL != logo {
		t.Fatalf("unexpected saved brand kit: %+v", saved)
	}

	// Other workspace remains unconfigured (tenant isolation)
	otherWS, _ := uuid.NewV7()
	otherKit, _ := svc.Get(ctx, otherWS)
	if otherKit.IsConfigured {
		t.Fatalf("expected other workspace to stay unconfigured")
	}
}

func TestBrandKitService_UploadLogo_TenantScopedAndValidated(t *testing.T) {
	repo := newMockBrandKitRepo()
	store := &mockStore{}
	svc := NewService(repo, store, 5*1024*1024)
	ctx := context.Background()
	wsID, _ := uuid.NewV7()

	// Seed BrandKit row first
	_, err := svc.Upsert(ctx, wsID, UpsertInput{BrandName: "Acme"})
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	// Reject SVG XSS upload
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if _, err := svc.UploadLogo(ctx, wsID, svg); !errors.Is(err, storage.ErrUnsupportedMedia) {
		t.Fatalf("expected ErrUnsupportedMedia for SVG, got %v", err)
	}

	// Accept valid PNG magic bytes and scope key to workspaceID
	pngBytes := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 24)...)
	res, err := svc.UploadLogo(ctx, wsID, pngBytes)
	if err != nil {
		t.Fatalf("UploadLogo failed: %v", err)
	}
	if !strings.Contains(store.lastKey, "workspaces/"+wsID.String()+"/brand-kit/logo-") || store.lastCT != "image/png" {
		t.Fatalf("unexpected storage key/contentType: key=%s ct=%s", store.lastKey, store.lastCT)
	}

	kit, _ := svc.Get(ctx, wsID)
	if kit.LogoURL != res.LogoURL {
		t.Fatalf("expected brand kit logoUrl %q to sync, got %q", res.LogoURL, kit.LogoURL)
	}
}
