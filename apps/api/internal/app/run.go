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
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	platformobservability "github.com/manovaspace/falak/apps/api/internal/platform/observability"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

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
	bundle, err := buildRuntimeBundle(ctx, mode, cfg, db, objectStore, cfg.JWTVerifier)
	if err != nil {
		return err
	}
	limits := bundle.entitlementsStore
	objectLifecycle := bundle.objectLifecycle
	pgAccess := bundle.pgAccess
	expirer := bundle.expirer
	provisioningStore := bundle.provisioningStore
	usedPermissions := bundle.usedPermissions
	inventoryStore := bundle.inventoryStore
	structureStore := bundle.dependencies.StructureStore
	expenseStore := bundle.expenseStore
	assetStore := bundle.assetStore
	discrepancyStore := bundle.discrepancyStore
	ratesStore := bundle.ratesStore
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
	_ = limits
	_ = structureStore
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

	dependencies := bundle.dependencies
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
