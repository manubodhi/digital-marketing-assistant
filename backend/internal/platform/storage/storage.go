package storage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
)

var (
	ErrInvalidObjectKey  = errors.New("invalid storage object key")
	ErrFileTooLarge      = errors.New("uploaded file exceeds maximum allowed size")
	ErrEmptyFile         = errors.New("uploaded file is empty")
	ErrUnsupportedMedia  = errors.New("only PNG, JPEG, and WebP images are supported")
	ErrStorageUploadFail = errors.New("failed to store object")
	ErrObjectNotFound    = errors.New("storage object not found")
)

type Store interface {
	Put(ctx context.Context, key, contentType string, data []byte) (publicURL string, err error)
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// SanitizeObjectKey cleans and verifies a relative object key against traversal attacks.
func SanitizeObjectKey(rawKey string) (string, error) {
	trimmed := strings.TrimSpace(strings.ReplaceAll(rawKey, "\\", "/"))
	if trimmed == "" || strings.HasPrefix(trimmed, "/") || strings.Contains(trimmed, "\x00") {
		return "", ErrInvalidObjectKey
	}
	cleaned := path.Clean(trimmed)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", ErrInvalidObjectKey
	}
	return cleaned, nil
}

// ValidateImageUpload inspects image magic bytes via http.DetectContentType and enforces size limits.
// SVG is explicitly excluded to prevent stored XSS payloads in uploaded brand assets.
func ValidateImageUpload(data []byte, maxBytes int64) (ext string, contentType string, err error) {
	if len(data) == 0 {
		return "", "", ErrEmptyFile
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return "", "", fmt.Errorf("%w (limit %d bytes)", ErrFileTooLarge, maxBytes)
	}

	detected := http.DetectContentType(data)
	switch detected {
	case "image/png":
		return ".png", "image/png", nil
	case "image/jpeg":
		return ".jpg", "image/jpeg", nil
	case "image/webp":
		return ".webp", "image/webp", nil
	default:
		return "", "", ErrUnsupportedMedia
	}
}
