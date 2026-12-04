package seo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/brandkit"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ai"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

var (
	ErrSeedTopicRequired    = errors.New("seedTopic is required")
	ErrTargetKeywordReq     = errors.New("targetKeyword is required")
	ErrArticleTitleRequired = errors.New("title is required")
	ErrArticleNotFound      = errors.New("SEO article not found")
	ErrKeywordNotFound      = errors.New("SEO keyword not found")
	ErrInvalidArticleStatus = errors.New("status must be draft, ready, or published")
)

type Service struct {
	repo     Repository
	brandKit brandkit.Repository
	aiGen    ai.Generator
}

func NewService(repo Repository, brandKit brandkit.Repository, aiGen ai.Generator) *Service {
	return &Service{
		repo:     repo,
		brandKit: brandKit,
		aiGen:    aiGen,
	}
}

type KeywordDTO struct {
	ID              string `json:"id"`
	WorkspaceID     string `json:"workspaceId"`
	SeedTopic       string `json:"seedTopic"`
	Keyword         string `json:"keyword"`
	SearchIntent    string `json:"searchIntent"`
	SearchVolumeEst int32  `json:"searchVolumeEst"`
	DifficultyScore int32  `json:"difficultyScore"`
	IsTracked       bool   `json:"isTracked"`
	CreatedAt       string `json:"createdAt"`
}

type ArticleDTO struct {
	ID              string          `json:"id"`
	WorkspaceID     string          `json:"workspaceId"`
	TargetKeyword   string          `json:"targetKeyword"`
	Title           string          `json:"title"`
	Slug            string          `json:"slug"`
	MetaDescription string          `json:"metaDescription"`
	ContentMarkdown string          `json:"contentMarkdown"`
	SEOScore        int32           `json:"seoScore"`
	Checklist       []ChecklistItem `json:"checklist"`
	Status          string          `json:"status"`
	CreatedAt       string          `json:"createdAt"`
	UpdatedAt       string          `json:"updatedAt"`
}

type ScoutKeywordsInput struct {
	SeedTopic string `json:"seedTopic"`
}

type GenerateArticleInput struct {
	TargetKeyword string `json:"targetKeyword"`
	Topic         string `json:"topic"`
	ToneOverride  string `json:"toneOverride"`
}

type UpdateArticleInput struct {
	TargetKeyword   string `json:"targetKeyword"`
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	MetaDescription string `json:"metaDescription"`
	ContentMarkdown string `json:"contentMarkdown"`
	Status          string `json:"status"`
}

func (s *Service) ListKeywords(ctx context.Context, workspaceID uuid.UUID) ([]KeywordDTO, error) {
	rows, err := s.repo.ListKeywords(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	out := make([]KeywordDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toKeywordDTO(row))
	}
	return out, nil
}

func (s *Service) ScoutKeywords(ctx context.Context, workspaceID uuid.UUID, input ScoutKeywordsInput) ([]KeywordDTO, error) {
	seed := strings.TrimSpace(input.SeedTopic)
	if seed == "" {
		return nil, ErrSeedTopicRequired
	}

	brand := s.loadBrandContext(ctx, workspaceID)
	candidates := buildKeywordCandidates(seed, brand.Industry)

	out := make([]KeywordDTO, 0, len(candidates))
	for _, cand := range candidates {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		row, err := s.repo.UpsertKeyword(ctx, db.UpsertSEOKeywordParams{
			ID:              database.UUIDToPgtype(id),
			WorkspaceID:     database.UUIDToPgtype(workspaceID),
			SeedTopic:       seed,
			Keyword:         cand.keyword,
			SearchIntent:    cand.intent,
			SearchVolumeEst: cand.volume,
			DifficultyScore: cand.difficulty,
			IsTracked:       true,
		})
		if err != nil {
			return nil, err
		}
		out = append(out, toKeywordDTO(*row))
	}
	return out, nil
}

func (s *Service) DeleteKeyword(ctx context.Context, workspaceID, keywordID uuid.UUID) error {
	n, err := s.repo.DeleteKeyword(ctx, keywordID, workspaceID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrKeywordNotFound
	}
	return nil
}

func (s *Service) ListArticles(ctx context.Context, workspaceID uuid.UUID) ([]ArticleDTO, error) {
	rows, err := s.repo.ListArticles(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	out := make([]ArticleDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toArticleDTO(row))
	}
	return out, nil
}

func (s *Service) GetArticle(ctx context.Context, workspaceID, articleID uuid.UUID) (*ArticleDTO, error) {
	row, err := s.repo.GetArticleByID(ctx, articleID, workspaceID)
	if err != nil {
		return nil, err
	}
	dto := toArticleDTO(*row)
	return &dto, nil
}

