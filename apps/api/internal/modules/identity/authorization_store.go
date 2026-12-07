package identity

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// AssignmentDetail carries one active role assignment together with its
// optional expiry and amount limit.
type AssignmentDetail struct {
	OrgID               string
	Subject             string
	RoleKey             string
	Scope               authorization.Scope
	ExpiresAt           *time.Time
	MaxAmountMinorUnits *big.Int
}

// AssignmentDetailStore is an optional extension of authorization.Store that
// returns active assignment details including amount limits.
type AssignmentDetailStore interface {
	authorization.Store
	AssignmentDetails(ctx context.Context, orgID, subject string) ([]AssignmentDetail, error)
}

// PostgresAuthorizationStore adapts the identity role tables to the shared
// authorization.Store port. Every query is scoped by organization.
type PostgresAuthorizationStore struct {
	queries *sqlcgen.Queries
	// Now returns the clock used when filtering expired assignments. Nil uses time.Now.
	Now func() time.Time
}

// NewPostgresAuthorizationStore returns the authorization store over the
// identity schema.
func NewPostgresAuthorizationStore(db *sql.DB) *PostgresAuthorizationStore {
	return &PostgresAuthorizationStore{queries: sqlcgen.New(db)}
}

func (s *PostgresAuthorizationStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// Roles returns the role definitions of one organization.
func (s *PostgresAuthorizationStore) Roles(ctx context.Context, orgID string) ([]authorization.RoleDef, error) {
	if cached, ok := cachedRoles(ctx, orgID); ok {
		return cached, nil
	}
	org, err := uuid.Parse(orgID)
	if err != nil {
		return nil, fmt.Errorf("authorization: parse organization %q: %w", orgID, err)
	}
	rows, err := s.queries.ListAuthorizationRoles(tenancy.WithOrg(ctx, org), org)
	if err != nil {
		return nil, err
	}
	roles := make([]authorization.RoleDef, 0)
	byKey := make(map[string]int)
	for _, row := range rows {
		index, exists := byKey[row.Key]
		if !exists {
			index = len(roles)
			byKey[row.Key] = index
			roles = append(roles, authorization.RoleDef{Key: row.Key, System: row.System})
		}
		if row.Permission != "" {
			roles[index].Permissions = append(roles[index].Permissions, CanonicalPermission(authorization.Permission(row.Permission)))
		}
	}
	for i := range roles {
		roles[i].Permissions = CanonicalPermissions(roles[i].Permissions)
	}
	storeRoles(ctx, orgID, roles)
	return roles, nil
}

// Assignments returns the active (non-expired) assignments for one subject in
// one organization.
func (s *PostgresAuthorizationStore) Assignments(ctx context.Context, orgID, subject string) ([]authorization.Assignment, error) {
	details, err := s.AssignmentDetails(ctx, orgID, subject)
	if err != nil {
		return nil, err
	}
	assignments := make([]authorization.Assignment, 0, len(details))
	for _, d := range details {
		assignments = append(assignments, authorization.Assignment{
			OrgID:   d.OrgID,
			Subject: d.Subject,
			RoleKey: d.RoleKey,
			Scope:   d.Scope,
		})
	}
	return assignments, nil
}

// AssignmentDetails returns the active (non-expired) assignments with their
// optional expiry and amount limits for one subject in one organization.
func (s *PostgresAuthorizationStore) AssignmentDetails(ctx context.Context, orgID, subject string) ([]AssignmentDetail, error) {
	if cached, ok := cachedAssignmentDetails(ctx, orgID, subject); ok {
		return cached, nil
	}
	org, err := uuid.Parse(orgID)
	if err != nil {
		return nil, fmt.Errorf("authorization: parse organization %q: %w", orgID, err)
	}
	rows, err := s.queries.ListAuthorizationAssignments(tenancy.WithOrg(ctx, org), sqlcgen.ListAuthorizationAssignmentsParams{
		OrgID:   org,
		Subject: subject,
		Column3: s.now(),
	})
	if err != nil {
		return nil, err
	}
	// The organization defaults resolve inheriting grants. Read them in the same
	// request context so a default change is seen by the next check.
	defaultRows, err := s.queries.ListRoleAmountLimits(tenancy.WithOrg(ctx, org), org)
	if err != nil {
		return nil, fmt.Errorf("authorization: read amount limit defaults: %w", err)
	}
	defaults := defaultsFromRows(defaultRows)
	details := make([]AssignmentDetail, 0, len(rows))
	for _, row := range rows {
		var exp *time.Time
		if row.ExpiresAt.Valid {
			t := row.ExpiresAt.Time.UTC()
			exp = &t
		}
		explicit, err := parseStoredAmount(row.MaxAmountMinorUnits)
		if err != nil {
			return nil, err
		}
		effective := resolveEffectiveMaxAmount(row.RoleKey, row.MaxAmountSource, explicit, defaults)
		var maxAmt *big.Int
		if effective != nil {
			maxAmt = big.NewInt(*effective)
		}
		details = append(details, AssignmentDetail{
			OrgID:               orgID,
			Subject:             subject,
			RoleKey:             row.RoleKey,
			Scope:               authorization.Scope{Type: row.ScopeType, ID: row.ScopeID},
			ExpiresAt:           exp,
			MaxAmountMinorUnits: maxAmt,
		})
	}
	storeAssignmentDetails(ctx, orgID, subject, details)
	return details, nil
}

// authorizationCache keeps role, assignment and scope-containment reads for
// one request. The middleware attaches a fresh cache to every request context,
// so a repeated check in the same handler does not repeat the query and nothing
// outlives the request.
type authorizationCache struct {
	mu                sync.Mutex
	roles             map[string][]authorization.RoleDef
	roleDefs          map[string][]RoleDefinition
	assignmentDetails map[string][]AssignmentDetail
	locationSites     map[string]cachedLocationSite
	siteLocations     map[string][]uuid.UUID
	enabledModules    map[string][]string
	manifests         map[string]CapabilityManifest
}

type cachedLocationSite struct {
	siteID uuid.UUID
	found  bool
}

type authorizationCacheKey struct{}

func withAuthorizationCache(ctx context.Context) context.Context {
	return context.WithValue(ctx, authorizationCacheKey{}, &authorizationCache{
		roles:             make(map[string][]authorization.RoleDef),
		roleDefs:          make(map[string][]RoleDefinition),
		assignmentDetails: make(map[string][]AssignmentDetail),
		locationSites:     make(map[string]cachedLocationSite),
		siteLocations:     make(map[string][]uuid.UUID),
	})
}

func authorizationCacheFrom(ctx context.Context) *authorizationCache {
	cache, _ := ctx.Value(authorizationCacheKey{}).(*authorizationCache)
	return cache
}

func cachedRoles(ctx context.Context, orgID string) ([]authorization.RoleDef, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return nil, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	roles, ok := cache.roles[orgID]
	return cloneRoleDefs(roles), ok
}

func storeRoles(ctx context.Context, orgID string, roles []authorization.RoleDef) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.roles[orgID] = cloneRoleDefs(roles)
}

