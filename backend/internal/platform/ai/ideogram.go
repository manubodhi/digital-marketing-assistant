package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type IdeogramGenerator struct {
	endpoint   string
	apiKey     string
	model      string
	httpClient *http.Client
	copyHelper *MockGenerator
}

func NewIdeogramGenerator(endpoint, apiKey, model string, httpClient *http.Client) *IdeogramGenerator {
	if endpoint == "" {
		endpoint = "https://api.ideogram.ai"
	}
	if model == "" {
		model = "V_2"
	}
	return &IdeogramGenerator{
		endpoint:   strings.TrimRight(endpoint, "/"),
		apiKey:     apiKey,
		model:      model,
		httpClient: httpClient,
		copyHelper: NewMockGenerator(),
	}
}

func (g *IdeogramGenerator) ProviderName() string {
	return "ideogram"
}

func (g *IdeogramGenerator) GenerateCopy(ctx context.Context, req CopyRequest) ([]CopyVariant, error) {
	return g.copyHelper.GenerateCopy(ctx, req)
}

func (g *IdeogramGenerator) GenerateBackground(ctx context.Context, req ImageRequest) ([]byte, error) {
	aspectToken := "ASPECT_1_1"
	switch req.AspectRatio {
	case "4:5":
		aspectToken = "ASPECT_4_5"
	case "9:16":
		aspectToken = "ASPECT_9_16"
	case "16:9":
		aspectToken = "ASPECT_16_9"
	}

	payload := map[string]any{
		"image_request": map[string]any{
			"prompt": fmt.Sprintf(
				"%s. Studio photography background for %s (%s), colors %s and %s, clean composition without text overlays.",
				req.Prompt, req.Brand.BrandName, req.Brand.Industry, req.Brand.PrimaryColor, req.Brand.SecondaryColor,
			),
			"aspect_ratio": aspectToken,
			"model":        g.model,
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint+"/generate", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Api-Key", g.apiKey)

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProviderRequest, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: ideogram returned HTTP %d", ErrProviderRequest, resp.StatusCode)
	}

	var parsed struct {
		Data []struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("%w: decode ideogram response: %v", ErrProviderRequest, err)
	}
	if len(parsed.Data) == 0 || !strings.HasPrefix(parsed.Data[0].URL, "https://") {
		return nil, fmt.Errorf("%w: ideogram returned missing https image url", ErrProviderRequest)
	}

	imgReq, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.Data[0].URL, nil)
	if err != nil {
		return nil, err
	}
	imgResp, err := g.httpClient.Do(imgReq)
	if err != nil {
		return nil, fmt.Errorf("%w: fetch ideogram asset: %v", ErrProviderRequest, err)
	}
	defer func() { _ = imgResp.Body.Close() }()
	if imgResp.StatusCode < 200 || imgResp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: ideogram asset returned HTTP %d", ErrProviderRequest, imgResp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(imgResp.Body, 15<<20))
}
