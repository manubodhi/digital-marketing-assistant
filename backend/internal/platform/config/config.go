package config

import (
	"errors"
	"os"
)

const devJWTSecret = "dev-insecure-jwt-secret-change-in-production-min-32-bytes"

var (
	ErrMissingJWTSecret = errors.New("JWT_SECRET must be set in non-development environments")
	ErrWeakJWTSecret    = errors.New("JWT_SECRET must be at least 32 bytes long")
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	Environment string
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

	return &Config{
		Port:        port,
		DatabaseURL: dbURL,
		JWTSecret:   jwtSecret,
		Environment: env,
	}, nil
}
