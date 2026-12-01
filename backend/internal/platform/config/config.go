package config

import (
	"crypto/sha256"
	"errors"
	"os"
	"strings"
)

const devJWTSecret = "dev-insecure-jwt-secret-change-in-production-min-32-bytes"

var (
	ErrMissingJWTSecret      = errors.New("JWT_SECRET must be set in non-development environments")
	ErrWeakJWTSecret         = errors.New("JWT_SECRET must be at least 32 bytes long")
	ErrWeakTOTPEncryptionKey = errors.New("TOTP_ENCRYPTION_KEY must be at least 32 bytes long")
)

type Config struct {
	Port               string
	DatabaseURL        string
	JWTSecret          string
	TOTPEncryptionKey  [32]byte
	Environment        string
	FrontendURL        string
	CORSAllowedOrigins []string
	CookieSecure       bool
}

func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgrespassword@127.0.0.1:5432/marketing_assistant?sslmode=disable"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if env != "development" {
			return nil, ErrMissingJWTSecret
		}
		jwtSecret = devJWTSecret
	} else {
		if env != "development" && jwtSecret == devJWTSecret {
			return nil, ErrMissingJWTSecret
		}
		if len(jwtSecret) < 32 {
			return nil, ErrWeakJWTSecret
		}
	}

	frontendURL := strings.TrimRight(os.Getenv("FRONTEND_URL"), "/")
	if frontendURL == "" {
		frontendURL = "http://localhost:5173"
	}

	rawOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	var origins []string
	if rawOrigins == "" {
		origins = []string{"http://localhost:5173", "http://localhost:3000", "http://127.0.0.1:4173"}
	} else {
		for _, o := range strings.Split(rawOrigins, ",") {
			trimmed := strings.TrimSpace(o)
			if trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
	}

	var totpEncKey [32]byte
	rawTOTPKey := os.Getenv("TOTP_ENCRYPTION_KEY")
	if rawTOTPKey != "" {
		if len(rawTOTPKey) < 32 {
			return nil, ErrWeakTOTPEncryptionKey
		}
		totpEncKey = sha256.Sum256([]byte(rawTOTPKey))
	} else {
		totpEncKey = sha256.Sum256([]byte("totp-aes-gcm-v1:" + jwtSecret))
	}

	return &Config{
		Port:               port,
		DatabaseURL:        dbURL,
		JWTSecret:          jwtSecret,
		TOTPEncryptionKey:  totpEncKey,
		Environment:        env,
		FrontendURL:        frontendURL,
		CORSAllowedOrigins: origins,
		CookieSecure:       env != "development",
	}, nil
}