func cachedRoleDefinitions(ctx context.Context, orgID string) ([]RoleDefinition, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil || cache.roleDefs == nil {
		return nil, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	defs, ok := cache.roleDefs[orgID]
	if !ok {
		return nil, false
	}
	out := make([]RoleDefinition, len(defs))
	for i, d := range defs {
		out[i] = RoleDefinition{
			Key:         d.Key,
			Name:        d.Name,
			System:      d.System,
			Permissions: append([]authorization.Permission(nil), d.Permissions...),
		}
	}
	return out, true
}

func storeRoleDefinitions(ctx context.Context, orgID string, defs []RoleDefinition) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.roleDefs == nil {
		cache.roleDefs = make(map[string][]RoleDefinition)
	}
	copied := make([]RoleDefinition, len(defs))
	for i, d := range defs {
		copied[i] = RoleDefinition{
			Key:         d.Key,
			Name:        d.Name,
			System:      d.System,
			Permissions: append([]authorization.Permission(nil), d.Permissions...),
		}
	}
	cache.roleDefs[orgID] = copied
}

func cachedAssignmentDetails(ctx context.Context, orgID, subject string) ([]AssignmentDetail, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return nil, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	details, ok := cache.assignmentDetails[orgID+"\x00"+subject]
	return cloneAssignmentDetails(details), ok
}

