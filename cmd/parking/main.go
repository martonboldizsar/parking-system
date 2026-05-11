package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"parking-system/internal/api"
	"parking-system/internal/config"
	"parking-system/internal/repository/postgres"
	"parking-system/internal/service"
	"parking-system/internal/unifi"
	"parking-system/internal/unifi/native"
	"parking-system/internal/unifi/noop"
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
	var noopAdapter *noop.Adapter // non-nil only in noop mode, used for dev simulation
	switch cfg.IntegrationMode {
	case "native":
		provider = native.New(cfg.UnifiURL, cfg.UnifiAPIToken, log)
	default:
		log.Info("using noop UniFi provider")
		noopAdapter = noop.New()
		provider = noopAdapter
	}

	// Services
	auditSvc      := service.NewAuditService(auditRepo)
	authSvc       := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	siteSvc       := service.NewSiteService(siteRepo, siteAccessRepo, siteManagerRepo, bookingRepo, sessionRepo)
	gateSvc       := service.NewGateService(gateRepo, gateActRepo, provider, auditSvc)
	bookingSvc    := service.NewBookingService(bookingRepo, vehicleRepo, siteRepo, siteAccessRepo, siteManagerRepo, auditSvc)
	invitationSvc := service.NewInvitationService(invitationRepo, auditSvc)
	sessionSvc    := service.NewSessionService(pool, sessionRepo, gateRepo, vehicleRepo, bookingRepo, invitationRepo, auditSvc)
	peopleSvc     := service.NewPeopleService(sessionRepo, vehicleRepo, userRepo, invitationRepo, siteAccessRepo, siteManagerRepo)
	unifiSyncSvc  := service.NewUnifiSyncService(userRepo, siteRepo, siteAccessRepo, siteManagerRepo, vehicleRepo, invitationRepo, bookingRepo, sessionRepo, gateRepo, auditRepo)

	// HTTP server
	router := api.NewRouter(cfg, api.Services{
		Auth:        authSvc,
		Sites:       siteSvc,
		Sessions:    sessionSvc,
		People:      peopleSvc,
		Bookings:    bookingSvc,
		Invitations: invitationSvc,
		Gates:       gateSvc,
		UnifiSync:   unifiSyncSvc,
		Simulator:   noopAdapter, // nil when integration_mode=native — disables /dev routes
		Audit:       auditSvc,
	}, log)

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
	ingestor   := worker.NewIngestor(provider, sessionSvc, gateRepo, log)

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
