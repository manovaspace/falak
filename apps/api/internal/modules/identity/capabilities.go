package identity

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/big"
	"sort"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// CapabilitiesVersionHeader carries the caller's current capability manifest
// version on every authenticated API response so the web can refetch when
// roles, assignments, or modules change (IAM design §8).
const CapabilitiesVersionHeader = "X-Capabilities-Version"

// PermissionCapability describes one granted permission in the caller's
// capability manifest.
type PermissionCapability struct {
	Scope     string   `json:"scope"`
	Sites     []string `json:"sites,omitempty"`
	Locations []string `json:"locations,omitempty"`
	MaxAmount *int64   `json:"max_amount,omitempty"`
}

// CapabilityManifest is the response body of GET /api/v1/me/capabilities.
type CapabilityManifest struct {
	OrgID       string                          `json:"org_id"`
	Version     string                          `json:"version"`
	Modules     []string                        `json:"modules"`
	Permissions map[string]PermissionCapability `json:"permissions"`
	Fields      map[string]string               `json:"fields"`
}

// CapabilitiesResolver computes a member's capability manifest from the same
// authorization store used by permission checks.
type CapabilitiesResolver interface {
	CapabilityManifest(ctx context.Context, principal authorization.Principal, enabledModules, switchableModules []string) (CapabilityManifest, error)
}

type capabilitiesVersionLocalKeyType struct{}

var capabilitiesVersionLocalKey = capabilitiesVersionLocalKeyType{}

// CapabilityManifest computes principal's effective capability manifest from
// the authorizer's catalog, role definitions, active assignments, and scope
// containment lookup.
func (a aliasingAuthorizer) CapabilityManifest(ctx context.Context, principal authorization.Principal, enabledModules, switchableModules []string) (CapabilityManifest, error) {
	if principal.OrgID == "" || principal.Subject == "" {
		return emptyManifest(principal.OrgID, enabledModules), nil
	}
	roles, details, err := a.loadRolesAndDetails(ctx, principal.OrgID, principal.Subject)
	if err != nil {
		return CapabilityManifest{}, err
	}
	return buildCapabilityManifest(ctx, a.catalog, roles, details, a.lookup, principal.OrgID, principal.Subject, enabledModules, switchableModules)
}

func (a aliasingAuthorizer) loadRolesAndDetails(ctx context.Context, orgID, subject string) ([]authorization.RoleDef, []AssignmentDetail, error) {
	if a.store != nil {
		roles, err := a.store.Roles(ctx, orgID)
		if err != nil {
			return nil, nil, err
		}
		details, err := a.store.AssignmentDetails(ctx, orgID, subject)
		if err != nil {
			return nil, nil, err
		}
		return roles, details, nil
	}
	if a.rawStore == nil {
		return nil, nil, nil
	}
	roles, err := a.rawStore.Roles(ctx, orgID)
	if err != nil {
		return nil, nil, err
	}
	assignments, err := a.rawStore.Assignments(ctx, orgID, subject)
	if err != nil {
		return nil, nil, err
	}
	details := make([]AssignmentDetail, 0, len(assignments))
	for _, assign := range assignments {
		details = append(details, AssignmentDetail{
			OrgID:   assign.OrgID,
			Subject: assign.Subject,
			RoleKey: assign.RoleKey,
			Scope:   assign.Scope,
		})
	}
	return roles, details, nil
}

type permGrantBuckets struct {
	orgGrants      []AssignmentDetail
	siteGrants     map[string][]AssignmentDetail
	locationGrants map[string][]AssignmentDetail
}

