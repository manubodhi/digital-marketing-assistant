package ads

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
	ErrAdsDisabled       = errors.New("paid ads launcher is disabled in this environment")
	ErrUnsupportedAdChan = errors.New("unsupported paid ad channel")
	ErrAdProviderFailed  = errors.New("paid ad provider request failed")
)

type Targeting struct {
	Locations        []string `json:"locations,omitempty"`
	AgeMin           int      `json:"ageMin,omitempty"`
	AgeMax           int      `json:"ageMax,omitempty"`
	Keywords         []string `json:"keywords,omitempty"`
	WhatsAppGreeting string   `json:"whatsappGreeting,omitempty"`
}

type LaunchRequest struct {
	Channel      string // meta | google | whatsapp
	Objective    string // traffic | lead_gen | search | pmax | click_to_whatsapp
	CampaignName string
	DailyBudget  float64
	AccountID    string
	AccessToken  string
	Targeting    Targeting
}

type StatusRequest struct {
	Channel            string
	ExternalCampaignID string
	AccountID          string
	AccessToken        string
	Status             string // active | paused
}

type Launcher interface {
	LaunchCampaign(ctx context.Context, req LaunchRequest) (externalCampaignID string, err error)
	SetCampaignStatus(ctx context.Context, req StatusRequest) error
}

func NewLauncherFromConfig(cfg config.SocialConfig, httpClient *http.Client) (Launcher, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	switch cfg.Mode {
	case config.ModeDisabled:
		return nil, ErrAdsDisabled
	case config.ModeMock:
		return &MockLauncher{}, nil
	case config.ModeLive:
		return &LiveLauncher{
			metaGraphURL:      strings.TrimRight(cfg.MetaGraphURL, "/"),
			googleAdsEndpoint: strings.TrimRight(cfg.GoogleAdsEndpoint, "/"),
			httpClient:        httpClient,
		}, nil
	default:
		return nil, fmt.Errorf("%w: mode=%q", ErrAdsDisabled, cfg.Mode)
	}
}

type MockLauncher struct {
	FailWith error
}

func (m *MockLauncher) LaunchCampaign(_ context.Context, req LaunchRequest) (string, error) {
	if m.FailWith != nil {
		return "", m.FailWith
	}
	if req.Channel != "meta" && req.Channel != "google" && req.Channel != "whatsapp" {
		return "", ErrUnsupportedAdChan
	}
	return fmt.Sprintf("mock_camp_%s_%s", req.Channel, uuid.NewString()[:8]), nil
}

func (m *MockLauncher) SetCampaignStatus(_ context.Context, _ StatusRequest) error {
	return m.FailWith
}

type LiveLauncher struct {
	metaGraphURL      string
	googleAdsEndpoint string
	httpClient        *http.Client
}

func (l *LiveLauncher) LaunchCampaign(ctx context.Context, req LaunchRequest) (string, error) {
	switch req.Channel {
	case "meta", "whatsapp":
		return l.launchMetaFamily(ctx, req)
	case "google":
		return l.launchGoogleAds(ctx, req)
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedAdChan, req.Channel)
	}
}

func (l *LiveLauncher) SetCampaignStatus(ctx context.Context, req StatusRequest) error {
	switch req.Channel {
	case "meta", "whatsapp":
		statusToken := "PAUSED"
		if req.Status == "active" {
			statusToken = "ACTIVE"
		}
		endpoint := fmt.Sprintf("%s/%s", l.metaGraphURL, req.ExternalCampaignID)
		var out map[string]any
		return l.doJSON(ctx, http.MethodPost, endpoint, req.AccessToken, map[string]string{"status": statusToken}, &out)
	case "google":
		statusToken := "PAUSED"
		if req.Status == "active" {
			statusToken = "ENABLED"
		}
		endpoint := fmt.Sprintf("%s/customers/%s/campaigns:mutate", l.googleAdsEndpoint, req.AccountID)
		payload := map[string]any{
			"operations": []map[string]any{
				{
					"update": map[string]string{
						"resourceName": fmt.Sprintf("customers/%s/campaigns/%s", req.AccountID, req.ExternalCampaignID),
						"status":       statusToken,
					},
					"updateMask": "status",
				},
			},
		}
		var out map[string]any
		return l.doJSON(ctx, http.MethodPost, endpoint, req.AccessToken, payload, &out)
	default:
		return ErrUnsupportedAdChan
	}
}

func (l *LiveLauncher) launchMetaFamily(ctx context.Context, req LaunchRequest) (string, error) {
	objective := "OUTCOME_TRAFFIC"
	switch req.Objective {
	case "lead_gen":
		objective = "OUTCOME_LEADS"
	case "click_to_whatsapp":
		objective = "OUTCOME_ENGAGEMENT"
	}

	endpoint := fmt.Sprintf("%s/act_%s/campaigns", l.metaGraphURL, strings.TrimPrefix(req.AccountID, "act_"))
	payload := map[string]any{
		"name":         req.CampaignName,
		"objective":    objective,
		"daily_budget": int64(req.DailyBudget * 100),
		"status":       "ACTIVE",
	}
	if req.Channel == "whatsapp" {
		payload["destination_type"] = "WHATSAPP"
		if req.Targeting.WhatsAppGreeting != "" {
			payload["greeting_text"] = req.Targeting.WhatsAppGreeting
		}
	}

	var out struct {
		ID string `json:"id"`
	}
	if err := l.doJSON(ctx, http.MethodPost, endpoint, req.AccessToken, payload, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

func (l *LiveLauncher) launchGoogleAds(ctx context.Context, req LaunchRequest) (string, error) {
	chanType := "SEARCH"
	if req.Objective == "pmax" {
		chanType = "PERFORMANCE_MAX"
	}
	endpoint := fmt.Sprintf("%s/customers/%s/campaigns:mutate", l.googleAdsEndpoint, req.AccountID)
	payload := map[string]any{
		"operations": []map[string]any{
			{
				"create": map[string]any{
					"name":                   req.CampaignName,
					"advertisingChannelType": chanType,
					"status":                 "ENABLED",
					"dailyBudgetMicros":      int64(req.DailyBudget * 1_000_000),
				},
			},
		},
	}

	var out struct {
		Results []struct {
			ResourceName string `json:"resourceName"`
		} `json:"results"`
	}
	if err := l.doJSON(ctx, http.MethodPost, endpoint, req.AccessToken, payload, &out); err != nil {
		return "", err
	}
	if len(out.Results) == 0 {
		return "", fmt.Errorf("%w: empty google ads mutate results", ErrAdProviderFailed)
	}
	return out.Results[0].ResourceName, nil
}

func (l *LiveLauncher) doJSON(ctx context.Context, method, endpoint, bearerToken string, payload any, dest any) error {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+bearerToken)

	resp, err := l.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAdProviderFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: status %d", ErrAdProviderFailed, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(dest)
}
