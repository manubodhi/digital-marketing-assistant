package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/connections"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/creative"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/social"
)

var (
	ErrInvalidCreativeID     = errors.New("valid workspace creativeId is required")
	ErrCreativeNotReady      = errors.New("creative must be ready before scheduling")
	ErrInvalidPlatforms      = errors.New("at least one valid platform (meta, instagram, whatsapp) is required")
	ErrInvalidScheduledTime  = errors.New("scheduledFor must be a valid RFC3339 timestamp")
	ErrInvalidSocialAccount  = errors.New("social account not found in workspace")
	ErrPostNotFound          = errors.New("scheduled post not found in workspace")
	ErrPostNotEditable       = errors.New("scheduled post cannot be edited in its current status")
	ErrPublisherUnavailable  = errors.New("social publisher is disabled or unavailable")
)

const maxPublishRetries = 3

type ScheduledPostDTO struct {
	ID              string    `json:"id"`
	WorkspaceID     uuid.UUID `json:"workspaceId"`
	CreativeID      string    `json:"creativeId"`
	SocialAccountID string    `json:"socialAccountId,omitempty"`
	Platforms       []string  `json:"platforms"`
	ScheduledFor    string    `json:"scheduledFor"`
	CaptionOverride string    `json:"captionOverride,omitempty"`
	ExternalPostID  string    `json:"externalPostId,omitempty"`
	RetryCount      int32     `json:"retryCount"`
	NextRetryAt     string    `json:"nextRetryAt,omitempty"`
	Status          string    `json:"status"`
	PublishedAt     string    `json:"publishedAt,omitempty"`
	ErrorLog        string    `json:"errorLog,omitempty"`
	CreatedAt       string    `json:"createdAt"`
}

type ScheduleInput struct {
	CreativeID      string   `json:"creativeId"`
	SocialAccountID string   `json:"socialAccountId"`
	Platforms       []string `json:"platforms"`
	ScheduledFor    string   `json:"scheduledFor"`
	CaptionOverride string   `json:"captionOverride"`
}

type UpdateScheduleInput struct {
	Platforms       []string `json:"platforms"`
	ScheduledFor    string   `json:"scheduledFor"`
	CaptionOverride string   `json:"captionOverride"`
}

type Service struct {
	repo         Repository
	creativeRepo creative.Repository
	connService  *connections.Service
	publisher    social.Publisher
	nowFn        func() time.Time
}

func NewService(
	repo Repository,
	creativeRepo creative.Repository,
	connService *connections.Service,
	publisher social.Publisher,
) *Service {
	return &Service{
		repo:         repo,
		creativeRepo: creativeRepo,
		connService:  connService,
		publisher:    publisher,
		nowFn:        func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) List(ctx context.Context, workspaceID uuid.UUID) ([]ScheduledPostDTO, error) {
	rows, err := s.repo.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list scheduled posts: %w", err)
	}
	out := make([]ScheduledPostDTO, 0, len(rows))
	for i := range rows {
		out = append(out, *mapScheduledPostDTO(&rows[i]))
	}
	return out, nil
}

