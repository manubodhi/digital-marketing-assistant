package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriodSeconds = 30
	totpDigits        = 6
	totpSkewSteps     = 1 // +/- 30s tolerance
)

var (
	ErrInvalidTOTPSecret = errors.New("invalid TOTP base32 secret")
)

var base32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateTOTPSecret creates a 160-bit cryptographically random secret encoded in Base32 (no padding).
func GenerateTOTPSecret() (string, error) {
	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil {
		return "", fmt.Errorf("failed to generate totp secret: %w", err)
	}
	return base32NoPad.EncodeToString(secret), nil
}

// BuildOTPAuthURI builds a standard otpauth://totp URI compatible with authenticator apps.
func BuildOTPAuthURI(issuer, accountEmail, base32Secret string) string {
	label := url.PathEscape(issuer + ":" + accountEmail)
	q := url.Values{}
	q.Set("secret", base32Secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return fmt.Sprintf("otpauth://totp/%s?%s", label, q.Encode())
}

// GenerateTOTPCode computes the 6-digit RFC 6238 TOTP value for a given timestamp.
func GenerateTOTPCode(base32Secret string, t time.Time) (string, error) {
	counter := uint64(t.UTC().Unix() / totpPeriodSeconds)
	return generateHOTP(base32Secret, counter)
}

// VerifyTOTPCode verifies a 6-digit TOTP code using constant-time comparison with +/- 1 step clock skew.
func VerifyTOTPCode(base32Secret, code string, now time.Time) bool {
	normalized := strings.TrimSpace(code)
	if len(normalized) != totpDigits {
		return false
	}
	for i := 0; i < len(normalized); i++ {
		if normalized[i] < '0' || normalized[i] > '9' {
			return false
		}
	}

	step := now.UTC().Unix() / totpPeriodSeconds
	for offset := -totpSkewSteps; offset <= totpSkewSteps; offset++ {
		candidateStep := step + int64(offset)
		if candidateStep < 0 {
			continue
		}
		expected, err := generateHOTP(base32Secret, uint64(candidateStep))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(normalized), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

func generateHOTP(base32Secret string, counter uint64) (string, error) {
	cleaned := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(base32Secret), " ", ""))
	key, err := base32NoPad.DecodeString(cleaned)
	if err != nil || len(key) == 0 {
		return "", ErrInvalidTOTPSecret
	}

	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	truncated := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])

	otp := truncated % 1_000_000
	return fmt.Sprintf("%06d", otp), nil
}

// NormalizeBackupCode normalizes user input (uppercase, strips spaces and hyphens).
func NormalizeBackupCode(code string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(code))
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	return cleaned
}

// HashBackupCode returns the lowercase SHA-256 hex digest of a normalized backup code.
func HashBackupCode(code string) string {
	sum := sha256.Sum256([]byte(NormalizeBackupCode(code)))
	return hex.EncodeToString(sum[:])
}

// GenerateBackupCodes creates N single-use formatted recovery codes (XXXX-XXXX) and their SHA-256 hashes.
func GenerateBackupCodes(count int) ([]string, []string, error) {
	if count <= 0 {
		return nil, nil, errors.New("backup code count must be positive")
	}

	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // unambiguous Crockford-like subset
	plain := make([]string, 0, count)
	hashes := make([]string, 0, count)
	buf := make([]byte, 8)

	for i := 0; i < count; i++ {
		if _, err := rand.Read(buf); err != nil {
			return nil, nil, fmt.Errorf("failed to generate backup code: %w", err)
		}
		var raw strings.Builder
		for j := 0; j < 8; j++ {
			raw.WriteByte(alphabet[int(buf[j])%len(alphabet)])
		}
		s := raw.String()
		formatted := s[:4] + "-" + s[4:]
		plain = append(plain, formatted)
		hashes = append(hashes, HashBackupCode(formatted))
	}

	return plain, hashes, nil
}
