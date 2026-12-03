package oauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

const (
	defaultFacebookAuthURL     = "https://www.facebook.com/v21.0/dialog/oauth"
	defaultFacebookTokenURL    = "https://graph.facebook.com/v21.0/oauth/access_token"
	defaultFacebookUserInfoURL = "https://graph.facebook.com/v21.0/me"
)

type FacebookProvider struct {
	cfg        config.OAuthProviderConfig
	httpClient *http.Client
}

func NewFacebookProvider(cfg config.OAuthProviderConfig, httpClient *http.Client) *FacebookProvider {
	if cfg.DisplayName == "" {
		cfg.DisplayName = "Facebook"
	}
	if cfg.AuthURL == "" {
		cfg.AuthURL = defaultFacebookAuthURL
	}
	if cfg.TokenURL == "" {
		cfg.TokenURL = defaultFacebookTokenURL
	}
	if cfg.UserInfoURL == "" {
		cfg.UserInfoURL = defaultFacebookUserInfoURL
	}
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"email", "public_profile"}
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &FacebookProvider{cfg: cfg, httpClient: httpClient}
}

func (p *FacebookProvider) Name() string                 { return "facebook" }
func (p *FacebookProvider) DisplayName() string          { return p.cfg.DisplayName }
func (p *FacebookProvider) Mode() config.IntegrationMode { return config.ModeLive }

func (p *FacebookProvider) AuthCodeURL(state, codeChallenge string) string {
	q := url.Values{}
	q.Set("client_id", p.cfg.ClientID)
	q.Set("redirect_uri", p.cfg.RedirectURL)
	q.Set("response_type", "code")
	q.Set("scope", strings.Join(p.cfg.Scopes, ","))
	q.Set("state", state)
	q.Set("code_challenge", codeChallenge)
	q.Set("code_challenge_method", "S256")
	return p.cfg.AuthURL + "?" + q.Encode()
}

func (p *FacebookProvider) ExchangeAndFetchProfile(ctx context.Context, code, codeVerifier string) (*UserProfile, error) {
	form := url.Values{}
	form.Set("client_id", p.cfg.ClientID)
	form.Set("client_secret", p.cfg.ClientSecret)
	form.Set("redirect_uri", p.cfg.RedirectURL)
	form.Set("code", code)
	form.Set("code_verifier", codeVerifier)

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
		return nil, fmt.Errorf("%w: facebook token endpoint returned %d", ErrInvalidOAuthCode, tokenResp.StatusCode)
	}

	var tokenPayload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenPayload); err != nil || tokenPayload.AccessToken == "" {
		return nil, fmt.Errorf("%w: invalid token response", ErrInvalidOAuthCode)
	}

	meURL, err := url.Parse(p.cfg.UserInfoURL)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid userinfo url", ErrInvalidOAuthCode)
	}
	q := meURL.Query()
	q.Set("fields", "id,name,email")
	q.Set("appsecret_proof", computeAppSecretProof(tokenPayload.AccessToken, p.cfg.ClientSecret))
	meURL.RawQuery = q.Encode()

	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, meURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: build me request: %v", ErrInvalidOAuthCode, err)
	}
	userReq.Header.Set("Authorization", "Bearer "+tokenPayload.AccessToken)

	userResp, err := p.httpClient.Do(userReq)
	if err != nil {
		return nil, fmt.Errorf("%w: profile fetch failed: %v", ErrInvalidOAuthCode, err)
	}
	defer func() { _ = userResp.Body.Close() }()

	if userResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: facebook profile endpoint returned %d", ErrInvalidOAuthCode, userResp.StatusCode)
	}

	var profilePayload struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(userResp.Body).Decode(&profilePayload); err != nil {
		return nil, fmt.Errorf("%w: decode profile: %v", ErrInvalidOAuthCode, err)
	}
	if strings.TrimSpace(profilePayload.ID) == "" {
		return nil, fmt.Errorf("%w: missing facebook user id", ErrInvalidOAuthCode)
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
		ProviderUserID: profilePayload.ID,
		Email:          email,
		// Facebook Graph /me does not assert an email_verified claim; fail safe for Pre-ATO prevention.
		EmailVerified: false,
		FullName:      fullName,
	}, nil
}

func computeAppSecretProof(accessToken, appSecret string) string {
	mac := hmac.New(sha256.New, []byte(appSecret))
	_, _ = mac.Write([]byte(accessToken))
	return hex.EncodeToString(mac.Sum(nil))
}
