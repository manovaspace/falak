// Package app wires the selected modules into one process. Entrypoints under
// cmd/ only choose a mode; configuration, adapters and startup live here.
package app

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
)

// Mode is the set of modules one process runs.
type Mode string

const (
	// ModeAll runs every module in one process through the in-process
	// strategies. This is the demo and current deployment shape.
	ModeAll Mode = "all"
	// ModeExpenses runs only expenses with its own HTTP server and database
	// connection.
	ModeExpenses Mode = "expenses"
	// ModeIdentity runs only identity, its public routes and the internal
	// service-to-service API with its own HTTP server and database connection.
	ModeIdentity Mode = "identity"
	// ModeInventory runs inventory and item logos with its own HTTP server and
	// database connection. Identity is resolved through IDENTITY_MODE.
	ModeInventory Mode = "inventory"
)

// Valid reports whether the mode is one this binary can run.
func (m Mode) Valid() bool {
	return m == ModeAll || m == ModeExpenses || m == ModeIdentity || m == ModeInventory
}

// RouterConfig is the transport configuration shared by every mode. Context
// carries the process cancellation signal into request tracing.
type RouterConfig struct {
	Context        context.Context
	AllowedOrigins []string
	BodyLimit      int
	// TrustPrivateProxies makes c.IP() read X-Forwarded-For for loopback and
	// private peers only. Caddy is the only peer that reaches the API and it
	// overwrites X-Forwarded-For, so a client cannot set its own address.
	TrustPrivateProxies bool
}

// NewRouter builds the Fiber app for one mode from already-constructed ports.
// It is the wiring both the binaries and the integration tests use.
func NewRouter(mode Mode, cfg RouterConfig, dependencies httpapi.RouteDependencies) *fiber.App {
	ctx := cfg.Context
	if ctx == nil {
		ctx = context.Background()
	}
	fiberConfig := fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      "Falak API",
		BodyLimit:    cfg.BodyLimit,
		// Fiber v2 defaulted both connection buffers to 4096; v3 raises them to
		// 8192. Keep the previous request/response size boundary.
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		// Slow clients must not hold connections forever; the write limit leaves
		// room for streaming a 10 MiB expense file.
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	if cfg.TrustPrivateProxies {
		// The shared Caddy is the only peer, and it overwrites X-Forwarded-For
		// with the address it saw. Trust only loopback and private peers, and
		// validate the header so c.IP() returns one address for per-IP limits.
		fiberConfig.TrustProxy = true
		fiberConfig.TrustProxyConfig = fiber.TrustProxyConfig{Private: true, Loopback: true}
		fiberConfig.ProxyHeader = fiber.HeaderXForwardedFor
		fiberConfig.EnableIPValidation = true
	}
	app := fiber.New(fiberConfig)
	// Fiber v3 removed DisableStartupMessage; the pre-startup hook suppresses
	// the banner so the service logs its own structured line.
	app.Hooks().OnPreStartupMessage(func(data *fiber.PreStartupMessageData) error {
		data.PreventDefault = true
		return nil
	})

	// Recover is first so a panic in any later middleware or handler becomes a
	// 500 for that request instead of terminating the process for every tenant.
	app.Use(recover.New())
	app.Use(observability.Middleware(ctx))
	app.Use(versioning.Middleware(dependencies.Version))
	if len(cfg.AllowedOrigins) > 0 {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.AllowedOrigins,
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID", "Traceparent", "Tracestate"},
			ExposeHeaders:    []string{identity.CapabilitiesVersionHeader},
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowCredentials: true,
		}))
	}

	httpapi.RegisterHealth(app, dependencies)
	versioning.RegisterRoutes(app, dependencies.Version)
	switch mode {
	case ModeExpenses:
		httpapi.RegisterExpenses(app, dependencies)
		httpapi.RegisterRefsInternal(app, dependencies)
	case ModeIdentity:
		httpapi.RegisterIdentity(app, dependencies)
		httpapi.RegisterIdentityInternal(app, dependencies)
		httpapi.RegisterRefsInternal(app, dependencies)
	case ModeInventory:
		httpapi.RegisterInventory(app, dependencies)
		httpapi.RegisterItemLogos(app, dependencies)
		httpapi.RegisterRefsInternal(app, dependencies)
	default:
		httpapi.RegisterIdentity(app, dependencies)
		httpapi.RegisterInventory(app, dependencies)
		httpapi.RegisterExpenses(app, dependencies)
		httpapi.RegisterItemLogos(app, dependencies)
		httpapi.RegisterBranding(app, dependencies)
		httpapi.RegisterTenantEntry(app, dependencies)
		httpapi.RegisterPeople(app, dependencies)
		httpapi.RegisterStructure(app, dependencies)
		httpapi.RegisterParties(app, dependencies)
		httpapi.RegisterSales(app, dependencies)
		httpapi.RegisterAssets(app, dependencies)
		httpapi.RegisterDiscrepancies(app, dependencies)
		httpapi.RegisterNotifications(app, dependencies)
		httpapi.RegisterReports(app, dependencies)
		httpapi.RegisterModules(app, dependencies)
		httpapi.RegisterTenantData(app, dependencies)
		httpapi.RegisterStaff(app, dependencies)
		httpapi.RegisterRefsInternal(app, dependencies)
	}
	return app
}
