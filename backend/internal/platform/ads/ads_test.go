package ads

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewLauncherFromConfig_And_Mock(t *testing.T) {
	if _, err := NewLauncherFromConfig(config.SocialConfig{Mode: config.ModeDisabled}, nil); !errors.Is(err, ErrAdsDisabled) {
		t.Fatalf("expected ErrAdsDisabled, got %v", err)
	}

	launcher, err := NewLauncherFromConfig(config.SocialConfig{Mode: config.ModeMock}, nil)
	if err != nil {
		t.Fatal(err)
	}
	id, err := launcher.LaunchCampaign(context.Background(), LaunchRequest{
		Channel:      "whatsapp",
		Objective:    "click_to_whatsapp",
		CampaignName: "Diwali WhatsApp Leads",
		DailyBudget:  25,
	})
	if err != nil || !strings.HasPrefix(id, "mock_camp_whatsapp_") {
		t.Fatalf("unexpected mock campaign launch: id=%s err=%v", id, err)
	}
}

func TestLiveLauncher_MetaGoogleWhatsAppContracts(t *testing.T) {
	var seenURLs []string
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			seenURLs = append(seenURLs, r.URL.Path)
			if strings.Contains(r.URL.Path, "campaigns:mutate") {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(`{"results":[{"resourceName":"customers/123/campaigns/999"}]}`)),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{"id":"meta_camp_777"}`)),
			}, nil
		}),
	}

	launcher, err := NewLauncherFromConfig(config.SocialConfig{
		Mode:              config.ModeLive,
		MetaGraphURL:      "https://graph.facebook.com/v21.0",
		GoogleAdsEndpoint: "https://googleads.googleapis.com/v17",
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	metaID, err := launcher.LaunchCampaign(context.Background(), LaunchRequest{
		Channel:      "meta",
		Objective:    "lead_gen",
		CampaignName: "Meta Lead Form",
		DailyBudget:  50,
		AccountID:    "998877",
		AccessToken:  "tok-meta",
	})
	if err != nil || metaID != "meta_camp_777" {
		t.Fatalf("meta launch failed: id=%s err=%v", metaID, err)
	}

	googleID, err := launcher.LaunchCampaign(context.Background(), LaunchRequest{
		Channel:      "google",
		Objective:    "pmax",
		CampaignName: "Google PMax",
		DailyBudget:  40,
		AccountID:    "123-456-7890",
		AccessToken:  "tok-gads",
	})
	if err != nil || !strings.Contains(googleID, "campaigns/999") {
		t.Fatalf("google launch failed: id=%s err=%v", googleID, err)
	}

	if err := launcher.SetCampaignStatus(context.Background(), StatusRequest{
		Channel:            "meta",
		ExternalCampaignID: metaID,
		AccessToken:        "tok-meta",
		Status:             "paused",
	}); err != nil {
		t.Fatalf("pause failed: %v", err)
	}

	if len(seenURLs) != 3 {
		t.Fatalf("expected 3 HTTP calls, got %v", seenURLs)
	}
}
