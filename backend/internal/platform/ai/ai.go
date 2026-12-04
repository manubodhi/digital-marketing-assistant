package ai

import (
	"context"
	"errors"
)

var (
	ErrAIDisabled       = errors.New("AI creative generation is disabled in this environment")
	ErrUnsupportedAI    = errors.New("unsupported AI provider")
	ErrProviderRequest  = errors.New("AI provider request failed")
	ErrInvalidDimension = errors.New("unsupported aspect ratio")
)

type BrandContext struct {
	BrandName      string
	Industry       string
	PrimaryColor   string
	SecondaryColor string
	AccentColor    string
	BrandVoice     string
	HeadingFont    string
	BodyFont       string
}

type CopyVariant struct {
	Tone     string   `json:"tone"`
	Headline string   `json:"headline"`
	Caption  string   `json:"caption"`
	CTA      string   `json:"cta"`
	Hashtags []string `json:"hashtags"`
}

type CopyRequest struct {
	Prompt    string
	Preset    string
	MediaType string
	Brand     BrandContext
}

type ImageRequest struct {
	Prompt      string
	Preset      string
	AspectRatio string
	Brand       BrandContext
}

type Generator interface {
	ProviderName() string
	GenerateCopy(ctx context.Context, req CopyRequest) ([]CopyVariant, error)
	GenerateBackground(ctx context.Context, req ImageRequest) ([]byte, error)
}

func DimensionsForAspectRatio(aspectRatio string) (width, height int, err error) {
	switch aspectRatio {
	case "1:1":
		return 1080, 1080, nil
	case "4:5":
		return 1080, 1350, nil
	case "9:16":
		return 1080, 1920, nil
	case "16:9":
		return 1920, 1080, nil
	default:
		return 0, 0, ErrInvalidDimension
	}
}
