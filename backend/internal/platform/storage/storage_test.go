package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestValidateImageUpload_MagicBytesAndSize(t *testing.T) {
	pngHeader := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 32)...)
	ext, ct, err := ValidateImageUpload(pngHeader, 5*1024*1024)
	if err != nil || ext != ".png" || ct != "image/png" {
		t.Fatalf("expected valid PNG, got ext=%s ct=%s err=%v", ext, ct, err)
	}

	// Reject SVG XSS payload
	svgPayload := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if _, _, err := ValidateImageUpload(svgPayload, 5*1024*1024); !errors.Is(err, ErrUnsupportedMedia) {
		t.Fatalf("expected ErrUnsupportedMedia for SVG payload, got %v", err)
	}

	// Reject oversized payload
	if _, _, err := ValidateImageUpload(pngHeader, 10); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}

	// Reject empty payload
	if _, _, err := ValidateImageUpload(nil, 1024); !errors.Is(err, ErrEmptyFile) {
		t.Fatalf("expected ErrEmptyFile, got %v", err)
	}
}

func TestLocalStore_PutDeleteAndTraversalGuard(t *testing.T) {
	dir := t.TempDir()
	store, err := NewLocalStore(dir, "http://localhost:8080/uploads")
	if err != nil {
		t.Fatalf("NewLocalStore failed: %v", err)
	}

	url, err := store.Put(context.Background(), "workspaces/ws-1/logo.png", "image/png", []byte("png-bytes"))
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if url != "http://localhost:8080/uploads/workspaces/ws-1/logo.png" {
		t.Fatalf("unexpected public URL: %s", url)
	}

	content, err := os.ReadFile(filepath.Join(dir, "workspaces", "ws-1", "logo.png"))
	if err != nil || string(content) != "png-bytes" {
		t.Fatalf("expected written file content, got %q err=%v", content, err)
	}

	got, err := store.Get(context.Background(), "workspaces/ws-1/logo.png")
	if err != nil || string(got) != "png-bytes" {
		t.Fatalf("store.Get failed: got=%q err=%v", got, err)
	}

	// Traversal attempts must fail cleanly
	for _, badKey := range []string{"../etc/passwd", "/etc/passwd", "workspaces/../../secret.png", ""} {
		if _, err := store.Put(context.Background(), badKey, "image/png", []byte("x")); !errors.Is(err, ErrInvalidObjectKey) {
			t.Fatalf("expected ErrInvalidObjectKey for %q, got %v", badKey, err)
		}
	}

	if err := store.Delete(context.Background(), "workspaces/ws-1/logo.png"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "workspaces", "ws-1", "logo.png")); !os.IsNotExist(err) {
		t.Fatalf("expected file to be deleted")
	}
}

func TestS3Store_SigV4SigningPutAndDelete(t *testing.T) {
	var seenMethods []string
	var seenAuthHeader string
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			seenMethods = append(seenMethods, r.Method)
			seenAuthHeader = r.Header.Get("Authorization")
			if r.Header.Get("x-amz-date") == "" || r.Header.Get("x-amz-content-sha256") == "" {
				return &http.Response{StatusCode: http.StatusForbidden, Body: io.NopCloser(bytes.NewReader(nil))}, nil
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(nil))}, nil
		}),
	}

	s3 := NewS3Store("https://s3.us-east-1.amazonaws.com", "assets-bucket", "us-east-1", "AKIAEXAMPLE", "secretEXAMPLE", "https://cdn.example.com", client)

	url, err := s3.Put(context.Background(), "workspaces/ws-1/logo.png", "image/png", []byte("img"))
	if err != nil {
		t.Fatalf("S3 Put failed: %v", err)
	}
	if url != "https://cdn.example.com/workspaces/ws-1/logo.png" {
		t.Fatalf("unexpected CDN URL: %s", url)
	}
	if !strings.HasPrefix(seenAuthHeader, "AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE/") {
		t.Fatalf("unexpected SigV4 header: %s", seenAuthHeader)
	}

	if err := s3.Delete(context.Background(), "workspaces/ws-1/logo.png"); err != nil {
		t.Fatalf("S3 Delete failed: %v", err)
	}
	if len(seenMethods) != 2 || seenMethods[0] != http.MethodPut || seenMethods[1] != http.MethodDelete {
		t.Fatalf("unexpected methods recorded: %v", seenMethods)
	}
}
