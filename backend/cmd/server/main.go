package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/analytics"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/auth"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/brandkit"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/campaigns"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/connections"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/creative"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/leads"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ads"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/ai"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/config"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/mailer"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/middleware"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/oauth"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/response"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/social"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/storage"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/token"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/scheduler"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/seo"
	"github.com/manubodhi/digital-marketing-assistant/backend/internal/workspace"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Fatal: Invalid configuration: %v", err)
	}
	ctx := context.Background()

	// 1. Database Connection Pool & Embedded Schema Migrations
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Fatal: Failed to initialize database: %v", err)
	}
	defer pool.Close()

	if err := database.RunMigrations(ctx, pool); err != nil {
		log.Fatalf("Fatal: Failed to apply database migrations: %v", err)
	}

	// 2. sqlc Queries Engine
	queries := db.New(pool)

	// 3. Platform Managers & Plug-and-Play Integration Registries
	tokenManager := token.NewTokenManager(cfg.JWTSecret, 15*time.Minute)
	mailSender := mailer.NewLogSender(cfg.FrontendURL)
	oauthRegistry, err := oauth.NewRegistryFromConfig(cfg.Environment, cfg.Integrations.OAuth, nil)
	if err != nil {
		log.Fatalf("Fatal: Failed to initialize OAuth registry: %v", err)
	}
	objectStore, err := storage.NewStoreFromConfig(cfg.Integrations.Storage, nil)
	if err != nil {
		log.Fatalf("Fatal: Failed to initialize storage: %v", err)
	}
	log.Printf("Configuration initialized (%s)", cfg.RedactedSummary())

	// 4. Domain Repositories & Services (Constructor Factory Pattern)
	authRepo := auth.NewRepository(pool, queries)
	authService := auth.NewService(authRepo, tokenManager, mailSender, cfg.TOTPEncryptionKey, oauthRegistry)
	authHandler := auth.NewHandler(authService, cfg.CookieSecure)

	workspaceRepo := workspace.NewRepository(pool, queries)
	workspaceService := workspace.NewService(workspaceRepo, mailSender)
	workspaceHandler := workspace.NewHandler(workspaceService)

	brandKitRepo := brandkit.NewRepository(queries)
	brandKitService := brandkit.NewService(brandKitRepo, objectStore, cfg.Integrations.Storage.MaxUploadBytes)
	brandKitHandler := brandkit.NewHandler(brandKitService, cfg.Integrations.Storage.MaxUploadBytes)

	aiGenerator, err := ai.NewGeneratorFromConfig(cfg.Integrations.AI, nil)
	if err != nil && !errors.Is(err, ai.ErrAIDisabled) {
		log.Fatalf("Fatal: Failed to initialize AI generator: %v", err)
	}
	reelRenderer := ai.NewReelRendererFromConfig(cfg.Integrations.AI)
	creativeRepo := creative.NewRepository(pool)
	creativeService := creative.NewService(
		creativeRepo,
		brandKitRepo,
		objectStore,
		aiGenerator,
		reelRenderer,
		cfg.Integrations.Storage.PublicBaseURL,
		cfg.TOTPEncryptionKey,
		cfg.Integrations.AI,
		nil,
	)
	creativeHandler := creative.NewHandler(creativeService)

	socialPublisher, err := social.NewPublisherFromConfig(cfg.Integrations.Social, nil)
	if err != nil && !errors.Is(err, social.ErrSocialDisabled) {
		log.Fatalf("Fatal: Failed to initialize social publisher: %v", err)
	}
	connRepo := connections.NewRepository(pool)
	connService := connections.NewService(connRepo, cfg.TOTPEncryptionKey)
	connHandler := connections.NewHandler(connService)

	schedRepo := scheduler.NewRepository(pool)
	schedService := scheduler.NewService(schedRepo, creativeRepo, connService, socialPublisher)
	schedHandler := scheduler.NewHandler(schedService)

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()
	go schedService.StartWorker(workerCtx, 15*time.Second)

	adLauncher, err := ads.NewLauncherFromConfig(cfg.Integrations.Social, nil)
	if err != nil && !errors.Is(err, ads.ErrAdsDisabled) {
		log.Fatalf("Fatal: Failed to initialize ad launcher: %v", err)
	}
	campRepo := campaigns.NewRepository(pool)
	campService := campaigns.NewService(campRepo, creativeRepo, connService, adLauncher)
	campHandler := campaigns.NewHandler(campService)

	waMessenger, err := social.NewWhatsAppMessengerFromConfig(cfg.Integrations.Social, nil)
	if err != nil && !errors.Is(err, social.ErrSocialDisabled) {
		log.Fatalf("Fatal: Failed to initialize WhatsApp messenger: %v", err)
	}
	leadsRepo := leads.NewRepository(pool)
	leadsService := leads.NewService(
		leadsRepo,
		connService,
		waMessenger,
		cfg.Integrations.Social.MetaWebhookVerifyToken,
		cfg.Integrations.Social.MetaAppSecret,
	)
	leadsHandler := leads.NewHandler(leadsService)

	seoRepo := seo.NewRepository(pool)
	seoService := seo.NewService(seoRepo, brandKitRepo, aiGenerator)
	seoHandler := seo.NewHandler(seoService)

	analyticsRepo := analytics.NewRepository(pool)
	analyticsService := analytics.NewService(analyticsRepo)
	analyticsHandler := analytics.NewHandler(analyticsService)
	go analyticsService.StartWorker(workerCtx, 5*time.Minute)

	// 5. HTTP Router
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Workspace-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"version":   "0.1.0",
		})
	}

	// Health Check
	r.Get("/api/health", healthHandler)

	// Safe Local Asset Serving (strict nosniff + sandbox CSP, no directory listing)
	if cfg.Integrations.Storage.Mode == "" || cfg.Integrations.Storage.Mode == "local" {
		fileServer := http.StripPrefix("/uploads/", http.FileServer(noDirListingFS{fs: http.Dir(cfg.Integrations.Storage.LocalDir)}))
		r.Get("/uploads/*", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'none'")
			fileServer.ServeHTTP(w, r)
		})
	}

	// API v1 Routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", healthHandler)

		// Public Meta Lead Generation Webhook
		r.Get("/webhooks/meta/leads", leadsHandler.VerifyMetaWebhook)
		r.Post("/webhooks/meta/leads", leadsHandler.HandleMetaWebhook)

		// Public Auth Routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/2fa/login", authHandler.VerifyTwoFactorLogin)
			r.Post("/refresh", authHandler.Refresh)
			r.Post("/logout", authHandler.Logout)
			r.Post("/forgot-password", authHandler.ForgotPassword)
			r.Post("/reset-password", authHandler.ResetPassword)
			r.Post("/verify-email", authHandler.VerifyEmail)
			r.Get("/oauth/providers", authHandler.ListOAuthProviders)

			r.Group(func(r chi.Router) {
				r.Use(middleware.OptionalAuth(tokenManager))
				r.Post("/oauth/{provider}/start", authHandler.StartOAuth)
				r.Post("/oauth/{provider}/callback", authHandler.OAuthCallback)
			})

			r.Group(func(r chi.Router) {
				r.Use(middleware.Auth(tokenManager))
				r.Post("/resend-verification", authHandler.ResendVerification)
				r.Get("/identities", authHandler.ListIdentities)
				r.Delete("/identities/{provider}", authHandler.UnlinkIdentity)
				r.Get("/2fa/status", authHandler.GetTwoFactorStatus)
				r.Post("/2fa/setup", authHandler.SetupTwoFactor)
				r.Post("/2fa/enable", authHandler.EnableTwoFactor)
				r.Post("/2fa/disable", authHandler.DisableTwoFactor)
				r.Post("/2fa/backup-codes/regenerate", authHandler.RegenerateBackupCodes)
			})
		})

		// Protected Workspace Routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(tokenManager))

			r.Route("/workspaces", func(r chi.Router) {
				r.Get("/", workspaceHandler.ListWorkspaces)
				r.Post("/", workspaceHandler.CreateWorkspace)
				r.Post("/invitations/accept", workspaceHandler.AcceptInvitation)

				// Tenant-Isolated Workspace Routes
				r.Route("/{workspaceId}", func(r chi.Router) {
					r.Use(middleware.TenantGuard(workspaceService))

					r.Get("/members", workspaceHandler.ListMembers)
					r.Get("/brand-kit", brandKitHandler.Get)
					r.Get("/ai-config", creativeHandler.GetAIConfig)
					r.Get("/creatives", creativeHandler.List)
					r.Post("/creatives/generate", creativeHandler.Generate)
					r.Get("/creatives/{creativeId}", creativeHandler.Get)
					r.Get("/connections", connHandler.List)
					r.Get("/scheduled-posts", schedHandler.List)
					r.Post("/scheduled-posts", schedHandler.Schedule)
					r.Patch("/scheduled-posts/{postId}", schedHandler.UpdateSchedule)
					r.Post("/scheduled-posts/{postId}/publish-now", schedHandler.PublishNow)
					r.Get("/campaigns", campHandler.List)
					r.Get("/leads", leadsHandler.List)
					r.Get("/leads/export", leadsHandler.ExportCSV)
					r.Get("/leads/{leadId}", leadsHandler.GetDetail)
					r.Get("/whatsapp/auto-reply", leadsHandler.GetAutoReply)
					r.Get("/seo/keywords", seoHandler.ListKeywords)
					r.Get("/seo/articles", seoHandler.ListArticles)
					r.Get("/seo/articles/{articleId}", seoHandler.GetArticle)
					r.Get("/analytics/overview", analyticsHandler.GetOverview)
					r.Get("/analytics/export", analyticsHandler.ExportCSV)

					r.Group(func(r chi.Router) {
						r.Use(middleware.RequireRoles("owner", "admin"))
						r.Put("/brand-kit", brandKitHandler.Upsert)
						r.Post("/brand-kit/logo", brandKitHandler.UploadLogo)
						r.Put("/ai-config", creativeHandler.UpsertAIConfig)
						r.Delete("/ai-config", creativeHandler.DeleteAIConfig)
						r.Delete("/creatives/{creativeId}", creativeHandler.Delete)
						r.Post("/connections", connHandler.Connect)
						r.Post("/connections/{connectionId}/refresh", connHandler.Refresh)
						r.Delete("/connections/{connectionId}", connHandler.Disconnect)
						r.Delete("/scheduled-posts/{postId}", schedHandler.Delete)
						r.Post("/campaigns", campHandler.Create)
						r.Post("/campaigns/{campaignId}/launch", campHandler.Launch)
						r.Post("/campaigns/{campaignId}/pause", campHandler.Pause)
						r.Post("/campaigns/{campaignId}/resume", campHandler.Resume)
						r.Delete("/campaigns/{campaignId}", campHandler.Delete)
						r.Post("/leads", leadsHandler.Create)
						r.Patch("/leads/{leadId}", leadsHandler.Update)
						r.Delete("/leads/{leadId}", leadsHandler.Delete)
						r.Post("/leads/{leadId}/whatsapp", leadsHandler.SendWhatsApp)
						r.Put("/whatsapp/auto-reply", leadsHandler.UpsertAutoReply)
						r.Post("/seo/keywords/scout", seoHandler.ScoutKeywords)
						r.Delete("/seo/keywords/{keywordId}", seoHandler.DeleteKeyword)
						r.Post("/seo/articles/generate", seoHandler.GenerateArticle)
						r.Put("/seo/articles/{articleId}", seoHandler.UpdateArticle)
						r.Delete("/seo/articles/{articleId}", seoHandler.DeleteArticle)
						r.Post("/analytics/sync", analyticsHandler.Sync)
						r.Post("/analytics/recommendations/{recommendationId}/approve", analyticsHandler.ApproveRecommendation)
						r.Post("/analytics/recommendations/{recommendationId}/dismiss", analyticsHandler.DismissRecommendation)
						r.Get("/invitations", workspaceHandler.ListInvitations)
						r.Post("/invitations", workspaceHandler.CreateInvitation)
						r.Delete("/invitations/{invitationId}", workspaceHandler.RevokeInvitation)
						r.Delete("/members/{memberId}", workspaceHandler.RemoveMember)
					})

					r.Group(func(r chi.Router) {
						r.Use(middleware.RequireRoles("owner"))
						r.Put("/members/{memberId}/role", workspaceHandler.UpdateMemberRole)
					})
				})
			})
		})
	})

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server listening on port %s (env: %s)...", cfg.Port, cfg.Environment)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

type noDirListingFS struct {
	fs http.FileSystem
}

func (n noDirListingFS) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil || stat.IsDir() {
		_ = f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}
