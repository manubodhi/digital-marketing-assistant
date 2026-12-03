package storage

import (
	"fmt"
	"net/http"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

// NewStoreFromConfig constructs the configured plug-and-play object store (local disk vs S3-compatible).
func NewStoreFromConfig(cfg config.StorageConfig, httpClient *http.Client) (Store, error) {
	switch cfg.Mode {
	case "", "local":
		return NewLocalStore(cfg.LocalDir, cfg.PublicBaseURL)
	case "s3":
		return NewS3Store(
			cfg.S3Endpoint,
			cfg.S3Bucket,
			cfg.S3Region,
			cfg.S3AccessKeyID,
			cfg.S3SecretKey,
			cfg.PublicBaseURL,
			httpClient,
		), nil
	default:
		return nil, fmt.Errorf("unsupported storage mode: %s", cfg.Mode)
	}
}
