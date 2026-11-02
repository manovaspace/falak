package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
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

// Removal counts the role rows deleted for one subject in one organization.
type Removal struct {
	Scoped int64
	Legacy int64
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

	mu       sync.RWMutex
	positive map[uuid.UUID]struct{}
}

// NewStore builds the store over an already-open database. defaultModules is
// the parsed DEFAULT_MODULES list the process validated at start-up.
func NewStore(db *sql.DB, defaultModules []entitlements.Module) *Store {
	modules := make([]entitlements.Module, len(defaultModules))
	copy(modules, defaultModules)
	return &Store{
		db:             db,
		queries:        sqlcgen.New(db),
		defaultModules: modules,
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
	provisioned, err := s.queries.GetProvisioned(ctx, orgID)
	if err != nil {
		return false, fmt.Errorf("read provisioning state: %w", err)
	}
	if provisioned {
		s.cache(orgID)
	}
	return provisioned, nil
}

// ProvisionOrg writes the four system roles, the default entitlements and the
// provisioning row in one transaction. Every write is INSERT ... ON CONFLICT,
// so running the same event twice leaves the same state.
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
	if err := entitlements.InsertDefaultsTx(orgCtx, tx, orgID, s.defaultModules); err != nil {
		return fmt.Errorf("insert default entitlements: %w", err)
	}
	if err := sqlcgen.New(tx).InsertProvisionedOrg(orgCtx, sqlcgen.InsertProvisionedOrgParams{
		OrgID:  orgID,
		Source: eventSource,
	}); err != nil {
		return fmt.Errorf("insert provisioning row: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit provisioning transaction: %w", err)
	}
	s.cache(orgID)
	return nil
}

// RemoveSubjectAssignments deletes one subject's scoped and legacy role rows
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
	if err := tx.Commit(); err != nil {
		return Removal{}, fmt.Errorf("commit assignment removal transaction: %w", err)
	}
	return Removal{Scoped: removed.Scoped, Legacy: removed.Legacy}, nil
}

func (s *Store) cache(orgID uuid.UUID) {
	s.mu.Lock()
	s.positive[orgID] = struct{}{}
	s.mu.Unlock()
}