func (s *Service) GenerateArticle(ctx context.Context, workspaceID uuid.UUID, input GenerateArticleInput) (*ArticleDTO, error) {
	kw := strings.TrimSpace(input.TargetKeyword)
	if kw == "" {
		return nil, ErrTargetKeywordReq
	}
	topic := strings.TrimSpace(input.Topic)
	if topic == "" {
		topic = kw
	}

	brand := s.loadBrandContext(ctx, workspaceID)
	if strings.TrimSpace(input.ToneOverride) != "" {
		brand.BrandVoice = strings.TrimSpace(input.ToneOverride)
	}

	title, metaDesc, markdown := s.buildArticleContent(ctx, kw, topic, brand)
	slug := Slugify(title)
	score, checklist := ScoreArticle(title, metaDesc, slug, kw, markdown)
	checklistBytes, err := json.Marshal(checklist)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	row, err := s.repo.CreateArticle(ctx, db.CreateSEOArticleParams{
		ID:              database.UUIDToPgtype(id),
		WorkspaceID:     database.UUIDToPgtype(workspaceID),
		TargetKeyword:   kw,
		Title:           title,
		Slug:            slug,
		MetaDescription: metaDesc,
		ContentMarkdown: markdown,
		SeoScore:        int32(score),
		Checklist:       checklistBytes,
		Status:          "draft",
	})
	if err != nil {
		return nil, err
	}
	dto := toArticleDTO(*row)
	return &dto, nil
}

func (s *Service) UpdateArticle(ctx context.Context, workspaceID, articleID uuid.UUID, input UpdateArticleInput) (*ArticleDTO, error) {
	existing, err := s.repo.GetArticleByID(ctx, articleID, workspaceID)
	if err != nil {
		return nil, err
	}

	kw := strings.TrimSpace(input.TargetKeyword)
	if kw == "" {
		kw = existing.TargetKeyword
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, ErrArticleTitleRequired
	}
	slug := strings.TrimSpace(input.Slug)
	if slug == "" {
		slug = Slugify(title)
	} else {
		slug = Slugify(slug)
	}
	metaDesc := strings.TrimSpace(input.MetaDescription)
	markdown := input.ContentMarkdown
	status := strings.TrimSpace(strings.ToLower(input.Status))
	if status == "" {
		status = existing.Status
	}
	if status != "draft" && status != "ready" && status != "published" {
		return nil, ErrInvalidArticleStatus
	}

	score, checklist := ScoreArticle(title, metaDesc, slug, kw, markdown)
	checklistBytes, err := json.Marshal(checklist)
	if err != nil {
		return nil, err
	}

	row, err := s.repo.UpdateArticle(ctx, db.UpdateSEOArticleParams{
		ID:              database.UUIDToPgtype(articleID),
		WorkspaceID:     database.UUIDToPgtype(workspaceID),
		TargetKeyword:   kw,
		Title:           title,
		Slug:            slug,
		MetaDescription: metaDesc,
		ContentMarkdown: markdown,
		SeoScore:        int32(score),
		Checklist:       checklistBytes,
		Status:          status,
	})
	if err != nil {
		return nil, err
	}
	dto := toArticleDTO(*row)
	return &dto, nil
}

func (s *Service) DeleteArticle(ctx context.Context, workspaceID, articleID uuid.UUID) error {
	n, err := s.repo.DeleteArticle(ctx, articleID, workspaceID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrArticleNotFound
	}
	return nil
}

func (s *Service) loadBrandContext(ctx context.Context, workspaceID uuid.UUID) ai.BrandContext {
	brand := ai.BrandContext{
		BrandName:  "Your Brand",
		Industry:   "Digital Marketing",
		BrandVoice: "authoritative and helpful",
	}
	if s.brandKit == nil {
		return brand
	}
	kit, err := s.brandKit.GetByWorkspaceID(ctx, workspaceID)
	if err != nil {
		return brand
	}
	if strings.TrimSpace(kit.BrandName) != "" {
		brand.BrandName = kit.BrandName
	}
	if strings.TrimSpace(kit.Industry) != "" {
		brand.Industry = kit.Industry
	}
	if strings.TrimSpace(kit.BrandVoice) != "" {
		brand.BrandVoice = kit.BrandVoice
	}
	return brand
}

