package connections

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/crypto"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

var (
	ErrInvalidPlatform    = errors.New("platform must be meta, instagram, google_ads, or whatsapp")
	ErrAccountIDRequired  = errors.New("accountId and accountName are required")
	ErrInvalidAccessToken = errors.New("accessToken must be at least 8 characters")
	ErrConnectionNotFound = errors.New("connected account not found in workspace")
)

type SocialAccountDTO struct {
	ID              string    `json:"id"`
	WorkspaceID     uuid.UUID `json:"workspaceId"`
	Platform        string    `json:"platform"`
	AccountID       string    `json:"accountId"`
	AccountName     string    `json:"accountName"`
	HealthStatus    string    `json:"healthStatus"` // healthy | expiring_soon | expired
	DaysUntilExpiry *int      `json:"daysUntilExpiry,omitempty"`
	TokenExpiresAt  string    `json:"tokenExpiresAt,omitempty"`
	ConnectedAt     string    `json:"connectedAt"`
	LastRefreshedAt string    `json:"lastRefreshedAt,omitempty"`
}

type ConnectInput struct {
	Platform       string `json:"platform"`
	AccountID      string `json:"accountId"`
	AccountName    string `json:"accountName"`
	AccessToken    string `json:"accessToken"`
	RefreshToken   string `json:"refreshToken"`
	ExpiresInDays  *int   `json:"expiresInDays"`
	TokenExpiresAt string `json:"tokenExpiresAt"`
}

type RefreshInput struct {
	AccessToken   string `json:"accessToken"`
	RefreshToken  string `json:"refreshToken"`
	ExpiresInDays *int   `json:"expiresInDays"`
}

type Service struct {
	repo          Repository
	encryptionKey [32]byte
	nowFn         func() time.Time
}

func NewService(repo Repository, encryptionKey [32]byte) *Service {
	return &Service{
		repo:          repo,
		encryptionKey: encryptionKey,
		nowFn:         func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) List(ctx context.Context, workspaceID uuid.UUID) ([]SocialAccountDTO, error) {
	rows, err := s.repo.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list social accounts: %w", err)
	}
	now := s.nowFn()
	out := make([]SocialAccountDTO, 0, len(rows))
	for i := range rows {
		out = append(out, *mapAccountDTO(&rows[i], now))
	}
	return out, nil
}

