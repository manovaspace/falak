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

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/imports"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/itemlogos"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantentry"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	platformobservability "github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

// moduleIdentity is the union of the identity client methods the inventory and
// expenses modules and the authenticator need. The in-process and HTTP
// strategies both implement it, so wiring chooses the strategy and not the
// call sites.
type moduleIdentity interface {
	Check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error)
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
	DisplayName(ctx context.Context, subject string) (string, error)
	DisplayNames(ctx context.Context, subjects []string) (map[string]string, error)
	SetDisplayName(ctx context.Context, subject, name string) error
	SubjectsMatching(ctx context.Context, pattern string) ([]string, error)
}

// usesHTTPIdentity reports whether this process shape resolves identity through
// the identity service's internal HTTP API instead of the in-process strategy.
// cmd/all always stays in-process even if IDENTITY_MODE is set.
func usesHTTPIdentity(mode Mode, cfg config.Config) bool {
	return (mode == ModeExpenses || mode == ModeInventory) && cfg.IdentityMode == "http"
}

// Run starts one process shape. Every entrypoint under cmd/ calls this function
// with its mode and contains no wiring of its own.
func Run(mode Mode) error {
	if !mode.Valid() {
		return fmt.Errorf("unknown process mode %q", mode)
	}
	loadConfig := config.Load
	if mode == ModeIdentity {
		loadConfig = config.LoadWithoutObjectStorage
	}
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("invalid service configuration: %w", err)
	}
	if mode == ModeIdentity && cfg.IdentityInternalToken == "" {
		return errors.New("IDENTITY_INTERNAL_TOKEN is required by the identity service")
	}
	version := versioning.GetCurrentIdentity()
	telemetryConfig := orbit.ConfigFromEnv("falak-api", version.Version)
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
	// RequestAttrs reads the organization and authenticated subject from the
	// request context. The registration is process-wide and idempotent, so it
	// runs once here for every cmd entrypoint.
	platformobservability.RegisterContextAttrs()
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
	db, err := database.OpenPool(ctx, cfg.DatabaseURL, database.Pool{MaxOpenConns: cfg.DBMaxOpenConns, MaxIdleConns: cfg.DBMaxIdleConns})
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
	// The identity service serves no expense files and is started without the
	// object-storage settings every other mode requires. Inventory serves item
	// logos from object storage, so it uses the default configuration that
	// requires the S3 settings. In local mode, empty S3Endpoint selects a
	// disabled ObjectStore that fails on use instead of at boot.
	objectStore, err := newObjectStore(ctx, mode, cfg)
	if err != nil {
		return err
	}

	evaluator, err := identity.NewEvaluator()
	if err != nil {
		return errors.New("authorization evaluator initialization failed")
	}
	// A module that runs beside identity resolves roles and names through the
	// in-process strategy. A process that runs expenses or inventory and is configured for the
	// split shape resolves them through the identity service's internal HTTP API
	// instead. Either way the route checks go through an authorization.Checker:
	// the in-process RBAC engine or the identity service's Check endpoint.
	// The plan limits are read from the shared database in every mode. Each
	// write that a limit can refuse receives this port, and the owning module
	// supplies the usage count (PlanUsages).
	limits := entitlements.NewPostgresStore(db)
	objectLifecycle := storageobjects.New(db, objectStore, limits).WithMeter(storageMeter{})
	var accessStore identity.AccessStore
	var pgAccess *identity.PostgresAccessStore
	var expirer identity.AssignmentExpirer
	var checker authorization.Authorizer
	var identityModule moduleIdentity
	var identityClient *identity.Client
	if usesHTTPIdentity(mode, cfg) {
		httpClient := identity.NewHTTPClient(cfg.IdentityURL, cfg.IdentityInternalToken, &http.Client{Timeout: 5 * time.Second})
		checker = httpClient
		identityModule = httpClient
	} else {
		pgAccess = identity.NewPostgresAccessStore(db).WithLimits(limits)
		accessStore = pgAccess
		expirer = pgAccess
		// System roles are code, but their definitions live per organization in
		// the identity schema. The sync is idempotent and runs before the first
		// request can check a permission.
		if err := identity.SyncSystemRoles(ctx, db, cfg.DefaultOrgID); err != nil {
			return errors.New("authorization role sync failed")
		}
		identityClient = identity.NewClient(accessStore)
		identityModule = identityClient
	}
	// Build structure and inventory stores in every process shape: identity
	// validates site/location scopes and evaluates site-to-location containment
	// through structure's port without reading another module's tables directly.
	entitlementsStore := entitlements.NewPostgresStore(db)
	structureStore := structure.NewPostgresStore(db)
	inventoryStore := inventory.NewPostgresStore(db, identityModule).WithLimits(entitlementsStore)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	inventoryStore = inventoryStore.WithSites(structureSiteReader{port: sitePort})
	structureStore = structureStore.WithLocationChecker(inventoryStore)
	if identityClient != nil {
		authorizer, err := identity.NewAuthorizerWithScopes(
			identity.NewPostgresAuthorizationStore(db),
			httpapi.NewScopeContainmentPort(sitePort),
		)
		if err != nil {
			return errors.New("authorization initialization failed")
		}
		identityClient.Authorizer = authorizer
		checker = authorizer
	}
	// Provisioning is read from the shared database in every mode. cmd/all and
	// cmd/identity start the event consumer; the split inventory and expenses
	// processes only read the row, matching how they read entitlements.
	provisioningStore := provisioning.NewStore(db, cfg.DefaultModules, cfg.DefaultPlan).
		WithStorageInitializer(objectLifecycle)
	usedPermissions := &identity.PermissionRecorder{}
	knownModules := entitlements.ModuleNames()
	switchableModules := make([]string, len(knownModules))
	for i, module := range knownModules {
		switchableModules[i] = string(module)
	}
	if checker == nil {
		return errors.New("authorization initialization failed: missing authorizer")
	}
	middleware.FixableByResolver = identity.FixableByErrorCode
	authenticator := identity.Authenticator{
		Verifier: cfg.JWTVerifier,
		Repository: identity.Repository{
			Store: accessStore,
			Roles: identityModule,
			Modules: func(ctx context.Context, orgID uuid.UUID) ([]string, error) {
				return entitlements.EnabledNames(ctx, entitlementsStore, orgID)
			},
			SwitchableModules: switchableModules,
		},
		Authorizer:      checker,
		Evaluator:       evaluator,
		FallbackOrg:     cfg.DefaultOrgID,
		RequireOrgClaim: !cfg.TenancyFallback,
		Provisioning:    provisioningStore,
		// The lifecycle gate reads membership, organization and account state
		// from the shared database in every mode, on every request.
		States:          identity.NewPostgresAccessStates(db),
		UsedPermissions: usedPermissions,
	}
	// The identity data owner consumes the Orbit Auth lifecycle events. The
	// in-process transport cannot receive events from another service, so the
	// consumer stays off and provisioning is completed by the migration seed
	// plus the next process that receives the event.
	// The outbox relay runs on its own context, so a stop signal never cuts a
	// batch in half. The shutdown tail stops it and drains what is left. All
	// three stay nil when this process runs no relay.
	var (
		relay     *outbox.Relay
		stopRelay context.CancelFunc
		relayDone chan struct{}
		// eventBus is the open bus, or nil when no bus is configured. The purchase
		// consumers subscribe on it once their stores exist.
		eventBus messagebus.Bus
	)
	if cfg.BusTransport == "inproc" {
		orbit.Logger().Info("event bus disabled: BUS_TRANSPORT=inproc")
	} else {
		bus, err := provisioning.OpenBus(ctx)
		if err != nil {
			return errors.New("message bus initialization failed")
		}
		defer func() {
			if err := bus.Close(); err != nil {
				orbit.Logger().Warn("message bus shutdown did not complete")
			}
		}()
		// The identity data owner consumes Orbit Auth lifecycle events.
		if mode == ModeAll || mode == ModeIdentity {
			consumer := provisioning.NewConsumer(bus, provisioningStore, orbit.Logger())
			if err := consumer.Start(ctx); err != nil {
				return errors.New("provisioning consumer initialization failed")
			}
			orbit.Logger().Info("provisioning consumer subscribed", "transport", cfg.BusTransport)
		}
		eventBus = bus
		// The process that writes expenses or inventory publishes their events. Any
		// shape may relay because the lock is SKIP LOCKED, but only the writer has rows.
		if mode == ModeAll || mode == ModeExpenses || mode == ModeInventory {
			// The relay declares each domain's stream before its first publish, on NATS
			// only. The bus creates a stream only on Subscribe, and meter, payments and
			// falak events have no subscriber. The declarer closes after the relay stops.
			declarer, err := openRelayStreamDeclarer(os.Getenv("BUS_TRANSPORT"), os.Getenv("BUS_NATS_URL"))
			if err != nil {
				return errors.New("stream declarer initialization failed")
			}
			var relayCtx context.Context
			relay = &outbox.Relay{DB: db, Bus: bus, Logger: orbit.Logger()}
			if declarer != nil {
				defer declarer.Close()
				relay.EnsureStream = declarer.Ensure
			}
			relayCtx, stopRelay = context.WithCancel(context.Background())
			relayDone = make(chan struct{})
			// An early return (the listener failing) skips the shutdown tail. Stop
			// the relay and wait for its batch, which BatchTimeout bounds, before
			// the deferred bus and database closes run. On the normal path the
			// tail has already stopped it, so this returns at once.
			defer func() {
				stopRelay()
				<-relayDone
			}()
			go func() {
				defer close(relayDone)
				relay.Run(relayCtx)
			}()
			orbit.Logger().Info("payment outbox relay started", "transport", cfg.BusTransport)
		}
	}
	var staffAuth *staff.StaffAuthenticator
	if cfg.StaffJWKSURL != "" {
		staffAuth = &staff.StaffAuthenticator{
			Verifier: staff.NewRemoteJWKSVerifier(cfg.StaffJWKSURL, 5*time.Minute),
			Issuer:   cfg.StaffIssuer,
			Audience: cfg.StaffAudience,
		}
		if cfg.StaffIssuer == "" || cfg.StaffAudience == "" {
			orbit.Logger().Warn("staff routes will refuse every token until STAFF_ISSUER and STAFF_AUDIENCE are both set", "issuer_set", cfg.StaffIssuer != "", "audience_set", cfg.StaffAudience != "")
		}
	}
	staffStore := &staff.StoreAdapter{
		Provisioning: provisioningStore,
		Entitlements: entitlementsStore,
	}
	staffAudit := staff.NewPostgresAuditReader(db)
	partiesStore := parties.NewPostgresStore(db).WithSites(structureSiteReader{port: sitePort})
	inventoryStore = inventoryStore.WithSuppliers(httpapi.NewSupplierDirectoryPort(partiesStore))
	notificationStore := notifications.NewPostgresStore(db)
	discrepancyStore := discrepancies.NewPostgresStore(db)
	if pgAccess != nil {
		discrepancyStore = discrepancyStore.WithNotifications(
			httpapi.NewDiscrepancyNotifierPort(notificationStore),
			httpapi.NewDiscrepancyRecipientPort(pgAccess),
		)
	}
	assetStore := assets.NewPostgresStore(db)
	discrepancyStore = discrepancyStore.WithResolutionApplier(newAssetCountResolutionApplier(assetStore))
	ratesStore := rates.NewPostgresStore(db)
	expenseStore := expenses.NewPostgresStore(db, identityModule).
		WithObjectLifecycle(objectLifecycle).
		WithLimits(entitlementsStore).
		WithPartySync(partiesStore).
		WithPartyReader(httpapi.NewPartyReaderPort(partiesStore)).
		WithRates(httpapi.NewRatePort(ratesStore)).
		WithDiscrepancies(newExpenseDiscrepancyPort(discrepancies.NewPort(discrepancyStore))).
		WithPeriodChecker(dayClosePeriodChecker{store: sales.NewPostgresStore(db)}).
		WithLedgerReposter(expenses.NewLedgerJournalReposter())
	expenseStore = expenseStore.WithReceiveDiscrepancies(newDiscrepancyReceiveAdapter(discrepancyStore))
	var (
		rateRunner *rates.Runner
		stopRates  context.CancelFunc
		ratesDone  chan struct{}
	)
	if (mode == ModeAll || mode == ModeExpenses) && cfg.RateFeedSource != "off" {
		rateSource := rates.NewTGJUSource(cfg.RateFeedTGJUURL, nil, orbit.Logger())
		rateRunner = rates.NewRunner(rateSource, ratesStore, cfg.RateFeedInterval, orbit.Logger())
		rateCtx, cancelRates := context.WithCancel(context.Background())
		stopRates = cancelRates
		ratesDone = make(chan struct{})
		defer func() {
			stopRates()
			<-ratesDone
		}()
		go func() {
			defer close(ratesDone)
			rateRunner.Run(rateCtx)
		}()
		orbit.Logger().Info("rate feed runner started", "source", cfg.RateFeedSource, "interval", cfg.RateFeedInterval.String())
	}
	if (mode == ModeAll || mode == ModeIdentity) && expirer != nil {
		expiryRunner := identity.NewExpiryRunner(expirer, 24*time.Hour, orbit.Logger())
		expiryCtx, stopExpiry := context.WithCancel(context.Background())
		expiryDone := make(chan struct{})
		defer func() {
			stopExpiry()
			<-expiryDone
		}()
		go func() {
			defer close(expiryDone)
			expiryRunner.Run(expiryCtx)
		}()
		orbit.Logger().Info("assignment expiry runner started", "interval", (24 * time.Hour).String())
	}
	if mode == ModeAll && pgAccess != nil {
		ageingRunner := discrepancies.NewAgeingRunner(
			discrepancyStore,
			ageingOrgLister{prov: provisioningStore, access: pgAccess},
			24*time.Hour,
			orbit.Logger(),
		)
		ageingRunner.WithUnbilledSweeper(expenseStore)
		ageingCtx, stopAgeing := context.WithCancel(context.Background())
		ageingDone := make(chan struct{})
		defer func() {
			stopAgeing()
			<-ageingDone
		}()
		go func() {
			defer close(ageingDone)
			ageingRunner.Run(ageingCtx)
		}()
		orbit.Logger().Info("discrepancy ageing runner started", "interval", (24 * time.Hour).String())
	}
	if mode == ModeAll || mode == ModeExpenses || mode == ModeInventory {
		cleanupCtx, stopCleanup := context.WithCancel(context.Background())
		cleanupDone := make(chan struct{})
		defer func() {
			stopCleanup()
			<-cleanupDone
		}()
		go func() {
			defer close(cleanupDone)
			runStorageCleanup(cleanupCtx, ageingOrgLister{prov: provisioningStore, access: pgAccess}, objectLifecycle, time.Minute, orbit.Logger())
		}()
	}
	describerRegistry := NewDescriberRegistry()
	internalDescribers := NewDescriberRegistry()
	describerRegistry.Register("parties", partiesStore)
	internalDescribers.Register("parties", partiesStore)
	describerRegistry.Register("inventory", inventoryStore)
	internalDescribers.Register("inventory", inventoryStore)
	describerRegistry.Register("finance", expenseStore)
	internalDescribers.Register("finance", expenseStore)
	// Closed records from before #658 name bill lines as expenses/expense_line (#678).
	describerRegistry.Register("expenses", expenses.NewLegacyLineDescriber(expenseStore))
	internalDescribers.Register("expenses", expenses.NewLegacyLineDescriber(expenseStore))

	// Purchase consumers: inventory applies finance.purchase.* and finance applies
	// the inventory receive outcomes. Each runs where its module runs, on the bus
	// the process opened, and the inbox makes a redelivery a no-op.
	if eventBus != nil {
		if err := subscribePurchaseConsumers(ctx, eventBus, mode, inventoryStore, expenseStore, orbit.Logger()); err != nil {
			return err
		}
		if err := subscribeAssetConsumers(ctx, eventBus, mode, assetStore, expenseStore, orbit.Logger()); err != nil {
			return err
		}
	}

	peopleStore := people.NewStore(db).
		WithParties(peoplePartyPort{store: partiesStore}).
		WithFinance(NewPeopleFinanceLedger(expenseStore))
	dependencies := httpapi.RouteDependencies{
		Database:           db,
		ExpenseStore:       expenseStore,
		AccessStore:        accessStore,
		InventoryStore:     inventoryStore,
		ReceivePort:        httpapi.NewReceivePort(inventoryStore, entitlementsStore),
		AssetPort:          httpapi.NewAssetPort(assetStore, entitlementsStore),
		Branding:           branding.NewStore(db, objectStore).WithObjectLifecycle(objectLifecycle),
		TenantResolver:     tenantentry.NewGatewayResolver(cfg.AuthGatewayURL, nil),
		People:             peopleStore,
		PeoplePayslips:     peopleStore,
		PeopleWorkLogs:     peopleStore,
		PeoplePaymentGate:  expenses.NewPayslipGate(expenseStore),
		StructureStore:     structureStore,
		PartyStore:         partiesStore,
		SalesStore:         sales.NewPostgresStore(db),
		AssetStore:         assetStore,
		ImportStore:        imports.NewPostgresStore(db),
		AssetCounts:        newAssetCountDiscrepancyPort(discrepancies.NewPort(discrepancyStore)),
		SalesDiscrepancies: newSalesDiscrepancyPort(discrepancies.NewPort(discrepancyStore)),
		DiscrepancyStore:   discrepancyStore,
		LedgerPeriods:      ledgerstore.NewPeriodStore(db),
		LedgerReports:      ledgerstore.NewReportReader(db),
		NotificationStore:  notificationStore,
		Entitlements:       entitlementsStore,
		Subscriptions:      entitlementsStore,
		PlanUsages:         PlanUsages(),
		ObjectStore:        objectStore,
		ObjectLifecycle:    objectLifecycle,
		ItemLogoStore: func(owners itemlogos.OwnerLookup) itemlogos.Store {
			if objectLifecycle != nil {
				return itemlogos.NewStore(db, objectStore, owners, objectLifecycle)
			}
			return itemlogos.Store{Objects: objectStore, Owners: owners}
		},
		ExpenseMax:            cfg.ExpenseMaxBytes,
		AuthGateway:           cfg.AuthGatewayURL,
		HTTPClient:            &http.Client{Timeout: 8 * time.Second},
		CookieSecure:          cfg.CookieSecure,
		Authenticator:         authenticator,
		IdentityInternalToken: cfg.IdentityInternalToken,
		Version:               version,
		StaffStore:            staffStore,
		StaffAudit:            staffAudit,
		StaffAuthenticator:    staffAuth,
		StaffTenants:          staffStore,
		StaffUsage:            metering.NewPostgresStore(db),
		OrgProvisioner:        provisioningStore,
		TenantURLTemplate:     cfg.TenantURLTemplate,
		DomainProvisioner:     newVercelDomainProvisioner(cfg),
		GoogleRedirectURI:     cfg.GoogleRedirectURI,
		DemoLoginAccounts:     cfg.DemoLoginAccounts,
		SSOStates:             identity.NewPostgresSSOStore(db),
		Describer:             describerRegistry,
		InternalDescriber:     internalDescribers,
		RatesStore:            ratesStore,
	}
	app := NewRouter(mode, RouterConfig{
		Context:             ctx,
		AllowedOrigins:      cfg.AllowedOrigins,
		BodyLimit:           int(cfg.ExpenseMaxBytes + 1<<20),
		TrustPrivateProxies: cfg.TrustPrivateProxies,
	}, dependencies)
	if _, err := identity.ValidateStartup(identity.RegisteredPermissions(), identity.SystemRoles(), usedPermissions.Permissions()); err != nil {
		return fmt.Errorf("permission catalog startup check failed: %w", err)
	}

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
	shutdownDeadline = time.Now().Add(20 * time.Second)
	shutdownCtx, cancelShutdown := context.WithDeadline(context.Background(), shutdownDeadline)
	defer cancelShutdown()
	orbit.Logger().Info("HTTP server shutting down", "mode", string(mode))
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		orbit.Logger().Warn("HTTP graceful shutdown did not complete")
	}
	// The HTTP server has stopped, so the requests it served have committed
	// their outbox rows. Stop the relay, wait for its last batch, then publish
	// what remains. Drain never overlaps Run.
	if relay != nil {
		stopRelay()
		select {
		case <-relayDone:
			published, err := relay.Drain(shutdownCtx)
			if err != nil {
				orbit.Logger().Warn("outbox drain did not complete", "error", err.Error())
			} else {
				orbit.Logger().Info("payment outbox drained", "published", published)
			}
		case <-shutdownCtx.Done():
			orbit.Logger().Warn("outbox relay did not stop before the shutdown deadline")
		}
	}
	if rateRunner != nil {
		stopRates()
		select {
		case <-ratesDone:
		case <-shutdownCtx.Done():
			orbit.Logger().Warn("rate feed runner did not stop before the shutdown deadline")
		}
	}
	orbit.Logger().Info("HTTP server stopped", "mode", string(mode))
	return serveErr
}

