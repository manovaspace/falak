package tenantdata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/imports"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var tehranLoc = time.FixedZone("Asia/Tehran", 3*3600+30*60)

// SeedOptions configures generic, time-relative seeding for an organization.
type SeedOptions struct {
	OffsetDays        int    `json:"offset_days"`
	Profile           string `json:"profile,omitempty"`
	PrimarySiteName   string `json:"primary_site_name,omitempty"`
	SecondarySiteName string `json:"secondary_site_name,omitempty"`
	IncludeInventory  *bool  `json:"include_inventory,omitempty"`
	IncludeExpenses   *bool  `json:"include_expenses,omitempty"`
}

// Result summarizes a reset or seed operation.
type Result struct {
	Action     string    `json:"action"`
	OrgID      uuid.UUID `json:"org_id"`
	AnchorDate string    `json:"anchor_date,omitempty"`
	OffsetDays int       `json:"offset_days,omitempty"`
	Profile    string    `json:"profile,omitempty"`
	Sites      []string  `json:"sites,omitempty"`
}

// Service orchestrates per-tenant factory resets and time-relative seeding.
type Service struct {
	DB        *sql.DB
	PartyRead expenses.PartyReader
	RateRead  expenses.ValuationRateReader
	Env       func() string
	Now       func() time.Time
}

// NewServiceFromDatabase builds a Service when db is a *sql.DB, or returns nil.
func NewServiceFromDatabase(db any, partyRead expenses.PartyReader, wrapRates func(*rates.PostgresStore) expenses.ValuationRateReader) Operations {
	sqlDB, ok := db.(*sql.DB)
	if !ok || sqlDB == nil {
		return nil
	}
	var rateRead expenses.ValuationRateReader
	if wrapRates != nil {
		rateRead = wrapRates(rates.NewPostgresStore(sqlDB))
	}
	return &Service{
		DB:        sqlDB,
		PartyRead: partyRead,
		RateRead:  rateRead,
	}
}

func (s *Service) environment() string {
	if s.Env != nil {
		return strings.ToLower(strings.TrimSpace(s.Env()))
	}
	return config.DeploymentEnvironment()
}

// IsProduction reports whether the current deployment is production.
func (s *Service) IsProduction() bool {
	env := s.environment()
	return env == "production" || env == "prod"
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

// Reset clears all transactional and tenant-created data for orgID while
// preserving identity roles/assignments, entitlements, and provisioning, then
// restores the day-1 initial «مرکز اصلی» site.
func (s *Service) Reset(ctx context.Context, orgID uuid.UUID, actor, reason string) (Result, error) {
	if s.DB == nil {
		return Result{}, errors.New("tenantdata: database is not configured")
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.DB, nil)
	if err != nil {
		return Result{}, fmt.Errorf("begin tenant reset: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(orgCtx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "tenant_data:"+orgID.String()); err != nil {
		return Result{}, fmt.Errorf("acquire tenant reset lock: %w", err)
	}

	resets := []func(context.Context, *sql.Tx) error{
		notifications.ResetOrgData,
		imports.ResetOrgData,
		discrepancies.ResetOrgData,
		sales.ResetOrgData,
		ledger.ResetOrgData,
		people.ResetOrgData,
		assets.ResetOrgData,
		expenses.ResetOrgData,
		rates.ResetOrgData,
		parties.ResetOrgData,
		inventory.ResetOrgData,
		branding.ResetOrgData,
		storageobjects.ResetOrgData,
		func(ctx context.Context, tx *sql.Tx) error {
			return metering.ResetStorageOrgData(ctx, tx, orgID)
		},
		structure.ResetOrgData,
	}
	for _, fn := range resets {
		if err := fn(orgCtx, tx); err != nil {
			return Result{}, err
		}
	}

	if err := iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       "tenant_data.reset",
		TargetType:   "org",
		TargetID:     orgID.String(),
		Reason:       reason,
	}); err != nil {
		return Result{}, err
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("commit tenant reset: %w", err)
	}
	return Result{
		Action: "reset",
		OrgID:  orgID,
		Sites:  []string{structure.DefaultSiteName},
	}, nil
}

