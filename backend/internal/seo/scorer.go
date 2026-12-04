package seo

import (
	"fmt"
	"regexp"
	"strings"
)

type ChecklistItem struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify produces a clean URL slug from a title or keyword.
func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	s = nonAlnumRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "seo-article"
	}
	return s
}

// ScoreArticle evaluates an article against 8 on-page SEO checks and returns a 0-100 score.
func ScoreArticle(title, metaDesc, slug, targetKeyword, markdown string) (int, []ChecklistItem) {
	kw := strings.ToLower(strings.TrimSpace(targetKeyword))
	titleLower := strings.ToLower(strings.TrimSpace(title))
	metaLower := strings.ToLower(strings.TrimSpace(metaDesc))
	slugLower := strings.ToLower(strings.TrimSpace(slug))
	bodyLower := strings.ToLower(markdown)

	words := strings.Fields(markdown)
	wordCount := len(words)

	titleLen := len([]rune(strings.TrimSpace(title)))
	metaLen := len([]rune(strings.TrimSpace(metaDesc)))

	hasH2 := strings.Contains(markdown, "\n## ") || strings.HasPrefix(strings.TrimSpace(markdown), "## ")
	kwSlug := Slugify(kw)

	kwOccurrences := 0
	if kw != "" {
		kwOccurrences = strings.Count(bodyLower, kw)
	}
	density := 0.0
	if wordCount > 0 && kw != "" {
		kwWords := len(strings.Fields(kw))
		density = (float64(kwOccurrences*kwWords) / float64(wordCount)) * 100.0
	}

	checks := []ChecklistItem{
		{
			ID:     "title_length",
			Label:  "SEO Title Length (30-60 chars)",
			Passed: titleLen >= 30 && titleLen <= 60,
			Detail: fmt.Sprintf("%d characters", titleLen),
		},
		{
			ID:     "title_keyword",
			Label:  "Target Keyword in Title",
			Passed: kw != "" && strings.Contains(titleLower, kw),
			Detail: ternary(kw != "" && strings.Contains(titleLower, kw), "Included in title", "Missing from title"),
		},
		{
			ID:     "meta_length",
			Label:  "Meta Description Length (120-160 chars)",
			Passed: metaLen >= 120 && metaLen <= 160,
			Detail: fmt.Sprintf("%d characters", metaLen),
		},
		{
			ID:     "meta_keyword",
			Label:  "Target Keyword in Meta Description",
			Passed: kw != "" && strings.Contains(metaLower, kw),
			Detail: ternary(kw != "" && strings.Contains(metaLower, kw), "Included in meta description", "Missing from meta description"),
		},
		{
			ID:     "slug_keyword",
			Label:  "Target Keyword in URL Slug",
			Passed: kwSlug != "" && strings.Contains(slugLower, kwSlug),
			Detail: "/" + slugLower,
		},
		{
			ID:     "headings",
			Label:  "Structured H2 Subheadings",
			Passed: hasH2,
			Detail: ternary(hasH2, "Contains H2 sections", "Add ## subheadings"),
		},
		{
			ID:     "word_count",
			Label:  "Minimum Word Count (300+ words)",
			Passed: wordCount >= 300,
			Detail: fmt.Sprintf("%d words", wordCount),
		},
		{
			ID:     "keyword_density",
			Label:  "Healthy Keyword Density (0.5% - 3.0%)",
			Passed: density >= 0.5 && density <= 3.0,
			Detail: fmt.Sprintf("%.1f%% (%d occurrences)", density, kwOccurrences),
		},
	}

	passedCount := 0
	for _, c := range checks {
		if c.Passed {
			passedCount++
		}
	}
	score := (passedCount * 100) / len(checks)
	return score, checks
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
