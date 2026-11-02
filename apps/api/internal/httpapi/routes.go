package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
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
	InventoryStore inventory.Store
	ObjectStore    storage.ObjectStore
	ReceiptMax     int64
	AuthGateway    string
	HTTPClient     *http.Client
	CookieSecure   bool
	Authenticator  identity.Authenticator
	// IdentityInternalToken authenticates the service-to-service identity API.
	// It is set only by the identity entrypoint; the all-in-one process never
	// registers that group.
	IdentityInternalToken string
	Version               versioning.VersionIdentity
}

// Register composes every route served by the all-in-one process. Keep route
// changes here so openapi-check inspects the same Fiber route table as the
// server. The split entrypoint selects module registrars instead of calling
// this function.
func Register(app *fiber.App, dependencies RouteDependencies) {
	RegisterHealth(app, dependencies)
	versioning.RegisterRoutes(app, dependencies.Version)
	RegisterIdentity(app, dependencies)
	RegisterInventory(app, dependencies)
	RegisterReceipts(app, dependencies)
	RegisterItemLogos(app, dependencies)
}

// RegisterHealth serves the liveness and readiness probes. Readiness checks the
// database and object storage the selected modules need.
func RegisterHealth(app *fiber.App, dependencies RouteDependencies) {
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/readyz", func(c fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := dependencies.Database.PingContext(pingCtx); err != nil {
			return fiber.NewError(fiber.StatusServiceUnavailable, "database unavailable")
		}
		// The identity service serves no receipt files and passes no object
		// store; a process that does must prove storage is reachable.
		if dependencies.ObjectStore != nil {
			if err := dependencies.ObjectStore.Ping(pingCtx); err != nil {
				return fiber.NewError(fiber.StatusServiceUnavailable, "object storage unavailable")
			}
		}
		return c.SendStatus(fiber.StatusOK)
	})
}

// RegisterIdentity mounts Orbit sign-in, profile and the role-administration
// routes. The identity service owns these routes; split modes do not call it.
func RegisterIdentity(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	identity.AuthHandler{
		GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient,
		CookieSecure: dependencies.CookieSecure, Authenticator: dependencies.Authenticator,
	}.Register(v1)
	admin := v1.Group("/admin", dependencies.Authenticator.Middleware(identity.PermUsersStaffManage))
	repository := identity.Repository{
		Store:     dependencies.AccessStore,
		Locations: locationValidator{store: dependencies.InventoryStore},
		Evaluator: dependencies.Authenticator.Evaluator,
	}
	admin.Get("/users/roles", repository.ListAssignments)
	admin.Put("/users/:subject/roles", repository.ReplaceAssignment)
	admin.Put("/users/:subject/display-name", repository.UpdateAccountDisplayName)
}

// locationValidator adapts the inventory store to the identity module's
// location-scope port. A process without inventory still serves identity; a
// scoped assignment then fails closed as an unknown location.
type locationValidator struct{ store inventory.Store }

func (v locationValidator) LocationExists(ctx context.Context, id uuid.UUID) (bool, error) {
	if v.store == nil {
		return false, nil
	}
	return v.store.LocationExists(ctx, id)
}

// RegisterIdentityInternal mounts the service-to-service identity API. It is
// registered only by the identity entrypoint and is never part of the public
// route table, so OpenAPI does not document it.
func RegisterIdentityInternal(app *fiber.App, dependencies RouteDependencies) {
	if dependencies.IdentityInternalToken == "" {
		return
	}
	identity.InternalHandler{Store: dependencies.AccessStore, Authorizer: dependencies.Authenticator.Authorizer}.Register(app, dependencies.IdentityInternalToken)
}

// RegisterInventory mounts the inventory module on the app it already groups
// under /api/v1.
func RegisterInventory(app *fiber.App, dependencies RouteDependencies) {
	inventory.NewHandler(dependencies.InventoryStore).RegisterRoutes(app, dependencies.Authenticator)
}

// RegisterReceipts mounts the receipts module. It is the only module the
// receipts split entrypoint registers.
func RegisterReceipts(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	receipts.Handler{
		Store: dependencies.ReceiptStore, Storage: dependencies.ObjectStore,
		MaxUpload: dependencies.ReceiptMax, Auth: dependencies.Authenticator,
	}.RegisterRoutes(v1)
}

// RegisterItemLogos mounts the public catalog art route. Logos stay with
// inventory until a separate need appears.
func RegisterItemLogos(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	itemlogos.Handler{Store: itemlogos.Store{
		Objects: dependencies.ObjectStore,
		Owners:  itemLogoOwners{store: dependencies.InventoryStore},
	}}.RegisterRoutes(v1)
}

// itemLogoOwners adapts the inventory store to the item-logos owner lookup
// without making itemlogos import inventory.
type itemLogoOwners struct{ store inventory.Store }

func (o itemLogoOwners) ItemLogoOrg(ctx context.Context, slug string) (uuid.UUID, bool, error) {
	return o.store.ItemLogoOrg(ctx, slug)
}
