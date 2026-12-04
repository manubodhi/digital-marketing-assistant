package creative

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/brandkit"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ai"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/crypto"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/storage"
)

var (
	ErrPromptRequired     = errors.New("prompt is required and must be at most 2000 characters")
	ErrInvalidAspectRatio = errors.New("aspectRatio must be one of 1:1, 4:5, 9:16, 16:9")
	ErrInvalidMediaType   = errors.New("mediaType must be poster or reel")
	ErrInvalidPreset      = errors.New("preset must be diwali, new_year, flash_sale, product_launch, or custom")
	ErrCreativeNotFound   = errors.New("creative not found in workspace")
	ErrCreativeInUse      = errors.New("creative is referenced by a scheduled post and cannot be deleted")
	ErrAIUnavailable      = errors.New("AI creative service is disabled or unavailable")
	ErrStorageUnavailable = errors.New("asset storage is not configured")
	ErrInvalidAIProvider  = errors.New("BYOK AI provider must be gemini or ideogram")
	ErrInvalidAPIKey      = errors.New("API key must be between 8 and 256 characters")
	ErrInvalidModelName   = errors.New("model name must be at most 100 characters")
)

type CreativeDTO struct {
	ID           string           `json:"id"`
	WorkspaceID  uuid.UUID        `json:"workspaceId"`
	Prompt       string           `json:"prompt"`
	AspectRatio  string           `json:"aspectRatio"`
	MediaType    string           `json:"mediaType"`
	Preset       string           `json:"preset"`
	ImageURL     string           `json:"imageUrl,omitempty"`
	VideoURL     string           `json:"videoUrl,omitempty"`
	ThumbnailURL string           `json:"thumbnailUrl,omitempty"`
	CopyCaption  string           `json:"copyCaption,omitempty"`
	Tags         []string         `json:"tags"`
	CopyVariants []ai.CopyVariant `json:"copyVariants"`
	Status       string           `json:"status"`
	ErrorMessage string           `json:"errorMessage,omitempty"`
	CreatedAt    string           `json:"createdAt"`
}

type GenerateInput struct {
	Prompt      string `json:"prompt"`
	AspectRatio string `json:"aspectRatio"`
	MediaType   string `json:"mediaType"`
	Preset      string `json:"preset"`
	OfferBadge  string `json:"offerBadge"`
}

type WorkspaceAIConfigDTO struct {
	WorkspaceID   uuid.UUID `json:"workspaceId"`
	Mode          string    `json:"mode"` // byok | platform | disabled
	Provider      string    `json:"provider"`
	HasAPIKey     bool      `json:"hasApiKey"`
	MaskedKeyHint string    `json:"maskedKeyHint,omitempty"`
	CopyModel     string    `json:"copyModel,omitempty"`
	ImageModel    string    `json:"imageModel,omitempty"`
	UpdatedAt     string    `json:"updatedAt,omitempty"`
}

type UpsertAIConfigInput struct {
	Provider   string `json:"provider"`
	APIKey     string `json:"apiKey"`
	CopyModel  string `json:"copyModel"`
	ImageModel string `json:"imageModel"`
}

type Service struct {
	repo          Repository
	brandKitRepo  brandkit.Repository
	store         storage.Store
	generator     ai.Generator
	reelRenderer  ai.ReelRenderer
	publicBaseURL string
	encryptionKey [32]byte
	baseAICfg     config.AIConfig
	httpClient    *http.Client
	reelSem       chan struct{}
	bgWG          sync.WaitGroup
}