// Seed loads generic or restaurant sample data for orgID anchored at
// requestTime + opts.OffsetDays in Asia/Tehran.
func (s *Service) Seed(ctx context.Context, orgID uuid.UUID, opts SeedOptions, actor, reason string) (Result, error) {
	if s.DB == nil {
		return Result{}, errors.New("tenantdata: database is not configured")
	}
	profile := strings.TrimSpace(opts.Profile)
	if profile == "" {
		profile = "restaurant"
	}
	if profile != "restaurant" && profile != "generic" {
		return Result{}, fmt.Errorf("unsupported seed profile %q", profile)
	}
	primaryName := strings.TrimSpace(opts.PrimarySiteName)
	secondaryName := strings.TrimSpace(opts.SecondarySiteName)
	if profile == "generic" {
		if primaryName == "" {
			primaryName = "شعبه مرکزی"
		}
		if secondaryName == "" {
			secondaryName = "انبار مرکزی"
		}
	}

	reqTehran := s.now().In(tehranLoc)
	anchor := time.Date(reqTehran.Year(), reqTehran.Month(), reqTehran.Day(), 0, 0, 0, 0, tehranLoc).AddDate(0, 0, opts.OffsetDays)

	orgCtx := tenancy.WithOrg(ctx, orgID)
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(s.DB))
	demoSites, err := structure.SeedDemoSitesWithOptions(orgCtx, s.DB, structure.SeedOptions{
		PrimarySiteName:   primaryName,
		SecondarySiteName: secondaryName,
	})
	if err != nil {
		return Result{}, err
	}

	siteStore := structure.NewPostgresStore(s.DB)
	sitesAdapter := seedSiteReader{store: siteStore}

	includeInv := opts.IncludeInventory == nil || *opts.IncludeInventory
	if includeInv {
		if err := inventory.NewPostgresStore(s.DB, identityClient).WithSites(sitesAdapter).SeedDemoDataAt(orgCtx, anchor); err != nil {
			return Result{}, err
		}
	}

	includeExp := opts.IncludeExpenses == nil || *opts.IncludeExpenses
	if includeExp {
		partyStore := parties.NewPostgresStore(s.DB).WithSites(sitesAdapter)
		rateStore := rates.NewPostgresStore(s.DB)
		if err := expenses.SeedDemoExpensesWithOptions(orgCtx, s.DB, expenses.DemoSeedDeps{
			Sites:     expenses.DemoSites{QarenID: demoSites.QarenID, SalmanID: demoSites.SalmanID},
			Subjects:  identityClient,
			Parties:   seedPartyWriter{store: partyStore},
			PartyRead: s.PartyRead,
			Rates:     seedRateWriter{store: rateStore},
			RateRead:  s.RateRead,
		}, expenses.DemoSeedOptions{
			OrgID:      orgID,
			AnchorDate: anchor,
		}); err != nil {
			return Result{}, err
		}
	}

	s.recordAudit(orgCtx, orgID, "tenant_data.seed", actor, reason, map[string]any{
		"profile":     profile,
		"offset_days": opts.OffsetDays,
		"anchor_date": anchor.Format("2006-01-02"),
	})

	if primaryName == "" {
		primaryName = structure.DemoSiteQarenName
	}
	if secondaryName == "" {
		secondaryName = structure.DemoSiteSalmanName
	}
	return Result{
		Action:     "seed",
		OrgID:      orgID,
		AnchorDate: anchor.Format("2006-01-02"),
		OffsetDays: opts.OffsetDays,
		Profile:    profile,
		Sites:      []string{primaryName, secondaryName},
	}, nil
}