func buildCapabilityManifest(
	ctx context.Context,
	catalog *authorization.Catalog,
	roles []authorization.RoleDef,
	details []AssignmentDetail,
	lookup ScopeContainmentLookup,
	orgID, subject string,
	enabledModules, switchableModules []string,
) (CapabilityManifest, error) {
	modules := normalizeSortedStrings(enabledModules)
	manifest := CapabilityManifest{
		OrgID:       orgID,
		Modules:     modules,
		Permissions: make(map[string]PermissionCapability),
		Fields:      make(map[string]string),
	}

	if catalog == nil || len(details) == 0 {
		manifest.Version = computeManifestVersion(manifest)
		return manifest, nil
	}

	var enabledSet, switchableSet map[string]bool
	if enabledModules != nil && len(switchableModules) > 0 {
		enabledSet = make(map[string]bool, len(modules))
		for _, m := range modules {
			enabledSet[m] = true
		}
		switchableSet = make(map[string]bool, len(switchableModules))
		for _, m := range switchableModules {
			switchableSet[m] = true
		}
	}

	rolePermsByKey := make(map[string][]authorization.Permission, len(roles))
	for _, role := range roles {
		rolePermsByKey[role.Key] = CanonicalPermissions(role.Permissions)
	}
	specsByKey := registeredSpecsByKey()
	impliesByKey := catalogImpliesMap(catalog)

	bucketsByPerm := make(map[authorization.Permission]*permGrantBuckets)
	for _, detail := range details {
		if (detail.OrgID != "" && detail.OrgID != orgID) || (detail.Subject != "" && detail.Subject != subject) {
			continue
		}
		rolePerms, ok := rolePermsByKey[detail.RoleKey]
		if !ok {
			continue
		}
		expanded := expandAssignmentPermissions(catalog, impliesByKey, rolePerms)
		for _, perm := range expanded {
			if !permissionModuleEnabled(specsByKey, perm, enabledSet, switchableSet) {
				continue
			}
			bucket := bucketsByPerm[perm]
			if bucket == nil {
				bucket = &permGrantBuckets{}
				bucketsByPerm[perm] = bucket
			}
			switch detail.Scope.Type {
			case "":
				bucket.orgGrants = append(bucket.orgGrants, detail)
			case string(ScopeSite):
				if detail.Scope.ID == "" {
					continue
				}
				if bucket.siteGrants == nil {
					bucket.siteGrants = make(map[string][]AssignmentDetail)
				}
				bucket.siteGrants[detail.Scope.ID] = append(bucket.siteGrants[detail.Scope.ID], detail)
			case string(ScopeLocation):
				if detail.Scope.ID == "" {
					continue
				}
				if bucket.locationGrants == nil {
					bucket.locationGrants = make(map[string][]AssignmentDetail)
				}
				bucket.locationGrants[detail.Scope.ID] = append(bucket.locationGrants[detail.Scope.ID], detail)
			}
		}
	}

	for perm, bucket := range bucketsByPerm {
		spec := specsByKey[perm]
		capPerm, ok, err := resolvePermissionCapability(ctx, orgID, spec, bucket, lookup)
		if err != nil {
			return CapabilityManifest{}, err
		}
		if ok {
			manifest.Permissions[string(perm)] = capPerm
		}
	}

	manifest.Version = computeManifestVersion(manifest)
	return manifest, nil
}

