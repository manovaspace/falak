package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/mcp"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	platformobservability "github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/ratelimit"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

type entitlementsModuleAdapter struct {
	store entitlements.Entitlements
}

func (a entitlementsModuleAdapter) Enabled(ctx context.Context, orgID uuid.UUID, module string) (bool, error) {
	return a.store.Enabled(ctx, orgID, entitlements.Module(module))
}

// RunMCP starts the dedicated read-only MCP HTTP server on cfg.MCPPort (ADR-058: 10113).
// It wires an internal in-process Falak router to guarantee 100% web parity without
// starting duplicate background workers or exposing public /api/v1 endpoints.
func RunMCP() error {
	cfg, err := config.LoadWithoutObjectStorage()
	if err != nil {
		return fmt.Errorf("invalid MCP server configuration: %w", err)
	}
	version := versioning.GetCurrentIdentity()
	telemetryConfig := orbit.ConfigFromEnv("falak-mcp", version.Version)
	if err := orbit.Configure(telemetryConfig); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = orbit.Shutdown(cleanupCtx)
		cancel()
		telemetryConfig.Exporter = orbit.ExporterConsole
		telemetryConfig.SentryDSN = ""
		if err := orbit.Configure(telemetryConfig); err != nil {
			return errors.New("observability initialization failed")
		}
	}
	platformobservability.RegisterContextAttrs()
	var shutdownDeadline time.Time
	defer func() {
		if shutdownDeadline.IsZero() {
			shutdownDeadline = time.Now().Add(10 * time.Second)
		}
		shutdownCtx, cancelShutdown := context.WithDeadline(context.Background(), shutdownDeadline)
		defer cancelShutdown()
		_ = orbit.Shutdown(shutdownCtx)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.OpenPool(ctx, cfg.DatabaseURL, database.Pool{MaxOpenConns: cfg.DBMaxOpenConns, MaxIdleConns: cfg.DBMaxIdleConns})
	if err != nil {
		return errors.New("database initialization failed")
	}
	defer func() { _ = db.Close() }()

	if err := migrations.EnsureCurrent(db); err != nil {
		return errors.New("database schema is not current; run migrations")
	}

	connChecker, err := identity.NewGRPCMCPConnectionChecker(cfg.AuthGRPCAddr)
	if err != nil {
		return fmt.Errorf("MCP connection checker initialization failed: %w", err)
	}
	defer func() { _ = connChecker.Close() }()

	internalVerifier := &mcp.InternalAccessVerifier{Base: cfg.JWTVerifier}
	disabledStorage := storage.NewDisabledStore("MCP server is read-only")
	bundle, err := buildRuntimeBundle(ctx, ModeAll, cfg, db, disabledStorage, internalVerifier)
	if err != nil {
		return err
	}

	internalRouter := NewRouter(ModeAll, RouterConfig{Context: ctx}, bundle.dependencies)
	if _, err := identity.ValidateStartup(identity.RegisteredPermissions(), identity.SystemRoles(), bundle.usedPermissions.Permissions()); err != nil {
		return fmt.Errorf("permission catalog startup check failed: %w", err)
	}

	var limiter ratelimit.Limiter
	if cfg.RedisAddr != "" {
		redisLimiter := ratelimit.NewRedisLimiter(cfg.RedisAddr, "falak:mcp:rl:")
		defer func() { _ = redisLimiter.Close() }()
		limiter = redisLimiter
	} else {
		limiter = ratelimit.NewMemoryLimiter()
	}

	mcpEnv := version.Environment
	if mcpEnv == "development" {
		if strings.Contains(cfg.MCPResourceURL, ".demo.") {
			mcpEnv = "demo"
		} else if strings.Contains(cfg.MCPResourceURL, "mcp.falak.manova.space") {
			mcpEnv = "production"
		}
	}

	mcpServer := &mcp.Server{
		Config: mcp.ServerConfig{
			ResourceURL:   cfg.MCPResourceURL,
			AuthIssuerURL: cfg.OAuthIssuerURL,
			ServerVersion: version.Version,
			BuildID:       version.BuildID,
			Environment:   mcpEnv,
		},
		Authorizer: identity.MCPAuthorizer{
			Verifier:          cfg.JWTVerifier,
			ExpectedResource:  cfg.MCPResourceURL,
			ConnectionChecker: connChecker,
			Provisioning:      bundle.dependencies.Authenticator.Provisioning,
			States:            bundle.dependencies.Authenticator.States,
			Modules:           entitlementsModuleAdapter{store: bundle.entitlementsStore},
			Authorizer:        bundle.dependencies.Authenticator.Authorizer,
			Store:             bundle.dependencies.AccessStore,
			Settings:          bundle.pgAccess,
		},
		Dispatcher: &mcp.InternalDispatcher{
			App:               internalRouter,
			Verifier:          internalVerifier,
			TenantURLTemplate: cfg.TenantURLTemplate,
			TenantSlug: func(ctx context.Context, orgID uuid.UUID) (string, error) {
				org, err := bundle.provisioningStore.GetOrg(ctx, orgID)
				if err != nil {
					return "", err
				}
				return org.Slug, nil
			},
			TenantDisplayName: func(ctx context.Context, orgID uuid.UUID) (string, error) {
				if bundle.dependencies.Branding == nil {
					return "", nil
				}
				rec, err := bundle.dependencies.Branding.Get(tenancy.WithOrg(ctx, orgID))
				if err != nil || rec.DisplayName == nil {
					return "", err
				}
				return strings.TrimSpace(*rec.DisplayName), nil
			},
		},
		Audit:   bundle.pgAccess,
		Limiter: limiter,
	}

	fiberConfig := fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      "Falak MCP",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	if cfg.TrustPrivateProxies {
		fiberConfig.TrustProxy = true
		fiberConfig.TrustProxyConfig = fiber.TrustProxyConfig{Private: true, Loopback: true}
		fiberConfig.ProxyHeader = fiber.HeaderXForwardedFor
		fiberConfig.EnableIPValidation = true
	}
	publicApp := fiber.New(fiberConfig)
	publicApp.Hooks().OnPreStartupMessage(func(data *fiber.PreStartupMessageData) error {
		data.PreventDefault = true
		return nil
	})
	publicApp.Use(recover.New())
	publicApp.Use(platformobservability.Middleware(ctx))
	publicApp.Use(cors.New(cors.Config{
		AllowOrigins: []string{"https://chatgpt.com", "https://gemini.google.com", "https://claude.ai"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "MCP-Protocol-Version", "Mcp-Session-Id", "X-Request-ID"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
	}))
	healthDeps := bundle.dependencies
	healthDeps.ObjectStore = nil
	httpapi.RegisterHealth(publicApp, healthDeps)
	mcpServer.Register(publicApp)

	listener, err := net.Listen("tcp", ":"+cfg.MCPPort)
	if err != nil {
		return errors.New("MCP HTTP listener initialization failed")
	}
	listenErr := make(chan error, 1)
	go func() { listenErr <- publicApp.Listener(listener) }()
	orbit.Logger().Info("MCP server listening", "port", cfg.MCPPort, "resource", cfg.MCPResourceURL)

	var serveErr error
	select {
	case err := <-listenErr:
		if err != nil && !errors.Is(err, net.ErrClosed) {
			serveErr = errors.New("MCP HTTP listener failed")
		}
	case <-ctx.Done():
	}

	shutdownDeadline = time.Now().Add(15 * time.Second)
	shutdownCtx, cancelShutdown := context.WithDeadline(context.Background(), shutdownDeadline)
	defer cancelShutdown()
	_ = publicApp.ShutdownWithContext(shutdownCtx)
	return serveErr
}
