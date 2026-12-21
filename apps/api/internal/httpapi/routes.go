package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/imports"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/itemlogos"
	"github.com/manovaspace/falak/apps/api/internal/modules/launcher"
	ledgerperiods "github.com/manovaspace/falak/apps/api/internal/modules/ledger/periods"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantdata"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantentry"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	"github.com/manovaspace/orbit-auth/tenancy"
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
	ExpenseStore   expenses.Store
	AccessStore    identity.AccessStore
	InventoryStore inventory.Store
	// ReceivePort answers the read-only inventory check of bill-first receive
	// allocations (ADR-082). nil answers module_not_enabled.
	ReceivePort expenses.ReceivePort
	// AssetPort answers the read-only assets lookup of bill asset lines
	// (manovaspace/falak#624). nil answers module_not_enabled.
	AssetPort   expenses.AssetPort
	ObjectStore storage.ObjectStore
	// ObjectLifecycle owns reservations and cleanup for every object writer.
	ObjectLifecycle *storageobjects.Service
	// ItemLogoStore builds the item-logo store with its owner lookup adapter.
	ItemLogoStore func(itemlogos.OwnerLookup) itemlogos.Store
	// Branding is tenant display name, palette and images. nil is kept for the
	// route-table check; its handlers answer 503 if a request reaches them.
	Branding *branding.Store
	// TenantResolver maps a tenant host label to its organization for the
	// public pre-sign-in routes. nil answers 503, like Branding.
	TenantResolver tenantentry.Resolver
	// People is the payroll and KPI document store. nil answers 503.
	People people.Persister
	// PeoplePayslips serves the payslip routes. nil answers 503. The People store implements it.
	PeoplePayslips people.PayslipPersister
	// PeopleWorkLogs serves work logs and engagement rates. nil answers 503. The People store implements it.
	PeopleWorkLogs people.WorkLogPersister
	// PeoplePaymentGate checks the finance permissions of payslip actions.
	PeoplePaymentGate people.PaymentGate
	// StructureStore manages organization sites («مرکز»). nil answers 503.
	StructureStore structure.Store
	// PartyStore manages the core party directory. nil answers 503.
	PartyStore parties.Store
	// SalesStore manages sales channels. nil answers 503.
	SalesStore sales.Store
	// AssetStore manages asset classes and assets. nil answers 503.
	AssetStore assets.Store
	// AssetCounts opens and reads the discrepancies of closed asset counts. nil leaves them unlinked.
	AssetCounts assets.CountDiscrepancies
	// ImportStore manages import batches and staged lines (manovaspace/falak#832). nil answers 503.
	ImportStore imports.Store
	// SalesDiscrepancies opens and resolves cash_over_short discrepancies for day closes.
	SalesDiscrepancies sales.DiscrepancyWriter
	// DiscrepancyStore manages cross-module discrepancy records and tolerances. nil answers 503.
	DiscrepancyStore discrepancies.Store
	// DiscrepancyMembers returns minimal active member names without requiring IAM permissions.
	DiscrepancyMembers discrepancies.MemberLookup
	// LedgerPeriods closes and reopens fiscal periods (ADR-088). nil answers 503.
	LedgerPeriods ledgerperiods.Store
	// LedgerReports reads the journal and the report source flag for the reports
	// module (ADR-088 slice 4). nil keeps every report on the entry-based path.
	LedgerReports reports.LedgerReader
	// NotificationStore manages per-subject in-app notifications. nil answers 503.
	NotificationStore notifications.Store
	// Entitlements answers the module check that runs before every inventory
	// and expenses permission check. nil is permissive and exists for route
	// contract tests that do not exercise the module switch.
	Entitlements entitlements.Entitlements
	// Subscriptions answers the effective subscription state for the write gate
	// on the module route groups. nil is permissive, like Entitlements.
	Subscriptions entitlements.SubscriptionStates
	// PlanUsages counts each plan meter for the plan route (GET /api/v1/plan).
	// It is set by the all-in-one process; the route answers without it only
	// in the route-table check.
	PlanUsages    planlimits.Usages
	ExpenseMax    int64
	AuthGateway   string
	HTTPClient    *http.Client
	CookieSecure  bool
	Authenticator identity.Authenticator
	// IdentityInternalToken authenticates the service-to-service identity API.
	// It is set only by the identity entrypoint; the all-in-one process never
	// registers that group.
	IdentityInternalToken string
	Version               versioning.VersionIdentity
	StaffStore            staff.Store
	StaffAudit            staff.AuditReader
	StaffAuthenticator    *staff.StaffAuthenticator
	// StaffTenants provisions the tenants the console creates. It is the staff store.
	StaffTenants staff.TenantStore
	// StaffUsage reads per-org usage projections and daily meter history for the console.
	StaffUsage staff.UsageReader
	// OrgProvisioner provisions an organization that an invitation accepted
	// through Falak has just joined, before its Falak roles are granted.
	OrgProvisioner identity.OrgProvisioner
	// TenantURLTemplate is TENANT_URL_TEMPLATE. It sets the accept link of a new
	// invitation; empty sends none.
	TenantURLTemplate string
	// DomainProvisioner registers new tenant hostnames on Vercel for HTTP-01
	// TLS issuance when VERCEL_TOKEN and VERCEL_PROJECT_ID are configured.
	DomainProvisioner staff.DomainProvisioner
	// GoogleRedirectURI is GOOGLE_REDIRECT_URI. Empty turns Google sign-in off.
	GoogleRedirectURI string
	// DemoLoginAccounts is DEMO_FAST_LOGIN_ACCOUNTS. Empty turns the demo fast
	// sign-in routes off.
	DemoLoginAccounts map[string]identity.DemoAccount
	// SSOStates stores the Google sign-in hand-off states. nil answers 503 on the
	// Google routes that need it.
	SSOStates identity.SSOStore
	// Describer resolves cross-module Ref summaries for handlers and services in
	// this process.
	Describer refs.Describer
	// InternalDescriber serves POST /internal/refs/describe for the local
	// modules hosted by this process in split mode.
	InternalDescriber refs.Describer
	// RatesStore serves staff manual rate quotes and tenant valuation rate reads.
	RatesStore *rates.PostgresStore
	// Membership answers whether a role grant's subject is an active member.
	// nil uses the Orbit Auth gateway (AuthGateway, HTTPClient); tests inject a fake.
	Membership identity.MembershipPort
}

func withCapabilityAuthenticator(dependencies RouteDependencies) identity.Authenticator {
	auth := dependencies.Authenticator
	if auth.Repository.Modules == nil && dependencies.Entitlements != nil {
		auth.Repository.Modules = moduleLister(dependencies.Entitlements)
	}
	if len(auth.Repository.SwitchableModules) == 0 {
		auth.Repository.SwitchableModules = switchableModuleNames()
	}
	return auth
}

// Register composes every route served by the all-in-one process. Keep route
// changes here so openapi-check inspects the same Fiber route table as the
// server. The split entrypoint selects module registrars instead of calling
// this function.
func Register(app *fiber.App, dependencies RouteDependencies) {
	dependencies.Authenticator = withCapabilityAuthenticator(dependencies)
	RegisterHealth(app, dependencies)
	versioning.RegisterRoutes(app, dependencies.Version)
	RegisterIdentity(app, dependencies)
	RegisterInventory(app, dependencies)
	RegisterExpenses(app, dependencies)
	RegisterItemLogos(app, dependencies)
	RegisterBranding(app, dependencies)
	RegisterTenantEntry(app, dependencies)
	RegisterPeople(app, dependencies)
	RegisterStructure(app, dependencies)
	RegisterParties(app, dependencies)
	RegisterSales(app, dependencies)
	RegisterAssets(app, dependencies)
	RegisterImports(app, dependencies)
	RegisterDiscrepancies(app, dependencies)
	RegisterNotifications(app, dependencies)
	RegisterReports(app, dependencies)
	RegisterModules(app, dependencies)
	RegisterTenantData(app, dependencies)
	RegisterStaff(app, dependencies)
}

