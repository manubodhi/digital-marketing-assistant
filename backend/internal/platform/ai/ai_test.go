package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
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

func TestNewGeneratorFromConfig(t *testing.T) {
	if _, err := NewGeneratorFromConfig(config.AIConfig{Mode: config.ModeDisabled}, nil); !errors.Is(err, ErrAIDisabled) {
		t.Fatalf("expected ErrAIDisabled, got %v", err)
	}

	gen, err := NewGeneratorFromConfig(config.AIConfig{Mode: config.ModeMock, Provider: "mock"}, nil)
	if err != nil || gen.ProviderName() != "mock" {
		t.Fatalf("expected mock generator, got %v err=%v", gen, err)
	}
}

func TestMockGenerator_And_CompositorDimensions(t *testing.T) {
	mock := NewMockGenerator()
	brand := BrandContext{
		BrandName:      "Acme Coffee",
		Industry:       "Cafe",
		PrimaryColor:   "#6366f1",
		SecondaryColor: "#0f172a",
		AccentColor:    "#f59e0b",
		BrandVoice:     "Friendly",
	}

	variants, err := mock.GenerateCopy(context.Background(), CopyRequest{
		Prompt:    "Fresh festive cold brew roast",
		Preset:    "diwali",
		MediaType: "poster",
		Brand:     brand,
	})
	if err != nil || len(variants) != 3 {
		t.Fatalf("expected 3 variants, got %d err=%v", len(variants), err)
	}

	// Build small dummy PNG logo
	logoImg := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			logoImg.SetRGBA(x, y, color.RGBA{225, 29, 72, 255})
		}
	}
	var logoBuf bytes.Buffer
	if err := png.Encode(&logoBuf, logoImg); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		ratio string
		w, h  int
	}{
		{"1:1", 1080, 1080},
		{"4:5", 1080, 1350},
		{"9:16", 1080, 1920},
		{"16:9", 1920, 1080},
	} {
		bg, err := mock.GenerateBackground(context.Background(), ImageRequest{
			Prompt:      "Diwali offer",
			Preset:      "diwali",
			AspectRatio: tc.ratio,
			Brand:       brand,
		})
		if err != nil || len(bg) == 0 {
			t.Fatalf("GenerateBackground(%s) failed: %v", tc.ratio, err)
		}

		poster, err := CompositePoster(CompositeInput{
			AspectRatio: tc.ratio,
			Headline:    variants[0].Headline,
			BadgeText:   "Diwali Special",
			CTAText:     variants[0].CTA,
			BrandName:   brand.BrandName,
			Background:  bg,
			LogoBytes:   logoBuf.Bytes(),
			Brand:       brand,
		})
		if err != nil {
			t.Fatalf("CompositePoster(%s) failed: %v", tc.ratio, err)
		}

		decoded, err := png.Decode(bytes.NewReader(poster))
		if err != nil {
			t.Fatalf("failed to decode composited PNG (%s): %v", tc.ratio, err)
		}
		if decoded.Bounds().Dx() != tc.w || decoded.Bounds().Dy() != tc.h {
			t.Fatalf("ratio %s: expected %dx%d, got %dx%d", tc.ratio, tc.w, tc.h, decoded.Bounds().Dx(), decoded.Bounds().Dy())
		}
	}
}

func TestPureGoReelRenderer_ProducesValidMP4(t *testing.T) {
	renderer := NewPureGoReelRenderer()
	mp4Bytes, ct, err := renderer.RenderReel(context.Background(), ReelRenderRequest{
		Brand: BrandContext{
			PrimaryColor:   "#6366f1",
			SecondaryColor: "#0f172a",
			AccentColor:    "#f59e0b",
		},
	})
	if err != nil {
		t.Fatalf("RenderReel failed: %v", err)
	}
	if ct != "video/mp4" {
		t.Fatalf("expected video/mp4, got %s", ct)
	}
	if len(mp4Bytes) < 256 || !bytes.Contains(mp4Bytes[:24], []byte("ftyp")) || !bytes.Contains(mp4Bytes, []byte("moov")) || !bytes.Contains(mp4Bytes, []byte("mdat")) {
		t.Fatalf("expected valid MP4 boxes (ftyp, moov, mdat)")
	}
}

func TestGeminiGenerator_RoundTrip(t *testing.T) {
	bgImg := image.NewRGBA(image.Rect(0, 0, 16, 16))
	var bgBuf bytes.Buffer
	_ = png.Encode(&bgBuf, bgImg)
	b64 := base64.StdEncoding.EncodeToString(bgBuf.Bytes())

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("x-goog-api-key") != "secret-gemini-key" {
				return &http.Response{StatusCode: http.StatusUnauthorized, Body: io.NopCloser(strings.NewReader("{}"))}, nil
			}
			if strings.Contains(r.URL.Path, ":generateContent") {
				variantsJSON, _ := json.Marshal([]CopyVariant{{
					Tone:     "Bold",
					Headline: "Live Gemini Headline",
					Caption:  "Crafted via Gemini API.",
					CTA:      "Buy Now",
					Hashtags: []string{"#Gemini", "#Marketing"},
				}})
				payload, _ := json.Marshal(map[string]any{
					"candidates": []map[string]any{
						{"content": map[string]any{"parts": []map[string]string{{"text": string(variantsJSON)}}}},
					},
				})
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(payload))}, nil
			}
			payload, _ := json.Marshal(map[string]any{
				"predictions": []map[string]string{{"bytesBase64Encoded": b64}},
			})
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(payload))}, nil
		}),
	}

	gen := NewGeminiGenerator("https://generativelanguage.googleapis.com", "secret-gemini-key", "gemini-2.5-flash", "imagen-3.0-generate-002", client)
	variants, err := gen.GenerateCopy(context.Background(), CopyRequest{Prompt: "Test", Brand: BrandContext{BrandName: "Acme"}})
	if err != nil || len(variants) != 1 || variants[0].Headline != "Live Gemini Headline" {
		t.Fatalf("Gemini GenerateCopy failed: %v %+v", err, variants)
	}
	imgBytes, err := gen.GenerateBackground(context.Background(), ImageRequest{Prompt: "Test", AspectRatio: "1:1"})
	if err != nil || !bytes.Equal(imgBytes, bgBuf.Bytes()) {
		t.Fatalf("Gemini GenerateBackground failed: %v", err)
	}
}
