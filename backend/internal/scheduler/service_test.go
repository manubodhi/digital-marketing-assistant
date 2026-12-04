package scheduler

import (
	"context"
	"crypto/sha256"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/connections"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/creative"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/social"
)

type mockSchedRepo struct {
	mu    sync.Mutex
	posts map[uuid.UUID]db.ScheduledPost
}

func newMockSchedRepo() *mockSchedRepo {
	return &mockSchedRepo{posts: make(map[uuid.UUID]db.ScheduledPost)}
}

func (m *mockSchedRepo) Create(_ context.Context, p db.CreateScheduledPostParams) (*db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := database.PgtypeToUUID(p.ID)
	row := db.ScheduledPost{
		ID:              p.ID,
		WorkspaceID:     p.WorkspaceID,
		CreativeID:      p.CreativeID,
		SocialAccountID: p.SocialAccountID,
		Platforms:       p.Platforms,
		ScheduledFor:    p.ScheduledFor,
		CaptionOverride: p.CaptionOverride,
		Status:          p.Status,
		CreatedAt:       pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}
	m.posts[id] = row
	return &row, nil
}

func (m *mockSchedRepo) GetByID(_ context.Context, id, workspaceID uuid.UUID) (*db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.posts[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrPostNotFound
	}
	return &row, nil
}

