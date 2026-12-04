package connections

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type mockConnRepo struct {
	mu    sync.Mutex
	items map[uuid.UUID]db.SocialAccount
}

func newMockConnRepo() *mockConnRepo {
	return &mockConnRepo{items: make(map[uuid.UUID]db.SocialAccount)}
}

func (m *mockConnRepo) ListByWorkspace(_ context.Context, workspaceID uuid.UUID) ([]db.SocialAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []db.SocialAccount
	for _, item := range m.items {
		if database.PgtypeToUUID(item.WorkspaceID) == workspaceID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (m *mockConnRepo) GetByID(_ context.Context, id, workspaceID uuid.UUID) (*db.SocialAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || database.PgtypeToUUID(item.WorkspaceID) != workspaceID {
		return nil, ErrConnectionNotFound
	}
	return &item, nil
}

func (m *mockConnRepo) GetByWorkspacePlatform(_ context.Context, workspaceID uuid.UUID, platform string) (*db.SocialAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, item := range m.items {
		if database.PgtypeToUUID(item.WorkspaceID) == workspaceID && item.Platform == platform {
			copyItem := item
			return &copyItem, nil
		}
	}
	return nil, ErrConnectionNotFound
}

func (m *mockConnRepo) Upsert(_ context.Context, p db.UpsertSocialAccountParams) (*db.SocialAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := database.PgtypeToUUID(p.ID)
	row := db.SocialAccount{
		ID:              p.ID,
		WorkspaceID:     p.WorkspaceID,
		Platform:        p.Platform,
		AccountID:       p.AccountID,
		AccountName:     p.AccountName,
		AccessTokenEnc:  p.AccessTokenEnc,
		RefreshTokenEnc: p.RefreshTokenEnc,
		TokenExpiresAt:  p.TokenExpiresAt,
		Status:          p.Status,
		ConnectedAt:     pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		LastRefreshedAt: pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.items[id] = row
	return &row, nil
}

func (m *mockConnRepo) RefreshToken(_ context.Context, id, workspaceID uuid.UUID, accessEnc, refreshEnc string, expiresAt pgtype.Timestamptz) (*db.SocialAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || database.PgtypeToUUID(item.WorkspaceID) != workspaceID {
		return nil, ErrConnectionNotFound
	}
	item.AccessTokenEnc = accessEnc
	if refreshEnc != "" {
		item.RefreshTokenEnc = database.TextToPgtype(refreshEnc)
	}
	item.TokenExpiresAt = expiresAt
	item.Status = "connected"
	item.LastRefreshedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.items[id] = item
	return &item, nil
}

func (m *mockConnRepo) Delete(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || database.PgtypeToUUID(item.WorkspaceID) != workspaceID {
		return 0, nil
	}
	delete(m.items, id)
	return 1, nil
}

func TestConnectionsService_EncryptionHealthRefreshAndIsolation(t *testing.T) {
	ctx := context.Background()
	ws1 := uuid.New()
	ws2 := uuid.New()
	key := sha256.Sum256([]byte("test-social-encryption-key-32-bytes!"))
	repo := newMockConnRepo()
	svc := NewService(repo, key)

	// Connect expiring-soon Instagram account (3 days)
	expDays := 3
	acc, err := svc.Connect(ctx, ws1, ConnectInput{
		Platform:      "instagram",
		AccountID:     "ig-biz-9001",
		AccountName:   "@solaris_tea",
		AccessToken:   "EAA-live-secret-token-value",
		ExpiresInDays: &expDays,
	})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if acc.HealthStatus != "expiring_soon" {
		t.Fatalf("expected expiring_soon health status, got %s", acc.HealthStatus)
	}

	// Stored ciphertext must not contain plaintext token
	cid, _ := uuid.Parse(acc.ID)
	stored := repo.items[cid]
	if strings.Contains(stored.AccessTokenEnc, "EAA-live-secret-token-value") {
		t.Fatalf("access token stored unencrypted!")
	}

	// Internal credential resolver decrypts accurately
	extID, plainTok, err := svc.ResolveDecryptedCredentials(ctx, ws1, &cid, "instagram")
	if err != nil || extID != "ig-biz-9001" || plainTok != "EAA-live-secret-token-value" {
		t.Fatalf("ResolveDecryptedCredentials failed: extID=%s err=%v", extID, err)
	}

	// Refresh to 60 days -> healthy
	healthyDays := 60
	refreshed, err := svc.Refresh(ctx, ws1, cid, RefreshInput{
		AccessToken:   "EAA-refreshed-token-value",
		ExpiresInDays: &healthyDays,
	})
	if err != nil || refreshed.HealthStatus != "healthy" {
		t.Fatalf("Refresh failed: %+v err=%v", refreshed, err)
	}

	// Tenant isolation: ws2 cannot refresh, resolve, or disconnect ws1's connection
	if _, _, err := svc.ResolveDecryptedCredentials(ctx, ws2, &cid, "instagram"); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("expected cross-tenant ErrConnectionNotFound, got %v", err)
	}
	if err := svc.Disconnect(ctx, ws2, cid); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("expected cross-tenant Disconnect ErrConnectionNotFound, got %v", err)
	}

	if err := svc.Disconnect(ctx, ws1, cid); err != nil {
		t.Fatalf("Disconnect failed: %v", err)
	}
}
