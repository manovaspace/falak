package identity

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresAuthorizationStore adapts the identity role tables to the shared
// authorization.Store port. Every query is scoped by organization.
type PostgresAuthorizationStore struct {
	queries *sqlcgen.Queries
}

// NewPostgresAuthorizationStore returns the authorization store over the
// identity schema.
func NewPostgresAuthorizationStore(db *sql.DB) *PostgresAuthorizationStore {
	return &PostgresAuthorizationStore{queries: sqlcgen.New(db)}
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

// Assignments returns the assignments for one subject in one organization.
func (s *PostgresAuthorizationStore) Assignments(ctx context.Context, orgID, subject string) ([]authorization.Assignment, error) {
	if cached, ok := cachedAssignments(ctx, orgID, subject); ok {
		return cached, nil
	}
	org, err := uuid.Parse(orgID)
	if err != nil {
		return nil, fmt.Errorf("authorization: parse organization %q: %w", orgID, err)
	}
	rows, err := s.queries.ListAuthorizationAssignments(tenancy.WithOrg(ctx, org), sqlcgen.ListAuthorizationAssignmentsParams{
		OrgID:   org,
		Subject: subject,
	})
	if err != nil {
		return nil, err
	}
	assignments := make([]authorization.Assignment, 0, len(rows))
	for _, row := range rows {
		assignments = append(assignments, authorization.Assignment{
			OrgID:   orgID,
			Subject: subject,
			RoleKey: row.RoleKey,
			Scope:   authorization.Scope{Type: row.ScopeType, ID: row.ScopeID},
		})
	}
	storeAssignments(ctx, orgID, subject, assignments)
	return assignments, nil
}

// authorizationCache keeps role, assignment and scope-containment reads for
// one request. The middleware attaches a fresh cache to every request context,
// so a repeated check in the same handler does not repeat the query and nothing
// outlives the request.
type authorizationCache struct {
	mu            sync.Mutex
	roles         map[string][]authorization.RoleDef
	assignments   map[string][]authorization.Assignment
	locationSites map[string]cachedLocationSite
	siteLocations map[string][]uuid.UUID
}

type cachedLocationSite struct {
	siteID uuid.UUID
	found  bool
}

type authorizationCacheKey struct{}

func withAuthorizationCache(ctx context.Context) context.Context {
	return context.WithValue(ctx, authorizationCacheKey{}, &authorizationCache{
		roles:         make(map[string][]authorization.RoleDef),
		assignments:   make(map[string][]authorization.Assignment),
		locationSites: make(map[string]cachedLocationSite),
		siteLocations: make(map[string][]uuid.UUID),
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

func cachedAssignments(ctx context.Context, orgID, subject string) ([]authorization.Assignment, bool) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return nil, false
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	assignments, ok := cache.assignments[orgID+"\x00"+subject]
	return cloneAssignments(assignments), ok
}

func storeAssignments(ctx context.Context, orgID, subject string, assignments []authorization.Assignment) {
	cache := authorizationCacheFrom(ctx)
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.assignments[orgID+"\x00"+subject] = cloneAssignments(assignments)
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

func cloneAssignments(assignments []authorization.Assignment) []authorization.Assignment {
	if assignments == nil {
		return nil
	}
	result := make([]authorization.Assignment, len(assignments))
	copy(result, assignments)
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