func storeAssignmentDetails(ctx context.Context, orgID, subject string, details []AssignmentDetail) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.assignmentDetails[orgID+"\x00"+subject] = cloneAssignmentDetails(details)
}

func cloneRoleDefs(roles []authorization.RoleDef) []authorization.RoleDef {
	if roles == nil {
		return nil
	}
	result := make([]authorization.RoleDef, len(roles))
	for i, role := range roles {
		result[i] = authorization.RoleDef{
			Key:         role.Key,
			System:      role.System,
			Permissions: append([]authorization.Permission(nil), role.Permissions...),
		}
	}
	return result
}

func cloneAssignmentDetails(details []AssignmentDetail) []AssignmentDetail {
	if details == nil {
		return nil
	}
	result := make([]AssignmentDetail, len(details))
	for i, d := range details {
		result[i] = d
		if d.ExpiresAt != nil {
			t := *d.ExpiresAt
			result[i].ExpiresAt = &t
		}
		if d.MaxAmountMinorUnits != nil {
			result[i].MaxAmountMinorUnits = new(big.Int).Set(d.MaxAmountMinorUnits)
		}
	}
	return result
}

func cachedLocationSiteFor(ctx context.Context, orgID string, locationID uuid.UUID) (uuid.UUID, bool, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil || cache.locationSites == nil {
		return uuid.Nil, false, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	entry, ok := cache.locationSites[orgID+"\x00"+locationID.String()]
	return entry.siteID, entry.found, ok
}

func storeLocationSiteFor(ctx context.Context, orgID string, locationID, siteID uuid.UUID, found bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.locationSites == nil {
		cache.locationSites = make(map[string]cachedLocationSite)
	}
	cache.locationSites[orgID+"\x00"+locationID.String()] = cachedLocationSite{siteID: siteID, found: found}
}

func cachedSiteLocationsFor(ctx context.Context, orgID string, siteID uuid.UUID) ([]uuid.UUID, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil || cache.siteLocations == nil {
		return nil, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	ids, ok := cache.siteLocations[orgID+"\x00"+siteID.String()]
	if !ok {
		return nil, false
	}
	return append([]uuid.UUID(nil), ids...), true
}

func storeSiteLocationsFor(ctx context.Context, orgID string, siteID uuid.UUID, ids []uuid.UUID) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.siteLocations == nil {
		cache.siteLocations = make(map[string][]uuid.UUID)
	}
	cache.siteLocations[orgID+"\x00"+siteID.String()] = append([]uuid.UUID(nil), ids...)
}

func cachedEnabledModulesFor(ctx context.Context, orgID string) ([]string, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil || cache.enabledModules == nil {
		return nil, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	mods, ok := cache.enabledModules[orgID]
	if !ok {
		return nil, false
	}
	return append([]string(nil), mods...), true
}

func storeEnabledModulesFor(ctx context.Context, orgID string, mods []string) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.enabledModules == nil {
		cache.enabledModules = make(map[string][]string)
	}
	copied := make([]string, len(mods))
	copy(copied, mods)
	cache.enabledModules[orgID] = copied
}

func cachedCapabilityManifestFor(ctx context.Context, orgID, subject string) (CapabilityManifest, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil || cache.manifests == nil {
		return CapabilityManifest{}, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	m, ok := cache.manifests[orgID+"\x00"+subject]
	return m, ok
}

func storeCapabilityManifestFor(ctx context.Context, orgID, subject string, m CapabilityManifest) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.manifests == nil {
		cache.manifests = make(map[string]CapabilityManifest)
	}
	cache.manifests[orgID+"\x00"+subject] = m
}
