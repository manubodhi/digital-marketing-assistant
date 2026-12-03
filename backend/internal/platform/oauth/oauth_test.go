package oauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(status int, payload interface{}) *http.Response {
	b, _ := json.Marshal(payload)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(b)),
	}
}

func TestGeneratePKCE_S256(t *testing.T) {
	verifier, challenge, err := GeneratePKCE()
	if err != nil {
		t.Fatalf("GeneratePKCE failed: %v", err)
	}
	if verifier == "" || challenge == "" || verifier == challenge {
		t.Fatalf("expected non-empty distinct verifier and challenge")
	}
	if ComputeS256Challenge(verifier) != challenge {
		t.Fatalf("ComputeS256Challenge mismatch")
	}
}

func TestNewRegistryFromConfig_GuardsMockInProd(t *testing.T) {
	_, err := NewRegistryFromConfig("production", map[string]config.OAuthProviderConfig{
		"google": {Mode: config.ModeMock},
	}, nil)
	if !errors.Is(err, config.ErrMockProviderInProd) {
		t.Fatalf("expected ErrMockProviderInProd, got %v", err)
	}

	reg, err := NewRegistryFromConfig("development", map[string]config.OAuthProviderConfig{
		"google":   {Mode: config.ModeMock, RedirectURL: "http://localhost:5173/oauth/callback/google"},
		"facebook": {Mode: config.ModeDisabled},
	}, nil)
	if err != nil {
		t.Fatalf("expected dev mock registry, got %v", err)
	}

	list := reg.List()
	if len(list) != 1 || list[0].Provider != "google" || list[0].Mode != "mock" {
		t.Fatalf("expected only enabled google provider, got %+v", list)
	}

	if _, err := reg.Get("facebook"); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("expected disabled facebook provider to return ErrProviderNotFound, got %v", err)
	}
}

func TestGoogleAndFacebookProviders_ExchangeAndProfile(t *testing.T) {
	googleClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/token":
				bodyBytes, _ := io.ReadAll(r.Body)
				form, _ := url.ParseQuery(string(bodyBytes))
				if form.Get("code_verifier") != "pkce-secret" || form.Get("client_secret") != "g-secret" {
					return jsonResponse(http.StatusUnauthorized, map[string]string{"error": "invalid_client"}), nil
				}
				return jsonResponse(http.StatusOK, map[string]string{"access_token": "g-access-tok"}), nil
			case "/userinfo":
				if r.Header.Get("Authorization") != "Bearer g-access-tok" {
					return jsonResponse(http.StatusUnauthorized, map[string]string{"error": "unauthorized"}), nil
				}
				return jsonResponse(http.StatusOK, map[string]interface{}{
					"sub":            "google-123",
					"email":          "Jane@Acme.com",
					"email_verified": true,
					"name":           "Jane Google",
				}), nil
			default:
				return jsonResponse(http.StatusNotFound, map[string]string{}), nil
			}
		}),
	}

	gp := NewGoogleProvider(config.OAuthProviderConfig{
		Mode:         config.ModeLive,
		ClientID:     "g-client",
		ClientSecret: "g-secret",
		RedirectURL:  "https://app.example.com/oauth/callback/google",
		AuthURL:      "https://google.mock.test/auth",
		TokenURL:     "https://google.mock.test/token",
		UserInfoURL:  "https://google.mock.test/userinfo",
	}, googleClient)

	authURL := gp.AuthCodeURL("state-1", "chal-1")
	parsedURL, _ := url.Parse(authURL)
	if parsedURL.Query().Get("code_challenge_method") != "S256" || parsedURL.Query().Get("state") != "state-1" {
		t.Fatalf("unexpected google AuthCodeURL: %s", authURL)
	}

	gProfile, err := gp.ExchangeAndFetchProfile(context.Background(), "auth-code", "pkce-secret")
	if err != nil {
		t.Fatalf("google exchange failed: %v", err)
	}
	if gProfile.ProviderUserID != "google-123" || gProfile.Email != "jane@acme.com" || !gProfile.EmailVerified {
		t.Fatalf("unexpected google profile: %+v", gProfile)
	}

	// Facebook Graph API test verifying appsecret_proof and fail-safe EmailVerified=false
	fbClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/token":
				return jsonResponse(http.StatusOK, map[string]string{"access_token": "fb-access-tok"}), nil
			case "/me":
				expectedProof := computeAppSecretProof("fb-access-tok", "fb-secret")
				if r.URL.Query().Get("appsecret_proof") != expectedProof {
					return jsonResponse(http.StatusForbidden, map[string]string{"error": "bad proof"}), nil
				}
				return jsonResponse(http.StatusOK, map[string]string{
					"id":    "fb-999",
					"name":  "Jane Meta",
					"email": "fbuser@acme.com",
				}), nil
			default:
				return jsonResponse(http.StatusNotFound, map[string]string{}), nil
			}
		}),
	}

	fp := NewFacebookProvider(config.OAuthProviderConfig{
		Mode:         config.ModeLive,
		ClientID:     "fb-client",
		ClientSecret: "fb-secret",
		RedirectURL:  "https://app.example.com/oauth/callback/facebook",
		AuthURL:      "https://fb.mock.test/auth",
		TokenURL:     "https://fb.mock.test/token",
		UserInfoURL:  "https://fb.mock.test/me",
	}, fbClient)

	fbProfile, err := fp.ExchangeAndFetchProfile(context.Background(), "fb-code", "pkce-secret")
	if err != nil {
		t.Fatalf("facebook exchange failed: %v", err)
	}
	if fbProfile.ProviderUserID != "fb-999" || fbProfile.EmailVerified || !strings.EqualFold(fbProfile.Email, "fbuser@acme.com") {
		t.Fatalf("unexpected facebook profile: %+v", fbProfile)
	}
}
