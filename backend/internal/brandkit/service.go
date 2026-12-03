package brandkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/storage"
)

var (
	ErrBrandNameRequired  = errors.New("brand name is required and must be at most 255 characters")
	ErrInvalidIndustry    = errors.New("industry must be at most 100 characters")
	ErrInvalidBrandVoice  = errors.New("brand voice must be at most 100 characters")
	ErrInvalidHexColor    = errors.New("brand colors must be valid 6-digit hex codes (e.g. #6366f1)")
	ErrInvalidFontName    = errors.New("font name must be at most 80 characters and contain only letters, numbers, spaces, hyphens, or underscores")
	ErrInvalidLogoURL     = errors.New("logo URL must use http(s):// or a relative /uploads path")
	ErrStorageUnavailable = errors.New("asset storage is not configured")
)

var (
	hexColorRegex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	fontNameRegex = regexp.MustCompile(`^[a-zA-Z0-9 _-]{1,80}$`)
)

type ColorsDTO struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
	Accent    string `json:"accent"`
}

type FontsDTO struct {
	Heading string `json:"heading"`
	Body    string `json:"body"`
}

type BrandKitDTO struct {
	ID           string    `json:"id"`
	WorkspaceID  uuid.UUID `json:"workspaceId"`
	IsConfigured bool      `json:"isConfigured"`
	BrandName    string    `json:"brandName"`
	Industry     string    `json:"industry"`
	Colors       ColorsDTO `json:"colors"`
	LogoURL      string    `json:"logoUrl,omitempty"`
	BrandVoice   string    `json:"brandVoice"`
	Fonts        FontsDTO  `json:"fonts"`
	UpdatedAt    string    `json:"updatedAt,omitempty"`
}

type UpsertInput struct {
	BrandName  string    `json:"brandName"`
	Industry   string    `json:"industry"`
	Colors     ColorsDTO `json:"colors"`
	LogoURL    *string   `json:"logoUrl"`
	BrandVoice string    `json:"brandVoice"`
	Fonts      FontsDTO  `json:"fonts"`
}

type LogoUploadDTO struct {
	LogoURL string `json:"logoUrl"`
}

type Repository interface {
	GetByWorkspaceID(ctx context.Context, workspaceID uuid.UUID) (*db.BrandKit, error)
	Upsert(ctx context.Context, id, workspaceID uuid.UUID, brandName, industry string, colorsJSON []byte, logoURL *string, brandVoice string, fontsJSON []byte) (*db.BrandKit, error)
	UpdateLogo(ctx context.Context, workspaceID uuid.UUID, logoURL string) error
}

type Service struct {
	repo           Repository
	store          storage.Store
	maxUploadBytes int64
}

func NewService(repo Repository, store storage.Store, maxUploadBytes int64) *Service {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 5 * 1024 * 1024
	}
	return &Service{
		repo:           repo,
		store:          store,
		maxUploadBytes: maxUploadBytes,
	}
}

func (s *Service) Get(ctx context.Context, workspaceID uuid.UUID) (*BrandKitDTO, error) {
	row, err := s.repo.GetByWorkspaceID(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to load brand kit: %w", err)
	}
	if row == nil {
		return &BrandKitDTO{
			WorkspaceID:  workspaceID,
			IsConfigured: false,
			BrandName:    "",
			Industry:     "General",
			Colors: ColorsDTO{
				Primary:   "#6366f1",
				Secondary: "#0f172a",
				Accent:    "#f59e0b",
			},
			BrandVoice: "Professional",
			Fonts: FontsDTO{
				Heading: "Inter",
				Body:    "Inter",
			},
		}, nil
	}

	return mapBrandKitDTO(row), nil
}

func (s *Service) Upsert(ctx context.Context, workspaceID uuid.UUID, input UpsertInput) (*BrandKitDTO, error) {
	brandName := strings.TrimSpace(input.BrandName)
	if brandName == "" || len(brandName) > 255 {
		return nil, ErrBrandNameRequired
	}

	industry := strings.TrimSpace(input.Industry)
	if industry == "" {
		industry = "General"
	}
	if len(industry) > 100 {
		return nil, ErrInvalidIndustry
	}

	brandVoice := strings.TrimSpace(input.BrandVoice)
	if brandVoice == "" {
		brandVoice = "Professional"
	}
	if len(brandVoice) > 100 {
		return nil, ErrInvalidBrandVoice
	}

	colors, err := normalizeColors(input.Colors)
	if err != nil {
		return nil, err
	}

	fonts, err := normalizeFonts(input.Fonts)
	if err != nil {
		return nil, err
	}

	var sanitizedLogo *string
	if input.LogoURL != nil {
		trimmedLogo := strings.TrimSpace(*input.LogoURL)
		if trimmedLogo != "" {
			if !isSafeLogoURL(trimmedLogo) {
				return nil, ErrInvalidLogoURL
			}
			sanitizedLogo = &trimmedLogo
		}
	}

	colorsJSON, err := json.Marshal(colors)
	if err != nil {
		return nil, err
	}
	fontsJSON, err := json.Marshal(fonts)
	if err != nil {
		return nil, err
	}

	kitID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate brand kit id: %w", err)
	}

	row, err := s.repo.Upsert(ctx, kitID, workspaceID, brandName, industry, colorsJSON, sanitizedLogo, brandVoice, fontsJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to save brand kit: %w", err)
	}

	return mapBrandKitDTO(row), nil
}