func expandAssignmentPermissions(
	catalog *authorization.Catalog,
	impliesByKey map[authorization.Permission][]authorization.Permission,
	rolePerms []authorization.Permission,
) []authorization.Permission {
	seen := make(map[authorization.Permission]struct{}, len(rolePerms)*2)
	out := make([]authorization.Permission, 0, len(rolePerms)*2)
	add := func(p authorization.Permission) {
		if !catalog.Has(p) {
			return
		}
		if _, exists := seen[p]; exists {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	for _, raw := range rolePerms {
		p := CanonicalPermission(raw)
		if !catalog.Has(p) {
			continue
		}
		add(p)
		for _, implied := range impliesByKey[p] {
			add(CanonicalPermission(implied))
		}
	}
	return out
}

func permissionModuleEnabled(
	specsByKey map[authorization.Permission]PermissionSpec,
	perm authorization.Permission,
	enabledSet, switchableSet map[string]bool,
) bool {
	if switchableSet == nil {
		return true
	}
	spec, ok := specsByKey[perm]
	if !ok {
		return true
	}
	if switchableSet[spec.Module] && !enabledSet[spec.Module] {
		return false
	}
	if spec.RequiresModule != "" && switchableSet[spec.RequiresModule] && !enabledSet[spec.RequiresModule] {
		return false
	}
	return true
}

func resolvePermissionCapability(
	ctx context.Context,
	orgID string,
	spec PermissionSpec,
	bucket *permGrantBuckets,
	lookup ScopeContainmentLookup,
) (PermissionCapability, bool, error) {
	if len(bucket.orgGrants) > 0 {
		capPerm := PermissionCapability{Scope: string(ScopeOrg)}
		if spec.SupportsAmountLimit {
			if limit, unlimited := resolveGrantSliceLimit(bucket.orgGrants); !unlimited && limit != nil {
				capPerm.MaxAmount = bigIntToInt64Ptr(limit)
			}
		}
		return capPerm, true, nil
	}

	if len(bucket.siteGrants) > 0 {
		sites := sortedMapKeys(bucket.siteGrants)
		var extraLocations []string
		for _, locID := range sortedMapKeys(bucket.locationGrants) {
			covered := false
			if lookup != nil {
				if parsedLoc, parseErr := uuid.Parse(locID); parseErr == nil && parsedLoc != uuid.Nil {
					siteID, found, err := resolveLocationSite(ctx, lookup, orgID, parsedLoc)
					if err != nil {
						return PermissionCapability{}, false, err
					}
					if found && siteID != uuid.Nil && len(bucket.siteGrants[siteID.String()]) > 0 {
						covered = true
					}
				}
			}
			if !covered {
				extraLocations = append(extraLocations, locID)
			}
		}
		capPerm := PermissionCapability{
			Scope:     "sites",
			Sites:     sites,
			Locations: extraLocations,
		}
		if spec.SupportsAmountLimit {
			capPerm.MaxAmount = resolveScopedMaxAmount(bucket, sites, extraLocations)
		}
		return capPerm, true, nil
	}

	if len(bucket.locationGrants) > 0 {
		locations := sortedMapKeys(bucket.locationGrants)
		capPerm := PermissionCapability{
			Scope:     "locations",
			Locations: locations,
		}
		if spec.SupportsAmountLimit {
			capPerm.MaxAmount = resolveScopedMaxAmount(bucket, nil, locations)
		}
		return capPerm, true, nil
	}

	return PermissionCapability{}, false, nil
}

func resolveScopedMaxAmount(bucket *permGrantBuckets, sites, locations []string) *int64 {
	allUnlimited := true
	var minLimit *big.Int
	applyScope := func(grants []AssignmentDetail) {
		limit, unlimited := resolveGrantSliceLimit(grants)
		if unlimited || limit == nil {
			return
		}
		allUnlimited = false
		if minLimit == nil || limit.Cmp(minLimit) < 0 {
			minLimit = limit
		}
	}
	for _, siteID := range sites {
		applyScope(bucket.siteGrants[siteID])
	}
	for _, locID := range locations {
		applyScope(bucket.locationGrants[locID])
	}
	if allUnlimited || minLimit == nil {
		return nil
	}
	return bigIntToInt64Ptr(minLimit)
}

func resolveGrantSliceLimit(grants []AssignmentDetail) (*big.Int, bool) {
	var maxAmt *big.Int
	for _, grant := range grants {
		if grant.MaxAmountMinorUnits == nil {
			return nil, true
		}
		if maxAmt == nil || grant.MaxAmountMinorUnits.Cmp(maxAmt) > 0 {
			maxAmt = new(big.Int).Set(grant.MaxAmountMinorUnits)
		}
	}
	if maxAmt == nil {
		return nil, true
	}
	return maxAmt, false
}

func bigIntToInt64Ptr(v *big.Int) *int64 {
	if v == nil || !v.IsInt64() {
		return nil
	}
	n := v.Int64()
	return &n
}

func emptyManifest(orgID string, enabledModules []string) CapabilityManifest {
	m := CapabilityManifest{
		OrgID:       orgID,
		Modules:     normalizeSortedStrings(enabledModules),
		Permissions: make(map[string]PermissionCapability),
		Fields:      make(map[string]string),
	}
	m.Version = computeManifestVersion(m)
	return m
}

func resolveManifestFromRoles(
	orgID string,
	roles []authorization.Role,
	enabledModules, switchableModules []string,
) CapabilityManifest {
	manifest := emptyManifest(orgID, enabledModules)
	if len(roles) == 0 {
		return manifest
	}
	var enabledSet, switchableSet map[string]bool
	if enabledModules != nil && len(switchableModules) > 0 {
		enabledSet = make(map[string]bool, len(manifest.Modules))
		for _, m := range manifest.Modules {
			enabledSet[m] = true
		}
		switchableSet = make(map[string]bool, len(switchableModules))
		for _, m := range switchableModules {
			switchableSet[m] = true
		}
	}
	specsByKey := registeredSpecsByKey()
	catalog, _ := NewCatalog()
	impliesByKey := catalogImpliesMap(catalog)

	for _, perm := range PermissionsForRoles(roles) {
		p := CanonicalPermission(perm)
		if permissionModuleEnabled(specsByKey, p, enabledSet, switchableSet) {
			manifest.Permissions[string(p)] = PermissionCapability{Scope: string(ScopeOrg)}
		}
		for _, implied := range impliesByKey[p] {
			imp := CanonicalPermission(implied)
			if permissionModuleEnabled(specsByKey, imp, enabledSet, switchableSet) {
				manifest.Permissions[string(imp)] = PermissionCapability{Scope: string(ScopeOrg)}
			}
		}
	}
	manifest.Version = computeManifestVersion(manifest)
	return manifest
}

func computeManifestVersion(m CapabilityManifest) string {
	h := sha256.New()
	writeLenStr(h, m.OrgID)
	writeCount(h, len(m.Modules))
	for _, mod := range m.Modules {
		writeLenStr(h, mod)
	}
	permKeys := make([]string, 0, len(m.Permissions))
	for k := range m.Permissions {
		permKeys = append(permKeys, k)
	}
	sort.Strings(permKeys)
	writeCount(h, len(permKeys))
	for _, k := range permKeys {
		p := m.Permissions[k]
		writeLenStr(h, k)
		writeLenStr(h, p.Scope)
		writeCount(h, len(p.Sites))
		for _, s := range p.Sites {
			writeLenStr(h, s)
		}
		writeCount(h, len(p.Locations))
		for _, l := range p.Locations {
			writeLenStr(h, l)
		}
		if p.MaxAmount != nil {
			_, _ = h.Write([]byte{1})
			writeLenStr(h, strconv.FormatInt(*p.MaxAmount, 10))
		} else {
			_, _ = h.Write([]byte{0})
		}
	}
	fieldKeys := make([]string, 0, len(m.Fields))
	for k := range m.Fields {
		fieldKeys = append(fieldKeys, k)
	}
	sort.Strings(fieldKeys)
	writeCount(h, len(fieldKeys))
	for _, k := range fieldKeys {
		writeLenStr(h, k)
		writeLenStr(h, m.Fields[k])
	}
	sum := h.Sum(nil)
	return "c-" + hex.EncodeToString(sum[:8])
}

func writeCount(h interface{ Write([]byte) (int, error) }, n int) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(n))
	_, _ = h.Write(buf[:])
}

