package config

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const devJWTSecret = "dev-insecure-jwt-secret-change-in-production-min-32-bytes"

var (
	ErrMissingJWTSecret         = errors.New("JWT_SECRET must be set in non-development environments")
	ErrWeakJWTSecret            = errors.New("JWT_SECRET must be at least 32 bytes long")
	ErrWeakTOTPEncryptionKey    = errors.New("TOTP_ENCRYPTION_KEY must be at least 32 bytes long")
	ErrInvalidEnvironment       = errors.New("APP_ENV must be development, staging, or production")
	ErrInvalidIntegrationMode   = errors.New("integration mode must be disabled, mock, or live")
	ErrMockProviderInProd       = errors.New("mock integration mode is forbidden in production")
	ErrIncompleteProviderConfig = errors.New("live OAuth provider requires clientId, clientSecret, and redirectUrl")
	ErrInsecureRedirectURL      = errors.New("live OAuth redirectUrl must use https:// outside development")
	ErrInvalidStorageConfig     = errors.New("invalid storage configuration")
	ErrInvalidAIConfig          = errors.New("invalid AI integration configuration")
)

type IntegrationMode string

const (
	ModeDisabled IntegrationMode = "disabled"
	ModeMock     IntegrationMode = "mock"
	ModeLive     IntegrationMode = "live"
)

type MailerConfig struct {
	Mode        string `json:"mode"`
	FromAddress string `json:"fromAddress"`
}

type StorageConfig struct {
	Mode            string `json:"mode"` // local | s3
	LocalDir        string `json:"localDir"`
	PublicBaseURL   string `json:"publicBaseUrl"`
	MaxUploadBytes  int64  `json:"maxUploadBytes"`
	S3Endpoint      string `json:"s3Endpoint,omitempty"`
	S3Bucket        string `json:"s3Bucket,omitempty"`
	S3Region        string `json:"s3Region,omitempty"`
	S3AccessKeyID   string `json:"-"`
	S3SecretKey     string `json:"-"`
}

type OAuthProviderConfig struct {
	Mode         IntegrationMode `json:"mode"`
	DisplayName  string          `json:"displayName"`
	ClientID     string          `json:"clientId"`
	ClientSecret string          `json:"-"` // Strictly loaded from environment / .env, never JSON config files
	RedirectURL  string          `json:"redirectUrl"`
	Scopes       []string        `json:"scopes"`
	AuthURL      string          `json:"authUrl,omitempty"`
	TokenURL     string          `json:"tokenUrl,omitempty"`
	UserInfoURL  string          `json:"userInfoUrl,omitempty"`
}

type AIConfig struct {
	Mode             IntegrationMode `json:"mode"` // disabled | mock | live
	Provider         string          `json:"provider"` // mock | gemini | ideogram
	CopyModel        string          `json:"copyModel"`
	ImageModel       string          `json:"imageModel"`
	VideoMode        string          `json:"videoMode"` // mock | disabled | ffmpeg
	FFmpegPath       string          `json:"ffmpegPath,omitempty"`
	GeminiEndpoint   string          `json:"geminiEndpoint,omitempty"`
	IdeogramEndpoint string          `json:"ideogramEndpoint,omitempty"`
	GeminiAPIKey     string          `json:"-"` // Strictly loaded from environment / .env
	IdeogramAPIKey   string          `json:"-"` // Strictly loaded from environment / .env
}

type SocialConfig struct {
	Mode                   IntegrationMode `json:"mode"` // disabled | mock | live
	MetaGraphURL           string          `json:"metaGraphUrl,omitempty"`
	WhatsAppGraphURL       string          `json:"whatsappGraphUrl,omitempty"`
	GoogleAdsEndpoint      string          `json:"googleAdsEndpoint,omitempty"`
	MetaWebhookVerifyToken string          `json:"-"` // Strictly loaded from environment / .env
	MetaAppSecret          string          `json:"-"` // Strictly loaded from environment / .env
}

type IntegrationsConfig struct {
	Mailer  MailerConfig                   `json:"mailer"`
	Storage StorageConfig                  `json:"storage"`
	AI      AIConfig                       `json:"ai"`
	Social  SocialConfig                   `json:"social"`
	OAuth   map[string]OAuthProviderConfig `json:"oauth"`
}