func NewService(
	repo Repository,
	brandKitRepo brandkit.Repository,
	store storage.Store,
	generator ai.Generator,
	reelRenderer ai.ReelRenderer,
	publicBaseURL string,
	encryptionKey [32]byte,
	baseAICfg config.AIConfig,
	httpClient *http.Client,
) *Service {
	if reelRenderer == nil {
		reelRenderer = ai.NewPureGoReelRenderer()
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &Service{
		repo:          repo,
		brandKitRepo:  brandKitRepo,
		store:         store,
		generator:     generator,
		reelRenderer:  reelRenderer,
		publicBaseURL: strings.TrimRight(strings.TrimSpace(publicBaseURL), "/"),
		encryptionKey: encryptionKey,
		baseAICfg:     baseAICfg,
		httpClient:    httpClient,
		reelSem:       make(chan struct{}, 4),
	}
}

func (s *Service) WaitPendingJobs() {
	s.bgWG.Wait()
}

func (s *Service) Generate(ctx context.Context, workspaceID uuid.UUID, input GenerateInput) (*CreativeDTO, error) {
	if s.store == nil {
		return nil, ErrStorageUnavailable
	}

	gen, err := s.resolveGenerator(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	prompt := strings.TrimSpace(input.Prompt)
	if prompt == "" || len(prompt) > 2000 {
		return nil, ErrPromptRequired
	}

	mediaType := strings.ToLower(strings.TrimSpace(input.MediaType))
	if mediaType == "" {
		mediaType = "poster"
	}
	if mediaType != "poster" && mediaType != "reel" {
		return nil, ErrInvalidMediaType
	}

	aspectRatio := strings.TrimSpace(input.AspectRatio)
	if aspectRatio == "" {
		if mediaType == "reel" {
			aspectRatio = "9:16"
		} else {
			aspectRatio = "1:1"
		}
	}
	if aspectRatio != "1:1" && aspectRatio != "4:5" && aspectRatio != "9:16" && aspectRatio != "16:9" {
		return nil, ErrInvalidAspectRatio
	}

	preset := strings.ToLower(strings.TrimSpace(input.Preset))
	if preset == "" {
		preset = "custom"
	}
	switch preset {
	case "diwali", "new_year", "flash_sale", "product_launch", "custom":
	default:
		return nil, ErrInvalidPreset
	}

	brandCtx, logoBytes := s.resolveBrandContext(ctx, workspaceID)
	creativeID, err := uuid.NewV7()
	if err != nil {
		creativeID = uuid.New()
	}

	if mediaType == "reel" {
		row, err := s.repo.Create(ctx, db.CreateCreativeParams{
			ID:           database.UUIDToPgtype(creativeID),
			WorkspaceID:  database.UUIDToPgtype(workspaceID),
			Prompt:       prompt,
			AspectRatio:  aspectRatio,
			MediaType:    mediaType,
			Preset:       database.TextToPgtype(preset),
			ImageUrl:     "",
			VideoUrl:     database.TextToPgtype(""),
			ThumbnailUrl: database.TextToPgtype(""),
			CopyCaption:  database.TextToPgtype(""),
			Tags:         []string{},
			CopyVariants: []byte("[]"),
			Status:       "generating",
			ErrorMessage: database.TextToPgtype(""),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to queue reel job: %w", err)
		}

		badgeText := resolveBadgeLabel(preset, input.OfferBadge, brandCtx.BrandName)
		s.dispatchReelJob(gen, creativeID, workspaceID, prompt, aspectRatio, preset, badgeText, brandCtx, logoBytes)
		return mapCreativeDTO(row), nil
	}

	// Synchronous poster pipeline: copy + background + composited PNG + store
	variants, bgBytes, err := s.generateAssets(ctx, gen, prompt, preset, mediaType, aspectRatio, brandCtx)
	if err != nil {
		return nil, err
	}

	primaryVariant := firstVariant(variants, prompt, brandCtx.BrandName)
	badgeText := resolveBadgeLabel(preset, input.OfferBadge, brandCtx.BrandName)
	posterPNG, err := ai.CompositePoster(ai.CompositeInput{
		AspectRatio: aspectRatio,
		Headline:    primaryVariant.Headline,
		BadgeText:   badgeText,
		CTAText:     primaryVariant.CTA,
		BrandName:   brandCtx.BrandName,
		Background:  bgBytes,
		LogoBytes:   logoBytes,
		Brand:       brandCtx,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to composite poster: %w", err)
	}

	posterKey := fmt.Sprintf("workspaces/%s/creatives/%s.png", workspaceID.String(), creativeID.String())
	imageURL, err := s.store.Put(ctx, posterKey, "image/png", posterPNG)
	if err != nil {
		return nil, fmt.Errorf("failed to store poster asset: %w", err)
	}

	variantsJSON, _ := json.Marshal(variants)
	row, err := s.repo.Create(ctx, db.CreateCreativeParams{
		ID:           database.UUIDToPgtype(creativeID),
		WorkspaceID:  database.UUIDToPgtype(workspaceID),
		Prompt:       prompt,
		AspectRatio:  aspectRatio,
		MediaType:    mediaType,
		Preset:       database.TextToPgtype(preset),
		ImageUrl:     imageURL,
		VideoUrl:     database.TextToPgtype(""),
		ThumbnailUrl: database.TextToPgtype(imageURL),
		CopyCaption:  database.TextToPgtype(primaryVariant.Caption),
		Tags:         nonNilTags(primaryVariant.Hashtags),
		CopyVariants: variantsJSON,
		Status:       "ready",
		ErrorMessage: database.TextToPgtype(""),
	})
	if err != nil {
		_ = s.store.Delete(ctx, posterKey)
		return nil, fmt.Errorf("failed to persist creative: %w", err)
	}

	return mapCreativeDTO(row), nil
}

func (s *Service) List(ctx context.Context, workspaceID uuid.UUID, limit, offset int32) ([]CreativeDTO, error) {
	if limit <= 0 || limit > 100 {
		limit = 24
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.repo.ListByWorkspace(ctx, workspaceID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list creatives: %w", err)
	}
	out := make([]CreativeDTO, 0, len(rows))
	for i := range rows {
		out = append(out, *mapCreativeDTO(&rows[i]))
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, workspaceID, creativeID uuid.UUID) (*CreativeDTO, error) {
	row, err := s.repo.GetByID(ctx, creativeID, workspaceID)
	if err != nil {
		return nil, err
	}
	return mapCreativeDTO(row), nil
}

func (s *Service) Delete(ctx context.Context, workspaceID, creativeID uuid.UUID) error {
	rows, err := s.repo.Delete(ctx, creativeID, workspaceID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrCreativeNotFound
	}

	if s.store != nil {
		ws := workspaceID.String()
		id := creativeID.String()
		_ = s.store.Delete(ctx, fmt.Sprintf("workspaces/%s/creatives/%s.png", ws, id))
		_ = s.store.Delete(ctx, fmt.Sprintf("workspaces/%s/creatives/%s-thumb.png", ws, id))
		_ = s.store.Delete(ctx, fmt.Sprintf("workspaces/%s/creatives/%s.mp4", ws, id))
	}
	return nil
}

func (s *Service) dispatchReelJob(
	gen ai.Generator,
	creativeID, workspaceID uuid.UUID,
	prompt, aspectRatio, preset, badgeText string,
	brandCtx ai.BrandContext,
	logoBytes []byte,
) {
	s.bgWG.Add(1)
	go func() {
		defer s.bgWG.Done()
		s.reelSem <- struct{}{}
		defer func() { <-s.reelSem }()

		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		defer func() {
			if r := recover(); r != nil {
				log.Printf("creative reel worker panic recovered: %v", r)
				s.markReelFailed(ctx, creativeID, workspaceID, "internal reel rendering error")
			}
		}()

		variants, bgBytes, err := s.generateAssets(ctx, gen, prompt, preset, "reel", aspectRatio, brandCtx)
		if err != nil {
			s.markReelFailed(ctx, creativeID, workspaceID, err.Error())
			return
		}

		primaryVariant := firstVariant(variants, prompt, brandCtx.BrandName)
		thumbPNG, err := ai.CompositePoster(ai.CompositeInput{
			AspectRatio: aspectRatio,
			Headline:    primaryVariant.Headline,
			BadgeText:   badgeText,
			CTAText:     primaryVariant.CTA,
			BrandName:   brandCtx.BrandName,
			Background:  bgBytes,
			LogoBytes:   logoBytes,
			Brand:       brandCtx,
		})
		if err != nil {
			s.markReelFailed(ctx, creativeID, workspaceID, err.Error())
			return
		}

		videoBytes, contentType, err := s.reelRenderer.RenderReel(ctx, ai.ReelRenderRequest{
			ThumbnailPNG: thumbPNG,
			Brand:        brandCtx,
		})
		if err != nil {
			s.markReelFailed(ctx, creativeID, workspaceID, err.Error())
			return
		}

		thumbKey := fmt.Sprintf("workspaces/%s/creatives/%s-thumb.png", workspaceID.String(), creativeID.String())
		thumbURL, err := s.store.Put(ctx, thumbKey, "image/png", thumbPNG)
		if err != nil {
			s.markReelFailed(ctx, creativeID, workspaceID, err.Error())
			return
		}

		videoKey := fmt.Sprintf("workspaces/%s/creatives/%s.mp4", workspaceID.String(), creativeID.String())
		videoURL, err := s.store.Put(ctx, videoKey, contentType, videoBytes)
		if err != nil {
			_ = s.store.Delete(ctx, thumbKey)
			s.markReelFailed(ctx, creativeID, workspaceID, err.Error())
			return
		}

		variantsJSON, _ := json.Marshal(variants)
		_, err = s.repo.UpdateStatusAndAssets(ctx, db.UpdateCreativeStatusAndAssetsParams{
			ID:           database.UUIDToPgtype(creativeID),
			WorkspaceID:  database.UUIDToPgtype(workspaceID),
			ImageUrl:     thumbURL,
			VideoUrl:     database.TextToPgtype(videoURL),
			ThumbnailUrl: database.TextToPgtype(thumbURL),
			CopyCaption:  database.TextToPgtype(primaryVariant.Caption),
			Tags:         nonNilTags(primaryVariant.Hashtags),
			CopyVariants: variantsJSON,
			Status:       "ready",
			ErrorMessage: database.TextToPgtype(""),
		})
		if err != nil {
			log.Printf("creative reel worker update error id=%s: %v", creativeID, err)
		}
	}()
}

func (s *Service) markReelFailed(ctx context.Context, creativeID, workspaceID uuid.UUID, reason string) {
	if len(reason) > 400 {
		reason = reason[:400]
	}
	_, _ = s.repo.UpdateStatusAndAssets(ctx, db.UpdateCreativeStatusAndAssetsParams{
		ID:           database.UUIDToPgtype(creativeID),
		WorkspaceID:  database.UUIDToPgtype(workspaceID),
		ImageUrl:     "",
		VideoUrl:     database.TextToPgtype(""),
		ThumbnailUrl: database.TextToPgtype(""),
		CopyCaption:  database.TextToPgtype(""),
		Tags:         []string{},
		CopyVariants: []byte("[]"),
		Status:       "failed",
		ErrorMessage: database.TextToPgtype(reason),
	})
}

func (s *Service) generateAssets(
	ctx context.Context,
	gen ai.Generator,
	prompt, preset, mediaType, aspectRatio string,
	brand ai.BrandContext,
) ([]ai.CopyVariant, []byte, error) {
	variants, err := gen.GenerateCopy(ctx, ai.CopyRequest{
		Prompt:    prompt,
		Preset:    preset,
		MediaType: mediaType,
		Brand:     brand,
	})
	if err != nil {
		return nil, nil, err
	}
	bgBytes, err := gen.GenerateBackground(ctx, ai.ImageRequest{
		Prompt:      prompt,
		Preset:      preset,
		AspectRatio: aspectRatio,
		Brand:       brand,
	})
	if err != nil {
		return nil, nil, err
	}
	return variants, bgBytes, nil
}

func (s *Service) GetWorkspaceAIConfig(ctx context.Context, workspaceID uuid.UUID) (*WorkspaceAIConfigDTO, error) {
	row, err := s.repo.GetAIConfig(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to load workspace AI config: %w", err)
	}
	if row != nil {
		updatedAt := ""
		if row.UpdatedAt.Valid {
			updatedAt = row.UpdatedAt.Time.UTC().Format(time.RFC3339)
		}
		return &WorkspaceAIConfigDTO{
			WorkspaceID:   workspaceID,
			Mode:          "byok",
			Provider:      row.Provider,
			HasAPIKey:     true,
			MaskedKeyHint: row.KeyHint,
			CopyModel:     row.CopyModel,
			ImageModel:    row.ImageModel,
			UpdatedAt:     updatedAt,
		}, nil
	}

	mode := "disabled"
	provider := ""
	if s.generator != nil {
		mode = "platform"
		provider = s.generator.ProviderName()
	}
	return &WorkspaceAIConfigDTO{
		WorkspaceID: workspaceID,
		Mode:        mode,
		Provider:    provider,
		HasAPIKey:   false,
		CopyModel:   s.baseAICfg.CopyModel,
		ImageModel:  s.baseAICfg.ImageModel,
	}, nil
}

func (s *Service) UpsertWorkspaceAIConfig(ctx context.Context, workspaceID uuid.UUID, input UpsertAIConfigInput) (*WorkspaceAIConfigDTO, error) {
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	if provider != "gemini" && provider != "ideogram" {
		return nil, ErrInvalidAIProvider
	}

	apiKey := strings.TrimSpace(input.APIKey)
	if len(apiKey) < 8 || len(apiKey) > 256 {
		return nil, ErrInvalidAPIKey
	}

	copyModel := strings.TrimSpace(input.CopyModel)
	imageModel := strings.TrimSpace(input.ImageModel)
	if len(copyModel) > 100 || len(imageModel) > 100 {
		return nil, ErrInvalidModelName
	}

	cipherBytes, err := crypto.EncryptAESGCM(s.encryptionKey, []byte(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt API key: %w", err)
	}
	encB64 := base64.StdEncoding.EncodeToString(cipherBytes)

	hint := "••••" + apiKey[len(apiKey)-4:]
	row, err := s.repo.UpsertAIConfig(ctx, db.UpsertWorkspaceAIConfigParams{
		WorkspaceID: database.UUIDToPgtype(workspaceID),
		Provider:    provider,
		ApiKeyEnc:   encB64,
		KeyHint:     hint,
		CopyModel:   copyModel,
		ImageModel:  imageModel,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to persist workspace AI config: %w", err)
	}

	updatedAt := ""
	if row.UpdatedAt.Valid {
		updatedAt = row.UpdatedAt.Time.UTC().Format(time.RFC3339)
	}
	return &WorkspaceAIConfigDTO{
		WorkspaceID:   workspaceID,
		Mode:          "byok",
		Provider:      row.Provider,
		HasAPIKey:     true,
		MaskedKeyHint: row.KeyHint,
		CopyModel:     row.CopyModel,
		ImageModel:    row.ImageModel,
		UpdatedAt:     updatedAt,
	}, nil
}

func (s *Service) DeleteWorkspaceAIConfig(ctx context.Context, workspaceID uuid.UUID) error {
	return s.repo.DeleteAIConfig(ctx, workspaceID)
}

func (s *Service) resolveGenerator(ctx context.Context, workspaceID uuid.UUID) (ai.Generator, error) {
	row, err := s.repo.GetAIConfig(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to load workspace AI config: %w", err)
	}
	if row != nil && strings.TrimSpace(row.ApiKeyEnc) != "" {
		cipherBytes, err := base64.StdEncoding.DecodeString(row.ApiKeyEnc)
		if err != nil {
			return nil, fmt.Errorf("corrupted workspace AI key encoding: %w", err)
		}
		plainBytes, err := crypto.DecryptAESGCM(s.encryptionKey, cipherBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt workspace AI key: %w", err)
		}
		apiKey := strings.TrimSpace(string(plainBytes))
		switch row.Provider {
		case "gemini":
			copyModel := row.CopyModel
			if copyModel == "" {
				copyModel = s.baseAICfg.CopyModel
			}
			imageModel := row.ImageModel
			if imageModel == "" {
				imageModel = s.baseAICfg.ImageModel
			}
			return ai.NewGeminiGenerator(s.baseAICfg.GeminiEndpoint, apiKey, copyModel, imageModel, s.httpClient), nil
		case "ideogram":
			return ai.NewIdeogramGenerator(s.baseAICfg.IdeogramEndpoint, apiKey, row.ImageModel, s.httpClient), nil
		}
	}

	if s.generator == nil {
		return nil, ErrAIUnavailable
	}
	return s.generator, nil
}

func (s *Service) resolveBrandContext(ctx context.Context, workspaceID uuid.UUID) (ai.BrandContext, []byte) {
	brand := ai.BrandContext{
		BrandName:      "",
		Industry:       "General",
		PrimaryColor:   "#6366f1",
		SecondaryColor: "#0f172a",
		AccentColor:    "#f59e0b",
		BrandVoice:     "Professional",
		HeadingFont:    "Inter",
		BodyFont:       "Inter",
	}

	if s.brandKitRepo == nil {
		return brand, nil
	}
	kit, err := s.brandKitRepo.GetByWorkspaceID(ctx, workspaceID)
	if err != nil || kit == nil {
		return brand, nil
	}

	brand.BrandName = kit.BrandName
	if kit.Industry != "" {
		brand.Industry = kit.Industry
	}
	if kit.BrandVoice != "" {
		brand.BrandVoice = kit.BrandVoice
	}

	var cols brandkit.ColorsDTO
	if len(kit.Colors) > 0 && json.Unmarshal(kit.Colors, &cols) == nil {
		if cols.Primary != "" {
			brand.PrimaryColor = cols.Primary
		}
		if cols.Secondary != "" {
			brand.SecondaryColor = cols.Secondary
		}
		if cols.Accent != "" {
			brand.AccentColor = cols.Accent
		}
	}

	var fonts brandkit.FontsDTO
	if len(kit.Fonts) > 0 && json.Unmarshal(kit.Fonts, &fonts) == nil {
		if fonts.Heading != "" {
			brand.HeadingFont = fonts.Heading
		}
		if fonts.Body != "" {
			brand.BodyFont = fonts.Body
		}
	}

	var logoBytes []byte
	if kit.LogoUrl.Valid && kit.LogoUrl.String != "" && s.store != nil {
		if key, ok := s.extractTenantObjectKey(workspaceID, kit.LogoUrl.String); ok {
			if data, err := s.store.Get(ctx, key); err == nil {
				logoBytes = data
			}
		}
	}
	return brand, logoBytes
}

// extractTenantObjectKey enforces SSRF + cross-tenant safety: logos are ONLY read directly from
// object storage if the stored URL maps to a key inside this workspace's own prefix.
func (s *Service) extractTenantObjectKey(workspaceID uuid.UUID, rawURL string) (string, bool) {
	expectedPrefix := "workspaces/" + workspaceID.String() + "/"
	trimmed := strings.TrimSpace(rawURL)

	if strings.HasPrefix(trimmed, "/uploads/") {
		candidate := strings.TrimPrefix(trimmed, "/uploads/")
		return candidate, strings.HasPrefix(candidate, expectedPrefix)
	}
	if s.publicBaseURL != "" && strings.HasPrefix(trimmed, s.publicBaseURL+"/") {
		candidate := strings.TrimPrefix(trimmed, s.publicBaseURL+"/")
		return candidate, strings.HasPrefix(candidate, expectedPrefix)
	}
	return "", false
}

func resolveBadgeLabel(preset, offerBadge, brandName string) string {
	if trimmed := strings.TrimSpace(offerBadge); trimmed != "" {
		if len(trimmed) > 36 {
			return trimmed[:36]
		}
		return trimmed
	}
	switch preset {
	case "diwali":
		return "DIWALI SPECIAL"
	case "new_year":
		return "NEW YEAR 2027"
	case "flash_sale":
		return "FLASH SALE"
	case "product_launch":
		return "NEW LAUNCH"
	default:
		if strings.TrimSpace(brandName) != "" {
			return strings.ToUpper(strings.TrimSpace(brandName))
		}
		return "FEATURED"
	}
}

func firstVariant(variants []ai.CopyVariant, fallbackPrompt, brandName string) ai.CopyVariant {
	if len(variants) > 0 {
		return variants[0]
	}
	return ai.CopyVariant{
		Tone:     "Professional",
		Headline: brandName,
		Caption:  fallbackPrompt,
		CTA:      "Learn More",
		Hashtags: []string{"#MarketingAI"},
	}
}

func nonNilTags(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	return tags
}

func mapCreativeDTO(row *db.Creative) *CreativeDTO {
	variants := make([]ai.CopyVariant, 0)
	if len(row.CopyVariants) > 0 {
		_ = json.Unmarshal(row.CopyVariants, &variants)
	}

	tags := row.Tags
	if tags == nil {
		tags = []string{}
	}

	preset := "custom"
	if row.Preset.Valid && row.Preset.String != "" {
		preset = row.Preset.String
	}

	createdAt := ""
	if row.CreatedAt.Valid {
		createdAt = row.CreatedAt.Time.UTC().Format(time.RFC3339)
	}

	return &CreativeDTO{
		ID:           database.PgtypeToUUID(row.ID).String(),
		WorkspaceID:  database.PgtypeToUUID(row.WorkspaceID),
		Prompt:       row.Prompt,
		AspectRatio:  row.AspectRatio,
		MediaType:    row.MediaType,
		Preset:       preset,
		ImageURL:     row.ImageUrl,
		VideoURL:     row.VideoUrl.String,
		ThumbnailURL: row.ThumbnailUrl.String,
		CopyCaption:  row.CopyCaption.String,
		Tags:         tags,
		CopyVariants: variants,
		Status:       row.Status,
		ErrorMessage: row.ErrorMessage.String,
		CreatedAt:    createdAt,
	}
}
