package token

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenManager_GenerateAndVerify(t *testing.T) {
	tm := NewTokenManager("super-secret-jwt-key-minimum-32-bytes!", 15*time.Minute)
	uid, _ := uuid.NewV7()

	tok, err := tm.GenerateAccessToken(uid, "user@example.com")
	if err != nil {
		t.Fatalf("expected token generation to succeed: %v", err)
	}

	claims, err := tm.VerifyToken(tok)
	if err != nil {
		t.Fatalf("expected token verification to succeed: %v", err)
	}

	if claims.UserID != uid || claims.Email != "user@example.com" {
		t.Errorf("claims mismatch: got %+v", claims)
	}
}

func TestTokenManager_ExpiredToken(t *testing.T) {
	tm := NewTokenManager("super-secret-jwt-key-minimum-32-bytes!", -1*time.Minute)
	uid, _ := uuid.NewV7()

	tok, err := tm.GenerateAccessToken(uid, "user@example.com")
	if err != nil {
		t.Fatalf("expected token generation to succeed: %v", err)
	}

	if _, err := tm.VerifyToken(tok); err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken for expired token, got %v", err)
	}
}

func TestOpaqueTokenGenerationAndHash(t *testing.T) {
	raw1, hash1, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	raw2, hash2, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if raw1 == "" || len(hash1) != 64 {
		t.Errorf("expected non-empty token and 64-char sha256 hex, got len=%d", len(hash1))
	}
	if raw1 == raw2 || hash1 == hash2 {
		t.Errorf("expected unique opaque tokens on successive calls")
	}
	if HashToken(raw1) != hash1 {
		t.Errorf("HashToken deterministic check failed")
	}
}
