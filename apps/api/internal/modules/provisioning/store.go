package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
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

// Removal counts the role assignments deleted for one subject in one organization.
type Removal struct {
	Scoped int64
}

// FirstOwnerGranter makes a subject the owner of an organization that has none.
// It reports whether it granted, and is a no-op when an owner already exists.
type FirstOwnerGranter interface {
	GrantFirstOwner(ctx context.Context, orgID uuid.UUID, subject string) (bool, error)
}

// AssignmentRemover removes one subject's role assignments in one organization.
type AssignmentRemover interface {
	RemoveSubjectAssignments(ctx context.Context, orgID uuid.UUID, subject string) (Removal, error)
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

// ProvisionOrg writes the five system roles, the default subscription, the
// default entitlements and the provisioning row in one transaction. The
// subscription and the entitlements are inserted only when absent, and the
// modules are the defaults the plan allows, so running the same event twice
// leaves the same state. An unknown or inactive default plan fails the whole
// transaction.
func (s *Store) ProvisionOrg(ctx context.Context, orgID uuid.UUID) error {
	if orgID == uuid.Nil {
		return errors.New("organization id is required")
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, s.db, nil)
	if err != nil {
		return fmt.Errorf("begin provisioning transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := identity.SyncOrganizationRolesTx(orgCtx, tx, orgID); err != nil {
		return fmt.Errorf("sync system roles: %w", err)
	}
	enabled, err := entitlements.InsertDefaultSubscriptionTx(orgCtx, tx, orgID, s.defaultPlan, s.defaultModules)
	if err != nil {
		return fmt.Errorf("assign default plan: %w", err)
	}
	result, err := tx.ExecContext(orgCtx, `
		INSERT INTO provisioning.orgs (org_id, source)
		VALUES ($1, $2)
		ON CONFLICT (org_id) DO NOTHING`, orgID, eventSource)
	if err != nil {
		return fmt.Errorf("insert provisioning row: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read provisioning row count: %w", err)
	}
	if inserted > 0 {
		if err := identity.InsertAuditTx(orgCtx, tx, orgID, identity.AuditEntry{
			ActorSubject: identity.AuditActorSystemAuthEvent,
			Action:       identity.AuditActionOrgProvisioned,
			TargetType:   "org",
			TargetID:     orgID.String(),
			After:        map[string]any{"source": eventSource, "plan": s.defaultPlan, "modules": moduleNames(enabled)},
		}); err != nil {
			return fmt.Errorf("audit organization provisioning: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit provisioning transaction: %w", err)
	}
	s.cache(orgID)
	return nil
}

// GrantFirstOwner provisions the organization if it is not provisioned yet
// (events for one organization arrive on separate subjects with no ordering
// guarantee) and then makes subject its owner when it has none. Everything it
// writes is idempotent.
func (s *Store) GrantFirstOwner(ctx context.Context, orgID uuid.UUID, subject string) (bool, error) {
	if err := s.ProvisionOrg(ctx, orgID); err != nil {
		return false, err
	}
	return identity.NewPostgresAccessStore(s.db).GrantFirstOwner(tenancy.WithOrg(ctx, orgID), subject)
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
