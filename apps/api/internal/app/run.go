package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/manovaspace/fryto-ops/apps/api/internal/httpapi"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/receipts"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/fryto-ops/apps/api/internal/versioning"
	orbit "github.com/manovaspace/orbit-observability"
)

// Run starts one process shape. Every entrypoint under cmd/ calls this function
// with its mode and contains no wiring of its own.
func Run(mode Mode) error {
	if !mode.Valid() {
		return fmt.Errorf("unknown process mode %q", mode)
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("invalid service configuration: %w", err)
	}
	version := versioning.GetCurrentIdentity()
	telemetryConfig := orbit.ConfigFromEnv("fryto-ops-api", version.Version)
	if err := orbit.Configure(telemetryConfig); err != nil {
		// Optional exporter/Sentry configuration must not prevent serving traffic.
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = orbit.Shutdown(cleanupCtx)
		cancel()
		telemetryConfig.Exporter = orbit.ExporterConsole
		telemetryConfig.SentryDSN = ""
		if err := orbit.Configure(telemetryConfig); err != nil {
			return errors.New("observability initialization failed")
		}
		orbit.Logger().Warn("optional telemetry configuration failed; console fallback enabled")
	}
	var shutdownDeadline time.Time
	defer func() {
		if shutdownDeadline.IsZero() {
			shutdownDeadline = time.Now().Add(10 * time.Second)
		}
		shutdownCtx, cancelShutdown := context.WithDeadline(context.Background(), shutdownDeadline)
		defer cancelShutdown()
		if err := orbit.Shutdown(shutdownCtx); err != nil {
			orbit.Logger().Warn("telemetry shutdown did not complete")
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return errors.New("database initialization failed")
	}
	defer func() {
		if err := db.Close(); err != nil {
			orbit.Logger().Warn("database shutdown did not complete")
		}
	}()
	if err := migrations.EnsureCurrent(db); err != nil {
		return errors.New("database schema is not current; run migrations")
	}
	objectStore, err := storage.NewS3Store(ctx, storage.S3Config{
		Endpoint: cfg.S3Endpoint, Region: cfg.S3Region, Bucket: cfg.S3Bucket,
		AccessKeyID: cfg.S3AccessKeyID, SecretAccessKey: cfg.S3SecretAccessKey,
	})
	if err != nil {
		return errors.New("object storage initialization failed")
	}

	evaluator, err := identity.NewEvaluator()
	if err != nil {
		return errors.New("authorization evaluator initialization failed")
	}
	accessStore := identity.NewPostgresAccessStore(db)
	identityClient := identity.NewClient(accessStore)
	authenticator := identity.Authenticator{
		Verifier: cfg.JWTVerifier,
		Repository: identity.Repository{
			Store: accessStore,
			Roles: identityClient,
		},
		Evaluator: evaluator,
	}
	dependencies := httpapi.RouteDependencies{
		Database:       db,
		ReceiptStore:   receipts.NewPostgresStore(db, identityClient),
		AccessStore:    accessStore,
		InventoryStore: inventory.NewPostgresStore(db, identityClient),
		ObjectStore:    objectStore,
		ReceiptMax:     cfg.ReceiptMaxBytes,
		AuthGateway:    cfg.AuthGatewayURL,
		HTTPClient:     &http.Client{Timeout: 8 * time.Second},
		CookieSecure:   cfg.CookieSecure,
		Authenticator:  authenticator,
		Version:        version,
	}
	app := NewRouter(mode, RouterConfig{
		Context:        ctx,
		AllowedOrigins: cfg.AllowedOrigins,
		BodyLimit:      int(cfg.ReceiptMaxBytes + 1<<20),
	}, dependencies)

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		return errors.New("HTTP listener initialization failed")
	}
	listenErr := make(chan error, 1)
	go func() { listenErr <- app.Listener(listener) }()
	orbit.Logger().Info("HTTP server listening", "port", cfg.Port, "mode", string(mode))
	var serveErr error
	select {
	case err := <-listenErr:
		if err != nil && !errors.Is(err, net.ErrClosed) {
			serveErr = errors.New("HTTP listener failed")
		}
	case <-ctx.Done():
	}
	shutdownDeadline = time.Now().Add(10 * time.Second)
	shutdownCtx, cancelShutdown := context.WithDeadline(context.Background(), shutdownDeadline)
	defer cancelShutdown()
	orbit.Logger().Info("HTTP server shutting down", "mode", string(mode))
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		orbit.Logger().Warn("HTTP graceful shutdown did not complete")
	}
	orbit.Logger().Info("HTTP server stopped", "mode", string(mode))
	return serveErr
}
