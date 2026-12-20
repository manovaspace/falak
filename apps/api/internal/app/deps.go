package app

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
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
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

type moduleIdentity interface {
	Check(ctx context.Context, principal authorization.Principal, permission authorization.Permission, resource authorization.Resource) (authorization.Decision, error)
	Roles(ctx context.Context, subject string) ([]authorization.Role, error)
	DisplayName(ctx context.Context, subject string) (string, error)
	DisplayNames(ctx context.Context, subjects []string) (map[string]string, error)
	SetDisplayName(ctx context.Context, subject, name string) error
	SubjectsMatching(ctx context.Context, pattern string) ([]string, error)
}

type runtimeBundle struct {
	dependencies      httpapi.RouteDependencies
	pgAccess          *identity.PostgresAccessStore
	expirer           identity.AssignmentExpirer
	usedPermissions   *identity.PermissionRecorder
	entitlementsStore *entitlements.PostgresStore
	provisioningStore *provisioning.Store
	objectLifecycle   *storageobjects.Service
	inventoryStore    *inventory.PostgresStore
	expenseStore      *expenses.PostgresStore
	assetStore        *assets.PostgresStore
	discrepancyStore  *discrepancies.PostgresStore
	ratesStore        *rates.PostgresStore
}

func buildRuntimeBundle(
	ctx context.Context,
	mode Mode,
	cfg config.Config,
	db *sql.DB,
	objectStore storage.ObjectStore,
	verifier identity.AccessTokenVerifier,
) (*runtimeBundle, error) {
	version := versioning.GetCurrentIdentity()
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		return nil, errors.New("authorization evaluator initialization failed")
	}
	limits := entitlements.NewPostgresStore(db)
	objectLifecycle := storageobjects.New(db, objectStore, limits).WithMeter(storageMeter{})

	var (
		accessStore    identity.AccessStore
		pgAccess       *identity.PostgresAccessStore
		expirer        identity.AssignmentExpirer
		checker        authorization.Authorizer
		identityModule moduleIdentity
		identityClient *identity.Client
	)
	if usesHTTPIdentity(mode, cfg) {
		httpClient := identity.NewHTTPClient(cfg.IdentityURL, cfg.IdentityInternalToken, &http.Client{Timeout: 5 * time.Second})
		checker = httpClient
		identityModule = httpClient
	} else {
		pgAccess = identity.NewPostgresAccessStore(db).WithLimits(limits)
		accessStore = pgAccess
		expirer = pgAccess
		if err := identity.SyncSystemRoles(ctx, db, cfg.DefaultOrgID); err != nil {
			return nil, errors.New("authorization role sync failed")
		}
		identityClient = identity.NewClient(accessStore)
		identityModule = identityClient
	}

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
			return nil, errors.New("authorization initialization failed")
		}
		identityClient.Authorizer = authorizer
		checker = authorizer
	}
	if checker == nil {
		return nil, errors.New("authorization initialization failed: missing authorizer")
	}

	provisioningStore := provisioning.NewStore(db, cfg.DefaultModules, cfg.DefaultPlan).
		WithStorageInitializer(objectLifecycle)
	usedPermissions := &identity.PermissionRecorder{}
	knownModules := entitlements.ModuleNames()
	switchableModules := make([]string, len(knownModules))
	for i, module := range knownModules {
		switchableModules[i] = string(module)
	}
	middleware.FixableByResolver = identity.FixableByErrorCode
	authenticator := identity.Authenticator{
		Verifier: verifier,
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
		States:          identity.NewPostgresAccessStates(db),
		UsedPermissions: usedPermissions,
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

	describerRegistry := NewDescriberRegistry()
	internalDescribers := NewDescriberRegistry()
	describerRegistry.Register("parties", partiesStore)
	internalDescribers.Register("parties", partiesStore)
	describerRegistry.Register("inventory", inventoryStore)
	internalDescribers.Register("inventory", inventoryStore)
	describerRegistry.Register("finance", expenseStore)
	internalDescribers.Register("finance", expenseStore)
	salesStore := sales.NewPostgresStore(db)
	describerRegistry.Register("sales", salesStore)
	internalDescribers.Register("sales", salesStore)
	describerRegistry.Register("assets", assetStore)
	internalDescribers.Register("assets", assetStore)
	describerRegistry.Register("expenses", expenses.NewLegacyLineDescriber(expenseStore))
	internalDescribers.Register("expenses", expenses.NewLegacyLineDescriber(expenseStore))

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
		SalesStore:         salesStore,
		AssetStore:         assetStore,
		ImportStore:        imports.NewPostgresStore(db),
		AssetCounts:        newAssetCountDiscrepancyPort(discrepancies.NewPort(discrepancyStore)),
		SalesDiscrepancies: newSalesDiscrepancyPort(discrepancies.NewPort(discrepancyStore)),
		DiscrepancyStore:   discrepancyStore,
		DiscrepancyMembers: newDiscrepancyMemberLookup(db),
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

	return &runtimeBundle{
		dependencies:      dependencies,
		pgAccess:          pgAccess,
		expirer:           expirer,
		usedPermissions:   usedPermissions,
		entitlementsStore: entitlementsStore,
		provisioningStore: provisioningStore,
		objectLifecycle:   objectLifecycle,
		inventoryStore:    inventoryStore,
		expenseStore:      expenseStore,
		assetStore:        assetStore,
		discrepancyStore:  discrepancyStore,
		ratesStore:        ratesStore,
	}, nil
}