func writeLenStr(h interface{ Write([]byte) (int, error) }, s string) {
	writeCount(h, len(s))
	_, _ = h.Write([]byte(s))
}

func normalizeSortedStrings(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, item := range in {
		if item == "" {
			continue
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}

func sortedMapKeys[V any](m map[string]V) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (a Authenticator) enabledModulesForRequest(ctx context.Context, orgID uuid.UUID) ([]string, error) {
	if a.Repository.Modules == nil {
		return nil, nil
	}
	if cached, ok := cachedEnabledModulesFor(ctx, orgID.String()); ok {
		return cached, nil
	}
	mods, err := a.Repository.Modules(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if mods == nil {
		mods = []string{}
	}
	storeEnabledModulesFor(ctx, orgID.String(), mods)
	return mods, nil
}

func (a Authenticator) resolveCapabilities(ctx context.Context, auth authenticatedRequest) (CapabilityManifest, error) {
	orgStr := auth.orgID.String()
	if cached, ok := cachedCapabilityManifestFor(ctx, orgStr, auth.subject); ok {
		return cached, nil
	}
	enabledModules, err := a.enabledModulesForRequest(ctx, auth.orgID)
	if err != nil {
		return CapabilityManifest{}, err
	}
	var manifest CapabilityManifest
	if resolver, ok := a.Authorizer.(CapabilitiesResolver); ok {
		manifest, err = resolver.CapabilityManifest(ctx, authorization.Principal{
			Subject: auth.subject,
			OrgID:   orgStr,
		}, enabledModules, a.Repository.SwitchableModules)
		if err != nil {
			return CapabilityManifest{}, err
		}
	} else {
		manifest = resolveManifestFromRoles(orgStr, auth.roles, enabledModules, a.Repository.SwitchableModules)
	}
	storeCapabilityManifestFor(ctx, orgStr, auth.subject, manifest)
	return manifest, nil
}

func (a Authenticator) setCapabilitiesHeader(c fiber.Ctx, auth authenticatedRequest) error {
	if version, ok := c.Locals(capabilitiesVersionLocalKey).(string); ok && version != "" {
		c.Set(CapabilitiesVersionHeader, version)
		return nil
	}
	manifest, err := a.resolveCapabilities(c.Context(), auth)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve Falak capabilities")
	}
	c.Locals(capabilitiesVersionLocalKey, manifest.Version)
	c.Set(CapabilitiesVersionHeader, manifest.Version)
	return nil
}

// capabilities handles GET /api/v1/me/capabilities.
func (h AuthHandler) capabilities(c fiber.Ctx) error {
	principal := PrincipalFromCtx(c)
	orgStr := principal.OrgID.String()
	if cached, ok := cachedCapabilityManifestFor(c.Context(), orgStr, principal.Subject); ok {
		c.Set(CapabilitiesVersionHeader, cached.Version)
		return c.JSON(cached)
	}
	auth := authenticatedRequest{
		subject: principal.Subject,
		orgID:   principal.OrgID,
		roles:   principal.Roles,
	}
	authenticator := h.withCapabilityDefaults()
	manifest, err := authenticator.resolveCapabilities(c.Context(), auth)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve Falak capabilities")
	}
	c.Set(CapabilitiesVersionHeader, manifest.Version)
	return c.JSON(manifest)
}

func (h AuthHandler) withCapabilityDefaults() Authenticator {
	auth := h.Authenticator
	if auth.Repository.Modules == nil && h.Modules != nil {
		auth.Repository.Modules = h.Modules
	}
	if len(auth.Repository.SwitchableModules) == 0 && len(h.SwitchableModules) > 0 {
		auth.Repository.SwitchableModules = h.SwitchableModules
	}
	return auth
}
