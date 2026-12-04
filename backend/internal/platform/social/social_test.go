package social

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewPublisherFromConfig(t *testing.T) {
	if _, err := NewPublisherFromConfig(config.SocialConfig{Mode: config.ModeDisabled}, nil); !errors.Is(err, ErrSocialDisabled) {
		t.Fatalf("expected ErrSocialDisabled, got %v", err)
	}

	pub, err := NewPublisherFromConfig(config.SocialConfig{Mode: config.ModeMock}, nil)
	if err != nil {
		t.Fatalf("expected mock publisher, got %v", err)
	}
	id, err := pub.Publish(context.Background(), PublishRequest{Platform: "meta", Caption: "Hello"})
	if err != nil || !strings.HasPrefix(id, "mock_meta_") {
		t.Fatalf("unexpected mock publish result: id=%s err=%v", id, err)
	}
}

func TestLivePublisher_MetaAndInstagram(t *testing.T) {
	var paths []string
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			paths = append(paths, r.URL.Path)
			if r.Header.Get("Authorization") != "Bearer page-secret-token" {
				return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader("{}"))}, nil
			}
			if strings.HasSuffix(r.URL.Path, "/media") {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewBufferString(`{"id":"container-1"}`))}, nil
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewBufferString(`{"id":"post-999"}`))}, nil
		}),
	}

	pub, err := NewPublisherFromConfig(config.SocialConfig{
		Mode:         config.ModeLive,
		MetaGraphURL: "https://graph.facebook.com/v21.0",
	}, client)
	if err != nil {
		t.Fatal(err)
	}

	metaID, err := pub.Publish(context.Background(), PublishRequest{
		Platform:    "meta",
		AccountID:   "page-123",
		AccessToken: "page-secret-token",
		Caption:     "Diwali drop!",
		ImageURL:    "https://cdn.example.com/poster.png",
	})
	if err != nil || metaID != "post-999" {
		t.Fatalf("meta publish failed: id=%s err=%v", metaID, err)
	}

	igID, err := pub.Publish(context.Background(), PublishRequest{
		Platform:    "instagram",
		AccountID:   "ig-456",
		AccessToken: "page-secret-token",
		Caption:     "Reel drop!",
		MediaType:   "reel",
		VideoURL:    "https://cdn.example.com/reel.mp4",
	})
	if err != nil || igID != "post-999" {
		t.Fatalf("instagram publish failed: id=%s err=%v", igID, err)
	}
	if len(paths) != 3 {
		t.Fatalf("expected 3 graph calls (1 meta + 2 ig steps), got %v", paths)
	}
}