// RegisterHealth serves the liveness and readiness probes. Readiness checks the
// database and object storage the selected modules need.
func RegisterHealth(app *fiber.App, dependencies RouteDependencies) {
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/readyz", func(c fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := dependencies.Database.PingContext(pingCtx); err != nil {
			return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "database unavailable")
		}
		// The identity service serves no expense files and passes no object
		// store; a process that does must prove storage is reachable.
		if dependencies.ObjectStore != nil {
			if err := dependencies.ObjectStore.Ping(pingCtx); err != nil {
				return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "object storage unavailable")
			}
		}
		return c.SendStatus(fiber.StatusOK)
	})
}

// itemPort adapts the inventory store to the expenses module's item lookup
// port. Expenses never imports inventory (ADR-052).
type itemPort struct{ store inventory.Store }

func (p itemPort) GetItem(ctx context.Context, id uuid.UUID) (*expenses.InventoryItem, error) {
	if p.store == nil {
		return nil, errors.New("inventory item lookup is unavailable")
	}
	item, err := p.store.GetItemByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &expenses.InventoryItem{
		ID: item.ID, SKU: item.SKU, NameFA: item.NameFA, NameEN: item.NameEN, Unit: item.Unit,
	}, nil
}

// RegisterIdentity mounts Orbit sign-in, profile, the role-administration and the
// member and invitation proxies. The identity service owns these routes; split
// modes do not call it.
func RegisterIdentity(app *fiber.App, dependencies RouteDependencies) {
	auth := withCapabilityAuthenticator(dependencies)
	v1 := app.Group("/api/v1")
	auditRecorder, _ := dependencies.AccessStore.(identity.IAMAuditRecorder)
	identity.AuthHandler{
		GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient,
		CookieSecure: dependencies.CookieSecure, Authenticator: auth,
		Audit:             auditRecorder,
		MCPAllowance:      auth.CheckMCPUse,
		Modules:           moduleLister(dependencies.Entitlements),
		SwitchableModules: switchableModuleNames(),
		Plan:              planLister(dependencies.Entitlements),
		Branding:          brandingProvider(dependencies.Branding),
		DemoLogin:         dependencies.DemoLoginAccounts,
	}.Register(v1)
	var partyLinker identity.PartyLinker
	if dependencies.PartyStore != nil {
		partyLinker = partyLinkerAdapter{store: dependencies.PartyStore}
	}
	offboardingPorts := newOffboardingPorts(dependencies)
	membership := dependencies.Membership
	if membership == nil {
		membership = identity.GatewayMembership{GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient}
	}
	mcpAuditReader, _ := dependencies.AccessStore.(identity.MCPAuditReader)
	repository := identity.Repository{
		Store:             dependencies.AccessStore,
		MCPAudit:          mcpAuditReader,
		Modules:           moduleLister(dependencies.Entitlements),
		SwitchableModules: switchableModuleNames(),
		Locations:         locationValidator{store: dependencies.InventoryStore},
		Sites:             siteValidator{store: dependencies.StructureStore},
		ScopeContainment:  NewScopeContainmentPort(structure.NewPort(dependencies.StructureStore, dependencies.InventoryStore)),
		Notifier:          NewAccessRequestNotifierPort(dependencies.NotificationStore),
		Members:           membership,
		Parties:           partyLinker,
		Offboarding:       offboardingPorts,
		Authorizer:        auth.Authorizer,
		Evaluator:         auth.Evaluator,
	}
	identity.RegisterIAM(v1, auth, repository)
	identity.MembersHandler{
		GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient,
		Store: dependencies.AccessStore, Parties: partyLinker,
		Locations: repository.Locations, Sites: repository.Sites, ScopeContainment: repository.ScopeContainment,
		Offboarding:       offboardingPorts,
		TenantURLTemplate: dependencies.TenantURLTemplate,
	}.Register(v1, auth)
	identity.InvitesHandler{
		GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient,
		Authenticator: auth,
		Store:         dependencies.AccessStore,
		Provisioner:   dependencies.OrgProvisioner,
		Parties:       partyLinker,
		Tenants:       tenantLookup(dependencies.TenantResolver),
	}.Register(v1)
	identity.GoogleSSO{
		GatewayURL: dependencies.AuthGateway, Client: dependencies.HTTPClient,
		CookieSecure: dependencies.CookieSecure, Authenticator: auth,
		States:            dependencies.SSOStates,
		Access:            dependencies.AccessStore,
		Provisioner:       dependencies.OrgProvisioner,
		Parties:           partyLinker,
		Tenants:           tenantLookup(dependencies.TenantResolver),
		RedirectURI:       dependencies.GoogleRedirectURI,
		TenantURLTemplate: dependencies.TenantURLTemplate,
	}.Register(v1)
}

// tenantLookup adapts the tenant resolver to the identity sign-in port. A nil
// resolver yields a nil lookup, which answers 503 for a tenant-bound route.
func tenantLookup(resolver tenantentry.Resolver) identity.TenantLookup {
	if resolver == nil {
		return nil
	}
	return func(ctx context.Context, slug string) (identity.SSOTenant, error) {
		tenant, err := resolver.Resolve(ctx, slug)
		if errors.Is(err, tenantentry.ErrTenantNotFound) {
			return identity.SSOTenant{}, identity.ErrSSOTenantNotFound
		}
		if err != nil {
			return identity.SSOTenant{}, err
		}
		return identity.SSOTenant{OrgID: tenant.OrgID, Retired: tenant.Retired}, nil
	}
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

// siteValidator adapts the structure store to the identity module's site-scope
// port. A process without structure fails closed as an unknown site.
type siteValidator struct{ store structure.Store }

func (v siteValidator) SiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	if v.store == nil {
		return false, nil
	}
	return v.store.SiteExists(ctx, id)
}

type scopeContainmentAdapter struct{ port structure.Port }

// NewScopeContainmentPort adapts structure.Port to identity's
// ScopeContainmentLookup without coupling identity to structure or inventory.
func NewScopeContainmentPort(port structure.Port) identity.ScopeContainmentLookup {
	return scopeContainmentAdapter{port: port}
}

func (a scopeContainmentAdapter) LocationSite(ctx context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	if a.port == nil {
		return uuid.Nil, false, nil
	}
	return a.port.SiteOfLocation(ctx, locationID)
}

func (a scopeContainmentAdapter) LocationsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	if a.port == nil {
		return nil, nil
	}
	return a.port.LocationsOfSite(ctx, siteID)
}

// RegisterIdentityInternal mounts the service-to-service identity API. It is
// registered only by the identity entrypoint and is never part of the public
// route table, so OpenAPI does not document it.
func RegisterIdentityInternal(app *fiber.App, dependencies RouteDependencies) {
	if dependencies.IdentityInternalToken == "" {
		return
	}
	identity.InternalHandler{
		Store:             dependencies.AccessStore,
		Authorizer:        dependencies.Authenticator.Authorizer,
		Modules:           moduleLister(dependencies.Entitlements),
		SwitchableModules: switchableModuleNames(),
	}.Register(app, dependencies.IdentityInternalToken)
}

// RegisterRefsInternal mounts the service-to-service cross-module reference
// summary route (/internal/refs/describe). It is never part of the public
// route table, so OpenAPI does not document it.
func RegisterRefsInternal(app *fiber.App, dependencies RouteDependencies) {
	if dependencies.IdentityInternalToken == "" {
		return
	}
	RefsInternalHandler{
		Describer:  dependencies.InternalDescriber,
		Authorizer: dependencies.Authenticator.Authorizer,
	}.Register(app, dependencies.IdentityInternalToken)
}

