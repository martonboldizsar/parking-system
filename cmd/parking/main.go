package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"parking-system/internal/api"
	"parking-system/internal/config"
	"parking-system/internal/repository/postgres"
	"parking-system/internal/service"
	"parking-system/internal/unifi"
	"parking-system/internal/unifi/native"
	"parking-system/internal/unifi/noop"
	"parking-system/internal/unifi/reloadable"
	"parking-system/internal/worker"
	"parking-system/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Default().Error("config error", "error", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	log.Info("parking-system starting", "port", cfg.Port, "integration", cfg.IntegrationMode)

	// Database
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := postgres.Migrate(context.Background(), pool); err != nil {
		log.Error("migration failed", "error", err)
		os.Exit(1)
	}
	log.Info("database ready")

	// Repositories
	userRepo        := postgres.NewUserRepo(pool)
	siteRepo        := postgres.NewSiteRepo(pool)
	siteAccessRepo  := postgres.NewSiteAuthorizationRepo(pool)
	siteManagerRepo := postgres.NewSiteManagerRepository(pool)
	gateRepo        := postgres.NewGateRepo(pool)
	gateActRepo     := postgres.NewGateActionRepo(pool)
	vehicleRepo     := postgres.NewVehicleRepo(pool)
	invitationRepo  := postgres.NewInvitationRepo(pool)
	bookingRepo     := postgres.NewBookingRepo(pool)
	sessionRepo     := postgres.NewSessionRepo(pool)
	auditRepo       := postgres.NewAuditRepo(pool)

	// UniFi provider
	var provider unifi.AccessProvider
	var streamProvider unifi.AccessProvider
	var noopAdapter *noop.Adapter // non-nil only in noop mode, used for dev simulation
	switch cfg.IntegrationMode {
	case "native":
		primaryProvider := native.New(cfg.UnifiURL, cfg.UnifiAPIToken, native.Options{
			APIBaseURL:        cfg.UnifiAPIBaseURL,
			WebsocketURL:      cfg.UnifiWSURL,
			UnlockURLTemplate: cfg.UnifiUnlockURL,
		}, log)
		provider = primaryProvider

		buildProviders := func(ctx context.Context) ([]unifi.AccessProvider, error) {
			providers := make([]unifi.AccessProvider, 0, 8)
			seen := map[string]struct{}{}

			if strings.TrimSpace(cfg.UnifiURL) != "" && strings.TrimSpace(cfg.UnifiAPIToken) != "" {
				key := strings.TrimSpace(cfg.UnifiURL) + "|" + strings.TrimSpace(cfg.UnifiAPIToken) + "|" + strings.TrimSpace(cfg.UnifiWSURL)
				seen[key] = struct{}{}
				providers = append(providers, primaryProvider)
			}

			sites, err := siteRepo.List(ctx)
			if err != nil {
				return nil, err
			}
			for _, site := range sites {
				siteCfg, cfgErr := siteRepo.GetUnifiConfig(ctx, site.ID)
				if cfgErr != nil {
					continue
				}
				if strings.TrimSpace(siteCfg.UnifiURL) == "" || strings.TrimSpace(siteCfg.UnifiAPIToken) == "" {
					continue
				}

				key := strings.TrimSpace(siteCfg.UnifiURL) + "|" + strings.TrimSpace(siteCfg.UnifiAPIToken) + "|" + strings.TrimSpace(siteCfg.UnifiWSURL)
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}

				siteProvider := native.New(siteCfg.UnifiURL, siteCfg.UnifiAPIToken, native.Options{
					APIBaseURL:        siteCfg.UnifiAPIBaseURL,
					WebsocketURL:      siteCfg.UnifiWSURL,
					UnlockURLTemplate: siteCfg.UnifiUnlockURLTemplate,
				}, log)
				providers = append(providers, siteProvider)
			}

			return providers, nil
		}

		streamProvider = reloadable.New(buildProviders, 20*time.Second, primaryProvider, log)
	default:
		log.Info("using noop UniFi provider")
		noopAdapter = noop.New()
		provider = noopAdapter
		streamProvider = provider
	}
	if streamProvider == nil {
		streamProvider = provider
	}

	// Services
	auditSvc      := service.NewAuditService(auditRepo)
	authSvc       := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	siteSvc       := service.NewSiteService(siteRepo, siteAccessRepo, siteManagerRepo, bookingRepo, sessionRepo)
	gateSvc       := service.NewGateService(gateRepo, gateActRepo, siteRepo, provider, auditSvc, log)
	bookingSvc    := service.NewBookingService(bookingRepo, vehicleRepo, siteRepo, siteAccessRepo, siteManagerRepo, auditSvc)
	invitationSvc := service.NewInvitationService(invitationRepo, auditSvc)
	sessionSvc    := service.NewSessionService(pool, sessionRepo, gateRepo, vehicleRepo, bookingRepo, invitationRepo, userRepo, siteAccessRepo, siteManagerRepo, gateSvc, auditSvc)
	peopleSvc     := service.NewPeopleService(sessionRepo, vehicleRepo, userRepo, invitationRepo, siteAccessRepo, siteManagerRepo)
	unifiSyncSvc  := service.NewUnifiSyncService(userRepo, siteRepo, siteAccessRepo, siteManagerRepo, vehicleRepo, invitationRepo, bookingRepo, sessionRepo, gateRepo, auditRepo)

	// HTTP server
	services := api.Services{
		Auth:        authSvc,
		Sites:       siteSvc,
		Sessions:    sessionSvc,
		People:      peopleSvc,
		Bookings:    bookingSvc,
		Invitations: invitationSvc,
		Gates:       gateSvc,
		UnifiSync:   unifiSyncSvc,
		Audit:       auditSvc,
	}
	if noopAdapter != nil {
		services.Simulator = noopAdapter
	}

	router := api.NewRouter(cfg, services, log)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	// Workers
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	reconciler := worker.NewReconciler(pool, sessionRepo, bookingRepo, cfg.StaleSessionAge, log)
	ingestor   := worker.NewIngestor(streamProvider, sessionSvc, gateRepo, log)

	go reconciler.Run(workerCtx)
	go ingestor.Run(workerCtx)

	// Start server in background
	go func() {
		log.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown on signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutdown signal received")

	workerCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	log.Info("parking-system stopped")
}
