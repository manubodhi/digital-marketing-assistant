package crypto

import (
	"bytes"
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestAESGCM_RoundTripAndTamperRejection(t *testing.T) {
	var key [32]byte
	for i := range key {
		key[i] = byte(i + 1)
	}
	plaintext := []byte("JBSWY3DPEHPK3PXP")

	enc, err := EncryptAESGCM(key, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM failed: %v", err)
	}
	if bytes.Equal(enc, plaintext) {
		t.Fatalf("expected encrypted bytes to differ from plaintext")
	}

	dec, err := DecryptAESGCM(key, enc)
	if err != nil {
		t.Fatalf("DecryptAESGCM failed: %v", err)
	}
	if !bytes.Equal(dec, plaintext) {
		t.Fatalf("expected %q, got %q", plaintext, dec)
	}

	// Tamper ciphertext byte
	enc[len(enc)-1] ^= 0xff
	if _, err := DecryptAESGCM(key, enc); err == nil {
		t.Fatalf("expected tampered ciphertext to fail authentication")
	}

	// Wrong key fails
	var wrongKey [32]byte
	if _, err := DecryptAESGCM(wrongKey, enc); err == nil {
		t.Fatalf("expected wrong key decryption to fail")
	}
}

func TestTOTP_RFC6238VectorAndSkewWindow(t *testing.T) {
	// RFC 6238 SHA1 test vector secret: ASCII "12345678901234567890"
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))

	// T = 59s -> counter 1 -> expected 8-digit 94287082, 6-digit = 287082
	ts := time.Unix(59, 0).UTC()
	code, err := GenerateTOTPCode(secret, ts)
	if err != nil {
		t.Fatalf("GenerateTOTPCode failed: %v", err)
	}
	if code != "287082" {
		t.Fatalf("expected RFC 6238 6-digit code 287082, got %s", code)
	}

	// Verify exact match
	if !VerifyTOTPCode(secret, code, ts) {
		t.Fatalf("expected exact TOTP verification to pass")
	}

	// Verify +/- 30s skew tolerance
	if !VerifyTOTPCode(secret, code, ts.Add(30*time.Second)) {
		t.Fatalf("expected +1 step skew TOTP verification to pass")
	}
	if !VerifyTOTPCode(secret, code, ts.Add(-30*time.Second)) {
		t.Fatalf("expected -1 step skew TOTP verification to pass")
	}

	// Outside +/- 1 step fails
	if VerifyTOTPCode(secret, code, ts.Add(90*time.Second)) {
		t.Fatalf("expected +3 step TOTP verification to fail")
	}

	// Invalid format fails
	if VerifyTOTPCode(secret, "abcdef", ts) {
		t.Fatalf("expected non-numeric code to fail")
	}
}

func TestBackupCodes_GenerationAndNormalization(t *testing.T) {
	plain, hashes, err := GenerateBackupCodes(10)
	if err != nil {
		t.Fatalf("GenerateBackupCodes failed: %v", err)
	}
	if len(plain) != 10 || len(hashes) != 10 {
		t.Fatalf("expected 10 backup codes, got %d/%d", len(plain), len(hashes))
	}

	// Formatting & case-insensitive/dashless hash equivalence
	sample := plain[0]
	if len(sample) != 9 || sample[4] != '-' {
		t.Fatalf("expected XXXX-XXXX format, got %q", sample)
	}
	dashlessLower := strings.ToLower(strings.ReplaceAll(sample, "-", ""))
	if HashBackupCode(dashlessLower) != hashes[0] {
		t.Fatalf("expected normalized backup code hash to match")
	}
}