// dayClosePeriodChecker treats a business date as closed when its sales day close
// exists and is finalized. It shares the sales store used by the day-close routes.
type dayClosePeriodChecker struct {
	store sales.DayCloseStore
}

func (c dayClosePeriodChecker) IsPeriodClosed(ctx context.Context, orgID uuid.UUID, at time.Time) (bool, error) {
	date, err := businessday.ParseDate(at.Format("2006-01-02"))
	if err != nil {
		return false, err
	}
	_, count, err := c.store.ListDayCloses(ctx, sales.DayCloseListFilter{
		FromDate: &date,
		ToDate:   &date,
		Status:   stringPointer(sales.DayCloseStatusClosed),
		Page:     1,
		PageSize: 1,
	})
	return count > 0, err
}

func stringPointer(value string) *string { return &value }

func newObjectStore(ctx context.Context, mode Mode, cfg config.Config) (storage.ObjectStore, error) {
	if mode == ModeIdentity {
		return nil, nil
	}
	if cfg.S3Endpoint == "" {
		orbit.Logger().Warn("object storage not configured in local dev; storage operations will fail until S3_* are set")
		return storage.NewDisabledStore("object storage not configured in local dev"), nil
	}
	store, err := storage.NewS3Store(ctx, storage.S3Config{
		Endpoint: cfg.S3Endpoint, Region: cfg.S3Region, Bucket: cfg.S3Bucket,
		AccessKeyID: cfg.S3AccessKeyID, SecretAccessKey: cfg.S3SecretAccessKey,
	})
	if err != nil {
		return nil, errors.New("object storage initialization failed")
	}
	return store, nil
}

