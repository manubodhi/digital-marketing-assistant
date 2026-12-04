package creative

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ai"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/storage"
)

type mockCreativeRepo struct {
	mu      sync.Mutex
	items   map[uuid.UUID]db.Creative
	inUseID uuid.UUID
}

func newMockCreativeRepo() *mockCreativeRepo {
	return &mockCreativeRepo{items: make(map[uuid.UUID]db.Creative)}
}

func (m *mockCreativeRepo) Create(_ context.Context, p db.CreateCreativeParams) (*db.Creative, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := database.PgtypeToUUID(p.ID)
	row := db.Creative{
		ID:           p.ID,
		WorkspaceID:  p.WorkspaceID,
		Prompt:       p.Prompt,
		AspectRatio:  p.AspectRatio,
		MediaType:    p.MediaType,
		Preset:       p.Preset,
		ImageUrl:     p.ImageUrl,
		VideoUrl:     p.VideoUrl,
		ThumbnailUrl: p.ThumbnailUrl,
		CopyCaption:  p.CopyCaption,
		Tags:         p.Tags,
		CopyVariants: p.CopyVariants,
		Status:       p.Status,
		ErrorMessage: p.ErrorMessage,
		CreatedAt:    pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.items[id] = row
	return &row, nil
}

func (m *mockCreativeRepo) GetByID(_ context.Context, id, workspaceID uuid.UUID) (*db.Creative, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrCreativeNotFound
	}
	return &row, nil
}

func (m *mockCreativeRepo) ListByWorkspace(_ context.Context, workspaceID uuid.UUID, limit, offset int32) ([]db.Creative, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res []db.Creative
	for _, row := range m.items {
		if database.PgtypeToUUID(row.WorkspaceID) == workspaceID {
			res = append(res, row)
		}
	}
	if int(offset) >= len(res) {
		return []db.Creative{}, nil
	}
	end := int(offset + limit)
	if end > len(res) {
		end = len(res)
	}
	return res[offset:end], nil
}

func (m *mockCreativeRepo) UpdateStatusAndAssets(_ context.Context, p db.UpdateCreativeStatusAndAssetsParams) (*db.Creative, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := database.PgtypeToUUID(p.ID)
	wsID := database.PgtypeToUUID(p.WorkspaceID)
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != wsID {
		return nil, ErrCreativeNotFound
	}
	row.ImageUrl = p.ImageUrl
	row.VideoUrl = p.VideoUrl
	row.ThumbnailUrl = p.ThumbnailUrl
	row.CopyCaption = p.CopyCaption
	row.Tags = p.Tags
	row.CopyVariants = p.CopyVariants
	row.Status = p.Status
	row.ErrorMessage = p.ErrorMessage
	m.items[id] = row
	return &row, nil
}

func (m *mockCreativeRepo) Delete(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id == m.inUseID {
		return 0, ErrCreativeInUse
	}
	row, ok := m.items[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return 0, nil
	}
	delete(m.items, id)
	return 1, nil
}

type mockBrandRepo struct {
	kits map[uuid.UUID]*db.BrandKit
}

func (m *mockBrandRepo) GetByWorkspaceID(_ context.Context, wsID uuid.UUID) (*db.BrandKit, error) {
	return m.kits[wsID], nil
}

func (m *mockBrandRepo) Upsert(_ context.Context, id, wsID uuid.UUID, brandName, industry string, colorsJSON []byte, logoURL *string, brandVoice string, fontsJSON []byte) (*db.BrandKit, error) {
	return nil, nil
}

func (m *mockBrandRepo) UpdateLogo(_ context.Context, wsID uuid.UUID, logoURL string) error {
	return nil
}

type memStore struct {
	mu      sync.Mutex
	objects map[string][]byte
	baseURL string
}

func newMemStore(baseURL string) *memStore {
	return &memStore{objects: make(map[string][]byte), baseURL: baseURL}
}

func (s *memStore) Put(_ context.Context, key, _ string, data []byte) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), data...)
	return s.baseURL + "/" + key, nil
}

func (s *memStore) Get(_ context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.objects[key]
	if !ok {
		return nil, storage.ErrObjectNotFound
	}
	return b, nil
}

