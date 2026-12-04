package ai

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

func NewGeneratorFromConfig(cfg config.AIConfig, httpClient *http.Client) (Generator, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	switch cfg.Mode {
	case config.ModeDisabled:
		return nil, ErrAIDisabled
	case config.ModeMock:
		return NewMockGenerator(), nil
	case config.ModeLive:
		switch strings.ToLower(strings.TrimSpace(cfg.Provider)) {
		case "gemini":
			return NewGeminiGenerator(cfg.GeminiEndpoint, cfg.GeminiAPIKey, cfg.CopyModel, cfg.ImageModel, httpClient), nil
		case "ideogram":
			return NewIdeogramGenerator(cfg.IdeogramEndpoint, cfg.IdeogramAPIKey, cfg.ImageModel, httpClient), nil
		default:
			return nil, fmt.Errorf("%w: %q", ErrUnsupportedAI, cfg.Provider)
		}
	default:
		return nil, fmt.Errorf("%w: mode=%q", ErrUnsupportedAI, cfg.Mode)
	}
}

func NewReelRendererFromConfig(cfg config.AIConfig) ReelRenderer {
	if strings.EqualFold(cfg.VideoMode, "ffmpeg") && strings.TrimSpace(cfg.FFmpegPath) != "" {
		return NewFFmpegReelRenderer(cfg.FFmpegPath)
	}
	return NewPureGoReelRenderer()
}