type structureSiteReader struct{ port structure.Port }

func (a structureSiteReader) ListStructureSites(ctx context.Context) ([]inventory.SiteRef, error) {
	sites, err := a.port.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, inventory.SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a structureSiteReader) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.port.SiteExists(ctx, id)
}

type ageingOrgLister struct {
	prov   *provisioning.Store
	access *identity.PostgresAccessStore
}

func (l ageingOrgLister) ListOrgIDs(ctx context.Context) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{})
	var out []uuid.UUID
	add := func(ids []uuid.UUID) {
		for _, id := range ids {
			if id == uuid.Nil {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	if l.prov != nil {
		ids, err := l.prov.ListOrgIDs(ctx)
		if err != nil {
			return nil, err
		}
		add(ids)
	}
	if l.access != nil {
		ids, err := l.access.ListOrganizationIDs(ctx)
		if err != nil {
			return nil, err
		}
		add(ids)
	}
	return out, nil
}

func newVercelDomainProvisioner(cfg config.Config) staff.DomainProvisioner {
	if cfg.VercelToken == "" || cfg.VercelProjectID == "" {
		return nil
	}
	return staff.VercelDomainClient{
		Token:     cfg.VercelToken,
		ProjectID: cfg.VercelProjectID,
		TeamID:    cfg.VercelTeamID,
		Client:    &http.Client{Timeout: 5 * time.Second},
	}
}
