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

func TestTokenManager_MFAChallengePurposeIsolation(t *testing.T) {
	tm := NewTokenManager("super-secret-jwt-key-minimum-32-bytes!", 15*time.Minute)
	uid, _ := uuid.NewV7()

	mfaTok, err := tm.GenerateMFAChallengeToken(uid, "user@example.com")
	if err != nil {
		t.Fatalf("expected MFA challenge token generation to succeed: %v", err)
	}

	// Challenge token MUST NOT verify as regular access token
	if _, err := tm.VerifyToken(mfaTok); err != ErrInvalidToken {
		t.Fatalf("expected VerifyToken to reject MFA challenge token, got %v", err)
	}

	// Challenge token MUST verify as MFA challenge
	claims, err := tm.VerifyMFAChallengeToken(mfaTok)
	if err != nil {
		t.Fatalf("expected VerifyMFAChallengeToken to succeed, got %v", err)
	}
	if claims.UserID != uid {
		t.Fatalf("expected user ID %s, got %s", uid, claims.UserID)
	}

	// Regular access token MUST NOT verify as MFA challenge
	accessTok, err := tm.GenerateAccessToken(uid, "user@example.com")
	if err != nil {
		t.Fatalf("expected access token generation to succeed: %v", err)
	}
	if _, err := tm.VerifyMFAChallengeToken(accessTok); err != ErrInvalidToken {
		t.Fatalf("expected VerifyMFAChallengeToken to reject access token, got %v", err)
	}

	stateTok, err := tm.GenerateOAuthStateToken("google", "link", &uid, "/ws/security", "nonce-123")
	if err != nil {
		t.Fatalf("GenerateOAuthStateToken failed: %v", err)
	}
	if _, err := tm.VerifyToken(stateTok); err != ErrInvalidToken {
		t.Fatalf("expected VerifyToken to reject OAuth state token, got %v", err)
	}
	if _, err := tm.VerifyOAuthStateToken(accessTok); err != ErrInvalidToken {
		t.Fatalf("expected VerifyOAuthStateToken to reject access token, got %v", err)
	}
	stateClaims, err := tm.VerifyOAuthStateToken(stateTok)
	if err != nil || stateClaims.Provider != "google" || stateClaims.Nonce != "nonce-123" || *stateClaims.LinkUserID != uid {
		t.Fatalf("unexpected oauth state claims: %+v err=%v", stateClaims, err)
	}
}