func (s *Service) buildArticleContent(ctx context.Context, kw, topic string, brand ai.BrandContext) (title, metaDesc, markdown string) {
	title = fmt.Sprintf("%s: Complete Guide for %s", capitalizeWords(kw), brand.BrandName)
	if len([]rune(title)) > 60 {
		title = fmt.Sprintf("%s Guide (%s)", capitalizeWords(kw), brand.BrandName)
	}
	if len([]rune(title)) < 30 {
		title = fmt.Sprintf("How to Master %s for Business Growth", capitalizeWords(kw))
	}

	metaDesc = fmt.Sprintf(
		"Discover practical strategies for %s in %s. Learn how %s helps teams drive measurable results with a %s approach.",
		kw, brand.Industry, brand.BrandName, brand.BrandVoice,
	)
	if len([]rune(metaDesc)) > 160 {
		runes := []rune(metaDesc)
		metaDesc = string(runes[:157]) + "..."
	}

	var aiSnippet string
	if s.aiGen != nil {
		variants, err := s.aiGen.GenerateCopy(ctx, ai.CopyRequest{
			Prompt:    fmt.Sprintf("Write an SEO blog intro and CTA about %s (%s) in a %s voice.", kw, topic, brand.BrandVoice),
			Preset:    "custom",
			MediaType: "poster",
			Brand:     brand,
		})
		if err == nil && len(variants) > 0 {
			aiSnippet = variants[0].Caption
		}
	}

	intro := fmt.Sprintf(
		"Building a repeatable strategy around **%s** is one of the highest-leverage moves for modern %s teams. At %s, we focus on clear, %s execution that turns organic search intent into qualified pipeline.",
		kw, brand.Industry, brand.BrandName, brand.BrandVoice,
	)
	if aiSnippet != "" {
		intro = aiSnippet + "\n\n" + intro
	}

	markdown = fmt.Sprintf(`# %s

%s

## Why %s Matters in %s

Searchers looking for %s are actively evaluating solutions, comparing workflows, and seeking trustworthy guidance. When your content answers those questions directly, you capture high-intent traffic without relying solely on paid acquisition.

To stand out in search results, align every section with real customer pain points. Focus on clarity, concrete examples, and measurable outcomes rather than generic filler.

## Step-by-Step Framework for %s

1. **Audit current performance:** Benchmark existing landing pages, conversion paths, and search impressions related to %s.
2. **Map search intent:** Separate informational research queries from commercial comparison pages so each URL serves one clear job.
3. **Optimize on-page structure:** Use descriptive H2 subheadings, concise paragraphs, and a compelling meta description that earns the click.
4. **Measure and iterate:** Track organic clicks, engaged time, and lead conversions every two weeks to refine your topic clusters.

## Common Pitfalls to Avoid

Many teams publish content around %s without connecting it to a clear next step. Avoid keyword stuffing, vague headlines, or burying your primary call to action below the fold. Keep your %s brand voice consistent from the opening hook to the final takeaway.

## Key Takeaways & Next Steps

Consistent execution around %s compounds month over month. Start with a focused pillar guide, link supporting articles back to your core offer, and monitor your on-page SEO checklist before publishing. Ready to put this into practice? Reach out to %s to accelerate your growth roadmap.
`, title, intro, capitalizeWords(kw), brand.Industry, kw, capitalizeWords(topic), kw, kw, brand.BrandVoice, kw, brand.BrandName)

	return title, metaDesc, markdown
}

type keywordCandidate struct {
	keyword    string
	intent     string
	volume     int32
	difficulty int32
}

func buildKeywordCandidates(seed, industry string) []keywordCandidate {
	base := strings.ToLower(strings.TrimSpace(seed))
	ind := strings.ToLower(strings.TrimSpace(industry))
	templates := []struct {
		pattern string
		intent  string
	}{
		{base, "informational"},
		{"best " + base + " tools", "commercial"},
		{base + " strategy guide", "informational"},
		{"how to optimize " + base, "informational"},
		{base + " for " + ind, "commercial"},
		{base + " pricing and roi", "transactional"},
	}

	out := make([]keywordCandidate, 0, len(templates))
	for _, t := range templates {
		kw := strings.TrimSpace(t.pattern)
		h := fnv.New32a()
		_, _ = h.Write([]byte(kw))
		sum := h.Sum32()
		vol := int32(400 + (sum % 4600))
		diff := int32(18 + (sum % 62))
		out = append(out, keywordCandidate{
			keyword:    kw,
			intent:     t.intent,
			volume:     vol,
			difficulty: diff,
		})
	}
	return out
}

func capitalizeWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

func toKeywordDTO(row db.SeoKeyword) KeywordDTO {
	return KeywordDTO{
		ID:              uuid.UUID(row.ID.Bytes).String(),
		WorkspaceID:     uuid.UUID(row.WorkspaceID.Bytes).String(),
		SeedTopic:       row.SeedTopic,
		Keyword:         row.Keyword,
		SearchIntent:    row.SearchIntent,
		SearchVolumeEst: row.SearchVolumeEst,
		DifficultyScore: row.DifficultyScore,
		IsTracked:       row.IsTracked,
		CreatedAt:       row.CreatedAt.Time.UTC().Format(time.RFC3339),
	}
}

func toArticleDTO(row db.SeoArticle) ArticleDTO {
	var checklist []ChecklistItem
	if len(row.Checklist) > 0 {
		_ = json.Unmarshal(row.Checklist, &checklist)
	}
	if checklist == nil {
		checklist = []ChecklistItem{}
	}
	return ArticleDTO{
		ID:              uuid.UUID(row.ID.Bytes).String(),
		WorkspaceID:     uuid.UUID(row.WorkspaceID.Bytes).String(),
		TargetKeyword:   row.TargetKeyword,
		Title:           row.Title,
		Slug:            row.Slug,
		MetaDescription: row.MetaDescription,
		ContentMarkdown: row.ContentMarkdown,
		SEOScore:        row.SeoScore,
		Checklist:       checklist,
		Status:          row.Status,
		CreatedAt:       row.CreatedAt.Time.UTC().Format(time.RFC3339),
		UpdatedAt:       row.UpdatedAt.Time.UTC().Format(time.RFC3339),
	}
}
