package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	ExpectedIssuer        = "digital-marketing-assistant"
	TokenPurposeAccess    = "access"
	TokenPurposeMFAChal   = "mfa_challenge"
	TokenPurposeOAuthStat = "oauth_state"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
)

type UserClaims struct {
	UserID  uuid.UUID `json:"user_id"`
	Email   string    `json:"email"`
	Purpose string    `json:"purpose,omitempty"`
	jwt.RegisteredClaims
}

type OAuthStateClaims struct {
	Provider     string     `json:"provider"`
	Intent       string     `json:"intent"`
	LinkUserID   *uuid.UUID `json:"link_user_id,omitempty"`
	SafeRedirect string     `json:"safe_redirect,omitempty"`
	Nonce        string     `json:"nonce"`
	Purpose      string     `json:"purpose"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secretKey     []byte
	tokenDuration time.Duration
}

func NewTokenManager(secretKey string, duration time.Duration) *TokenManager {
	return &TokenManager{
		secretKey:     []byte(secretKey),
		tokenDuration: duration,
	}
}

// GenerateAccessToken creates a signed HS256 JWT for the user
func (m *TokenManager) GenerateAccessToken(userID uuid.UUID, email string) (string, error) {
	now := time.Now().UTC()
	claims := UserClaims{
		UserID:  userID,
		Email:   email,
		Purpose: TokenPurposeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.tokenDuration)),
			Issuer:    ExpectedIssuer,
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signed, nil
}

// GenerateMFAChallengeToken creates a short-lived (5-minute) single-purpose pre-2FA challenge JWT.
func (m *TokenManager) GenerateMFAChallengeToken(userID uuid.UUID, email string) (string, error) {
	now := time.Now().UTC()
	claims := UserClaims{
		UserID:  userID,
		Email:   email,
		Purpose: TokenPurposeMFAChal,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
			Issuer:    ExpectedIssuer,
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign MFA challenge token: %w", err)
	}

	return signed, nil
}

// VerifyToken validates the HS256 JWT signature, issuer, purpose, and extracts access claims.
func (m *TokenManager) VerifyToken(tokenString string) (*UserClaims, error) {
	claims, err := m.parseClaims(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Purpose != TokenPurposeAccess {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// VerifyMFAChallengeToken validates a pre-2FA challenge JWT and rejects regular access tokens.
func (m *TokenManager) VerifyMFAChallengeToken(tokenString string) (*UserClaims, error) {
	claims, err := m.parseClaims(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Purpose != TokenPurposeMFAChal {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// GenerateOAuthStateToken creates a short-lived (10-minute) signed state JWT bound to CSRF nonce & PKCE flow.
func (m *TokenManager) GenerateOAuthStateToken(provider, intent string, linkUserID *uuid.UUID, safeRedirect, nonce string) (string, error) {
	now := time.Now().UTC()
	claims := OAuthStateClaims{
		Provider:     provider,
		Intent:       intent,
		LinkUserID:   linkUserID,
		SafeRedirect: safeRedirect,
		Nonce:        nonce,
		Purpose:      TokenPurposeOAuthStat,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
			Issuer:    ExpectedIssuer,
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign oauth state token: %w", err)
	}
	return signed, nil
}

// VerifyOAuthStateToken validates a short-lived OAuth state JWT and rejects access/MFA tokens.
func (m *TokenManager) VerifyOAuthStateToken(tokenString string) (*OAuthStateClaims, error) {
	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		&OAuthStateClaims{},
		func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return m.secretKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(ExpectedIssuer),
	)
	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := parsedToken.Claims.(*OAuthStateClaims)
	if !ok || !parsedToken.Valid || claims.Purpose != TokenPurposeOAuthStat {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (m *TokenManager) parseClaims(tokenString string) (*UserClaims, error) {
	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		&UserClaims{},
		func(t *jwt.Token) (interface{}, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return m.secretKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(ExpectedIssuer),
	)

	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := parsedToken.Claims.(*UserClaims)
	if !ok || !parsedToken.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// GenerateOpaqueToken generates a cryptographically random 256-bit token and its SHA-256 hex digest.
func GenerateOpaqueToken() (rawToken string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("failed to generate random token: %w", err)
	}
	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	tokenHash = HashToken(rawToken)
	return rawToken, tokenHash, nil
}

// HashToken returns the lowercase hex-encoded SHA-256 digest of a raw token.
func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}
