package main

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

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/manovaspace/fryto-ops/apps/api/internal/httpapi"
	"github.com/manovaspace/fryto-ops/apps/api/internal/middleware"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/receipts"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/observability"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/fryto-ops/apps/api/internal/versioning"
	orbit "github.com/manovaspace/orbit-observability"
)

func main() {
	if err := run(); err != nil {
		orbit.Logger().Error("server stopped", "reason", err.Error())
		os.Exit(1)
	}
}

func run() error {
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
	identityRepo := identity.Repository{Store: accessStore}
	authenticator := identity.Authenticator{Verifier: cfg.JWTVerifier, Repository: identityRepo, Evaluator: evaluator}
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      "Fryto Ops API",
		BodyLimit:    int(cfg.ReceiptMaxBytes + 1<<20),
		// Fiber v2 defaulted both connection buffers to 4096; v3 raises them to
		// 8192. Keep the previous request/response size boundary.
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
	})
	// Fiber v3 removed DisableStartupMessage; the pre-startup hook suppresses
	// the banner so the service logs its own structured line.
	app.Hooks().OnPreStartupMessage(func(data *fiber.PreStartupMessageData) error {
		data.PreventDefault = true
		return nil
	})

	app.Use(observability.Middleware(ctx))
	app.Use(versioning.Middleware(version))
	if len(cfg.AllowedOrigins) > 0 {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.AllowedOrigins,
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID", "Traceparent", "Tracestate"},
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowCredentials: true,
		}))
	}
	httpapi.Register(app, httpapi.RouteDependencies{
		Database: db, ReceiptStore: receipts.NewPostgresStore(db), AccessStore: accessStore,
		InventoryStore: inventory.NewPostgresStore(db), ObjectStore: objectStore, ReceiptMax: cfg.ReceiptMaxBytes,
		AuthGateway: cfg.AuthGatewayURL, HTTPClient: &http.Client{Timeout: 8 * time.Second},
		CookieSecure: cfg.CookieSecure, Authenticator: authenticator,
		Version: version,
	})

	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		return errors.New("HTTP listener initialization failed")
	}
	listenErr := make(chan error, 1)
	go func() { listenErr <- app.Listener(listener) }()
	orbit.Logger().Info("HTTP server listening", "port", cfg.Port)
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
	orbit.Logger().Info("HTTP server shutting down")
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		orbit.Logger().Warn("HTTP graceful shutdown did not complete")
	}
	orbit.Logger().Info("HTTP server stopped")
	return serveErr
}
