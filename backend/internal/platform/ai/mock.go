package ai

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

type MockGenerator struct{}

func NewMockGenerator() *MockGenerator {
	return &MockGenerator{}
}

func (m *MockGenerator) ProviderName() string {
	return "mock"
}

func (m *MockGenerator) GenerateCopy(_ context.Context, req CopyRequest) ([]CopyVariant, error) {
	brand := strings.TrimSpace(req.Brand.BrandName)
	if brand == "" {
		brand = "Your Brand"
	}
	industry := strings.TrimSpace(req.Brand.Industry)
	if industry == "" {
		industry = "Brand"
	}
	voice := strings.TrimSpace(req.Brand.BrandVoice)
	if voice == "" {
		voice = "Professional"
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		prompt = "Discover something extraordinary today"
	}

	tagRoot := sanitizeHashtag(brand)
	indTag := sanitizeHashtag(industry)
	presetTag, presetHeadline, presetCTA := presetCopyDefaults(req.Preset, brand)

	baseTags := []string{"#" + tagRoot, "#" + indTag, "#" + presetTag, "#MarketingAI"}
	if req.MediaType == "reel" {
		baseTags = append(baseTags, "#Reels", "#ShortFormVideo")
	}

	return []CopyVariant{
		{
			Tone:     fmt.Sprintf("%s • Promotional", voice),
			Headline: presetHeadline,
			Caption:  fmt.Sprintf("%s — %s Built for %s lovers with signature %s polish.", prompt, presetHeadline, strings.ToLower(industry), brand),
			CTA:      presetCTA,
			Hashtags: baseTags,
		},
		{
			Tone:     fmt.Sprintf("%s • Storytelling", voice),
			Headline: fmt.Sprintf("Crafted by %s", brand),
			Caption:  fmt.Sprintf("Every detail matters. Explore how %s brings '%s' to life in a %s voice.", brand, prompt, strings.ToLower(voice)),
			CTA:      "Explore Collection",
			Hashtags: append([]string{"#BrandStory"}, baseTags[:3]...),
		},
		{
			Tone:     fmt.Sprintf("%s • Urgency", voice),
			Headline: fmt.Sprintf("Limited Offer: %s", brand),
			Caption:  fmt.Sprintf("Don't miss out on %s from %s. Tap below while featured campaign slots last.", prompt, brand),
			CTA:      "Claim Offer Now",
			Hashtags: append([]string{"#LimitedTime"}, baseTags[:3]...),
		},
	}, nil
}

func (m *MockGenerator) GenerateBackground(_ context.Context, req ImageRequest) ([]byte, error) {
	w, h, err := DimensionsForAspectRatio(req.AspectRatio)
	if err != nil {
		return nil, err
	}

	cPrimary := ParseHexColorOrDefault(req.Brand.PrimaryColor, color.RGBA{99, 102, 241, 255})
	cSecondary := ParseHexColorOrDefault(req.Brand.SecondaryColor, color.RGBA{15, 23, 42, 255})
	cAccent := ParseHexColorOrDefault(req.Brand.AccentColor, color.RGBA{245, 158, 11, 255})

	// Render at 1/2 scale then let compositor scale smoothly for fast deterministic generation.
	sw, sh := w/2, h/2
	img := image.NewRGBA(image.Rect(0, 0, sw, sh))

	glowX := float64(sw) * 0.72
	glowY := float64(sh) * 0.28
	maxGlowDist := math.Hypot(float64(sw), float64(sh)) * 0.65

	for y := 0; y < sh; y++ {
		ty := float64(y) / float64(sh)
		for x := 0; x < sw; x++ {
			tx := float64(x) / float64(sw)
			base := blendColor(cSecondary, cPrimary, 0.55*tx+0.45*ty)

			dist := math.Hypot(float64(x)-glowX, float64(y)-glowY)
			if dist < maxGlowDist {
				strength := math.Pow(1.0-(dist/maxGlowDist), 2.2) * 0.45
				base = blendColor(base, cAccent, strength)
			}

			// Subtle architectural diagonal band
			diag := math.Abs((tx * 0.8) + (ty * 0.4) - 0.6)
			if diag < 0.08 {
				band := (1.0 - diag/0.08) * 0.14
				base = blendColor(base, color.RGBA{255, 255, 255, 255}, band)
			}

			img.SetRGBA(x, y, base)
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func presetCopyDefaults(preset, brand string) (tag, headline, cta string) {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "diwali":
		return "DiwaliSale", fmt.Sprintf("Illuminate Diwali with %s", brand), "Shop Festive Drop"
	case "new_year":
		return "NewYear2027", fmt.Sprintf("Fresh Start, New Heights with %s", brand), "Start Your Year"
	case "flash_sale":
		return "FlashSale", fmt.Sprintf("%s 48-Hour Flash Sale", brand), "Grab 30% Off"
	case "product_launch":
		return "NewLaunch", fmt.Sprintf("Introducing the New %s", brand), "See What's New"
	default:
		return "DailyPost", fmt.Sprintf("Elevate Every Moment with %s", brand), "Learn More"
	}
}

func sanitizeHashtag(input string) string {
	var b strings.Builder
	for _, r := range input {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "Brand"
	}
	return b.String()
}
