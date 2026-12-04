package social

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

var (
	ErrWhatsAppSendFailed = errors.New("whatsapp message send failed")
	ErrMetaLeadFetchFailed = errors.New("meta lead fetch failed")
)

type MetaLeadDetails struct {
	FullName string
	Email    string
	Phone    string
	Raw      map[string]any
}

type WhatsAppMessenger interface {
	SendText(ctx context.Context, phoneNumberID, accessToken, toPhone, body string) (string, error)
	FetchMetaLead(ctx context.Context, leadgenID, accessToken string) (*MetaLeadDetails, error)
}

func NewWhatsAppMessengerFromConfig(cfg config.SocialConfig, httpClient *http.Client) (WhatsAppMessenger, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	switch cfg.Mode {
	case config.ModeDisabled:
		return nil, ErrSocialDisabled
	case config.ModeMock:
		return &MockWhatsAppMessenger{}, nil
	case config.ModeLive:
		return &LiveWhatsAppMessenger{
			metaGraphURL:     strings.TrimRight(cfg.MetaGraphURL, "/"),
			whatsappGraphURL: strings.TrimRight(cfg.WhatsAppGraphURL, "/"),
			httpClient:       httpClient,
		}, nil
	default:
		return nil, fmt.Errorf("%w: mode=%q", ErrSocialDisabled, cfg.Mode)
	}
}

type MockWhatsAppMessenger struct {
	FailWith error
	Sent     []MockSentMessage
}

type MockSentMessage struct {
	PhoneNumberID string
	ToPhone       string
	Body          string
}

func (m *MockWhatsAppMessenger) SendText(_ context.Context, phoneNumberID, _, toPhone, body string) (string, error) {
	if m.FailWith != nil {
		return "", m.FailWith
	}
	if strings.TrimSpace(toPhone) == "" || strings.TrimSpace(body) == "" {
		return "", fmt.Errorf("%w: missing recipient or body", ErrWhatsAppSendFailed)
	}
	m.Sent = append(m.Sent, MockSentMessage{
		PhoneNumberID: phoneNumberID,
		ToPhone:       toPhone,
		Body:          body,
	})
	return fmt.Sprintf("wamid.mock_%s", uuid.NewString()[:8]), nil
}

func (m *MockWhatsAppMessenger) FetchMetaLead(_ context.Context, leadgenID, _ string) (*MetaLeadDetails, error) {
	if m.FailWith != nil {
		return nil, m.FailWith
	}
	return &MetaLeadDetails{
		FullName: "Meta Lead " + leadgenID,
	}, nil
}

type LiveWhatsAppMessenger struct {
	metaGraphURL     string
	whatsappGraphURL string
	httpClient       *http.Client
}

func (m *LiveWhatsAppMessenger) SendText(ctx context.Context, phoneNumberID, accessToken, toPhone, body string) (string, error) {
	if strings.TrimSpace(phoneNumberID) == "" || strings.TrimSpace(toPhone) == "" || strings.TrimSpace(body) == "" {
		return "", fmt.Errorf("%w: phoneNumberID, toPhone, and body are required", ErrWhatsAppSendFailed)
	}
	endpoint := fmt.Sprintf("%s/%s/messages", m.whatsappGraphURL, url.PathEscape(phoneNumberID))
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                strings.TrimSpace(toPhone),
		"type":              "text",
		"text": map[string]string{
			"preview_url": "false",
			"body":        body,
		},
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrWhatsAppSendFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("%w: status %d", ErrWhatsAppSendFailed, resp.StatusCode)
	}
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", fmt.Errorf("%w: decode: %v", ErrWhatsAppSendFailed, err)
	}
	if len(out.Messages) == 0 {
		return "", fmt.Errorf("%w: empty messages response", ErrWhatsAppSendFailed)
	}
	return out.Messages[0].ID, nil
}

func (m *LiveWhatsAppMessenger) FetchMetaLead(ctx context.Context, leadgenID, accessToken string) (*MetaLeadDetails, error) {
	if strings.TrimSpace(leadgenID) == "" || strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("%w: leadgenID and accessToken required", ErrMetaLeadFetchFailed)
	}
	endpoint := fmt.Sprintf("%s/%s?fields=id,created_time,field_data", m.metaGraphURL, url.PathEscape(leadgenID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMetaLeadFetchFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: status %d", ErrMetaLeadFetchFailed, resp.StatusCode)
	}
	var raw map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&raw); err != nil {
		return nil, fmt.Errorf("%w: decode: %v", ErrMetaLeadFetchFailed, err)
	}
	details := ExtractFieldData(raw)
	details.Raw = raw
	return details, nil
}

// ExtractFieldData parses Meta's field_data array into structured contact fields.
func ExtractFieldData(raw map[string]any) *MetaLeadDetails {
	details := &MetaLeadDetails{Raw: raw}
	items, ok := raw["field_data"].([]any)
	if !ok {
		return details
	}
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		values, _ := m["values"].([]any)
		if len(values) == 0 {
			continue
		}
		val, _ := values[0].(string)
		val = strings.TrimSpace(val)
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "full_name", "name":
			if details.FullName == "" {
				details.FullName = val
			}
		case "first_name":
			if details.FullName == "" {
				details.FullName = val
			}
		case "last_name":
			if details.FullName != "" && val != "" {
				details.FullName = details.FullName + " " + val
			} else if details.FullName == "" {
				details.FullName = val
			}
		case "email":
			if details.Email == "" {
				details.Email = val
			}
		case "phone_number", "phone", "mobile_number":
			if details.Phone == "" {
				details.Phone = val
			}
		}
	}
	return details
}
