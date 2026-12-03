package oauth

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

// DevMockProvider allows full local development/testing of OAuth login and linking without external IdP credentials.
type DevMockProvider struct {
	name        string
	displayName string
	redirectURL string
}

func NewMockProvider(name, displayName, redirectURL string) *DevMockProvider {
	cleanName := strings.ToLower(strings.TrimSpace(name))
	if displayName == "" && len(cleanName) > 0 {
		displayName = strings.ToUpper(cleanName[:1]) + cleanName[1:]
	}
	return &DevMockProvider{
		name:        cleanName,
		displayName: displayName,
		redirectURL: redirectURL,
	}
}

func (p *DevMockProvider) Name() string                 { return p.name }
func (p *DevMockProvider) DisplayName() string          { return p.displayName }
func (p *DevMockProvider) Mode() config.IntegrationMode { return config.ModeMock }

func (p *DevMockProvider) AuthCodeURL(state, _ string) string {
	u, err := url.Parse(p.redirectURL)
	if err != nil {
		return p.redirectURL
	}
	q := u.Query()
	q.Set("code", fmt.Sprintf("mock_%s_demo", p.name))
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String()
}

func (p *DevMockProvider) ExchangeAndFetchProfile(_ context.Context, code, _ string) (*UserProfile, error) {
	prefix := fmt.Sprintf("mock_%s_", p.name)
	if !strings.HasPrefix(code, prefix) {
		return nil, fmt.Errorf("%w: invalid mock authorization code", ErrInvalidOAuthCode)
	}
	suffix := strings.TrimPrefix(code, prefix)
	if suffix == "" {
		suffix = "demo"
	}

	email := fmt.Sprintf("%s.%s@oauth.local", p.name, strings.ToLower(suffix))
	if strings.Contains(suffix, "@") {
		email = strings.ToLower(suffix)
	}

	return &UserProfile{
		Provider:       p.name,
		ProviderUserID: fmt.Sprintf("mock-uid-%s-%s", p.name, strings.ToLower(suffix)),
		Email:          email,
		EmailVerified:  p.name == "google",
		FullName:       fmt.Sprintf("%s Demo User", p.displayName),
	}, nil
}
