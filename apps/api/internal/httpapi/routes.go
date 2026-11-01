package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/inventory"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/itemlogos"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/receipts"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/storage"
	"github.com/manovaspace/fryto-ops/apps/api/internal/versioning"
)

// Database is the readiness probe the health endpoint needs. The process hands
// its *sql.DB through this interface so no driver handle is held here.
type Database interface {
	PingContext(context.Context) error
}

// RouteDependencies contains the adapters needed by the product's HTTP routes.
// The route checker passes zero values because registration does not call them.
type RouteDependencies struct {
	Database       Database
	ReceiptStore   receipts.Store
	AccessStore    identity.AccessStore
	InventoryStore *inventory.Store
	ObjectStore    storage.ObjectStore
	ReceiptMax     int64
	AuthGateway    string
	HTTPClient     *http.Client
	CookieSecure   bool
	Authenticator  identity.Authenticator
	Version        versioning.VersionIdentity
}

// Register composes all routes served by the API process. Keep route changes
// here so openapi-check inspects the same Fiber route table as the server.
func Register(app *fiber.App, dependencies RouteDependencies) {
	app.Get("/healthz", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/readyz", func(c *fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		if err := dependencies.Database.PingContext(pingCtx); err != nil {
			return fiber.NewError(fiber.StatusServiceUnavailable, "database unavailable")
		}
		if err := dependencies.ObjectStore.Ping(pingCtx); err != nil {
			return fiber.NewError(fiber.StatusServiceUnavailable, "object storage unavailable")
		}
		return c.SendStatus(fiber.StatusOK)
	})

	versioning.RegisterRoutes(app, dependencies.Version)
	v1 := app.Group("/api/v1")
	identity.AuthHandler{
		GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient,
		CookieSecure: dependencies.CookieSecure, Authenticator: dependencies.Authenticator,
	}.Register(v1)
	admin := v1.Group("/admin", dependencies.Authenticator.Middleware(identity.PermUsersStaffManage))
	repository := identity.Repository{Store: dependencies.AccessStore, Evaluator: dependencies.Authenticator.Evaluator}
	admin.Get("/users/roles", repository.ListAssignments)
	admin.Put("/users/:subject/roles", repository.ReplaceAssignment)
	admin.Put("/users/:subject/display-name", repository.UpdateAccountDisplayName)

	inventory.NewHandler(dependencies.InventoryStore).RegisterRoutes(app, dependencies.Authenticator)
	receipts.Handler{
		Store: dependencies.ReceiptStore, Storage: dependencies.ObjectStore,
		MaxUpload: dependencies.ReceiptMax, Auth: dependencies.Authenticator,
	}.RegisterRoutes(v1)
	itemlogos.Handler{Store: itemlogos.Store{Objects: dependencies.ObjectStore}}.RegisterRoutes(v1)
}