// ResetAndSeed factory-resets orgID and reloads seed data relative to now + OffsetDays.
func (s *Service) ResetAndSeed(ctx context.Context, orgID uuid.UUID, opts SeedOptions, actor, reason string) (Result, error) {
	if _, err := s.Reset(ctx, orgID, actor, reason); err != nil {
		return Result{}, err
	}
	res, err := s.Seed(ctx, orgID, opts, actor, reason)
	if err != nil {
		return Result{}, err
	}
	res.Action = "reset_and_seed"
	return res, nil
}

func (s *Service) recordAudit(ctx context.Context, orgID uuid.UUID, action, actor, reason string, details map[string]any) {
	if s.DB == nil {
		return
	}
	tx, err := database.BeginTx(ctx, s.DB, nil)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback() }()
	if err := iamaudit.InsertTx(ctx, tx, orgID, iamaudit.Entry{
		ActorSubject: actor,
		Action:       action,
		TargetType:   "org",
		TargetID:     orgID.String(),
		After:        details,
		Reason:       reason,
	}); err != nil {
		return
	}
	_ = tx.Commit()
}

type seedSiteReader struct{ store *structure.PostgresStore }

func (a seedSiteReader) ListStructureSites(ctx context.Context) ([]inventory.SiteRef, error) {
	sites, err := a.store.ListSites(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, inventory.SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a seedSiteReader) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}

type seedPartyWriter struct{ store *parties.PostgresStore }

func (a seedPartyWriter) EnsureSeedParty(ctx context.Context, spec expenses.FrytoPartySpec) error {
	_, err := a.store.GetParty(ctx, spec.ID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, parties.ErrNotFound) {
		return err
	}
	roles := make([]parties.RoleInput, 0, len(spec.Roles))
	for _, r := range spec.Roles {
		roles = append(roles, parties.RoleInput{
			Role:  parties.PartyRole(r.Role),
			Since: r.Since,
			Until: r.Until,
		})
	}
	details := make([]parties.PaymentDetailInput, 0, len(spec.PaymentDetails))
	for _, pd := range spec.PaymentDetails {
		id := pd.ID
		details = append(details, parties.PaymentDetailInput{
			ID:           &id,
			Kind:         parties.PaymentDetailKind(pd.Kind),
			Value:        pd.Value,
			BankCode:     pd.BankCode,
			HolderName:   pd.HolderName,
			IsDefault:    pd.IsDefault,
			ActorSubject: "seed-finance",
		})
	}
	engagements := make([]parties.EngagementInput, 0, len(spec.Engagements))
	for _, eg := range spec.Engagements {
		engagements = append(engagements, parties.EngagementInput{
			SiteID:       eg.SiteID,
			Type:         parties.EngagementType(eg.Type),
			Label:        eg.Label,
			Position:     eg.Position,
			StartsOn:     eg.StartsOn,
			ActorSubject: "seed-finance",
		})
	}
	_, err = a.store.CreateParty(ctx, parties.CreatePartyInput{
		ID:             &spec.ID,
		Kind:           parties.PartyKind(spec.Kind),
		DisplayName:    spec.DisplayName,
		FirstName:      spec.FirstName,
		LastName:       spec.LastName,
		NationalCode:   spec.NationalCode,
		Mobile:         spec.Mobile,
		Description:    spec.Description,
		Roles:          roles,
		PaymentDetails: details,
		Engagements:    engagements,
		ActorSubject:   "seed-finance",
	})
	return err
}

type seedRateWriter struct{ store *rates.PostgresStore }

func (a seedRateWriter) EnsureSeedManualQuote(ctx context.Context, q expenses.FrytoRateQuoteSpec) error {
	_, err := a.store.InsertManualQuote(ctx, rates.ManualQuoteInput{
		UnitCode:  q.UnitCode,
		RateInIRR: q.RateInIRR,
		QuotedAt:  q.QuotedAt,
		Actor:     q.Actor,
		Reason:    q.Reason,
	})
	if errors.Is(err, rates.ErrQuoteConflict) {
		return nil
	}
	return err
}
