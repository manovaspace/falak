package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// eventSource is the provisioning row's source when auth.org.created created
// it. The migration writes "migration" for the rows it seeds.
const eventSource = "auth.org.created"

// ProvisionedPort answers whether one organization has been provisioned. The
// request middleware uses it; a positive answer is cached for the life of the
// process.
type ProvisionedPort interface {
	Provisioned(ctx context.Context, orgID uuid.UUID) (bool, error)
}

// Provisioner applies the product defaults for one organization.
type Provisioner interface {
	ProvisionOrg(ctx context.Context, orgID uuid.UUID) error
}

// StorageInitializer initializes storage for a new organization in its provisioning transaction.
type StorageInitializer interface {
	InitializeTx(context.Context, *sql.Tx, int32) error
}

// WithStorageInitializer configures the storage owner before requests or events arrive.
func (s *Store) WithStorageInitializer(initializer StorageInitializer) *Store {
	s.storage = initializer
	return s
}

// Removal counts the role assignments deleted for one subject in one organization.
type Removal struct {
	Scoped int64
}

// Store is the Postgres strategy for the provisioning port and the use case.
// It reads provisioning.orgs, writes the identity role definitions through the
// identity module and writes entitlements.org_modules through the entitlements
// module, all inside one transaction per organization.
type Store struct {
	db             *sql.DB
	queries        *sqlcgen.Queries
	defaultModules []entitlements.Module
	defaultPlan    string
	storage        StorageInitializer

	mu       sync.RWMutex
	positive map[uuid.UUID]struct{}
}

// NewStore builds the store over an already-open database. defaultModules is
// the parsed DEFAULT_MODULES list and defaultPlan the DEFAULT_PLAN key the
// process validated at start-up.
func NewStore(db *sql.DB, defaultModules []entitlements.Module, defaultPlan string) *Store {
	modules := make([]entitlements.Module, len(defaultModules))
	copy(modules, defaultModules)
	return &Store{
		db:             db,
		queries:        sqlcgen.New(db),
		defaultModules: modules,
		defaultPlan:    defaultPlan,
		positive:       make(map[uuid.UUID]struct{}),
	}
}

// Provisioned reports whether the organization has a provisioning row. Only a
// positive answer is cached, so a freshly delivered event takes effect without
// restarting the process.
func (s *Store) Provisioned(ctx context.Context, orgID uuid.UUID) (bool, error) {
	if orgID == uuid.Nil {
		return false, errors.New("organization id is required")
	}
	s.mu.RLock()
	_, cached := s.positive[orgID]
	s.mu.RUnlock()
	if cached {
		return true, nil
	}
	provisioned, err := s.queries.GetProvisioned(tenancy.WithOrg(ctx, orgID), orgID)
	if err != nil {
		return false, fmt.Errorf("read provisioning state: %w", err)
	}
	if provisioned {
		s.cache(orgID)
	}
	return provisioned, nil
}

