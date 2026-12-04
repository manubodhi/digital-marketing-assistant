package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type GeminiGenerator struct {
	endpoint   string
	apiKey     string
	copyModel  string
	imageModel string
	httpClient *http.Client
}

func NewGeminiGenerator(endpoint, apiKey, copyModel, imageModel string, httpClient *http.Client) *GeminiGenerator {
	if endpoint == "" {
		endpoint = "https://generativelanguage.googleapis.com"
	}
	if copyModel == "" {
		copyModel = "gemini-2.5-flash"
	}
	if imageModel == "" {
		imageModel = "imagen-3.0-generate-002"
	}
	return &GeminiGenerator{
		endpoint:   strings.TrimRight(endpoint, "/"),
		apiKey:     apiKey,
		copyModel:  copyModel,
		imageModel: imageModel,
		httpClient: httpClient,
	}
}

func (g *GeminiGenerator) ProviderName() string {
	return "gemini"
}

func (g *GeminiGenerator) GenerateCopy(ctx context.Context, req CopyRequest) ([]CopyVariant, error) {
	systemInstruction := fmt.Sprintf(
		"Generate exactly 3 digital marketing ad copy variants as JSON array items with keys tone, headline, caption, cta, hashtags (array of hashtag strings). Brand: %s (%s). Voice: %s. Preset: %s.",
		req.Brand.BrandName,
		req.Brand.Industry,
		req.Brand.BrandVoice,
		req.Preset,
	)

	payload := map[string]any{
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]string{
					{"text": systemInstruction + "\nPrompt: " + req.Prompt},
				},
			},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpointURL := fmt.Sprintf("%s/v1beta/models/%s:generateContent", g.endpoint, g.copyModel)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderRequest, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: gemini copy returned HTTP %d", ErrProviderRequest, resp.StatusCode)
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("%w: decode gemini response: %v", ErrProviderRequest, err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("%w: gemini returned empty candidates", ErrProviderRequest)
	}

	var variants []CopyVariant
	rawText := strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text)
	if err := json.Unmarshal([]byte(rawText), &variants); err != nil || len(variants) == 0 {
		return nil, fmt.Errorf("%w: invalid gemini JSON variants", ErrProviderRequest)
	}
	return variants, nil
}

func (g *GeminiGenerator) GenerateBackground(ctx context.Context, req ImageRequest) ([]byte, error) {
	styledPrompt := fmt.Sprintf(
		"%s. Aesthetic inspired by %s brand in %s industry, palette tones %s and %s, clean negative space for poster overlay typography, no embedded text.",
		req.Prompt,
		req.Brand.BrandName,
		req.Brand.Industry,
		req.Brand.PrimaryColor,
		req.Brand.SecondaryColor,
	)

	payload := map[string]any{
		"instances": []map[string]string{
			{"prompt": styledPrompt},
		},
		"parameters": map[string]any{
			"sampleCount": 1,
			"aspectRatio": req.AspectRatio,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpointURL := fmt.Sprintf("%s/v1beta/models/%s:predict", g.endpoint, g.imageModel)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderRequest, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: gemini image returned HTTP %d", ErrProviderRequest, resp.StatusCode)
	}

	var parsed struct {
		Predictions []struct {
			BytesBase64Encoded string `json:"bytesBase64Encoded"`
		} `json:"predictions"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("%w: decode gemini image: %v", ErrProviderRequest, err)
	}
	if len(parsed.Predictions) == 0 || parsed.Predictions[0].BytesBase64Encoded == "" {
		return nil, fmt.Errorf("%w: gemini returned empty predictions", ErrProviderRequest)
	}

	imgBytes, err := base64.StdEncoding.DecodeString(parsed.Predictions[0].BytesBase64Encoded)
	if err != nil {
		return nil, fmt.Errorf("%w: decode base64 image: %v", ErrProviderRequest, err)
	}
	return imgBytes, nil
}