func (s *Service) UploadLogo(ctx context.Context, workspaceID uuid.UUID, fileBytes []byte) (*LogoUploadDTO, error) {
	if s.store == nil {
		return nil, ErrStorageUnavailable
	}

	ext, contentType, err := storage.ValidateImageUpload(fileBytes, s.maxUploadBytes)
	if err != nil {
		return nil, err
	}

	assetID, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("failed to generate logo asset id: %w", err)
	}

	key := fmt.Sprintf("workspaces/%s/brand-kit/logo-%s%s", workspaceID.String(), assetID.String(), ext)
	publicURL, err := s.store.Put(ctx, key, contentType, fileBytes)
	if err != nil {
		return nil, err
	}

	// Best-effort sync to existing BrandKit row so reloading preserves the newly uploaded logo
	if existing, err := s.repo.GetByWorkspaceID(ctx, workspaceID); err == nil && existing != nil {
		if err := s.repo.UpdateLogo(ctx, workspaceID, publicURL); err != nil {
			return nil, fmt.Errorf("failed to update brand kit logo: %w", err)
		}
	}

	return &LogoUploadDTO{LogoURL: publicURL}, nil
}

func normalizeColors(c ColorsDTO) (ColorsDTO, error) {
	out := ColorsDTO{
		Primary:   fallbackIfEmpty(strings.TrimSpace(c.Primary), "#6366f1"),
		Secondary: fallbackIfEmpty(strings.TrimSpace(c.Secondary), "#0f172a"),
		Accent:    fallbackIfEmpty(strings.TrimSpace(c.Accent), "#f59e0b"),
	}
	if !hexColorRegex.MatchString(out.Primary) || !hexColorRegex.MatchString(out.Secondary) || !hexColorRegex.MatchString(out.Accent) {
		return ColorsDTO{}, ErrInvalidHexColor
	}
	return out, nil
}

func normalizeFonts(f FontsDTO) (FontsDTO, error) {
	out := FontsDTO{
		Heading: fallbackIfEmpty(strings.TrimSpace(f.Heading), "Inter"),
		Body:    fallbackIfEmpty(strings.TrimSpace(f.Body), "Inter"),
	}
	if !fontNameRegex.MatchString(out.Heading) || !fontNameRegex.MatchString(out.Body) {
		return FontsDTO{}, ErrInvalidFontName
	}
	return out, nil
}

func fallbackIfEmpty(val, fallback string) string {
	if val == "" {
		return fallback
	}
	return val
}

func isSafeLogoURL(raw string) bool {
	for i := 0; i < len(raw); i++ {
		if raw[i] < 0x20 || raw[i] == 0x7f {
			return false
		}
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		return true
	}
	return strings.HasPrefix(raw, "/uploads/") && !strings.HasPrefix(raw, "//") && !strings.HasPrefix(raw, "/\\")
}

func mapBrandKitDTO(row *db.BrandKit) *BrandKitDTO {
	colors := ColorsDTO{Primary: "#6366f1", Secondary: "#0f172a", Accent: "#f59e0b"}
	if len(row.Colors) > 0 {
		_ = json.Unmarshal(row.Colors, &colors)
	}
	fonts := FontsDTO{Heading: "Inter", Body: "Inter"}
	if len(row.Fonts) > 0 {
		_ = json.Unmarshal(row.Fonts, &fonts)
	}

	logo := ""
	if row.LogoUrl.Valid {
		logo = row.LogoUrl.String
	}

	return &BrandKitDTO{
		ID:           database.PgtypeToUUID(row.ID).String(),
		WorkspaceID:  database.PgtypeToUUID(row.WorkspaceID),
		IsConfigured: true,
		BrandName:    row.BrandName,
		Industry:     row.Industry,
		Colors:       colors,
		LogoURL:      logo,
		BrandVoice:   row.BrandVoice,
		Fonts:        fonts,
		UpdatedAt:    row.UpdatedAt.Time.UTC().Format(time.RFC3339),
	}
}
