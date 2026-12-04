package social

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

func TestMockWhatsAppMessenger(t *testing.T) {
	m, err := NewWhatsAppMessengerFromConfig(config.SocialConfig{Mode: config.ModeMock}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	id, err := m.SendText(context.Background(), "pn-123", "tok", "+15551234567", "Hello!")
	if err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty message ID")
	}
}

func TestLiveWhatsAppMessenger_SendTextAndFetchLead(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			var body string
			status := http.StatusNotFound
			if r.URL.Path == "/pn-999/messages" && r.Method == http.MethodPost {
				status = http.StatusOK
				body = `{"messages":[{"id":"wamid.live.1"}]}`
			} else if r.URL.Path == "/lead-777" && r.Method == http.MethodGet {
				status = http.StatusOK
				body = `{"id":"lead-777","field_data":[{"name":"full_name","values":["Ada Lovelace"]},{"name":"email","values":["ada@example.com"]},{"name":"phone_number","values":["+15559876543"]}]}`
			}
			return &http.Response{
				StatusCode: status,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(body)),
			}, nil
		}),
	}

	m, err := NewWhatsAppMessengerFromConfig(config.SocialConfig{
		Mode:             config.ModeLive,
		MetaGraphURL:     "https://graph.example.test",
		WhatsAppGraphURL: "https://graph.example.test",
	}, client)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	msgID, err := m.SendText(context.Background(), "pn-999", "secret-token", "+15551234567", "Hi Ada")
	if err != nil || msgID != "wamid.live.1" {
		t.Fatalf("SendText got (%q, %v), want (wamid.live.1, nil)", msgID, err)
	}

	lead, err := m.FetchMetaLead(context.Background(), "lead-777", "secret-token")
	if err != nil {
		t.Fatalf("FetchMetaLead failed: %v", err)
	}
	if lead.FullName != "Ada Lovelace" || lead.Email != "ada@example.com" || lead.Phone != "+15559876543" {
		t.Fatalf("unexpected lead details: %+v", lead)
	}
}
