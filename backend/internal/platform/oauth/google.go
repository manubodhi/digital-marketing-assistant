package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

const (
	defaultGoogleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultGoogleTokenURL    = "https://oauth2.googleapis.com/token"
	defaultGoogleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

type GoogleProvider struct {
	cfg        config.OAuthProviderConfig
	httpClient *http.Client
}

func NewGoogleProvider(cfg config.OAuthProviderConfig, httpClient *http.Client) *GoogleProvider {
	if cfg.DisplayName == "" {
		cfg.DisplayName = "Google"
	}
	if cfg.AuthURL == "" {
		cfg.AuthURL = defaultGoogleAuthURL
	}
	if cfg.TokenURL == "" {
		cfg.TokenURL = defaultGoogleTokenURL
	}
	if cfg.UserInfoURL == "" {
		cfg.UserInfoURL = defaultGoogleUserInfoURL
	}
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"openid", "email", "profile"}
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &GoogleProvider{cfg: cfg, httpClient: httpClient}
}

func (p *GoogleProvider) Name() string                 { return "google" }
func (p *GoogleProvider) DisplayName() string          { return p.cfg.DisplayName }
func (p *GoogleProvider) Mode() config.IntegrationMode { return config.ModeLive }

func (p *GoogleProvider) AuthCodeURL(state, codeChallenge string) string {
	q := url.Values{}
	q.Set("client_id", p.cfg.ClientID)
	q.Set("redirect_uri", p.cfg.RedirectURL)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(p.cfg.Scopes, " "))
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	q.Set("access_type", "online")
	q.Set("prompt", "select_account")
	return p.cfg.AuthURL + "?" + q.Encode()
}

func (p *GoogleProvider) ExchangeAndFetchProfile(ctx context.Context, code, codeVerifier string) (*UserProfile, error) {
	form := url.Values{}
	form.Set("client_id", p.cfg.ClientID)
	form.Set("client_secret", p.cfg.ClientSecret)
	form.Set("code", code)
	form.Set("code_verifier", codeVerifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", p.cfg.RedirectURL)

	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("%w: build token request: %v", ErrInvalidOAuthCode, err)
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	tokenResp, err := p.httpClient.Do(tokenReq)
	if err != nil {
		return nil, fmt.Errorf("%w: token exchange failed: %v", ErrInvalidOAuthCode, err)
	}
	defer func() { _ = tokenResp.Body.Close() }()

	if tokenResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: google token endpoint returned %d", ErrInvalidOAuthCode, tokenResp.StatusCode)
	}

	var tokenPayload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenPayload); err != nil || tokenPayload.AccessToken == "" {
		return nil, fmt.Errorf("%w: invalid token response", ErrInvalidOAuthCode)
	}

	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.cfg.UserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: build userinfo request: %v", ErrInvalidOAuthCode, err)
	}
	userReq.Header.Set("Authorization", "Bearer "+tokenPayload.AccessToken)

	userResp, err := p.httpClient.Do(userReq)
	if err != nil {
		return nil, fmt.Errorf("%w: userinfo fetch failed: %v", ErrInvalidOAuthCode, err)
	}
	defer func() { _ = userResp.Body.Close() }()

	if userResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: userinfo returned %d", ErrInvalidOAuthCode, userResp.StatusCode)
	}

	var profilePayload struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.NewDecoder(userResp.Body).Decode(&profilePayload); err != nil {
		return nil, fmt.Errorf("%w: decode userinfo: %v", ErrInvalidOAuthCode, err)
	}
	if strings.TrimSpace(profilePayload.Sub) == "" {
		return nil, fmt.Errorf("%w: missing sub claim", ErrInvalidOAuthCode)
	}
	email := strings.TrimSpace(strings.ToLower(profilePayload.Email))
	if email == "" {
		return nil, ErrProviderEmailUnavailable
	}

	fullName := strings.TrimSpace(profilePayload.Name)
	if fullName == "" {
		fullName = email
	}

	return &UserProfile{
		Provider:       p.Name(),
		ProviderUserID: profilePayload.Sub,
		Email:          email,
		EmailVerified:  profilePayload.EmailVerified,
		FullName:       fullName,
	}, nil
}