func (s *memStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

type failingReelRenderer struct{}

func (f failingReelRenderer) RenderReel(_ context.Context, _ ai.ReelRenderRequest) ([]byte, string, error) {
	return nil, "", errors.New("encoder offline")
}

func makeDummyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCreativeService_PosterGenerationWithBrandKitAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	ws1 := uuid.New()
	ws2 := uuid.New()

	repo := newMockCreativeRepo()
	store := newMemStore("http://localhost:8080/uploads")
	logoKey := "workspaces/" + ws1.String() + "/brand-kit/logo.png"
	_, _ = store.Put(ctx, logoKey, "image/png", makeDummyPNG(t))

	colsJSON, _ := json.Marshal(map[string]string{
		"primary":   "#2563eb",
		"secondary": "#0f172a",
		"accent":    "#f59e0b",
	})
	brandRepo := &mockBrandRepo{
		kits: map[uuid.UUID]*db.BrandKit{
			ws1: {
				WorkspaceID: database.UUIDToPgtype(ws1),
				BrandName:   "Solaris Tea",
				Industry:    "Beverages",
				BrandVoice:  "Bold",
				Colors:      colsJSON,
				LogoUrl:     database.TextToPgtype("http://localhost:8080/uploads/" + logoKey),
			},
			// Cross-tenant or external URL must be ignored by extractTenantObjectKey
			ws2: {
				WorkspaceID: database.UUIDToPgtype(ws2),
				BrandName:   "Attacker",
				LogoUrl:     database.TextToPgtype("http://169.254.169.254/latest/meta-data"),
			},
		},
	}

	svc := NewService(repo, brandRepo, store, ai.NewMockGenerator(), ai.NewPureGoReelRenderer(), "http://localhost:8080/uploads")

	created, err := svc.Generate(ctx, ws1, GenerateInput{
		Prompt:      "Diwali Festive Blend Launch with 20% off",
		AspectRatio: "4:5",
		MediaType:   "poster",
		Preset:      "diwali",
	})
	if err != nil {
		t.Fatalf("Generate poster failed: %v", err)
	}
	if created.Status != "ready" || created.MediaType != "poster" || created.AspectRatio != "4:5" {
		t.Fatalf("unexpected creative metadata: %+v", created)
	}
	if len(created.CopyVariants) != 3 {
		t.Fatalf("expected 3 copy variants, got %d", len(created.CopyVariants))
	}

	storedKey := "workspaces/" + ws1.String() + "/creatives/" + created.ID + ".png"
	pngBytes, err := store.Get(ctx, storedKey)
	if err != nil || len(pngBytes) == 0 {
		t.Fatalf("expected stored poster PNG at %s, err=%v", storedKey, err)
	}
	decoded, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil || decoded.Bounds().Dx() != 1080 || decoded.Bounds().Dy() != 1350 {
		t.Fatalf("expected 1080x1350 composited PNG, got %v err=%v", decoded, err)
	}

	// Tenant isolation: ws2 cannot fetch or delete ws1's creative
	cid, _ := uuid.Parse(created.ID)
	if _, err := svc.Get(ctx, ws2, cid); !errors.Is(err, ErrCreativeNotFound) {
		t.Fatalf("expected ErrCreativeNotFound for cross-tenant Get, got %v", err)
	}
	if err := svc.Delete(ctx, ws2, cid); !errors.Is(err, ErrCreativeNotFound) {
		t.Fatalf("expected ErrCreativeNotFound for cross-tenant Delete, got %v", err)
	}

	// SSRF guard: ws2 generating with metadata URL ignores external URL and still renders safely
	ws2Item, err := svc.Generate(ctx, ws2, GenerateInput{
		Prompt:      "Safe fallback poster",
		AspectRatio: "1:1",
	})
	if err != nil || ws2Item.Status != "ready" {
		t.Fatalf("expected ws2 fallback poster to succeed safely without SSRF, got %v err=%v", ws2Item, err)
	}
}

func TestCreativeService_AsyncReelLifecycle_AndValidation(t *testing.T) {
	ctx := context.Background()
	ws := uuid.New()
	repo := newMockCreativeRepo()
	store := newMemStore("http://localhost:8080/uploads")
	svc := NewService(repo, &mockBrandRepo{kits: map[uuid.UUID]*db.BrandKit{}}, store, ai.NewMockGenerator(), ai.NewPureGoReelRenderer(), "http://localhost:8080/uploads")

	// Validation checks
	if _, err := svc.Generate(ctx, ws, GenerateInput{Prompt: "   "}); !errors.Is(err, ErrPromptRequired) {
		t.Fatalf("expected ErrPromptRequired, got %v", err)
	}
	if _, err := svc.Generate(ctx, ws, GenerateInput{Prompt: "Hi", AspectRatio: "21:9"}); !errors.Is(err, ErrInvalidAspectRatio) {
		t.Fatalf("expected ErrInvalidAspectRatio, got %v", err)
	}

	// Async Reel returns generating immediately then transitions to ready
	queued, err := svc.Generate(ctx, ws, GenerateInput{
		Prompt:    "New Year Flash Countdown Reel",
		MediaType: "reel",
		Preset:    "new_year",
	})
	if err != nil {
		t.Fatalf("Generate reel failed: %v", err)
	}
	if queued.Status != "generating" || queued.AspectRatio != "9:16" {
		t.Fatalf("expected generating 9:16 reel immediately, got %+v", queued)
	}

	svc.WaitPendingJobs()

	cid, _ := uuid.Parse(queued.ID)
	completed, err := svc.Get(ctx, ws, cid)
	if err != nil {
		t.Fatalf("Get after async completion failed: %v", err)
	}
	if completed.Status != "ready" || completed.VideoURL == "" || completed.ThumbnailURL == "" {
		t.Fatalf("expected ready reel with videoUrl and thumbnailUrl, got %+v", completed)
	}

	// Failed renderer marks creative failed cleanly
	failSvc := NewService(repo, &mockBrandRepo{kits: map[uuid.UUID]*db.BrandKit{}}, store, ai.NewMockGenerator(), failingReelRenderer{}, "http://localhost:8080/uploads")
	failedJob, err := failSvc.Generate(ctx, ws, GenerateInput{Prompt: "Broken reel", MediaType: "reel"})
	if err != nil {
		t.Fatalf("expected initial queueing to succeed, got %v", err)
	}
	failSvc.WaitPendingJobs()
	fcid, _ := uuid.Parse(failedJob.ID)
	afterFail, _ := failSvc.Get(ctx, ws, fcid)
	if afterFail.Status != "failed" || afterFail.ErrorMessage == "" {
		t.Fatalf("expected failed status + error message, got %+v", afterFail)
	}

	// In-use creative returns ErrCreativeInUse (409)
	repo.inUseID = cid
	if err := svc.Delete(ctx, ws, cid); !errors.Is(err, ErrCreativeInUse) {
		t.Fatalf("expected ErrCreativeInUse, got %v", err)
	}
}