// RegisterInventory mounts the inventory module on the app it already groups
// under /api/v1. The module guard is registered first so a disabled inventory
// answers module_not_enabled before any permission check.
func RegisterInventory(app *fiber.App, dependencies RouteDependencies) {
	auth := withCapabilityAuthenticator(dependencies)
	app.Use(inventoryRoutePrefixes,
		auth.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleInventory),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	inventory.NewHandler(dependencies.InventoryStore).RegisterRoutes(app, auth)
}

// RegisterExpenses mounts the expenses module. It is the only module the
// expenses split entrypoint registers. Finance is today's entitlement name for
// expenses (ADR-045 D8).
func RegisterExpenses(app *fiber.App, dependencies RouteDependencies) {
	auth := withCapabilityAuthenticator(dependencies)
	app.Use(expensesRoutePrefixes,
		auth.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleFinance),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	var sites expenses.SiteReader
	if dependencies.StructureStore != nil {
		sites = sitePort{
			port:  structure.NewPort(dependencies.StructureStore, dependencies.InventoryStore),
			store: dependencies.StructureStore,
		}
	}
	var partyReader expenses.PartyReader
	if dependencies.PartyStore != nil {
		partyReader = partyPort{store: dependencies.PartyStore}
	}
	v1 := app.Group("/api/v1")
	var openDiscrepancies ledgerperiods.OpenDiscrepancies
	if dependencies.DiscrepancyStore != nil {
		openDiscrepancies = discrepancyOpenCounter{store: dependencies.DiscrepancyStore}
	}
	handler := expenses.Handler{
		Store: dependencies.ExpenseStore, Storage: dependencies.ObjectStore,
		Items:     itemPort{store: dependencies.InventoryStore},
		Receive:   dependencies.ReceivePort,
		Assets:    dependencies.AssetPort,
		Sites:     sites,
		Parties:   partyReader,
		Describer: dependencies.Describer,
		MaxUpload: dependencies.ExpenseMax, Auth: auth,
	}
	if dependencies.ObjectLifecycle != nil {
		handler.ObjectLifecycle = dependencies.ObjectLifecycle
	}
	handler.RegisterRoutes(v1)
	// Fiscal periods share the finance prefix, so they inherit its authentication
	// and module middleware (ADR-088).
	ledgerperiods.Handler{
		Store: dependencies.LedgerPeriods, Discrepancies: openDiscrepancies, Auth: auth,
	}.RegisterRoutes(v1)
}

// discrepancyOpenCounter answers the open discrepancy count of the organization
// for the fiscal period close warning (ADR-088).
type discrepancyOpenCounter struct {
	store discrepancies.Store
}

func (c discrepancyOpenCounter) OpenDiscrepancyCount(ctx context.Context) (int, error) {
	summary, err := c.store.Summary(ctx, nil, discrepancies.SiteScopeFilter{})
	if err != nil {
		return 0, err
	}
	return summary.TotalOpen, nil
}

type sitePort struct {
	port  structure.Port
	store structure.Store
}

func (p sitePort) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	if p.port == nil {
		return false, nil
	}
	return p.port.SiteExists(ctx, id)
}

func (p sitePort) SiteNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string)
	if len(ids) == 0 {
		return out, nil
	}
	var (
		sites []structure.Site
		err   error
	)
	switch {
	case p.store != nil:
		sites, err = p.store.ListSites(ctx, true)
	case p.port != nil:
		sites, err = p.port.ListSites(ctx)
	default:
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	wanted := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if id != uuid.Nil {
			wanted[id] = struct{}{}
		}
	}
	for _, s := range sites {
		if _, ok := wanted[s.ID]; ok {
			out[s.ID] = s.Name
		}
	}
	return out, nil
}

type partyPort struct{ store parties.Store }

// NewPartyReaderPort adapts parties.Store to expenses.PartyReader without
// coupling expenses to parties (ADR-052).
func NewPartyReaderPort(store parties.Store) expenses.PartyReader {
	return partyPort{store: store}
}

func (p partyPort) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	if p.store == nil {
		return false, nil
	}
	return p.store.PartyExists(ctx, id)
}

func (p partyPort) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	if p.store == nil {
		return map[uuid.UUID]string{}, nil
	}
	return p.store.PartyNames(ctx, ids)
}

func (p partyPort) SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error) {
	if p.store == nil {
		return nil, nil
	}
	return p.store.SearchPartyIDs(ctx, query)
}

func (p partyPort) PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]expenses.PartyRole, error) {
	if p.store == nil {
		return map[uuid.UUID][]expenses.PartyRole{}, nil
	}
	raw, err := p.store.PartyRoles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]expenses.PartyRole, len(raw))
	for id, roles := range raw {
		mapped := make([]expenses.PartyRole, len(roles))
		for i, r := range roles {
			mapped[i] = expenses.PartyRole(r)
		}
		out[id] = mapped
	}
	return out, nil
}

func (p partyPort) PartyIDsByRole(ctx context.Context, role expenses.PartyRole) ([]uuid.UUID, error) {
	if p.store == nil {
		return nil, nil
	}
	rows, err := p.store.LookupPartyNames(ctx, parties.PartyLookupFilter{Role: parties.PartyRole(role), Limit: 5000})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids, nil
}

func (p partyPort) PartyIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	if p.store == nil {
		return nil, nil
	}
	rows, err := p.store.LookupPartyNames(ctx, parties.PartyLookupFilter{SiteID: &siteID, Limit: 5000})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return ids, nil
}

func (p partyPort) PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error) {
	if p.store == nil {
		return false, nil
	}
	return p.store.PartyPaymentDetailBelongsToParty(ctx, partyID, detailID)
}

// RegisterItemLogos mounts the public catalog art route. Logos stay with
// inventory until a separate need appears.
func RegisterItemLogos(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	owners := itemLogoOwners{store: dependencies.InventoryStore}
	store := itemlogos.Store{Objects: dependencies.ObjectStore, Owners: owners}
	if dependencies.ItemLogoStore != nil {
		store = dependencies.ItemLogoStore(owners)
	}
	itemlogos.Handler{Store: store}.RegisterRoutes(v1)
}

// RegisterBranding mounts the tenant branding metadata and image routes. Every
// route authenticates; writes check settings.branding.manage in the handler.
// Branding is not an entitlement: a provisioned organization always has it.
func RegisterBranding(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	branding.Handler{Store: dependencies.Branding, Auth: dependencies.Authenticator}.RegisterRoutes(v1)
}

// RegisterTenantEntry mounts the public tenant routes the web edge calls before
// anyone has signed in. They authenticate nothing and return only what visiting
// the tenant host reveals: the organization id, name, slug and branding.
func RegisterTenantEntry(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	tenantentry.Handler{Resolver: dependencies.TenantResolver, Branding: dependencies.Branding}.RegisterRoutes(v1)
}

// RegisterPeople mounts the People module. The module guard runs first, so an
// organization without the `people` entitlement answers module_not_enabled
// before the people.manage permission check.
func RegisterPeople(app *fiber.App, dependencies RouteDependencies) {
	app.Use(peopleRoutePrefixes,
		dependencies.Authenticator.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModulePeople),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	v1 := app.Group("/api/v1")
	people.Handler{
		Store: dependencies.People, Payslips: dependencies.PeoplePayslips, WorkLogs: dependencies.PeopleWorkLogs,
		PaymentGate: dependencies.PeoplePaymentGate, SiteParties: partyPort{store: dependencies.PartyStore}, Auth: dependencies.Authenticator,
	}.RegisterRoutes(v1)
}

// RegisterStructure mounts core organization site endpoints under /api/v1/structure.
// Structure is core organization scaffolding (not an entitlement).
func RegisterStructure(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	structure.Handler{Store: dependencies.StructureStore, Auth: dependencies.Authenticator}.RegisterRoutes(v1)
}

// RegisterParties mounts the core party directory endpoints under /api/v1/parties.
// Parties is core tenant data (not gated by a subscribable entitlement).
func RegisterParties(app *fiber.App, dependencies RouteDependencies) {
	var sites parties.SiteReader
	if dependencies.StructureStore != nil {
		sites = sitePort{port: structure.NewPort(dependencies.StructureStore, dependencies.InventoryStore)}
	}
	v1 := app.Group("/api/v1")
	parties.Handler{Store: dependencies.PartyStore, Sites: sites, Auth: dependencies.Authenticator}.RegisterRoutes(v1)
}

