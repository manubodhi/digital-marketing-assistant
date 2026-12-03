package oauth

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
)

type Registry struct {
	providers map[string]Provider
	order     []string
}

func NewRegistry(providers ...Provider) *Registry {
	reg := &Registry{
		providers: make(map[string]Provider, len(providers)),
		order:     make([]string, 0, len(providers)),
	}
	for _, p := range providers {
		if p == nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(p.Name()))
		if name == "" {
			continue
		}
		if _, exists := reg.providers[name]; !exists {
			reg.order = append(reg.order, name)
		}
		reg.providers[name] = p
	}
	return reg
}

// NewRegistryFromConfig constructs enabled plug-and-play OAuth providers cleanly from typed IntegrationsConfig.
func NewRegistryFromConfig(
	env string,
	oauthCfg map[string]config.OAuthProviderConfig,
	httpClient *http.Client,
) (*Registry, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	names := make([]string, 0, len(oauthCfg))
	for name := range oauthCfg {
		names = append(names, name)
	}
	sort.Strings(names)

	var active []Provider
	for _, rawName := range names {
		name := strings.ToLower(strings.TrimSpace(rawName))
		cfg := oauthCfg[rawName]
		if cfg.Mode == "" || cfg.Mode == config.ModeDisabled {
			continue
		}
		if cfg.Mode == config.ModeMock {
			if env == "production" {
				return nil, fmt.Errorf("%w: oauth.%s", config.ErrMockProviderInProd, name)
			}
			active = append(active, NewMockProvider(name, cfg.DisplayName, cfg.RedirectURL))
			continue
		}
		if cfg.Mode != config.ModeLive {
			return nil, fmt.Errorf("%w: oauth.%s=%q", config.ErrInvalidIntegrationMode, name, cfg.Mode)
		}

		switch name {
		case "google":
			active = append(active, NewGoogleProvider(cfg, httpClient))
		case "facebook":
			active = append(active, NewFacebookProvider(cfg, httpClient))
		default:
			return nil, fmt.Errorf("unsupported live oauth provider: %s", name)
		}
	}

	return NewRegistry(active...), nil
}

func (r *Registry) Get(name string) (Provider, error) {
	if r == nil {
		return nil, ErrProviderNotFound
	}
	p, ok := r.providers[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return nil, ErrProviderNotFound
	}
	return p, nil
}

func (r *Registry) List() []ProviderDescriptor {
	if r == nil {
		return []ProviderDescriptor{}
	}
	out := make([]ProviderDescriptor, 0, len(r.order))
	for _, name := range r.order {
		p := r.providers[name]
		out = append(out, ProviderDescriptor{
			Provider:    p.Name(),
			DisplayName: p.DisplayName(),
			Mode:        string(p.Mode()),
		})
	}
	return out
}
