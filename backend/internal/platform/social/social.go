package social

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

var (
	ErrSocialDisabled      = errors.New("social publishing is disabled in this environment")
	ErrUnsupportedPlatform = errors.New("unsupported social publishing platform")
	ErrPublishFailed       = errors.New("social platform publish failed")
)

type PublishRequest struct {
	Platform    string
	AccountID   string
	AccessToken string
	Caption     string
	MediaType   string // poster | reel
	ImageURL    string
	VideoURL    string
}

type Publisher interface {
	Publish(ctx context.Context, req PublishRequest) (externalPostID string, err error)
}

func NewPublisherFromConfig(cfg config.SocialConfig, httpClient *http.Client) (Publisher, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	switch cfg.Mode {
	case config.ModeDisabled:
		return nil, ErrSocialDisabled
	case config.ModeMock:
		return &MockPublisher{}, nil
	case config.ModeLive:
		return &LivePublisher{
			metaGraphURL:     strings.TrimRight(cfg.MetaGraphURL, "/"),
			whatsappGraphURL: strings.TrimRight(cfg.WhatsAppGraphURL, "/"),
			httpClient:       httpClient,
		}, nil
	default:
		return nil, fmt.Errorf("%w: mode=%q", ErrSocialDisabled, cfg.Mode)
	}
}

type MockPublisher struct {
	FailWith error
}

func (m *MockPublisher) Publish(_ context.Context, req PublishRequest) (string, error) {
	if m.FailWith != nil {
		return "", m.FailWith
	}
	if strings.TrimSpace(req.Platform) == "" {
		return "", ErrUnsupportedPlatform
	}
	return fmt.Sprintf("mock_%s_%s", req.Platform, uuid.NewString()[:8]), nil
}

type LivePublisher struct {
	metaGraphURL     string
	whatsappGraphURL string
	httpClient       *http.Client
}

func (p *LivePublisher) Publish(ctx context.Context, req PublishRequest) (string, error) {
	switch req.Platform {
	case "meta":
		return p.publishMetaPage(ctx, req)
	case "instagram":
		return p.publishInstagram(ctx, req)
	case "whatsapp":
		return p.publishWhatsApp(ctx, req)
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedPlatform, req.Platform)
	}
}

func (p *LivePublisher) publishMetaPage(ctx context.Context, req PublishRequest) (string, error) {
	endpoint := fmt.Sprintf("%s/%s/photos", p.metaGraphURL, req.AccountID)
	payload := map[string]string{
		"message": req.Caption,
		"url":     req.ImageURL,
	}
	if req.MediaType == "reel" && req.VideoURL != "" {
		endpoint = fmt.Sprintf("%s/%s/videos", p.metaGraphURL, req.AccountID)
		payload = map[string]string{
			"description": req.Caption,
			"file_url":    req.VideoURL,
		}
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := p.postJSON(ctx, endpoint, req.AccessToken, payload, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

func (p *LivePublisher) publishInstagram(ctx context.Context, req PublishRequest) (string, error) {
	// Step 1: Create IG media container
	containerEndpoint := fmt.Sprintf("%s/%s/media", p.metaGraphURL, req.AccountID)
	containerPayload := map[string]string{
		"caption":   req.Caption,
		"image_url": req.ImageURL,
	}
	if req.MediaType == "reel" && req.VideoURL != "" {
		containerPayload = map[string]string{
			"caption":    req.Caption,
			"media_type": "REELS",
			"video_url":  req.VideoURL,
		}
	}
	var containerResp struct {
		ID string `json:"id"`
	}
	if err := p.postJSON(ctx, containerEndpoint, req.AccessToken, containerPayload, &containerResp); err != nil {
		return "", err
	}

	// Step 2: Publish IG media container
	pubEndpoint := fmt.Sprintf("%s/%s/media_publish", p.metaGraphURL, req.AccountID)
	var pubResp struct {
		ID string `json:"id"`
	}
	if err := p.postJSON(ctx, pubEndpoint, req.AccessToken, map[string]string{"creation_id": containerResp.ID}, &pubResp); err != nil {
		return "", err
	}
	return pubResp.ID, nil
}

func (p *LivePublisher) publishWhatsApp(ctx context.Context, req PublishRequest) (string, error) {
	endpoint := fmt.Sprintf("%s/%s/messages", p.whatsappGraphURL, req.AccountID)
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"type":              "text",
		"text":              map[string]string{"body": req.Caption},
	}
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := p.postJSON(ctx, endpoint, req.AccessToken, payload, &out); err != nil {
		return "", err
	}
	if len(out.Messages) == 0 {
		return "", fmt.Errorf("%w: empty whatsapp message response", ErrPublishFailed)
	}
	return out.Messages[0].ID, nil
}

func (p *LivePublisher) postJSON(ctx context.Context, endpoint, bearerToken string, payload any, dest any) error {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+bearerToken)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrPublishFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: status %d", ErrPublishFailed, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(dest); err != nil {
		return fmt.Errorf("%w: decode response: %v", ErrPublishFailed, err)
	}
	return nil
}