// RegisterDiscrepancies mounts the core cross-module discrepancy inbox under /api/v1/discrepancies.
// Discrepancies is core infrastructure (not gated by a subscribable entitlement);
// /unit-conversions is gated by the inventory entitlement and writable subscription (#1445 Q12A).
func RegisterDiscrepancies(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	var unitConvMW []fiber.Handler
	if dependencies.Entitlements != nil {
		unitConvMW = append(unitConvMW, entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleInventory))
	}
	if dependencies.Subscriptions != nil {
		unitConvMW = append(unitConvMW, entitlements.RequireWritableSubscription(dependencies.Subscriptions))
	}
	var onUnitConvChanged func(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string)
	if reconciler, ok := dependencies.ExpenseStore.(interface {
		ReconcileBillsForUnitConversion(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string)
	}); ok {
		onUnitConvChanged = reconciler.ReconcileBillsForUnitConversion
	}
	discrepancies.Handler{
		Store:                     dependencies.DiscrepancyStore,
		Describer:                 dependencies.Describer,
		Auth:                      dependencies.Authenticator,
		Members:                   dependencies.DiscrepancyMembers,
		UnitConversionMiddlewares: unitConvMW,
		OnUnitConversionChanged:   onUnitConvChanged,
	}.RegisterRoutes(v1)
}

// RegisterNotifications mounts the core member in-app notification endpoints
// under /api/v1/me/notifications (not gated by a subscribable entitlement).
func RegisterNotifications(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	notifications.Handler{
		Store: dependencies.NotificationStore,
		Auth:  dependencies.Authenticator,
	}.RegisterRoutes(v1)
}

type accessRequestNotifierPort struct{ port notifications.Port }

// NewAccessRequestNotifierPort adapts notifications.Port to
// identity.AccessRequestNotifier without coupling identity to notifications
// SQL (ADR-052).
func NewAccessRequestNotifierPort(port notifications.Port) identity.AccessRequestNotifier {
	if port == nil {
		return nil
	}
	return accessRequestNotifierPort{port: port}
}

func (p accessRequestNotifierPort) NotifyAccessRequest(ctx context.Context, input identity.AccessRequestNotification) error {
	if len(input.RecipientSubjects) == 0 {
		return nil
	}
	params := map[string]any{
		"request_id":        input.Request.ID.String(),
		"requester_subject": input.Request.Subject,
		"permission":        input.Request.Permission,
	}
	if input.Request.Scope != nil {
		params["scope_type"] = input.Request.Scope.Type
		params["scope_id"] = input.Request.Scope.ID
	}
	if input.Request.Note != "" {
		params["note"] = input.Request.Note
	}
	dedupKey := "access_request:" + input.Request.ID.String()
	_, err := p.port.Notify(ctx, notifications.CreateInput{
		RecipientSubjects: input.RecipientSubjects,
		Kind:              "access_request",
		TitleKey:          "notifications.access_request.requested",
		Params:            params,
		DedupKey:          &dedupKey,
	})
	return err
}

type discrepancyNotifierPort struct{ port notifications.Port }

// NewDiscrepancyNotifierPort adapts notifications.Port to discrepancies.Notifier
// without coupling discrepancies to notifications SQL (ADR-052).
func NewDiscrepancyNotifierPort(port notifications.Port) discrepancies.Notifier {
	if port == nil {
		return nil
	}
	return discrepancyNotifierPort{port: port}
}

func (p discrepancyNotifierPort) Notify(ctx context.Context, input discrepancies.NotificationInput) (int, error) {
	return p.port.Notify(ctx, notifications.CreateInput{
		RecipientSubjects: input.RecipientSubjects,
		Kind:              input.Kind,
		TitleKey:          input.TitleKey,
		Params:            input.Params,
		Link:              input.Link,
		DedupKey:          input.DedupKey,
	})
}

type discrepancyRecipientPort struct{ resolver identity.RecipientResolver }

// NewDiscrepancyRecipientPort adapts identity.RecipientResolver to
// discrepancies.RecipientResolver without coupling discrepancies to identity SQL (ADR-052).
func NewDiscrepancyRecipientPort(resolver identity.RecipientResolver) discrepancies.RecipientResolver {
	if resolver == nil {
		return nil
	}
	return discrepancyRecipientPort{resolver: resolver}
}

func (p discrepancyRecipientPort) ResolveResolvers(ctx context.Context, siteID *uuid.UUID) ([]string, error) {
	return p.resolver.ResolvePermissionSubjects(ctx, identity.PermDiscrepanciesResolve, siteID)
}

func (p discrepancyRecipientPort) ResolveRoleHolders(ctx context.Context, roleKey string, siteID *uuid.UUID) ([]string, error) {
	return p.resolver.ResolveRoleSubjects(ctx, roleKey, siteID)
}

func (p discrepancyRecipientPort) SubjectActive(ctx context.Context, subject string) (bool, error) {
	return p.resolver.SubjectActive(ctx, subject)
}

type partyLinkerAdapter struct{ store parties.Store }

func (a partyLinkerAdapter) ValidateInviteParty(ctx context.Context, partyID uuid.UUID) error {
	err := a.store.ValidateInviteParty(ctx, partyID)
	switch {
	case errors.Is(err, parties.ErrNotFound):
		return identity.ErrInvitePartyNotFound
	case errors.Is(err, parties.ErrConflict):
		return identity.ErrInvitePartyAlreadyLinked
	default:
		return err
	}
}

func (a partyLinkerAdapter) LinkAcceptedInviteParty(ctx context.Context, partyID uuid.UUID, subject, displayName, phone, email string) error {
	return a.store.LinkAcceptedInviteParty(ctx, partyID, subject, displayName, phone, email)
}

func (a partyLinkerAdapter) EnsureMemberParty(ctx context.Context, subject, displayName, phone, email string) (uuid.UUID, error) {
	return a.store.EnsureMemberParty(ctx, subject, displayName, phone, email)
}

func (a partyLinkerAdapter) PartyIDsBySubjects(ctx context.Context, subjects []string) (map[string]uuid.UUID, error) {
	return a.store.PartyIDsBySubjects(ctx, subjects)
}

// RegisterModules mounts the module launcher: the catalog with each module's
// state for the organization, the owner switches and the upgrade requests. The
// launcher is not behind a module guard, so it answers even when every module
// is off. The store is optional; the route table check passes none.
func RegisterModules(app *fiber.App, dependencies RouteDependencies) {
	store, _ := dependencies.Entitlements.(launcher.ModuleStore)
	plans, _ := dependencies.Entitlements.(launcher.PlanStore)
	v1 := app.Group("/api/v1")
	launcher.Handler{
		Store: store, Plans: plans, Usages: dependencies.PlanUsages,
		Auth: dependencies.Authenticator,
	}.RegisterRoutes(v1)
}

// RegisterStaff mounts the staff platform console API under /api/v1/staff.
func RegisterStaff(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	staffGroup := v1.Group("/staff", staff.StaffAuth(dependencies.StaffAuthenticator))
	var rateWriter staff.RateQuoteWriter
	if dependencies.RatesStore != nil {
		rateWriter = dependencies.RatesStore
	}
	var staffBranding staff.BrandingReader
	if dependencies.Branding != nil {
		staffBranding = dependencies.Branding
	}
	var reportSource staff.ReportSourceWriter
	if rw, ok := dependencies.LedgerReports.(staff.ReportSourceWriter); ok && dependencies.LedgerReports != nil {
		reportSource = rw
	}
	staff.Handler{
		Store:             dependencies.StaffStore,
		Audit:             dependencies.StaffAudit,
		Usages:            dependencies.PlanUsages,
		Tenants:           dependencies.StaffTenants,
		GatewayURL:        dependencies.AuthGateway,
		Client:            dependencies.HTTPClient,
		TenantURLTemplate: dependencies.TenantURLTemplate,
		Domains:           dependencies.DomainProvisioner,
		Rates:             rateWriter,
		Usage:             dependencies.StaffUsage,
		Branding:          staffBranding,
		ReportSource:      reportSource,
	}.RegisterRoutes(staffGroup)
	newTenantDataHandler(dependencies).RegisterStaffRoutes(staffGroup)
}

