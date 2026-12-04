package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("JWT_SECRET")
	os.Unsetenv("APP_ENV")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error for dev defaults, got %v", err)
	}

	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("expected default env development, got %s", cfg.Environment)
	}
	if cfg.DatabaseURL == "" {
		t.Errorf("expected non-empty default DatabaseURL")
	}
	if cfg.JWTSecret == "" {
		t.Errorf("expected non-empty default JWTSecret")
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("APP_ENV", "production")
	os.Setenv("JWT_SECRET", "prod-super-secret-jwt-key-minimum-32-bytes!")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("APP_ENV")
		os.Unsetenv("JWT_SECRET")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error with valid prod config, got %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.Port)
	}
	if cfg.Environment != "production" {
		t.Errorf("expected env production, got %s", cfg.Environment)
	}
}

func TestLoad_FailsInProductionWithoutSecret(t *testing.T) {
	os.Setenv("APP_ENV", "production")
	os.Unsetenv("JWT_SECRET")
	defer os.Unsetenv("APP_ENV")

	_, err := Load()
	if !errors.Is(err, ErrMissingJWTSecret) {
		t.Fatalf("expected ErrMissingJWTSecret, got %v", err)
	}
}

func TestLoad_FailsWithShortSecret(t *testing.T) {
	os.Setenv("APP_ENV", "production")
	os.Setenv("JWT_SECRET", "too-short")
	defer func() {
		os.Unsetenv("APP_ENV")
		os.Unsetenv("JWT_SECRET")
	}()

	_, err := Load()
	if !errors.Is(err, ErrWeakJWTSecret) {
		t.Fatalf("expected ErrWeakJWTSecret, got %v", err)
	}
}

func TestLoadWithOptions_JSONLayeringAndValidation(t *testing.T) {
	dir := t.TempDir()
	baseJSON := `{"port":"8080","integrations":{"oauth":{"google":{"mode":"disabled","clientId":"base-id"}}}}`
	devJSON := `{"integrations":{"oauth":{"google":{"mode":"mock"}}}}`
	localJSON := `{"port":"8888","integrations":{"oauth":{"google":{"clientId":"local-id"}}}}`

	if err := os.WriteFile(filepath.Join(dir, "base.json"), []byte(baseJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "development.json"), []byte(devJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "local.json"), []byte(localJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	// Dev loads base -> development -> local, overridden by env
	cfg, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			if k == "OAUTH_GOOGLE_CLIENT_SECRET" {
				return "super-secret-value", true
			}
			return "", false
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8888" || cfg.Integrations.OAuth["google"].ClientID != "local-id" {
		t.Fatalf("expected local.json overrides in dev, got port=%s clientId=%s", cfg.Port, cfg.Integrations.OAuth["google"].ClientID)
	}

	// Secrets must never appear in JSON serialization or summary
	b, _ := json.Marshal(cfg)
	if strings.Contains(string(b), "super-secret-value") || strings.Contains(cfg.RedactedSummary(), "super-secret-value") {
		t.Fatalf("secret leaked in marshaled config or redacted summary")
	}

	// Production rejects mock mode and skips local.json
	if _, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			env := map[string]string{
				"APP_ENV":           "production",
				"JWT_SECRET":        "prod-super-secret-jwt-key-minimum-32-bytes!",
				"OAUTH_GOOGLE_MODE": "mock",
			}
			v, ok := env[k]
			return v, ok
		},
	}); !errors.Is(err, ErrMockProviderInProd) {
		t.Fatalf("expected ErrMockProviderInProd, got %v", err)
	}

	// Live mode without secret fails closed
	if _, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			env := map[string]string{
				"APP_ENV":                "production",
				"JWT_SECRET":             "prod-super-secret-jwt-key-minimum-32-bytes!",
				"OAUTH_GOOGLE_MODE":      "live",
				"OAUTH_GOOGLE_CLIENT_ID": "prod-id",
			}
			v, ok := env[k]
			return v, ok
		},
	}); !errors.Is(err, ErrIncompleteProviderConfig) {
		t.Fatalf("expected ErrIncompleteProviderConfig, got %v", err)
	}

	// Live mode in prod with non-HTTPS redirect rejects cleanly
	if _, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			env := map[string]string{
				"APP_ENV":                    "production",
				"JWT_SECRET":                 "prod-super-secret-jwt-key-minimum-32-bytes!",
				"OAUTH_GOOGLE_MODE":          "live",
				"OAUTH_GOOGLE_CLIENT_ID":     "prod-id",
				"OAUTH_GOOGLE_CLIENT_SECRET": "prod-secret",
				"OAUTH_GOOGLE_REDIRECT_URL":  "http://localhost:5173/oauth/callback/google",
			}
			v, ok := env[k]
			return v, ok
		},
	}); !errors.Is(err, ErrInsecureRedirectURL) {
		t.Fatalf("expected ErrInsecureRedirectURL, got %v", err)
	}
}

func TestLoadWithOptions_AIAndStorageConfig(t *testing.T) {
	dir := t.TempDir()

	// Production rejects mock AI mode
	if _, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			env := map[string]string{
				"APP_ENV":     "production",
				"JWT_SECRET":  "prod-super-secret-jwt-key-minimum-32-bytes!",
				"AI_MODE":     "mock",
				"AI_PROVIDER": "mock",
			}
			v, ok := env[k]
			return v, ok
		},
	}); !errors.Is(err, ErrMockProviderInProd) {
		t.Fatalf("expected ErrMockProviderInProd for mock AI in prod, got %v", err)
	}

	// Live gemini without key fails closed
	if _, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			env := map[string]string{
				"APP_ENV":     "production",
				"JWT_SECRET":  "prod-super-secret-jwt-key-minimum-32-bytes!",
				"AI_MODE":     "live",
				"AI_PROVIDER": "gemini",
			}
			v, ok := env[k]
			return v, ok
		},
	}); !errors.Is(err, ErrInvalidAIConfig) {
		t.Fatalf("expected ErrInvalidAIConfig for missing Gemini API key, got %v", err)
	}

	// Valid live S3 + Gemini config loads and redacts secrets
	cfg, err := LoadWithOptions(LoadOptions{
		ConfigDir: dir,
		LookupEnv: func(k string) (string, bool) {
			env := map[string]string{
				"APP_ENV":                  "production",
				"JWT_SECRET":               "prod-super-secret-jwt-key-minimum-32-bytes!",
				"AI_MODE":                  "live",
				"AI_PROVIDER":              "gemini",
				"AI_GEMINI_API_KEY":        "gemini-top-secret-key",
				"STORAGE_MODE":             "s3",
				"STORAGE_S3_ENDPOINT":      "https://s3.us-east-1.amazonaws.com",
				"STORAGE_S3_BUCKET":        "assets",
				"STORAGE_PUBLIC_BASE_URL":  "https://cdn.example.com",
				"STORAGE_S3_ACCESS_KEY_ID": "AKIA123",
				"STORAGE_S3_SECRET_ACCESS_KEY": "s3-super-secret",
			}
			v, ok := env[k]
			return v, ok
		},
	})
	if err != nil {
		t.Fatalf("expected valid prod S3+Gemini config, got %v", err)
	}
	b, _ := json.Marshal(cfg)
	if strings.Contains(string(b), "gemini-top-secret-key") || strings.Contains(string(b), "s3-super-secret") {
		t.Fatalf("API/S3 secrets leaked in JSON marshal")
	}
	if strings.Contains(cfg.RedactedSummary(), "gemini-top-secret-key") {
		t.Fatalf("Gemini key leaked in summary")
	}
}