// OrgRecord is one provisioned tenant organization.
type OrgRecord struct {
	OrgID         uuid.UUID `json:"org_id"`
	ProvisionedAt time.Time `json:"provisioned_at"`
	Source        string    `json:"source"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
}

// ProvisionOrg writes the five system roles, the default subscription, the
// default entitlements and the provisioning row in one transaction. The
// subscription and the entitlements are inserted only when absent, and the
// modules are the defaults the plan allows, so running the same event twice
// leaves the same state. An unknown or inactive default plan fails the whole
// transaction.
func (s *Store) ProvisionOrg(ctx context.Context, orgID uuid.UUID) error {
	return s.ProvisionOrgWithMetadata(ctx, orgID, "", "")
}

// ProvisionOrgWithMetadata provisions an organization while preserving its
// human-readable display name and slug.
func (s *Store) ProvisionOrgWithMetadata(ctx context.Context, orgID uuid.UUID, name, slug string) error {
	_, err := s.ProvisionOrgWithMetadataCreated(ctx, orgID, name, slug)
	return err
}

// ProvisionOrgWithMetadataCreated is ProvisionOrgWithMetadata and also reports
// whether this call created the organization's provisioning row. false means an
// earlier call or the lifecycle consumer already provisioned it.
func (s *Store) ProvisionOrgWithMetadataCreated(ctx context.Context, orgID uuid.UUID, name, slug string) (bool, error) {
	if orgID == uuid.Nil {
		return false, errors.New("organization id is required")
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return false, fmt.Errorf("begin provisioning transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := identity.SyncOrganizationRolesTx(orgCtx, tx, orgID); err != nil {
		return false, fmt.Errorf("sync system roles: %w", err)
	}
	enabled, err := entitlements.InsertDefaultSubscriptionTx(orgCtx, tx, orgID, s.defaultPlan, s.defaultModules)
	if err != nil {
		return false, fmt.Errorf("assign default plan: %w", err)
	}
	if _, err := structure.EnsureDefaultSiteTx(orgCtx, tx, orgID); err != nil {
		return false, fmt.Errorf("ensure default site: %w", err)
	}
	if err := expenses.EnsureRestaurantTemplateTx(orgCtx, tx, orgID); err != nil {
		return false, fmt.Errorf("seed restaurant categories: %w", err)
	}
	if err := sales.EnsureRestaurantTemplateTx(orgCtx, tx, orgID); err != nil {
		return false, fmt.Errorf("seed restaurant sales channels: %w", err)
	}
	if err := inventory.EnsureRestaurantTemplateTx(orgCtx, tx, orgID); err != nil {
		return false, fmt.Errorf("seed restaurant inventory categories: %w", err)
	}
	var wasInserted bool
	err = tx.QueryRowContext(orgCtx, `
		INSERT INTO provisioning.orgs (org_id, source, name, slug)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (org_id) DO UPDATE
		SET name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE provisioning.orgs.name END,
		    slug = CASE WHEN EXCLUDED.slug <> '' THEN EXCLUDED.slug ELSE provisioning.orgs.slug END
		RETURNING (xmax = 0)`,
		orgID, eventSource, name, slug).Scan(&wasInserted)
	if err != nil {
		return false, fmt.Errorf("insert provisioning row: %w", err)
	}
	if wasInserted {
		if s.storage != nil {
			if err := s.storage.InitializeTx(orgCtx, tx, 1); err != nil {
				return false, fmt.Errorf("initialize organization storage: %w", err)
			}
		}
		auditPayload := map[string]any{"source": eventSource, "plan": s.defaultPlan, "modules": moduleNames(enabled)}
		if name != "" {
			auditPayload["name"] = name
		}
		if slug != "" {
			auditPayload["slug"] = slug
		}
		if err := identity.InsertAuditTx(orgCtx, tx, orgID, identity.AuditEntry{
			ActorSubject: identity.AuditActorSystemAuthEvent,
			Action:       identity.AuditActionOrgProvisioned,
			TargetType:   "org",
			TargetID:     orgID.String(),
			After:        auditPayload,
		}); err != nil {
			return false, fmt.Errorf("audit organization provisioning: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit provisioning transaction: %w", err)
	}
	s.cache(orgID)
	return wasInserted, nil
}

// UpdateOrgSlug updates only an organization's vanity slug and keeps its
// stored display name.
func (s *Store) UpdateOrgSlug(ctx context.Context, orgID uuid.UUID, slug string) error {
	if orgID == uuid.Nil {
		return errors.New("organization id is required")
	}
	return s.queries.UpdateOrgSlug(ctx, sqlcgen.UpdateOrgSlugParams{
		OrgID: orgID,
		Slug:  slug,
	})
}

// GetOrg loads an organization's provisioning metadata.
func (s *Store) GetOrg(ctx context.Context, orgID uuid.UUID) (OrgRecord, error) {
	row, err := s.queries.GetProvisionedOrg(ctx, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OrgRecord{}, errors.New("organization not found")
		}
		return OrgRecord{}, err
	}
	return OrgRecord{
		OrgID:         row.OrgID,
		ProvisionedAt: row.ProvisionedAt,
		Source:        row.Source,
		Name:          row.Name,
		Slug:          row.Slug,
	}, nil
}

// OrgFilter narrows ListOrgs across all tenants without RLS.
//
// Search matches name or slug, as before. When FilterOnly is false, OnlyIDs is
// ignored and every organization is a candidate. When FilterOnly is true, only
// the organizations in OnlyIDs are candidates, and an empty OnlyIDs matches
// nothing. ExceptIDs always removes its organizations from the candidates, so a
// caller can express "everything except these" without listing the rest.
type OrgFilter struct {
	Search     string
	FilterOnly bool
	OnlyIDs    []uuid.UUID
	ExceptIDs  []uuid.UUID
}

// ListOrgs returns one page of organizations matching filter and the number of
// organizations matching filter, which is the total for paging.
func (s *Store) ListOrgs(ctx context.Context, filter OrgFilter, limit, offset int) ([]OrgRecord, int64, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	if filter.FilterOnly && len(filter.OnlyIDs) == 0 {
		// An empty allow-list matches nothing. Returning here keeps it from
		// reaching SQL, where a missing list would mean every organization.
		return []OrgRecord{}, 0, nil
	}
	params := sqlcgen.SearchOrgsFilteredParams{
		Search:     strings.TrimSpace(filter.Search),
		OnlyIds:    idListArg(filter.FilterOnly, filter.OnlyIDs),
		ExceptIds:  idListArg(len(filter.ExceptIDs) > 0, filter.ExceptIDs),
		PageOffset: int32(offset),
		PageLimit:  int32(limit),
	}
	rows, err := s.queries.SearchOrgsFiltered(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("search orgs: %w", err)
	}
	total, err := s.queries.CountOrgsFiltered(ctx, sqlcgen.CountOrgsFilteredParams{
		Search:    params.Search,
		OnlyIds:   params.OnlyIds,
		ExceptIds: params.ExceptIds,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count orgs: %w", err)
	}
	records := make([]OrgRecord, 0, len(rows))
	for _, r := range rows {
		records = append(records, OrgRecord{
			OrgID:         r.OrgID,
			ProvisionedAt: r.ProvisionedAt,
			Source:        r.Source,
			Name:          r.Name,
			Slug:          r.Slug,
		})
	}
	return records, total, nil
}

// GrantTierRole gives subject the Falak role that matches its Orbit organization
// tier: owner gets the owner role and admin the admin role, both organization-wide.
// Any other tier answers false and grants nothing. The organization is provisioned
// first, because events for one organization arrive on separate subjects with no
// ordering guarantee. A repeated event grants nothing and answers false. Everything
// it writes is idempotent.
func (s *Store) GrantTierRole(ctx context.Context, orgID uuid.UUID, subject, tier string) (bool, error) {
	var roleKey string
	switch tier {
	case "owner":
		roleKey = string(identity.RoleOwner)
	case "admin":
		roleKey = string(identity.RoleAdmin)
	default:
		return false, nil
	}
	if err := s.ProvisionOrg(ctx, orgID); err != nil {
		return false, err
	}
	return identity.NewPostgresAccessStore(s.db).GrantAuthEventRole(tenancy.WithOrg(ctx, orgID), subject, roleKey)
}

// RemoveSubjectAssignments deletes one subject's role assignments
// in one organization in a single transaction. Another organization's rows are
// untouched.
func (s *Store) RemoveSubjectAssignments(ctx context.Context, orgID uuid.UUID, subject string) (Removal, error) {
	if orgID == uuid.Nil {
		return Removal{}, errors.New("organization id is required")
	}
	if subject == "" {
		return Removal{}, errors.New("subject is required")
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return Removal{}, fmt.Errorf("begin assignment removal transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	removed, err := identity.RemoveSubjectAssignmentsTx(orgCtx, tx, orgID, subject)
	if err != nil {
		return Removal{}, err
	}
	if removed.Scoped > 0 {
		if err := identity.InsertAuditTx(orgCtx, tx, orgID, identity.AuditEntry{
			ActorSubject: identity.AuditActorSystemAuthEvent,
			Action:       identity.AuditActionAssignmentsRemoved,
			TargetType:   "subject",
			TargetID:     subject,
			Before: map[string]any{
				"assignments": removed.Assignments,
			},
		}); err != nil {
			return Removal{}, fmt.Errorf("audit assignment removal: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Removal{}, fmt.Errorf("commit assignment removal transaction: %w", err)
	}
	return Removal{Scoped: removed.Scoped}, nil
}

// ListOrgIDs returns every provisioned organization ID.
func (s *Store) ListOrgIDs(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := s.queries.ListProvisionedOrgs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list provisioned orgs: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.OrgID)
	}
	return ids, nil
}

// idListArg encodes ids as the comma-separated text the filtered queries read.
// A disabled list is NULL, which the query treats as no restriction.
func idListArg(enabled bool, ids []uuid.UUID) sql.NullString {
	if !enabled {
		return sql.NullString{}
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id.String())
	}
	return sql.NullString{String: strings.Join(parts, ","), Valid: true}
}

func moduleNames(modules []entitlements.Module) []string {
	names := make([]string, len(modules))
	for i, module := range modules {
		names[i] = string(module)
	}
	return names
}

func (s *Store) cache(orgID uuid.UUID) {
	s.mu.Lock()
	s.positive[orgID] = struct{}{}
	s.mu.Unlock()
}