type Config struct {
	Port               string             `json:"port"`
	DatabaseURL        string             `json:"-"`
	JWTSecret          string             `json:"-"`
	TOTPEncryptionKey  [32]byte           `json:"-"`
	Environment        string             `json:"environment"`
	FrontendURL        string             `json:"frontendUrl"`
	CORSAllowedOrigins []string           `json:"corsAllowedOrigins"`
	CookieSecure       bool               `json:"cookieSecure"`
	Integrations       IntegrationsConfig `json:"integrations"`
}

type LoadOptions struct {
	ConfigDir string
	LookupEnv func(string) (string, bool)
}

func Load() (*Config, error) {
	return LoadWithOptions(LoadOptions{})
}

func LoadWithOptions(opts LoadOptions) (*Config, error) {
	dotEnv := loadDotEnvFiles(opts.ConfigDir)
	lookup := opts.LookupEnv
	if lookup == nil {
		lookup = func(key string) (string, bool) {
			if val, ok := os.LookupEnv(key); ok {
				return val, true
			}
			val, ok := dotEnv[key]
			return val, ok
		}
	}

	getEnv := func(key string) string {
		val, _ := lookup(key)
		return val
	}

	env := strings.TrimSpace(strings.ToLower(getEnv("APP_ENV")))
	if env == "" {
		env = "development"
	}
	if env != "development" && env != "staging" && env != "production" {
		return nil, ErrInvalidEnvironment
	}

	cfg := defaultConfig(env)

	configDir := strings.TrimSpace(opts.ConfigDir)
	if configDir == "" {
		configDir = strings.TrimSpace(getEnv("CONFIG_DIR"))
	}
	if configDir == "" {
		configDir = discoverConfigDir()
	}

	if configDir != "" {
		layerFiles := []string{
			filepath.Join(configDir, "base.json"),
			filepath.Join(configDir, env+".json"),
		}
		if env != "production" {
			layerFiles = append(layerFiles, filepath.Join(configDir, "local.json"))
		}
		for _, path := range layerFiles {
			if err := applyJSONLayer(cfg, path); err != nil {
				return nil, err
			}
		}
	}

	applyEnvOverrides(cfg, getEnv)

	if err := validateCryptoSecrets(getEnv, env); err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Environment != "development" && c.Environment != "staging" && c.Environment != "production" {
		return ErrInvalidEnvironment
	}

	for name, p := range c.Integrations.OAuth {
		switch p.Mode {
		case ModeDisabled, ModeMock, ModeLive:
		default:
			return fmt.Errorf("%w: oauth.%s=%q", ErrInvalidIntegrationMode, name, p.Mode)
		}

		if p.Mode == ModeMock && c.Environment == "production" {
			return fmt.Errorf("%w: oauth.%s", ErrMockProviderInProd, name)
		}

		if p.Mode == ModeLive {
			if strings.TrimSpace(p.ClientID) == "" || strings.TrimSpace(p.ClientSecret) == "" || strings.TrimSpace(p.RedirectURL) == "" {
				return fmt.Errorf("%w: oauth.%s", ErrIncompleteProviderConfig, name)
			}
			if c.Environment != "development" && !strings.HasPrefix(strings.ToLower(p.RedirectURL), "https://") {
				return fmt.Errorf("%w: oauth.%s", ErrInsecureRedirectURL, name)
			}
		}
	}

	switch c.Integrations.Storage.Mode {
	case "local":
		if strings.TrimSpace(c.Integrations.Storage.LocalDir) == "" || strings.TrimSpace(c.Integrations.Storage.PublicBaseURL) == "" {
			return fmt.Errorf("%w: local storage requires localDir and publicBaseUrl", ErrInvalidStorageConfig)
		}
	case "s3":
		s := c.Integrations.Storage
		if strings.TrimSpace(s.S3Endpoint) == "" || strings.TrimSpace(s.S3Bucket) == "" ||
			strings.TrimSpace(s.S3AccessKeyID) == "" || strings.TrimSpace(s.S3SecretKey) == "" ||
			strings.TrimSpace(s.PublicBaseURL) == "" {
			return fmt.Errorf("%w: s3 storage requires endpoint, bucket, publicBaseUrl, and credentials", ErrInvalidStorageConfig)
		}
	default:
		return fmt.Errorf("%w: unsupported storage mode %q", ErrInvalidStorageConfig, c.Integrations.Storage.Mode)
	}

	aiCfg := c.Integrations.AI
	switch aiCfg.Mode {
	case ModeDisabled, ModeMock, ModeLive:
	default:
		return fmt.Errorf("%w: ai mode=%q", ErrInvalidIntegrationMode, aiCfg.Mode)
	}
	if aiCfg.Mode == ModeMock && c.Environment == "production" {
		return fmt.Errorf("%w: ai", ErrMockProviderInProd)
	}
	switch aiCfg.Provider {
	case "mock", "gemini", "ideogram":
	default:
		return fmt.Errorf("%w: unsupported provider %q", ErrInvalidAIConfig, aiCfg.Provider)
	}
	if aiCfg.Mode == ModeLive {
		switch aiCfg.Provider {
		case "gemini":
			if strings.TrimSpace(aiCfg.GeminiAPIKey) == "" {
				return fmt.Errorf("%w: live gemini provider requires AI_GEMINI_API_KEY", ErrInvalidAIConfig)
			}
		case "ideogram":
			if strings.TrimSpace(aiCfg.IdeogramAPIKey) == "" {
				return fmt.Errorf("%w: live ideogram provider requires AI_IDEOGRAM_API_KEY", ErrInvalidAIConfig)
			}
		case "mock":
			return fmt.Errorf("%w: live ai mode cannot use mock provider", ErrInvalidAIConfig)
		}
	}

	switch c.Integrations.Social.Mode {
	case ModeDisabled, ModeMock, ModeLive:
	default:
		return fmt.Errorf("%w: social mode=%q", ErrInvalidIntegrationMode, c.Integrations.Social.Mode)
	}
	if c.Integrations.Social.Mode == ModeMock && c.Environment == "production" {
		return fmt.Errorf("%w: social", ErrMockProviderInProd)
	}

	return nil
}