func (m *mockSchedRepo) ListByWorkspace(_ context.Context, workspaceID uuid.UUID) ([]db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []db.ScheduledPost
	for _, p := range m.posts {
		if database.PgtypeToUUID(p.WorkspaceID) == workspaceID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *mockSchedRepo) ListDue(_ context.Context, limit int32) ([]db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	var out []db.ScheduledPost
	for _, p := range m.posts {
		if p.Status == "scheduled" && !p.ScheduledFor.Time.After(now) {
			if !p.NextRetryAt.Valid || !p.NextRetryAt.Time.After(now) {
				out = append(out, p)
				if int32(len(out)) >= limit {
					break
				}
			}
		}
	}
	return out, nil
}

func (m *mockSchedRepo) UpdateSchedule(_ context.Context, p db.UpdateScheduledPostScheduleParams) (*db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := database.PgtypeToUUID(p.ID)
	wsID := database.PgtypeToUUID(p.WorkspaceID)
	row, ok := m.posts[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != wsID || row.Status != "scheduled" {
		return nil, ErrPostNotEditable
	}
	row.ScheduledFor = p.ScheduledFor
	row.CaptionOverride = p.CaptionOverride
	row.Platforms = p.Platforms
	m.posts[id] = row
	return &row, nil
}

func (m *mockSchedRepo) MarkPublishing(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.posts[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID || row.Status != "scheduled" {
		return 0, nil
	}
	row.Status = "publishing"
	m.posts[id] = row
	return 1, nil
}

func (m *mockSchedRepo) MarkPublished(_ context.Context, id, workspaceID uuid.UUID, externalPostID string) (*db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.posts[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrPostNotFound
	}
	row.Status = "published"
	row.ExternalPostID = database.TextToPgtype(externalPostID)
	row.PublishedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.posts[id] = row
	return &row, nil
}

func (m *mockSchedRepo) MarkRetryOrFailed(_ context.Context, id, workspaceID uuid.UUID, status string, retryCount int32, nextRetryAt pgtype.Timestamptz, errorLog string) (*db.ScheduledPost, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.posts[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return nil, ErrPostNotFound
	}
	row.Status = status
	row.RetryCount = retryCount
	row.NextRetryAt = nextRetryAt
	row.ErrorLog = database.TextToPgtype(errorLog)
	m.posts[id] = row
	return &row, nil
}

func (m *mockSchedRepo) Delete(_ context.Context, id, workspaceID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.posts[id]
	if !ok || database.PgtypeToUUID(row.WorkspaceID) != workspaceID {
		return 0, nil
	}
	delete(m.posts, id)
	return 1, nil
}

type mockCreativeLookup struct {
	items map[uuid.UUID]db.Creative
}

func (m *mockCreativeLookup) Create(context.Context, db.CreateCreativeParams) (*db.Creative, error) {
	return nil, nil
}
func (m *mockCreativeLookup) GetByID(_ context.Context, id, workspaceID uuid.UUID) (*db.Creative, error) {
	c, ok := m.items[id]
	if !ok || database.PgtypeToUUID(c.WorkspaceID) != workspaceID {
		return nil, creative.ErrCreativeNotFound
	}
	return &c, nil
}
func (m *mockCreativeLookup) ListByWorkspace(context.Context, uuid.UUID, int32, int32) ([]db.Creative, error) {
	return nil, nil
}
func (m *mockCreativeLookup) UpdateStatusAndAssets(context.Context, db.UpdateCreativeStatusAndAssetsParams) (*db.Creative, error) {
	return nil, nil
}
func (m *mockCreativeLookup) Delete(context.Context, uuid.UUID, uuid.UUID) (int64, error) {
	return 0, nil
}
func (m *mockCreativeLookup) GetAIConfig(context.Context, uuid.UUID) (*db.WorkspaceAiConfig, error) {
	return nil, nil
}
func (m *mockCreativeLookup) UpsertAIConfig(context.Context, db.UpsertWorkspaceAIConfigParams) (*db.WorkspaceAiConfig, error) {
	return nil, nil
}
func (m *mockCreativeLookup) DeleteAIConfig(context.Context, uuid.UUID) error {
	return nil
}

type mockConnLookup struct {
	items map[uuid.UUID]db.SocialAccount
}

func (m *mockConnLookup) ListByWorkspace(context.Context, uuid.UUID) ([]db.SocialAccount, error) {
	return nil, nil
}
func (m *mockConnLookup) GetByID(_ context.Context, id, workspaceID uuid.UUID) (*db.SocialAccount, error) {
	c, ok := m.items[id]
	if !ok || database.PgtypeToUUID(c.WorkspaceID) != workspaceID {
		return nil, connections.ErrConnectionNotFound
	}
	return &c, nil
}
func (m *mockConnLookup) GetByWorkspacePlatform(context.Context, uuid.UUID, string) (*db.SocialAccount, error) {
	return nil, connections.ErrConnectionNotFound
}
func (m *mockConnLookup) Upsert(_ context.Context, p db.UpsertSocialAccountParams) (*db.SocialAccount, error) {
	row := db.SocialAccount{ID: p.ID, WorkspaceID: p.WorkspaceID, Platform: p.Platform, AccountID: p.AccountID, AccountName: p.AccountName, AccessTokenEnc: p.AccessTokenEnc}
	m.items[database.PgtypeToUUID(p.ID)] = row
	return &row, nil
}
func (m *mockConnLookup) RefreshToken(context.Context, uuid.UUID, uuid.UUID, string, string, pgtype.Timestamptz) (*db.SocialAccount, error) {
	return nil, nil
}
func (m *mockConnLookup) Delete(context.Context, uuid.UUID, uuid.UUID) (int64, error) { return 0, nil }

func TestSchedulerService_SchedulePublishWorkerAndRetryBackoff(t *testing.T) {
	ctx := context.Background()
	ws1 := uuid.New()
	ws2 := uuid.New()
	crID := uuid.New()

	creativeRepo := &mockCreativeLookup{
		items: map[uuid.UUID]db.Creative{
			crID: {
				ID:          database.UUIDToPgtype(crID),
				WorkspaceID: database.UUIDToPgtype(ws1),
				Status:      "ready",
				MediaType:   "poster",
				ImageUrl:    "https://cdn.example.com/poster.png",
				CopyCaption: database.TextToPgtype("Diwali Poster Caption"),
			},
		},
	}

	key := sha256.Sum256([]byte("test-key-32-bytes-long-enough!!!"))
	connSvc := connections.NewService(&mockConnLookup{items: map[uuid.UUID]db.SocialAccount{}}, key)
	schedRepo := newMockSchedRepo()
	svc := NewService(schedRepo, creativeRepo, connSvc, &social.MockPublisher{})

	// Cross-tenant creative reference must fail
	if _, err := svc.Schedule(ctx, ws2, ScheduleInput{
		CreativeID:   crID.String(),
		Platforms:    []string{"instagram"},
		ScheduledFor: time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
	}); !errors.Is(err, ErrInvalidCreativeID) {
		t.Fatalf("expected ErrInvalidCreativeID for cross-tenant creative, got %v", err)
	}

	// Schedule due post -> RunDueOnce publishes cleanly
	dueTime := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	scheduled, err := svc.Schedule(ctx, ws1, ScheduleInput{
		CreativeID:   crID.String(),
		Platforms:    []string{"instagram"},
		ScheduledFor: dueTime,
	})
	if err != nil || scheduled.Status != "scheduled" {
		t.Fatalf("Schedule failed: %+v err=%v", scheduled, err)
	}

	if err := svc.RunDueOnce(ctx); err != nil {
		t.Fatalf("RunDueOnce failed: %v", err)
	}
	pid, _ := uuid.Parse(scheduled.ID)
	afterPublish := schedRepo.posts[pid]
	if afterPublish.Status != "published" || afterPublish.ExternalPostID.String == "" {
		t.Fatalf("expected published status + external ID, got %+v", afterPublish)
	}

	// Retry backoff -> failed after 3rd failure
	failSvc := NewService(schedRepo, creativeRepo, connSvc, &social.MockPublisher{FailWith: errors.New("graph timeout")})
	retryPost, err := failSvc.Schedule(ctx, ws1, ScheduleInput{
		CreativeID:   crID.String(),
		Platforms:    []string{"meta"},
		ScheduledFor: dueTime,
	})
	if err != nil {
		t.Fatal(err)
	}
	rpid, _ := uuid.Parse(retryPost.ID)
	res1, _ := failSvc.PublishNow(ctx, ws1, rpid)
	if res1.Status != "scheduled" || res1.RetryCount != 1 || res1.NextRetryAt == "" {
		t.Fatalf("expected retry 1 with nextRetryAt, got %+v", res1)
	}

	// Simulate reaching 3rd attempt
	row := schedRepo.posts[rpid]
	row.RetryCount = 2
	schedRepo.posts[rpid] = row
	res3, _ := failSvc.PublishNow(ctx, ws1, rpid)
	if res3.Status != "failed" || res3.RetryCount != 3 || res3.ErrorLog == "" {
		t.Fatalf("expected terminal failed status on 3rd attempt, got %+v", res3)
	}
}