func newTenantDataHandler(dependencies RouteDependencies) tenantdata.Handler {
	var partyRead expenses.PartyReader
	if dependencies.PartyStore != nil {
		partyRead = NewPartyReaderPort(dependencies.PartyStore)
	}
	return tenantdata.Handler{
		Ops:  tenantdata.NewServiceFromDatabase(dependencies.Database, partyRead, NewRatePort),
		Auth: dependencies.Authenticator,
	}
}

// RegisterTenantData mounts /api/v1/tenant-data routes for non-production
// tenant owners and permitted roles.
func RegisterTenantData(app *fiber.App, dependencies RouteDependencies) {
	v1 := app.Group("/api/v1")
	newTenantDataHandler(dependencies).RegisterTenantRoutes(v1)
}

// peopleRoutePrefixes are the paths the People handler registers.
var peopleRoutePrefixes = []string{"/api/v1/people"}

// salesRoutePrefixes are the paths the Sales handler registers.
var salesRoutePrefixes = []string{"/api/v1/sales"}

// RegisterSales mounts the Sales module under /api/v1/sales. The module guard
// runs first so an organization without the `sales` entitlement answers
// module_not_enabled before any permission check.
func RegisterSales(app *fiber.App, dependencies RouteDependencies) {
	app.Use(salesRoutePrefixes,
		dependencies.Authenticator.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleSales),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	var partyReader sales.PartyReader
	if dependencies.PartyStore != nil {
		partyReader = salesPartyPort{store: dependencies.PartyStore}
	}
	dayCloseStore, _ := dependencies.SalesStore.(sales.DayCloseStore)
	var siteReader sales.SiteReader
	if dependencies.StructureStore != nil {
		siteReader = salesSitePort{port: structure.NewPort(dependencies.StructureStore, dependencies.InventoryStore)}
	}
	var accountReader sales.AccountReader
	if dependencies.ExpenseStore != nil {
		accountReader = salesAccountPort{store: dependencies.ExpenseStore}
	}
	var boxReader sales.SiteCashBoxReader
	if reader, ok := dependencies.ExpenseStore.(expenses.SiteCashBoxReader); ok {
		boxReader = salesSiteBoxesPort{reader: reader}
	}
	var financePoster sales.FinancePoster
	if poster, ok := dependencies.ExpenseStore.(expenses.DayClosePoster); ok {
		financePoster = salesFinancePort{poster: poster}
	}
	tipPayouts, _ := dependencies.SalesStore.(sales.TipPayoutStore)
	var tipFinance sales.TipPayoutFinance
	if poster, ok := dependencies.ExpenseStore.(expenses.TipPayoutPoster); ok {
		tipFinance = salesTipFinancePort{poster: poster}
	}
	var tipHours sales.TipHoursReader
	if dependencies.PeopleWorkLogs != nil {
		tipHours = salesTipHoursPort{logs: dependencies.PeopleWorkLogs}
	}
	v1 := app.Group("/api/v1")
	sales.Handler{
		Store:          dependencies.SalesStore,
		DayCloses:      dayCloseStore,
		Parties:        partyReader,
		PaymentMethods: paymentMethodPort{},
		Sites:          siteReader,
		Accounts:       accountReader,
		Boxes:          boxReader,
		Finance:        financePoster,
		Discrepancies:  dependencies.SalesDiscrepancies,
		TipPayouts:     tipPayouts,
		TipFinance:     tipFinance,
		TipHours:       tipHours,
		Auth:           dependencies.Authenticator,
	}.RegisterRoutes(v1)
}

// assetsRoutePrefixes are the paths the assets module serves.
var assetsRoutePrefixes = []string{"/api/v1/assets"}

// RegisterAssets mounts the assets module under /api/v1/assets. Turning the
// assets entitlement off answers 403 here only; inventory and finance keep working.
func RegisterAssets(app *fiber.App, dependencies RouteDependencies) {
	app.Use(assetsRoutePrefixes,
		dependencies.Authenticator.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleAssets),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	var sites assets.SiteReader
	if dependencies.StructureStore != nil {
		sites = assetsSitePort{port: structure.NewPort(dependencies.StructureStore, dependencies.InventoryStore)}
	}
	var parties assets.PartyReader
	if dependencies.PartyStore != nil {
		parties = assetsPartyPort{store: dependencies.PartyStore}
	}
	v1 := app.Group("/api/v1")
	var bill assets.BillStore
	if b, ok := dependencies.AssetStore.(assets.BillStore); ok {
		bill = b
	}
	assets.Handler{Store: dependencies.AssetStore, Sites: sites, Parties: parties, Counts: dependencies.AssetCounts, Bill: bill, Auth: dependencies.Authenticator}.RegisterRoutes(v1)
}

// importsRoutePrefixes are the paths the imports module serves.
var importsRoutePrefixes = []string{"/api/v1/imports"}

// RegisterImports mounts the imports module under /api/v1/imports. Turning the
// imports entitlement off answers 403 here only.
func RegisterImports(app *fiber.App, dependencies RouteDependencies) {
	app.Use(importsRoutePrefixes,
		dependencies.Authenticator.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleImports),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	var sites imports.SiteReader
	if dependencies.StructureStore != nil {
		sites = importsSitePort{port: structure.NewPort(dependencies.StructureStore, dependencies.InventoryStore)}
	}
	v1 := app.Group("/api/v1")
	imports.Handler{Store: dependencies.ImportStore, Sites: sites, Auth: dependencies.Authenticator}.RegisterRoutes(v1)
}

type importsSitePort struct{ port structure.Port }

func (p importsSitePort) SiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.port.SiteExists(ctx, id)
}

type assetsSitePort struct{ port structure.Port }

func (p assetsSitePort) SiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.port.SiteExists(ctx, id)
}

type assetsPartyPort struct{ store parties.Store }

func (p assetsPartyPort) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.store.PartyExists(ctx, id)
}

type salesSitePort struct{ port structure.Port }

func (p salesSitePort) SiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.port.SiteExists(ctx, id)
}

func (p salesSitePort) ListSites(ctx context.Context) ([]sales.SiteInfo, error) {
	sites, err := p.port.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]sales.SiteInfo, 0, len(sites))
	for _, s := range sites {
		cutoff, cErr := p.port.BusinessDayCutoff(ctx, s.ID)
		if cErr != nil {
			return nil, cErr
		}
		out = append(out, sales.SiteInfo{
			ID:                s.ID,
			Name:              s.Name,
			BusinessDayCutoff: cutoff,
		})
	}
	return out, nil
}

func (p salesSitePort) BusinessDayCutoff(ctx context.Context, siteID uuid.UUID) (time.Duration, error) {
	return p.port.BusinessDayCutoff(ctx, siteID)
}

func (p salesSitePort) BusinessDateForSite(ctx context.Context, siteID uuid.UUID, occurredAt time.Time) (businessday.Date, error) {
	return p.port.BusinessDateForSite(ctx, siteID, occurredAt)
}

type salesAccountPort struct{ store expenses.Store }

func (p salesAccountPort) AccountInfo(ctx context.Context, id uuid.UUID) (sales.AccountInfo, error) {
	acc, err := p.store.MoneyAccount(ctx, id)
	if err != nil {
		if errors.Is(err, expenses.ErrMoneyAccountNotFound) {
			return sales.AccountInfo{}, sales.ErrMoneyAccountNotFound
		}
		return sales.AccountInfo{}, err
	}
	var siteID *uuid.UUID
	if acc.SiteID != nil {
		if parsed, parseErr := uuid.Parse(*acc.SiteID); parseErr == nil {
			siteID = &parsed
		}
	}
	return sales.AccountInfo{
		ID:       id,
		SiteID:   siteID,
		Label:    acc.Label,
		IsActive: acc.IsActive,
	}, nil
}