func (c *Config) RedactedSummary() string {
	names := make([]string, 0, len(c.Integrations.OAuth))
	for name := range c.Integrations.OAuth {
		names = append(names, name)
	}
	sort.Strings(names)

	oauthStates := make([]string, 0, len(names))
	for _, name := range names {
		p := c.Integrations.OAuth[name]
		oauthStates = append(oauthStates, fmt.Sprintf("%s=%s", name, p.Mode))
	}

	return fmt.Sprintf(
		"env=%s port=%s mailer=%s storage=%s ai=%s:%s social=%s oauth=[%s]",
		c.Environment,
		c.Port,
		c.Integrations.Mailer.Mode,
		c.Integrations.Storage.Mode,
		c.Integrations.AI.Provider,
		c.Integrations.AI.Mode,
		c.Integrations.Social.Mode,
		strings.Join(oauthStates, ","),
	)
}

func defaultConfig(env string) *Config {
	defaultOAuthMode := ModeDisabled
	if env == "development" {
		defaultOAuthMode = ModeMock
	}

	defaultAIMode := ModeDisabled
	defaultAIProvider := "gemini"
	defaultVideoMode := "disabled"
	if env == "development" {
		defaultAIMode = ModeMock
		defaultAIProvider = "mock"
		defaultVideoMode = "mock"
	}

	return &Config{
		Port:               "8080",
		DatabaseURL:        "postgres://postgres:postgrespassword@127.0.0.1:5432/marketing_assistant?sslmode=disable",
		Environment:        env,
		FrontendURL:        "http://localhost:5173",
		CORSAllowedOrigins: []string{"http://localhost:5173", "http://localhost:3000", "http://127.0.0.1:4173"},
		CookieSecure:       env != "development",
		Integrations: IntegrationsConfig{
			Mailer: MailerConfig{
				Mode:        "log",
				FromAddress: "no-reply@marketingai.local",
			},
			Storage: StorageConfig{
				Mode:           "local",
				LocalDir:       "uploads",
				PublicBaseURL:  "http://localhost:8080/uploads",
				MaxUploadBytes: 5 * 1024 * 1024,
				S3Region:       "us-east-1",
			},
			AI: AIConfig{
				Mode:             defaultAIMode,
				Provider:         defaultAIProvider,
				CopyModel:        "gemini-2.5-flash",
				ImageModel:       "imagen-3.0-generate-002",
				VideoMode:        defaultVideoMode,
				FFmpegPath:       "ffmpeg",
				GeminiEndpoint:   "https://generativelanguage.googleapis.com",
				IdeogramEndpoint: "https://api.ideogram.ai",
			},
			Social: SocialConfig{
				Mode:              defaultOAuthMode,
				MetaGraphURL:      "https://graph.facebook.com/v21.0",
				WhatsAppGraphURL:  "https://graph.facebook.com/v21.0",
				GoogleAdsEndpoint: "https://googleads.googleapis.com/v17",
			},
			OAuth: map[string]OAuthProviderConfig{
				"google": {
					Mode:        defaultOAuthMode,
					DisplayName: "Google",
					RedirectURL: "http://localhost:5173/oauth/callback/google",
					Scopes:      []string{"openid", "email", "profile"},
				},
				"facebook": {
					Mode:        defaultOAuthMode,
					DisplayName: "Facebook",
					RedirectURL: "http://localhost:5173/oauth/callback/facebook",
					Scopes:      []string{"email", "public_profile"},
				},
			},
		},
	}
}