func (s *Service) Connect(ctx context.Context, workspaceID uuid.UUID, input ConnectInput) (*SocialAccountDTO, error) {
	platform := strings.ToLower(strings.TrimSpace(input.Platform))
	switch platform {
	case "meta", "instagram", "google_ads", "whatsapp":
	default:
		return nil, ErrInvalidPlatform
	}

	accountID := strings.TrimSpace(input.AccountID)
	accountName := strings.TrimSpace(input.AccountName)
	if accountID == "" || len(accountID) > 255 || accountName == "" || len(accountName) > 255 {
		return nil, ErrAccountIDRequired
	}

	accessToken := strings.TrimSpace(input.AccessToken)
	if len(accessToken) < 8 || len(accessToken) > 4096 {
		return nil, ErrInvalidAccessToken
	}

	accessEnc, err := s.encryptString(accessToken)
	if err != nil {
		return nil, err
	}

	var refreshEnc string
	if rt := strings.TrimSpace(input.RefreshToken); rt != "" {
		refreshEnc, err = s.encryptString(rt)
		if err != nil {
			return nil, err
		}
	}

	expiresAt := s.resolveExpiry(input.ExpiresInDays, input.TokenExpiresAt, 60)

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	row, err := s.repo.Upsert(ctx, db.UpsertSocialAccountParams{
		ID:              database.UUIDToPgtype(id),
		WorkspaceID:     database.UUIDToPgtype(workspaceID),
		Platform:        platform,
		AccountID:       accountID,
		AccountName:     accountName,
		AccessTokenEnc:  accessEnc,
		RefreshTokenEnc: database.TextToPgtype(refreshEnc),
		TokenExpiresAt:  expiresAt,
		Status:          computeTokenHealth(expiresAt, s.nowFn()),
		Metadata:        []byte("{}"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to store social connection: %w", err)
	}

	return mapAccountDTO(row, s.nowFn()), nil
}

func (s *Service) Refresh(ctx context.Context, workspaceID, connectionID uuid.UUID, input RefreshInput) (*SocialAccountDTO, error) {
	accessToken := strings.TrimSpace(input.AccessToken)
	if len(accessToken) < 8 || len(accessToken) > 4096 {
		return nil, ErrInvalidAccessToken
	}

	accessEnc, err := s.encryptString(accessToken)
	if err != nil {
		return nil, err
	}

	var refreshEnc string
	if rt := strings.TrimSpace(input.RefreshToken); rt != "" {
		refreshEnc, err = s.encryptString(rt)
		if err != nil {
			return nil, err
		}
	}

	expiresAt := s.resolveExpiry(input.ExpiresInDays, "", 60)
	row, err := s.repo.RefreshToken(ctx, connectionID, workspaceID, accessEnc, refreshEnc, expiresAt)
	if err != nil {
		return nil, err
	}
	return mapAccountDTO(row, s.nowFn()), nil
}

func (s *Service) Disconnect(ctx context.Context, workspaceID, connectionID uuid.UUID) error {
	rows, err := s.repo.Delete(ctx, connectionID, workspaceID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrConnectionNotFound
	}
	return nil
}

// ResolveDecryptedCredentials is an internal backend helper for scheduler/campaign workers.
func (s *Service) ResolveDecryptedCredentials(ctx context.Context, workspaceID uuid.UUID, connectionID *uuid.UUID, platform string) (accountID string, accessToken string, err error) {
	var row *db.SocialAccount
	if connectionID != nil {
		row, err = s.repo.GetByID(ctx, *connectionID, workspaceID)
	} else {
		row, err = s.repo.GetByWorkspacePlatform(ctx, workspaceID, platform)
	}
	if err != nil {
		return "", "", err
	}
	plain, err := s.decryptString(row.AccessTokenEnc)
	if err != nil {
		return "", "", fmt.Errorf("failed to decrypt social access token: %w", err)
	}
	return row.AccountID, plain, nil
}

func (s *Service) encryptString(plain string) (string, error) {
	cipherBytes, err := crypto.EncryptAESGCM(s.encryptionKey, []byte(plain))
	if err != nil {
		return "", fmt.Errorf("failed to encrypt token: %w", err)
	}
	return base64.StdEncoding.EncodeToString(cipherBytes), nil
}

func (s *Service) decryptString(encB64 string) (string, error) {
	cipherBytes, err := base64.StdEncoding.DecodeString(encB64)
	if err != nil {
		return "", err
	}
	plainBytes, err := crypto.DecryptAESGCM(s.encryptionKey, cipherBytes)
	if err != nil {
		return "", err
	}
	return string(plainBytes), nil
}

func (s *Service) resolveExpiry(days *int, rawISO string, defaultDays int) pgtype.Timestamptz {
	if strings.TrimSpace(rawISO) != "" {
		if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(rawISO)); err == nil {
			return pgtype.Timestamptz{Time: parsed.UTC(), Valid: true}
		}
	}
	d := defaultDays
	if days != nil {
		d = *days
	}
	return pgtype.Timestamptz{Time: s.nowFn().Add(time.Duration(d) * 24 * time.Hour), Valid: true}
}

func computeTokenHealth(exp pgtype.Timestamptz, now time.Time) string {
	if !exp.Valid {
		return "healthy"
	}
	remaining := exp.Time.Sub(now)
	if remaining <= 0 {
		return "expired"
	}
	if remaining <= 7*24*time.Hour {
		return "expiring_soon"
	}
	return "healthy"
}

func mapAccountDTO(row *db.SocialAccount, now time.Time) *SocialAccountDTO {
	health := computeTokenHealth(row.TokenExpiresAt, now)
	var daysPtr *int
	expiresStr := ""
	if row.TokenExpiresAt.Valid {
		expiresStr = row.TokenExpiresAt.Time.UTC().Format(time.RFC3339)
		days := int(row.TokenExpiresAt.Time.Sub(now).Hours() / 24)
		daysPtr = &days
	}

	connectedStr := ""
	if row.ConnectedAt.Valid {
		connectedStr = row.ConnectedAt.Time.UTC().Format(time.RFC3339)
	}
	refreshedStr := ""
	if row.LastRefreshedAt.Valid {
		refreshedStr = row.LastRefreshedAt.Time.UTC().Format(time.RFC3339)
	}

	return &SocialAccountDTO{
		ID:              database.PgtypeToUUID(row.ID).String(),
		WorkspaceID:     database.PgtypeToUUID(row.WorkspaceID),
		Platform:        row.Platform,
		AccountID:       row.AccountID,
		AccountName:     row.AccountName,
		HealthStatus:    health,
		DaysUntilExpiry: daysPtr,
		TokenExpiresAt:  expiresStr,
		ConnectedAt:     connectedStr,
		LastRefreshedAt: refreshedStr,
	}
}