func (s *Service) Schedule(ctx context.Context, workspaceID uuid.UUID, input ScheduleInput) (*ScheduledPostDTO, error) {
	creativeID, err := uuid.Parse(strings.TrimSpace(input.CreativeID))
	if err != nil {
		return nil, ErrInvalidCreativeID
	}

	cr, err := s.creativeRepo.GetByID(ctx, creativeID, workspaceID)
	if err != nil {
		return nil, ErrInvalidCreativeID
	}
	if cr.Status != "ready" {
		return nil, ErrCreativeNotReady
	}

	platforms, err := normalizePlatforms(input.Platforms)
	if err != nil {
		return nil, err
	}

	scheduledAt, err := time.Parse(time.RFC3339, strings.TrimSpace(input.ScheduledFor))
	if err != nil {
		return nil, ErrInvalidScheduledTime
	}

	var socialAccountPg pgtype.UUID
	if rawAcc := strings.TrimSpace(input.SocialAccountID); rawAcc != "" {
		accID, err := uuid.Parse(rawAcc)
		if err != nil {
			return nil, ErrInvalidSocialAccount
		}
		if s.connService != nil {
			if _, _, err := s.connService.ResolveDecryptedCredentials(ctx, workspaceID, &accID, platforms[0]); err != nil {
				return nil, ErrInvalidSocialAccount
			}
		}
		socialAccountPg = database.UUIDToPgtype(accID)
	}

	postID, err := uuid.NewV7()
	if err != nil {
		postID = uuid.New()
	}

	row, err := s.repo.Create(ctx, db.CreateScheduledPostParams{
		ID:              database.UUIDToPgtype(postID),
		WorkspaceID:     database.UUIDToPgtype(workspaceID),
		CreativeID:      database.UUIDToPgtype(creativeID),
		SocialAccountID: socialAccountPg,
		Platforms:       platforms,
		ScheduledFor:    pgtype.Timestamptz{Time: scheduledAt.UTC(), Valid: true},
		CaptionOverride: database.TextToPgtype(strings.TrimSpace(input.CaptionOverride)),
		Status:          "scheduled",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to schedule post: %w", err)
	}
	return mapScheduledPostDTO(row), nil
}

func (s *Service) UpdateSchedule(ctx context.Context, workspaceID, postID uuid.UUID, input UpdateScheduleInput) (*ScheduledPostDTO, error) {
	existing, err := s.repo.GetByID(ctx, postID, workspaceID)
	if err != nil {
		return nil, err
	}
	if existing.Status != "scheduled" {
		return nil, ErrPostNotEditable
	}

	platforms := existing.Platforms
	if len(input.Platforms) > 0 {
		platforms, err = normalizePlatforms(input.Platforms)
		if err != nil {
			return nil, err
		}
	}

	scheduledAt := existing.ScheduledFor.Time
	if strings.TrimSpace(input.ScheduledFor) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(input.ScheduledFor))
		if err != nil {
			return nil, ErrInvalidScheduledTime
		}
		scheduledAt = parsed.UTC()
	}

	caption := existing.CaptionOverride
	if input.CaptionOverride != "" {
		caption = database.TextToPgtype(strings.TrimSpace(input.CaptionOverride))
	}

	row, err := s.repo.UpdateSchedule(ctx, db.UpdateScheduledPostScheduleParams{
		ID:              database.UUIDToPgtype(postID),
		WorkspaceID:     database.UUIDToPgtype(workspaceID),
		ScheduledFor:    pgtype.Timestamptz{Time: scheduledAt, Valid: true},
		CaptionOverride: caption,
		Platforms:       platforms,
	})
	if err != nil {
		return nil, err
	}
	return mapScheduledPostDTO(row), nil
}

func (s *Service) PublishNow(ctx context.Context, workspaceID, postID uuid.UUID) (*ScheduledPostDTO, error) {
	if s.publisher == nil {
		return nil, ErrPublisherUnavailable
	}
	row, err := s.repo.GetByID(ctx, postID, workspaceID)
	if err != nil {
		return nil, err
	}
	if row.Status != "scheduled" {
		return nil, ErrPostNotEditable
	}
	return s.executePublish(ctx, row)
}

func (s *Service) Delete(ctx context.Context, workspaceID, postID uuid.UUID) error {
	rows, err := s.repo.Delete(ctx, postID, workspaceID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrPostNotFound
	}
	return nil
}

// StartWorker runs the background social publishing loop until ctx is canceled.
func (s *Service) StartWorker(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 15 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.RunDueOnce(ctx); err != nil {
				log.Printf("scheduler worker tick error: %v", err)
			}
		}
	}
}

func (s *Service) RunDueOnce(ctx context.Context) error {
	if s.publisher == nil {
		return nil
	}
	due, err := s.repo.ListDue(ctx, 20)
	if err != nil {
		return err
	}
	for i := range due {
		if _, err := s.executePublish(ctx, &due[i]); err != nil {
			log.Printf("scheduler post %s publish attempt error: %v", database.PgtypeToUUID(due[i].ID), err)
		}
	}
	return nil
}