func (p salesAccountPort) AccountLabels(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(ids))
	for _, id := range ids {
		acc, err := p.store.MoneyAccount(ctx, id)
		if err != nil {
			if errors.Is(err, expenses.ErrMoneyAccountNotFound) {
				continue
			}
			return nil, err
		}
		out[id] = acc.Label
	}
	return out, nil
}

type salesSiteBoxesPort struct{ reader expenses.SiteCashBoxReader }

func (p salesSiteBoxesPort) SiteCashBoxesSummary(ctx context.Context, query sales.SiteCashBoxesQuery) (sales.SiteCashBoxesSummary, error) {
	res, err := p.reader.SiteCashBoxesSummary(ctx, expenses.SiteCashBoxesQuery{
		SiteID:             query.SiteID,
		PreferredCashBoxID: query.PreferredCashBoxID,
		WindowStart:        query.WindowStart,
		WindowEnd:          query.WindowEnd,
		ExcludeDayCloseID:  query.ExcludeDayCloseID,
	})
	if err != nil {
		return sales.SiteCashBoxesSummary{}, err
	}
	var out sales.SiteCashBoxesSummary
	if res.CashBox != nil {
		out.CashBox = &sales.SiteBoxSummary{
			AccountID:    res.CashBox.AccountID,
			Currency:     res.CashBox.Currency,
			OpeningMinor: res.CashBox.OpeningMinor,
			InMinor:      res.CashBox.InMinor,
			OutMinor:     res.CashBox.OutMinor,
		}
	}
	if res.TipBox != nil {
		out.TipBox = &sales.SiteBoxSummary{
			AccountID:    res.TipBox.AccountID,
			Currency:     res.TipBox.Currency,
			OpeningMinor: res.TipBox.OpeningMinor,
			InMinor:      res.TipBox.InMinor,
			OutMinor:     res.TipBox.OutMinor,
		}
	}
	return out, nil
}

// salesTipFinancePort maps a sales tip payout to the expenses tip-payout posting (manovaspace/falak#547).
type salesTipFinancePort struct{ poster expenses.TipPayoutPoster }

func (p salesTipFinancePort) PostTipPayout(ctx context.Context, input sales.TipPayoutPostInput) ([]uuid.UUID, error) {
	lines := make([]expenses.TipPayoutPostLine, 0, len(input.Lines))
	for _, line := range input.Lines {
		lines = append(lines, expenses.TipPayoutPostLine{PersonPartyID: line.PartyID, AmountMinor: line.AmountMinor})
	}
	ids, err := p.poster.PostTipPayout(ctx, expenses.TipPayoutPost{
		PayoutID:       input.PayoutID,
		SiteID:         input.SiteID,
		Kind:           input.Kind,
		TotalMinor:     input.TotalMinor,
		MenuValueMinor: input.MenuValueMinor,
		Lines:          lines,
		OccurredAt:     input.OccurredAt,
		ActorSubject:   input.ActorSubject,
	})
	if err != nil {
		switch {
		case errors.Is(err, expenses.ErrPeriodClosed):
			return nil, sales.ErrPeriodClosed
		case errors.Is(err, expenses.ErrTipBoxNotFound):
			return nil, sales.ErrTipBoxNotFound
		default:
			return nil, err
		}
	}
	return ids, nil
}

// salesTipHoursPort reads the minutes a party worked at a site in one period from the
// people work logs (manovaspace/falak#545). Logs without minutes (daily shifts) are not counted.
type salesTipHoursPort struct{ logs people.WorkLogPersister }

func (p salesTipHoursPort) WorkMinutesByParty(ctx context.Context, siteID uuid.UUID, period string) (map[uuid.UUID]int64, error) {
	rows, err := p.logs.ListWorkLogs(ctx, period, people.WorkLogSites{SiteIDs: []uuid.UUID{siteID}})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]int64)
	for _, row := range rows {
		if row.SiteID != siteID || row.Minutes == nil {
			continue
		}
		out[row.PartyID] += *row.Minutes
	}
	return out, nil
}

type salesFinancePort struct{ poster expenses.DayClosePoster }

func (p salesFinancePort) PostDayCloseEntries(ctx context.Context, input sales.PostDayCloseInput) ([]uuid.UUID, error) {
	totals := make([]expenses.DayCloseAccountTotal, len(input.AccountTotals))
	for i, t := range input.AccountTotals {
		totals[i] = expenses.DayCloseAccountTotal{
			MoneyAccountID: t.MoneyAccountID,
			AmountMinor:    t.AmountMinor,
			PaymentMethod:  t.PaymentMethod,
		}
	}
	tips := make([]expenses.DayCloseTipPosting, len(input.TipPostings))
	for i, t := range input.TipPostings {
		tips[i] = expenses.DayCloseTipPosting{
			MoneyAccountID: t.MoneyAccountID,
			AmountMinor:    t.AmountMinor,
			PaymentMethod:  t.PaymentMethod,
			PersonPartyID:  t.PersonPartyID,
		}
	}
	var adj *expenses.DayCloseCashAdjustment
	if input.CashAdjustment != nil {
		adj = &expenses.DayCloseCashAdjustment{
			MoneyAccountID: input.CashAdjustment.MoneyAccountID,
			DeltaMinor:     input.CashAdjustment.DeltaMinor,
		}
	}
	var tipAdj *expenses.DayCloseCashAdjustment
	if input.TipBoxAdjustment != nil {
		tipAdj = &expenses.DayCloseCashAdjustment{
			MoneyAccountID: input.TipBoxAdjustment.MoneyAccountID,
			DeltaMinor:     input.TipBoxAdjustment.DeltaMinor,
		}
	}
	ids, err := p.poster.PostDayCloseEntries(ctx, expenses.DayClosePostInput{
		DayCloseID:       input.DayCloseID,
		SiteID:           input.SiteID,
		BusinessDate:     input.BusinessDate.String(),
		Version:          input.Version,
		OccurredAt:       input.OccurredAt,
		ActorSubject:     input.ActorSubject,
		AccountTotals:    totals,
		TipPostings:      tips,
		CashAdjustment:   adj,
		TipBoxAdjustment: tipAdj,
	})
	if errors.Is(err, expenses.ErrPeriodClosed) {
		return nil, sales.ErrPeriodClosed
	}
	return ids, err
}

func (p salesFinancePort) ReverseDayCloseEntries(ctx context.Context, input sales.ReverseDayCloseInput) error {
	err := p.poster.ReverseDayCloseEntries(ctx, expenses.DayCloseReverseInput{
		DayCloseID:    input.DayCloseID,
		ClosedVersion: input.ClosedVersion,
		ReopenVersion: input.ReopenVersion,
		ActorSubject:  input.ActorSubject,
		Reason:        input.Reason,
	})
	if errors.Is(err, expenses.ErrPeriodClosed) {
		return sales.ErrPeriodClosed
	}
	return err
}

func (p salesFinancePort) DayCloseArtifacts(ctx context.Context, keys []sales.DayCloseArtifactKey) (map[uuid.UUID]sales.DayCloseArtifacts, error) {
	expKeys := make([]expenses.DayCloseArtifactKey, len(keys))
	for i, k := range keys {
		expKeys[i] = expenses.DayCloseArtifactKey{
			DayCloseID: k.DayCloseID,
			Version:    k.Version,
		}
	}
	raw, err := p.poster.DayCloseArtifacts(ctx, expKeys)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]sales.DayCloseArtifacts, len(raw))
	for id, art := range raw {
		vals := make([]sales.DayCloseValuation, len(art.Valuations))
		for i, v := range art.Valuations {
			vals[i] = sales.DayCloseValuation{
				Unit:             v.Unit,
				RateQuoteID:      v.RateQuoteID,
				RateInIRR:        v.RateInIRR,
				QuotedAt:         v.QuotedAt,
				Source:           v.Source,
				EquivalentAmount: v.EquivalentAmount,
				IsStale:          v.IsStale,
				Missing:          v.Missing,
				IsManualOverride: v.IsManualOverride,
			}
		}
		out[id] = sales.DayCloseArtifacts{
			PostedEntryIDs: art.PostedEntryIDs,
			Valuations:     vals,
		}
	}
	return out, nil
}