func applyEnvOverrides(cfg *Config, getEnv func(string) string) {
	if port := strings.TrimSpace(getEnv("PORT")); port != "" {
		cfg.Port = port
	}
	if dbURL := strings.TrimSpace(getEnv("DATABASE_URL")); dbURL != "" {
		cfg.DatabaseURL = dbURL
	}
	if frontendURL := strings.TrimRight(strings.TrimSpace(getEnv("FRONTEND_URL")), "/"); frontendURL != "" {
		cfg.FrontendURL = frontendURL
	}
	if rawOrigins := strings.TrimSpace(getEnv("CORS_ALLOWED_ORIGINS")); rawOrigins != "" {
		var origins []string
		for _, o := range strings.Split(rawOrigins, ",") {
			trimmed := strings.TrimSpace(o)
			if trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
		if len(origins) > 0 {
			cfg.CORSAllowedOrigins = origins
		}
	}

	jwtSecret := getEnv("JWT_SECRET")
	if jwtSecret == "" {
		if cfg.Environment == "development" {
			jwtSecret = devJWTSecret
		}
	}
	cfg.JWTSecret = jwtSecret

	rawTOTPKey := getEnv("TOTP_ENCRYPTION_KEY")
	if rawTOTPKey != "" {
		cfg.TOTPEncryptionKey = sha256.Sum256([]byte(rawTOTPKey))
	} else {
		cfg.TOTPEncryptionKey = sha256.Sum256([]byte("totp-aes-gcm-v1:" + jwtSecret))
	}

	if mailerMode := strings.TrimSpace(strings.ToLower(getEnv("MAILER_MODE"))); mailerMode != "" {
		cfg.Integrations.Mailer.Mode = mailerMode
	}
	if mailerFrom := strings.TrimSpace(getEnv("MAILER_FROM_ADDRESS")); mailerFrom != "" {
		cfg.Integrations.Mailer.FromAddress = mailerFrom
	}

	if storageMode := strings.TrimSpace(strings.ToLower(getEnv("STORAGE_MODE"))); storageMode != "" {
		cfg.Integrations.Storage.Mode = storageMode
	}
	if localDir := strings.TrimSpace(getEnv("STORAGE_LOCAL_DIR")); localDir != "" {
		cfg.Integrations.Storage.LocalDir = localDir
	}
	if publicBase := strings.TrimRight(strings.TrimSpace(getEnv("STORAGE_PUBLIC_BASE_URL")), "/"); publicBase != "" {
		cfg.Integrations.Storage.PublicBaseURL = publicBase
	}
	if rawMax := strings.TrimSpace(getEnv("STORAGE_MAX_UPLOAD_BYTES")); rawMax != "" {
		if parsed, err := strconv.ParseInt(rawMax, 10, 64); err == nil && parsed > 0 {
			cfg.Integrations.Storage.MaxUploadBytes = parsed
		}
	}
	if endpoint := strings.TrimRight(strings.TrimSpace(getEnv("STORAGE_S3_ENDPOINT")), "/"); endpoint != "" {
		cfg.Integrations.Storage.S3Endpoint = endpoint
	}
	if bucket := strings.TrimSpace(getEnv("STORAGE_S3_BUCKET")); bucket != "" {
		cfg.Integrations.Storage.S3Bucket = bucket
	}
	if region := strings.TrimSpace(getEnv("STORAGE_S3_REGION")); region != "" {
		cfg.Integrations.Storage.S3Region = region
	}
	if accessKey := strings.TrimSpace(getEnv("STORAGE_S3_ACCESS_KEY_ID")); accessKey != "" {
		cfg.Integrations.Storage.S3AccessKeyID = accessKey
	}
	if secretKey := strings.TrimSpace(getEnv("STORAGE_S3_SECRET_ACCESS_KEY")); secretKey != "" {
		cfg.Integrations.Storage.S3SecretKey = secretKey
	}

	if aiMode := strings.TrimSpace(strings.ToLower(getEnv("AI_MODE"))); aiMode != "" {
		cfg.Integrations.AI.Mode = IntegrationMode(aiMode)
	}
	if aiProvider := strings.TrimSpace(strings.ToLower(getEnv("AI_PROVIDER"))); aiProvider != "" {
		cfg.Integrations.AI.Provider = aiProvider
	}
	if copyModel := strings.TrimSpace(getEnv("AI_COPY_MODEL")); copyModel != "" {
		cfg.Integrations.AI.CopyModel = copyModel
	}
	if imageModel := strings.TrimSpace(getEnv("AI_IMAGE_MODEL")); imageModel != "" {
		cfg.Integrations.AI.ImageModel = imageModel
	}
	if videoMode := strings.TrimSpace(strings.ToLower(getEnv("AI_VIDEO_MODE"))); videoMode != "" {
		cfg.Integrations.AI.VideoMode = videoMode
	}
	if ffmpegPath := strings.TrimSpace(getEnv("AI_FFMPEG_PATH")); ffmpegPath != "" {
		cfg.Integrations.AI.FFmpegPath = ffmpegPath
	}
	if geminiEndpoint := strings.TrimRight(strings.TrimSpace(getEnv("AI_GEMINI_ENDPOINT")), "/"); geminiEndpoint != "" {
		cfg.Integrations.AI.GeminiEndpoint = geminiEndpoint
	}
	if ideogramEndpoint := strings.TrimRight(strings.TrimSpace(getEnv("AI_IDEOGRAM_ENDPOINT")), "/"); ideogramEndpoint != "" {
		cfg.Integrations.AI.IdeogramEndpoint = ideogramEndpoint
	}
	if geminiKey := strings.TrimSpace(getEnv("AI_GEMINI_API_KEY")); geminiKey != "" {
		cfg.Integrations.AI.GeminiAPIKey = geminiKey
	}
	if ideogramKey := strings.TrimSpace(getEnv("AI_IDEOGRAM_API_KEY")); ideogramKey != "" {
		cfg.Integrations.AI.IdeogramAPIKey = ideogramKey
	}

	if socialMode := strings.TrimSpace(strings.ToLower(getEnv("SOCIAL_MODE"))); socialMode != "" {
		cfg.Integrations.Social.Mode = IntegrationMode(socialMode)
	}
	if metaURL := strings.TrimRight(strings.TrimSpace(getEnv("SOCIAL_META_GRAPH_URL")), "/"); metaURL != "" {
		cfg.Integrations.Social.MetaGraphURL = metaURL
	}
	if waURL := strings.TrimRight(strings.TrimSpace(getEnv("SOCIAL_WHATSAPP_GRAPH_URL")), "/"); waURL != "" {
		cfg.Integrations.Social.WhatsAppGraphURL = waURL
	}
	if gAdsURL := strings.TrimRight(strings.TrimSpace(getEnv("SOCIAL_GOOGLE_ADS_ENDPOINT")), "/"); gAdsURL != "" {
		cfg.Integrations.Social.GoogleAdsEndpoint = gAdsURL
	}
	if verifyToken := strings.TrimSpace(getEnv("META_WEBHOOK_VERIFY_TOKEN")); verifyToken != "" {
		cfg.Integrations.Social.MetaWebhookVerifyToken = verifyToken
	}
	if appSecret := strings.TrimSpace(getEnv("META_APP_SECRET")); appSecret != "" {
		cfg.Integrations.Social.MetaAppSecret = appSecret
	}

	for name, provider := range cfg.Integrations.OAuth {
		prefix := "OAUTH_" + strings.ToUpper(name) + "_"
		if mode := strings.TrimSpace(strings.ToLower(getEnv(prefix + "MODE"))); mode != "" {
			provider.Mode = IntegrationMode(mode)
		}
		if clientID := strings.TrimSpace(getEnv(prefix + "CLIENT_ID")); clientID != "" {
			provider.ClientID = clientID
		}
		if clientSecret := strings.TrimSpace(getEnv(prefix + "CLIENT_SECRET")); clientSecret != "" {
			provider.ClientSecret = clientSecret
		}
		if redirectURL := strings.TrimSpace(getEnv(prefix + "REDIRECT_URL")); redirectURL != "" {
			provider.RedirectURL = redirectURL
		}
		cfg.Integrations.OAuth[name] = provider
	}

	// Enforce cryptographic secret validation right after env overrides
	// (returned via Validate wrapper check below).
	cfg.CookieSecure = cfg.Environment != "development"
}

func validateCryptoSecrets(getEnv func(string) string, env string) error {
	jwtSecret := getEnv("JWT_SECRET")
	if jwtSecret == "" {
		if env != "development" {
			return ErrMissingJWTSecret
		}
	} else {
		if env != "development" && jwtSecret == devJWTSecret {
			return ErrMissingJWTSecret
		}
		if len(jwtSecret) < 32 {
			return ErrWeakJWTSecret
		}
	}

	if rawTOTPKey := getEnv("TOTP_ENCRYPTION_KEY"); rawTOTPKey != "" && len(rawTOTPKey) < 32 {
		return ErrWeakTOTPEncryptionKey
	}

	return nil
}

func applyJSONLayer(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	// Deep merge OAuth provider map cleanly so partial env JSON overrides don't drop base defaults.
	prevOAuth := make(map[string]OAuthProviderConfig, len(cfg.Integrations.OAuth))
	for k, v := range cfg.Integrations.OAuth {
		prevOAuth[k] = v
	}

	type rawIntegrations struct {
		Mailer  *MailerConfig                  `json:"mailer"`
		Storage *StorageConfig                 `json:"storage"`
		AI      *AIConfig                      `json:"ai"`
		Social  *SocialConfig                  `json:"social"`
		OAuth   map[string]OAuthProviderConfig `json:"oauth"`
	}
	type rawConfig struct {
		Port               *string          `json:"port"`
		FrontendURL        *string          `json:"frontendUrl"`
		CORSAllowedOrigins []string         `json:"corsAllowedOrigins"`
		Integrations       *rawIntegrations `json:"integrations"`
	}

	var parsed rawConfig
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	if parsed.Port != nil && strings.TrimSpace(*parsed.Port) != "" {
		cfg.Port = strings.TrimSpace(*parsed.Port)
	}
	if parsed.FrontendURL != nil && strings.TrimSpace(*parsed.FrontendURL) != "" {
		cfg.FrontendURL = strings.TrimRight(strings.TrimSpace(*parsed.FrontendURL), "/")
	}
	if len(parsed.CORSAllowedOrigins) > 0 {
		cfg.CORSAllowedOrigins = parsed.CORSAllowedOrigins
	}
	if parsed.Integrations != nil {
		if parsed.Integrations.Mailer != nil {
			if strings.TrimSpace(parsed.Integrations.Mailer.Mode) != "" {
				cfg.Integrations.Mailer.Mode = strings.TrimSpace(parsed.Integrations.Mailer.Mode)
			}
			if strings.TrimSpace(parsed.Integrations.Mailer.FromAddress) != "" {
				cfg.Integrations.Mailer.FromAddress = strings.TrimSpace(parsed.Integrations.Mailer.FromAddress)
			}
		}
		if parsed.Integrations.Storage != nil {
			s := parsed.Integrations.Storage
			if strings.TrimSpace(s.Mode) != "" {
				cfg.Integrations.Storage.Mode = strings.TrimSpace(strings.ToLower(s.Mode))
			}
			if strings.TrimSpace(s.LocalDir) != "" {
				cfg.Integrations.Storage.LocalDir = strings.TrimSpace(s.LocalDir)
			}
			if strings.TrimSpace(s.PublicBaseURL) != "" {
				cfg.Integrations.Storage.PublicBaseURL = strings.TrimRight(strings.TrimSpace(s.PublicBaseURL), "/")
			}
			if s.MaxUploadBytes > 0 {
				cfg.Integrations.Storage.MaxUploadBytes = s.MaxUploadBytes
			}
			if strings.TrimSpace(s.S3Endpoint) != "" {
				cfg.Integrations.Storage.S3Endpoint = strings.TrimRight(strings.TrimSpace(s.S3Endpoint), "/")
			}
			if strings.TrimSpace(s.S3Bucket) != "" {
				cfg.Integrations.Storage.S3Bucket = strings.TrimSpace(s.S3Bucket)
			}
			if strings.TrimSpace(s.S3Region) != "" {
				cfg.Integrations.Storage.S3Region = strings.TrimSpace(s.S3Region)
			}
		}
		if parsed.Integrations.AI != nil {
			a := parsed.Integrations.AI
			if a.Mode != "" {
				cfg.Integrations.AI.Mode = IntegrationMode(strings.TrimSpace(strings.ToLower(string(a.Mode))))
			}
			if strings.TrimSpace(a.Provider) != "" {
				cfg.Integrations.AI.Provider = strings.TrimSpace(strings.ToLower(a.Provider))
			}
			if strings.TrimSpace(a.CopyModel) != "" {
				cfg.Integrations.AI.CopyModel = strings.TrimSpace(a.CopyModel)
			}
			if strings.TrimSpace(a.ImageModel) != "" {
				cfg.Integrations.AI.ImageModel = strings.TrimSpace(a.ImageModel)
			}
			if strings.TrimSpace(a.VideoMode) != "" {
				cfg.Integrations.AI.VideoMode = strings.TrimSpace(strings.ToLower(a.VideoMode))
			}
			if strings.TrimSpace(a.FFmpegPath) != "" {
				cfg.Integrations.AI.FFmpegPath = strings.TrimSpace(a.FFmpegPath)
			}
			if strings.TrimSpace(a.GeminiEndpoint) != "" {
				cfg.Integrations.AI.GeminiEndpoint = strings.TrimRight(strings.TrimSpace(a.GeminiEndpoint), "/")
			}
			if strings.TrimSpace(a.IdeogramEndpoint) != "" {
				cfg.Integrations.AI.IdeogramEndpoint = strings.TrimRight(strings.TrimSpace(a.IdeogramEndpoint), "/")
			}
		}
		if parsed.Integrations.Social != nil {
			sc := parsed.Integrations.Social
			if sc.Mode != "" {
				cfg.Integrations.Social.Mode = IntegrationMode(strings.TrimSpace(strings.ToLower(string(sc.Mode))))
			}
			if strings.TrimSpace(sc.MetaGraphURL) != "" {
				cfg.Integrations.Social.MetaGraphURL = strings.TrimRight(strings.TrimSpace(sc.MetaGraphURL), "/")
			}
			if strings.TrimSpace(sc.WhatsAppGraphURL) != "" {
				cfg.Integrations.Social.WhatsAppGraphURL = strings.TrimRight(strings.TrimSpace(sc.WhatsAppGraphURL), "/")
			}
			if strings.TrimSpace(sc.GoogleAdsEndpoint) != "" {
				cfg.Integrations.Social.GoogleAdsEndpoint = strings.TrimRight(strings.TrimSpace(sc.GoogleAdsEndpoint), "/")
			}
		}
		for k, override := range parsed.Integrations.OAuth {
			base := prevOAuth[k]
			if override.Mode != "" {
				base.Mode = override.Mode
			}
			if override.DisplayName != "" {
				base.DisplayName = override.DisplayName
			}
			if override.ClientID != "" {
				base.ClientID = override.ClientID
			}
			if override.RedirectURL != "" {
				base.RedirectURL = override.RedirectURL
			}
			if len(override.Scopes) > 0 {
				base.Scopes = override.Scopes
			}
			if override.AuthURL != "" {
				base.AuthURL = override.AuthURL
			}
			if override.TokenURL != "" {
				base.TokenURL = override.TokenURL
			}
			if override.UserInfoURL != "" {
				base.UserInfoURL = override.UserInfoURL
			}
			prevOAuth[k] = base
		}
		cfg.Integrations.OAuth = prevOAuth
	}

	return nil
}

func discoverConfigDir() string {
	candidates := []string{"configs", filepath.Join("backend", "configs")}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return ""
}

func loadDotEnvFiles(configDir string) map[string]string {
	values := make(map[string]string)
	envName := strings.TrimSpace(strings.ToLower(os.Getenv("APP_ENV")))
	if envName == "" {
		envName = "development"
	}

	var dirs []string
	if configDir != "" {
		dirs = append(dirs, filepath.Dir(configDir))
	}
	dirs = append(dirs, ".", "backend")

	for _, dir := range dirs {
		parseDotEnvInto(filepath.Join(dir, ".env"), values)
		parseDotEnvInto(filepath.Join(dir, ".env."+envName), values)
	}
	return values
}

func parseDotEnvInto(path string, dst map[string]string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if key != "" {
			dst[key] = val
		}
	}
}
