package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

var (
	ErrProviderNotFound         = errors.New("oauth provider is not configured or enabled")
	ErrInvalidOAuthCode         = errors.New("oauth authorization code exchange failed")
	ErrProviderEmailUnavailable = errors.New("oauth provider did not return an email address")
)

type UserProfile struct {
	Provider       string
	ProviderUserID string
	Email          string
	EmailVerified  bool
	FullName       string
}

type ProviderDescriptor struct {
	Provider    string `json:"provider"`
	DisplayName string `json:"displayName"`
	Mode        string `json:"mode"`
}

type Provider interface {
	Name() string
	DisplayName() string
	Mode() config.IntegrationMode
	AuthCodeURL(state, codeChallenge string) string
	ExchangeAndFetchProfile(ctx context.Context, code, codeVerifier string) (*UserProfile, error)
}

// GeneratePKCE creates a 256-bit random code_verifier and its RFC 7636 S256 code_challenge.
func GeneratePKCE() (verifier, challenge string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("failed to generate PKCE verifier: %w", err)
	}
	verifier = base64.RawURLEncoding.EncodeToString(buf)
	challenge = ComputeS256Challenge(verifier)
	return verifier, challenge, nil
}

// ComputeS256Challenge computes BASE64URL-ENCODE(SHA256(verifier)).
func ComputeS256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