type salesPartyPort struct{ store parties.Store }

func (p salesPartyPort) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.store.PartyExists(ctx, id)
}

func (p salesPartyPort) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return p.store.PartyNames(ctx, ids)
}

// paymentMethodPort adapts expenses' closed payment methods to sales.
type paymentMethodPort struct{}

func (paymentMethodPort) PaymentMethods() []sales.PaymentMethod {
	raw := expenses.ClosedPaymentMethods()
	out := make([]sales.PaymentMethod, len(raw))
	for i, m := range raw {
		out[i] = sales.PaymentMethod{
			Key:    m.Key,
			NameFA: m.NameFA,
			NameEN: m.NameEN,
		}
	}
	return out
}

var reportsRoutePrefixes = []string{"/api/v1/reports"}

// RegisterReports mounts /api/v1/reports endpoints, gated by the finance
// entitlement and reading finance, sales (when present), and structure through
// Go ports (ADR-052).
func RegisterReports(app *fiber.App, dependencies RouteDependencies) {
	auth := withCapabilityAuthenticator(dependencies)
	app.Use(reportsRoutePrefixes,
		auth.Middleware(""),
		entitlements.RequireModule(dependencies.Entitlements, entitlements.ModuleFinance),
		entitlements.RequireWritableSubscription(dependencies.Subscriptions),
	)
	var financeReader reports.FinanceReader
	if rs, ok := dependencies.ExpenseStore.(reportFinanceReader); ok {
		financeReader = reportFinancePort{store: rs}
	}
	var salesReader reports.SalesReader
	if rs, ok := dependencies.SalesStore.(reportSalesReader); ok {
		salesReader = reportSalesPort{store: rs}
	}
	var structureReader reports.StructureReader
	if dependencies.StructureStore != nil {
		structureReader = reportStructurePort{store: dependencies.StructureStore}
	}
	v1 := app.Group("/api/v1")
	reports.Handler{
		Finance:      financeReader,
		Sales:        salesReader,
		Structure:    structureReader,
		Entitlements: dependencies.Entitlements,
		Auth:         auth,
		Ledger:       dependencies.LedgerReports,
	}.RegisterRoutes(v1)
}

type reportFinanceReader interface {
	ListReportEntries(ctx context.Context, filter expenses.ReportEntryFilter) ([]expenses.ReportEntry, error)
	ListMoneyAccountBalances(ctx context.Context, at *time.Time) ([]expenses.ReportMoneyAccount, error)
	ListReportValuationUnits(ctx context.Context) ([]expenses.ReportValuationUnit, error)
}

type reportFinancePort struct{ store reportFinanceReader }

func (p reportFinancePort) ListReportEntries(ctx context.Context, filter reports.FinanceEntryFilter) ([]reports.EntryRecord, error) {
	rows, err := p.store.ListReportEntries(ctx, expenses.ReportEntryFilter{
		From: filter.From,
		To:   filter.To,
	})
	if err != nil {
		return nil, err
	}
	out := make([]reports.EntryRecord, len(rows))
	for i, r := range rows {
		allocs := make([]reports.EntryAllocation, len(r.Allocations))
		for j, a := range r.Allocations {
			allocs[j] = reports.EntryAllocation{SiteID: a.SiteID, BasisPoints: a.BasisPoints}
		}
		vals := make([]reports.EntryValuation, len(r.Valuations))
		for j, v := range r.Valuations {
			vals[j] = reports.EntryValuation{
				UnitCode:         v.UnitCode,
				EquivalentAmount: v.EquivalentAmount,
				IsStale:          v.IsStale,
				Missing:          v.Missing,
			}
		}
		out[i] = reports.EntryRecord{
			ID:                  r.ID,
			Type:                r.Type,
			ReversesEntryType:   r.ReversesEntryType,
			CategoryID:          r.CategoryID,
			CategorySlug:        r.CategorySlug,
			CategoryNameFA:      r.CategoryNameFA,
			CategoryNameEN:      r.CategoryNameEN,
			StandardCode:        r.StandardCode,
			Nature:              r.Nature,
			AmountMinorUnits:    r.AmountMinorUnits,
			OccurredAt:          r.OccurredAt,
			SiteID:              r.SiteID,
			FromAccountSiteID:   r.FromAccountSiteID,
			ToAccountSiteID:     r.ToAccountSiteID,
			Allocations:         allocs,
			PersonPartyID:       r.PersonPartyID,
			PersonName:          r.PersonName,
			CounterpartyPartyID: r.CounterpartyPartyID,
			CounterpartyName:    r.CounterpartyName,
			ProviderID:          r.ProviderID,
			PartyRoles:          r.PartyRoles,
			PaymentStatus:       r.PaymentStatus,
			SourceModule:        r.SourceModule,
			Extras:              r.Extras,
			RecordedBySubject:   r.RecordedBySubject,
			RecordedByName:      r.RecordedByName,
			Valuations:          vals,
		}
	}
	return out, nil
}

func (p reportFinancePort) ListMoneyAccountBalances(ctx context.Context, at *time.Time) ([]reports.MoneyAccountBalance, error) {
	rows, err := p.store.ListMoneyAccountBalances(ctx, at)
	if err != nil {
		return nil, err
	}
	out := make([]reports.MoneyAccountBalance, len(rows))
	for i, r := range rows {
		out[i] = reports.MoneyAccountBalance{
			AccountID:               r.AccountID,
			Kind:                    r.Kind,
			Label:                   r.Label,
			SiteID:                  r.SiteID,
			Currency:                r.Currency,
			IsTipBox:                r.IsTipBox,
			IsActive:                r.IsActive,
			BalanceMinorUnits:       r.BalanceMinorUnits,
			LastReconciledAt:        r.LastReconciledAt,
			LastReconciledDiffMinor: r.LastReconciledDiffMinor,
		}
	}
	return out, nil
}

func (p reportFinancePort) ListValuationUnits(ctx context.Context) ([]reports.ValuationUnit, error) {
	rows, err := p.store.ListReportValuationUnits(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]reports.ValuationUnit, len(rows))
	for i, r := range rows {
		out[i] = reports.ValuationUnit{
			Code:     r.Code,
			Name:     r.Name,
			Kind:     r.Kind,
			Decimals: r.Decimals,
		}
	}
	return out, nil
}

type reportSalesReader interface {
	SummarizeDayClosesForReports(ctx context.Context, filter sales.ReportDayCloseFilter) (*sales.ReportDayCloseSummary, error)
}

type reportSalesPort struct{ store reportSalesReader }

func (p reportSalesPort) SummarizeDayCloses(ctx context.Context, filter reports.SalesDayCloseFilter) (*reports.SalesDayCloseSummary, error) {
	res, err := p.store.SummarizeDayClosesForReports(ctx, sales.ReportDayCloseFilter{
		From:   filter.From,
		To:     filter.To,
		SiteID: filter.SiteID,
		SiteScope: sales.SiteScopeFilter{
			Restrict: filter.SiteScope.Restrict,
			SiteIDs:  filter.SiteScope.SiteIDs,
		},
	})
	if err != nil || res == nil {
		return nil, err
	}
	channels := make([]reports.DayCloseChannelTotal, len(res.ByChannel))
	for i, ch := range res.ByChannel {
		channels[i] = reports.DayCloseChannelTotal{
			ChannelID:   ch.ChannelID,
			ChannelName: ch.ChannelName,
			ChannelKind: ch.ChannelKind,
			AmountMinor: ch.AmountMinor,
			OrderCount:  ch.OrderCount,
		}
	}
	return &reports.SalesDayCloseSummary{
		ClosedCount:    res.ClosedCount,
		OpenCount:      res.OpenCount,
		OpenTotalMinor: strconv.FormatInt(res.OpenTotalMinor, 10),
		ByChannel:      channels,
	}, nil
}