func (s *Service) executePublish(ctx context.Context, row *db.ScheduledPost) (*ScheduledPostDTO, error) {
	postID := database.PgtypeToUUID(row.ID)
	wsID := database.PgtypeToUUID(row.WorkspaceID)

	claimed, err := s.repo.MarkPublishing(ctx, postID, wsID)
	if err != nil {
		return nil, err
	}
	if claimed == 0 {
		return nil, ErrPostNotEditable
	}

	creativeID := database.PgtypeToUUID(row.CreativeID)
	cr, err := s.creativeRepo.GetByID(ctx, creativeID, wsID)
	if err != nil {
		return s.handlePublishFailure(ctx, row, fmt.Errorf("creative missing: %w", err))
	}

	platform := "meta"
	if len(row.Platforms) > 0 {
		platform = row.Platforms[0]
	}

	var connPtr *uuid.UUID
	if row.SocialAccountID.Valid {
		c := database.PgtypeToUUID(row.SocialAccountID)
		connPtr = &c
	}

	accountID := "default-mock-account"
	accessToken := "mock-token"
	if s.connService != nil {
		if resolvedAcc, resolvedTok, credErr := s.connService.ResolveDecryptedCredentials(ctx, wsID, connPtr, platform); credErr == nil {
			accountID = resolvedAcc
			accessToken = resolvedTok
		} else if connPtr != nil {
			return s.handlePublishFailure(ctx, row, credErr)
		}
	}

	caption := cr.CopyCaption.String
	if row.CaptionOverride.Valid && strings.TrimSpace(row.CaptionOverride.String) != "" {
		caption = row.CaptionOverride.String
	}

	externalID, err := s.publisher.Publish(ctx, social.PublishRequest{
		Platform:    platform,
		AccountID:   accountID,
		AccessToken: accessToken,
		Caption:     caption,
		MediaType:   cr.MediaType,
		ImageURL:    cr.ImageUrl,
		VideoURL:    cr.VideoUrl.String,
	})
	if err != nil {
		return s.handlePublishFailure(ctx, row, err)
	}

	updated, err := s.repo.MarkPublished(ctx, postID, wsID, externalID)
	if err != nil {
		return nil, err
	}
	return mapScheduledPostDTO(updated), nil
}

func (s *Service) handlePublishFailure(ctx context.Context, row *db.ScheduledPost, cause error) (*ScheduledPostDTO, error) {
	postID := database.PgtypeToUUID(row.ID)
	wsID := database.PgtypeToUUID(row.WorkspaceID)
	nextRetryCount := row.RetryCount + 1

	errMsg := cause.Error()
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}

	status := "scheduled"
	var nextRetryPg pgtype.Timestamptz
	if nextRetryCount >= maxPublishRetries {
		status = "failed"
	} else {
		backoff := time.Duration(1<<uint(nextRetryCount)) * time.Minute
		nextRetryPg = pgtype.Timestamptz{Time: s.nowFn().Add(backoff), Valid: true}
	}

	updated, err := s.repo.MarkRetryOrFailed(ctx, postID, wsID, status, nextRetryCount, nextRetryPg, errMsg)
	if err != nil {
		return nil, err
	}
	return mapScheduledPostDTO(updated), nil
}

func normalizePlatforms(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, ErrInvalidPlatforms
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		norm := strings.ToLower(strings.TrimSpace(p))
		switch norm {
		case "meta", "instagram", "whatsapp":
			if !seen[norm] {
				seen[norm] = true
				out = append(out, norm)
			}
		default:
			return nil, ErrInvalidPlatforms
		}
	}
	if len(out) == 0 {
		return nil, ErrInvalidPlatforms
	}
	return out, nil
}

func mapScheduledPostDTO(row *db.ScheduledPost) *ScheduledPostDTO {
	socialID := ""
	if row.SocialAccountID.Valid {
		socialID = database.PgtypeToUUID(row.SocialAccountID).String()
	}
	scheduledStr := ""
	if row.ScheduledFor.Valid {
		scheduledStr = row.ScheduledFor.Time.UTC().Format(time.RFC3339)
	}
	nextRetryStr := ""
	if row.NextRetryAt.Valid {
		nextRetryStr = row.NextRetryAt.Time.UTC().Format(time.RFC3339)
	}
	publishedStr := ""
	if row.PublishedAt.Valid {
		publishedStr = row.PublishedAt.Time.UTC().Format(time.RFC3339)
	}
	createdStr := ""
	if row.CreatedAt.Valid {
		createdStr = row.CreatedAt.Time.UTC().Format(time.RFC3339)
	}
	platforms := row.Platforms
	if platforms == nil {
		platforms = []string{}
	}

	return &ScheduledPostDTO{
		ID:              database.PgtypeToUUID(row.ID).String(),
		WorkspaceID:     database.PgtypeToUUID(row.WorkspaceID),
		CreativeID:      database.PgtypeToUUID(row.CreativeID).String(),
		SocialAccountID: socialID,
		Platforms:       platforms,
		ScheduledFor:    scheduledStr,
		CaptionOverride: row.CaptionOverride.String,
		ExternalPostID:  row.ExternalPostID.String,
		RetryCount:      row.RetryCount,
		NextRetryAt:     nextRetryStr,
		Status:          row.Status,
		PublishedAt:     publishedStr,
		ErrorLog:        row.ErrorLog.String,
		CreatedAt:       createdStr,
	}
}