type reportStructurePort struct{ store structure.Store }

func (p reportStructurePort) ListSites(ctx context.Context) ([]reports.SiteInfo, error) {
	rows, err := p.store.ListSites(ctx, true)
	if err != nil {
		return nil, err
	}
	out := make([]reports.SiteInfo, len(rows))
	for i, s := range rows {
		out[i] = reports.SiteInfo{
			ID:     s.ID,
			Name:   s.Name,
			Active: s.Active,
		}
	}
	return out, nil
}

// brandingProvider adapts the branding store to the identity session response
// without making identity import branding.
func brandingProvider(store *branding.Store) identity.BrandingProvider {
	if store == nil {
		return nil
	}
	return func(ctx context.Context, orgID uuid.UUID) (identity.BrandingInfo, error) {
		record, err := store.Get(tenancy.WithOrg(ctx, orgID))
		if err != nil {
			return identity.BrandingInfo{}, err
		}
		response := branding.ResponseFor(record)
		return identity.BrandingInfo{
			DisplayName:       response.DisplayName,
			Primary:           response.Primary,
			Accent:            response.Accent,
			PrimaryForeground: response.PrimaryForeground,
			LogoURL:           response.LogoURL,
			IconURL:           response.IconURL,
		}, nil
	}
}

// itemLogoOwners adapts the inventory store to the item-logos owner lookup
// without making itemlogos import inventory.
type itemLogoOwners struct{ store inventory.Store }

func (o itemLogoOwners) ItemLogoOrg(ctx context.Context, slug string) (uuid.UUID, bool, error) {
	return o.store.ItemLogoOrg(ctx, slug)
}

// inventoryRoutePrefixes are the paths the inventory handler registers. Fiber
// middleware matches path prefixes, so one declaration covers the nested item
// threshold and movement routes without coupling this file to their shapes.
var inventoryRoutePrefixes = []string{
	"/api/v1/categories",
	"/api/v1/locations",
	"/api/v1/items",
	"/api/v1/item-location-settings",
	"/api/v1/balances",
	"/api/v1/movements",
	"/api/v1/dashboard-summary",
	"/api/v1/reasons",
	"/api/v1/inventory",
}

// expensesRoutePrefixes are the paths the expenses handler registers.
var expensesRoutePrefixes = []string{
	"/api/v1/expense-categories",
	"/api/v1/expenses",
	"/api/v1/entries",
	"/api/v1/payments",
	"/api/v1/transfers",
	"/api/v1/accounts",
	"/api/v1/money-accounts",
	"/api/v1/cheques",
	"/api/v1/cheque-books",
	"/api/v1/guarantees",
	"/api/v1/finance",
	"/api/v1/current-accounts",
	"/api/v1/providers",
	"/api/v1/reference-units",
	"/api/v1/rate-quotes",
	// Deprecated: remove after the web release that uses /accounts and /providers.
	"/api/v1/bank-accounts",
	"/api/v1/receivers",
}

// moduleLister adapts the entitlement port to the identity session response.
func moduleLister(ent entitlements.Entitlements) identity.ModuleLister {
	if ent == nil {
		return nil
	}
	return func(ctx context.Context, orgID uuid.UUID) ([]string, error) {
		return entitlements.EnabledNames(ctx, ent, orgID)
	}
}

func switchableModuleNames() []string {
	known := entitlements.ModuleNames()
	names := make([]string, len(known))
	for i, module := range known {
		names[i] = string(module)
	}
	return names
}

// sessionPlanReader is the optional part of the entitlement strategy that
// reads the organization's plan. The Postgres store has it; a strategy without
// plans, such as AllEnabled, answers plan: null.
type sessionPlanReader interface {
	SessionPlan(ctx context.Context, orgID uuid.UUID) (*entitlements.PlanSummary, error)
}

// planLister adapts the entitlement plan reader to the identity session response.
func planLister(ent entitlements.Entitlements) identity.PlanLister {
	reader, ok := ent.(sessionPlanReader)
	if !ok {
		return nil
	}
	return func(ctx context.Context, orgID uuid.UUID) (*identity.SessionPlan, error) {
		plan, err := reader.SessionPlan(ctx, orgID)
		if err != nil || plan == nil {
			return nil, err
		}
		return &identity.SessionPlan{Key: plan.Key, NameFA: plan.NameFa, NameEN: plan.NameEn, State: string(plan.State)}, nil
	}
}

type ratePort struct {
	store *rates.PostgresStore
}

// NewRatePort wraps the platform rates store as expenses.ValuationRateReader so
// the expenses module reads reference units and quotes without cross-module SQL.
func NewRatePort(store *rates.PostgresStore) expenses.ValuationRateReader {
	if store == nil {
		return nil
	}
	return ratePort{store: store}
}

func (p ratePort) ListReferenceUnits(ctx context.Context) ([]expenses.ValuationUnit, error) {
	rows, err := p.store.ListReferenceUnits(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]expenses.ValuationUnit, 0, len(rows))
	for _, r := range rows {
		out = append(out, expenses.ValuationUnit{
			Code:     r.Code,
			Name:     r.Name,
			Kind:     r.Kind,
			Decimals: r.Decimals,
		})
	}
	return out, nil
}

func (p ratePort) ListRateQuotes(ctx context.Context, filter expenses.RateQuoteFilter) ([]expenses.RateQuote, int, error) {
	rows, total, err := p.store.ListRateQuotes(ctx, rates.RateQuoteFilter{
		UnitCode: filter.UnitCode,
		From:     filter.From,
		To:       filter.To,
		Limit:    filter.Limit,
		Offset:   filter.Offset,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]expenses.RateQuote, 0, len(rows))
	for _, r := range rows {
		out = append(out, toExpenseRateQuote(r))
	}
	return out, total, nil
}

func (p ratePort) ReferenceUnitsTx(ctx context.Context, tx sqlcgen.DBTX, codes []string) (map[string]expenses.ValuationUnit, error) {
	rows, err := p.store.ReferenceUnitsTx(ctx, tx, codes)
	if err != nil {
		return nil, err
	}
	out := make(map[string]expenses.ValuationUnit, len(rows))
	for code, u := range rows {
		out[code] = expenses.ValuationUnit{
			Code:     u.Code,
			Name:     u.Name,
			Kind:     u.Kind,
			Decimals: u.Decimals,
		}
	}
	return out, nil
}

func (p ratePort) LatestQuotesTx(ctx context.Context, tx sqlcgen.DBTX, codes []string, at time.Time) (map[string]expenses.RateQuote, error) {
	rows, err := p.store.LatestQuotesTx(ctx, tx, codes, at)
	if err != nil {
		return nil, err
	}
	out := make(map[string]expenses.RateQuote, len(rows))
	for code, q := range rows {
		out[code] = toExpenseRateQuote(q)
	}
	return out, nil
}

func (p ratePort) QuoteSources(ctx context.Context, quoteIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return p.store.QuoteSources(ctx, quoteIDs)
}

func toExpenseRateQuote(q rates.RateQuote) expenses.RateQuote {
	return expenses.RateQuote{
		ID:            q.ID,
		UnitCode:      q.UnitCode,
		RateInIRR:     q.RateInIRR,
		QuotedAt:      q.QuotedAt,
		FetchedAt:     q.FetchedAt,
		Source:        q.Source,
		SourceVersion: q.SourceVersion,
		SourceKey:     q.SourceKey,
		IsManual:      q.IsManual,
	}
}
