package identity

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

type spyScopeLookup struct {
	locationToSite map[uuid.UUID]uuid.UUID
	siteLocations  map[uuid.UUID][]uuid.UUID
	locCalls       atomic.Int32
	siteCalls      atomic.Int32
}

func (s *spyScopeLookup) LocationSite(_ context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	s.locCalls.Add(1)
	siteID, ok := s.locationToSite[locationID]
	return siteID, ok, nil
}

func (s *spyScopeLookup) LocationsBySite(_ context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	s.siteCalls.Add(1)
	return append([]uuid.UUID(nil), s.siteLocations[siteID]...), nil
}

// TestScopeContainment verifies ADR-089 hierarchical scope containment
// (org ⊃ site ⊃ location) across Check, AllowedScopes, request caching,
// grant delegation, and role-scope support checks.
func TestScopeContainment(t *testing.T) {
	const orgID = "org-containment"
	siteA := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	siteB := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	locA1 := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1")
	locA2 := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2")
	locB1 := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1")
	locUnknown := uuid.MustParse("cccccccc-cccc-cccc-cccc-ccccccccccc1")

	lookup := &spyScopeLookup{
		locationToSite: map[uuid.UUID]uuid.UUID{
			locA1: siteA,
			locA2: siteA,
			locB1: siteB,
		},
		siteLocations: map[uuid.UUID][]uuid.UUID{
			siteA: {locA2, locA1}, // intentionally unsorted to verify deterministic sorting
			siteB: {locB1},
		},
	}

	buildAuthorizer := func(subject string, assignments []authorization.Assignment) authorization.Authorizer {
		t.Helper()
		store := memstore.New()
		store.SetRoles(orgID, SystemRoles())
		store.SetAssignments(orgID, subject, assignments)
		authz, err := NewAuthorizerWithScopes(store, lookup)
		if err != nil {
			t.Fatalf("NewAuthorizerWithScopes() error = %v", err)
		}
		return authz
	}

	t.Run("check matrix for org, site, and location grants", func(t *testing.T) {
		tests := []struct {
			name   string
			grant  authorization.Scope
			target []authorization.Scope
			want   bool
		}{
			{
				name:   "org grant allows org resource",
				grant:  authorization.Scope{},
				target: nil,
				want:   true,
			},
			{
				name:   "org grant allows site resource",
				grant:  authorization.Scope{},
				target: []authorization.Scope{{Type: string(ScopeSite), ID: siteA.String()}},
				want:   true,
			},
			{
				name:   "org grant allows location resource",
				grant:  authorization.Scope{},
				target: []authorization.Scope{LocationScope(locB1.String())},
				want:   true,
			},
			{
				name:   "site A grant denies org resource",
				grant:  authorization.Scope{Type: string(ScopeSite), ID: siteA.String()},
				target: nil,
				want:   false,
			},
			{
				name:   "site A grant allows site A resource",
				grant:  authorization.Scope{Type: string(ScopeSite), ID: siteA.String()},
				target: []authorization.Scope{{Type: string(ScopeSite), ID: siteA.String()}},
				want:   true,
			},
			{
				name:   "site A grant denies site B resource",
				grant:  authorization.Scope{Type: string(ScopeSite), ID: siteA.String()},
				target: []authorization.Scope{{Type: string(ScopeSite), ID: siteB.String()}},
				want:   false,
			},
			{
				name:   "site A grant allows location inside site A",
				grant:  authorization.Scope{Type: string(ScopeSite), ID: siteA.String()},
				target: []authorization.Scope{LocationScope(locA1.String())},
				want:   true,
			},
			{
				name:   "site A grant denies location inside site B",
				grant:  authorization.Scope{Type: string(ScopeSite), ID: siteA.String()},
				target: []authorization.Scope{LocationScope(locB1.String())},
				want:   false,
			},
			{
				name:   "site A grant denies unknown location",
				grant:  authorization.Scope{Type: string(ScopeSite), ID: siteA.String()},
				target: []authorization.Scope{LocationScope(locUnknown.String())},
				want:   false,
			},
			{
				name:   "location A1 grant allows location A1",
				grant:  LocationScope(locA1.String()),
				target: []authorization.Scope{LocationScope(locA1.String())},
				want:   true,
			},
			{
				name:   "location A1 grant denies location A2 in same site",
				grant:  LocationScope(locA1.String()),
				target: []authorization.Scope{LocationScope(locA2.String())},
				want:   false,
			},
			{
				name:   "location A1 grant does not grant site A resource",
				grant:  LocationScope(locA1.String()),
				target: []authorization.Scope{{Type: string(ScopeSite), ID: siteA.String()}},
				want:   false,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				const subject = "subject-matrix"
				authz := buildAuthorizer(subject, []authorization.Assignment{
					{OrgID: orgID, Subject: subject, RoleKey: string(RoleSupervisor), Scope: tt.grant},
				})
				decision, err := authz.Check(
					context.Background(),
					authorization.Principal{Subject: subject, OrgID: orgID},
					PermInventoryWrite,
					authorization.Resource{OrgID: orgID, Scopes: tt.target},
				)
				if err != nil {
					t.Fatalf("Check() error = %v", err)
				}
				if decision.Allowed != tt.want {
					t.Fatalf("Check() allowed = %v, want %v (reason=%s)", decision.Allowed, tt.want, decision.Reason)
				}
			})
		}
	})

	t.Run("location-to-site and site-to-locations lookups are cached once per request context", func(t *testing.T) {
		const subject = "subject-cache"
		authz := buildAuthorizer(subject, []authorization.Assignment{
			{OrgID: orgID, Subject: subject, RoleKey: string(RoleSupervisor), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteA.String()}},
		})
		principal := authorization.Principal{Subject: subject, OrgID: orgID}
		resource := authorization.Resource{OrgID: orgID, Scopes: []authorization.Scope{LocationScope(locA1.String())}}

		lookup.locCalls.Store(0)
		lookup.siteCalls.Store(0)

		reqCtx := withAuthorizationCache(context.Background())
		for i := 0; i < 4; i++ {
			decision, err := authz.Check(reqCtx, principal, PermInventoryWrite, resource)
			if err != nil || !decision.Allowed {
				t.Fatalf("Check(%d) = %+v, %v", i, decision, err)
			}
		}
		if got := lookup.locCalls.Load(); got != 1 {
			t.Fatalf("LocationSite calls within one request context = %d, want 1", got)
		}

		for i := 0; i < 3; i++ {
			all, ids, err := authz.AllowedScopes(reqCtx, principal, PermInventoryBalanceRead, string(ScopeLocation))
			if err != nil || all || len(ids) != 2 {
				t.Fatalf("AllowedScopes(%d) = (%v, %v, %v)", i, all, ids, err)
			}
		}
		if got := lookup.siteCalls.Load(); got != 1 {
			t.Fatalf("LocationsBySite calls within one request context = %d, want 1", got)
		}

		// A fresh request context does not reuse the previous request's cache.
		nextReqCtx := withAuthorizationCache(context.Background())
		if _, err := authz.Check(nextReqCtx, principal, PermInventoryWrite, resource); err != nil {
			t.Fatal(err)
		}
		if got := lookup.locCalls.Load(); got != 2 {
			t.Fatalf("LocationSite calls across two request contexts = %d, want 2", got)
		}
	})

	t.Run("AllowedScopes resolves site and location containment plus union", func(t *testing.T) {
		const (
			orgUser      = "org-user"
			siteUser     = "site-user"
			mixedUser    = "mixed-user"
			locationUser = "loc-user"
		)
		store := memstore.New()
		store.SetRoles(orgID, SystemRoles())
		store.SetAssignments(orgID, orgUser, []authorization.Assignment{
			{OrgID: orgID, Subject: orgUser, RoleKey: string(RoleSupervisor)},
		})
		store.SetAssignments(orgID, siteUser, []authorization.Assignment{
			{OrgID: orgID, Subject: siteUser, RoleKey: string(RoleSupervisor), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteA.String()}},
		})
		store.SetAssignments(orgID, mixedUser, []authorization.Assignment{
			{OrgID: orgID, Subject: mixedUser, RoleKey: string(RoleSupervisor), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteA.String()}},
			{OrgID: orgID, Subject: mixedUser, RoleKey: string(RoleSupervisor), Scope: LocationScope(locA1.String())},
			{OrgID: orgID, Subject: mixedUser, RoleKey: string(RoleSupervisor), Scope: LocationScope(locB1.String())},
		})
		store.SetAssignments(orgID, locationUser, []authorization.Assignment{
			{OrgID: orgID, Subject: locationUser, RoleKey: string(RoleSupervisor), Scope: LocationScope(locA1.String())},
		})
		authz, err := NewAuthorizerWithScopes(store, lookup)
		if err != nil {
			t.Fatal(err)
		}

		// Org-wide user gets all=true for both site and location.
		for _, scopeType := range []string{string(ScopeSite), string(ScopeLocation)} {
			all, ids, err := authz.AllowedScopes(context.Background(), authorization.Principal{Subject: orgUser, OrgID: orgID}, PermInventoryWrite, scopeType)
			if err != nil || !all || len(ids) != 0 {
				t.Fatalf("orgUser AllowedScopes(%s) = (%v, %v, %v), want (true, nil, nil)", scopeType, all, ids, err)
			}
		}

		// Site A user gets [siteA] for site and [locA1, locA2] for location.
		all, siteIDs, err := authz.AllowedScopes(context.Background(), authorization.Principal{Subject: siteUser, OrgID: orgID}, PermInventoryWrite, string(ScopeSite))
		if err != nil || all || !slices.Equal(siteIDs, []string{siteA.String()}) {
			t.Fatalf("siteUser AllowedScopes(site) = (%v, %v, %v)", all, siteIDs, err)
		}
		all, locIDs, err := authz.AllowedScopes(context.Background(), authorization.Principal{Subject: siteUser, OrgID: orgID}, PermInventoryWrite, string(ScopeLocation))
		wantSiteALocs := []string{locA1.String(), locA2.String()}
		slices.Sort(wantSiteALocs)
		if err != nil || all || !slices.Equal(locIDs, wantSiteALocs) {
			t.Fatalf("siteUser AllowedScopes(location) = (%v, %v, %v), want (false, %v, nil)", all, locIDs, err, wantSiteALocs)
		}

		// Site A + direct locA1 + direct locB1 yields sorted deduplicated union.
		all, mixedLocs, err := authz.AllowedScopes(context.Background(), authorization.Principal{Subject: mixedUser, OrgID: orgID}, PermInventoryWrite, string(ScopeLocation))
		wantUnion := []string{locA1.String(), locA2.String(), locB1.String()}
		slices.Sort(wantUnion)
		if err != nil || all || !slices.Equal(mixedLocs, wantUnion) {
			t.Fatalf("mixedUser AllowedScopes(location) = (%v, %v, %v), want (false, %v, nil)", all, mixedLocs, err, wantUnion)
		}

		// Location-only user gets empty for site and [locA1] for location.
		all, locUserSites, err := authz.AllowedScopes(context.Background(), authorization.Principal{Subject: locationUser, OrgID: orgID}, PermInventoryWrite, string(ScopeSite))
		if err != nil || all || len(locUserSites) != 0 {
			t.Fatalf("locationUser AllowedScopes(site) = (%v, %v, %v), want (false, [], nil)", all, locUserSites, err)
		}
		all, locUserLocs, err := authz.AllowedScopes(context.Background(), authorization.Principal{Subject: locationUser, OrgID: orgID}, PermInventoryWrite, string(ScopeLocation))
		if err != nil || all || !slices.Equal(locUserLocs, []string{locA1.String()}) {
			t.Fatalf("locationUser AllowedScopes(location) = (%v, %v, %v)", all, locUserLocs, err)
		}
	})

	t.Run("canGrantWithScopes enforces site-to-location containment", func(t *testing.T) {
		catalog, err := NewCatalog()
		if err != nil {
			t.Fatal(err)
		}
		roles := SystemRoles()
		siteAGranter := []authorization.Assignment{
			{OrgID: orgID, Subject: "granter", RoleKey: string(RoleSupervisor), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteA.String()}},
		}
		locAGranter := []authorization.Assignment{
			{OrgID: orgID, Subject: "granter", RoleKey: string(RoleSupervisor), Scope: LocationScope(locA1.String())},
		}
		orgGranter := []authorization.Assignment{
			{OrgID: orgID, Subject: "granter", RoleKey: string(RoleSupervisor)},
		}

		cases := []struct {
			name    string
			granter []authorization.Assignment
			target  authorization.Assignment
			want    bool
		}{
			{
				name:    "site A granter can grant staff at location inside site A",
				granter: siteAGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff), Scope: LocationScope(locA1.String())},
				want:    true,
			},
			{
				name:    "site A granter cannot grant staff at location inside site B",
				granter: siteAGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff), Scope: LocationScope(locB1.String())},
				want:    false,
			},
			{
				name:    "site A granter can grant staff at site A",
				granter: siteAGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteA.String()}},
				want:    true,
			},
			{
				name:    "site A granter cannot grant staff at site B",
				granter: siteAGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteB.String()}},
				want:    false,
			},
			{
				name:    "site A granter cannot grant org-wide staff",
				granter: siteAGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff)},
				want:    false,
			},
			{
				name:    "location A1 granter cannot grant site A",
				granter: locAGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteA.String()}},
				want:    false,
			},
			{
				name:    "org granter can grant site and location",
				granter: orgGranter,
				target:  authorization.Assignment{OrgID: orgID, Subject: "target", RoleKey: string(RoleStaff), Scope: authorization.Scope{Type: string(ScopeSite), ID: siteB.String()}},
				want:    true,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				allowed, err := canGrantWithScopes(context.Background(), catalog, tc.granter, roles, tc.target, lookup)
				if err != nil {
					t.Fatalf("canGrantWithScopes() error = %v", err)
				}
				if allowed != tc.want {
					t.Fatalf("canGrantWithScopes() = %v, want %v", allowed, tc.want)
				}
			})
		}
	})

	t.Run("validateRoleScopeSupport rejects org-only permissions at site and location scope", func(t *testing.T) {
		roles := []RoleDefinition{
			{Key: string(RoleSupervisor), System: true, Permissions: []authorization.Permission{PermInventoryCatalogRead, PermInventoryBalanceRead, PermInventoryAdjust, PermInventoryWrite, PermMovementsReadAll}},
			{Key: string(RoleStaff), System: true, Permissions: []authorization.Permission{PermInventoryCatalogRead, PermInventoryWrite, PermMovementsReadOwn}},
			{Key: string(RoleAdmin), System: true, Permissions: adminRolePermissions},
			{Key: "org-only-custom", Permissions: []authorization.Permission{PermSystemManage}},
			{Key: "site-custom", Permissions: []authorization.Permission{PermStructureSitesRead, PermReportsRead}},
		}

		for _, scopeType := range []string{string(ScopeSite), string(ScopeLocation)} {
			if err := validateRoleScopeSupport(roles, string(RoleSupervisor), scopeType); err != nil {
				t.Fatalf("supervisor at %s unexpectedly rejected: %v", scopeType, err)
			}
			if err := validateRoleScopeSupport(roles, string(RoleStaff), scopeType); err != nil {
				t.Fatalf("staff at %s unexpectedly rejected: %v", scopeType, err)
			}
			for _, rejectedRole := range []string{string(RoleAdmin), "org-only-custom"} {
				err := validateRoleScopeSupport(roles, rejectedRole, scopeType)
				var failure *middleware.Failure
				if !errors.As(err, &failure) || failure.Code != apierr.InvalidScope {
					t.Fatalf("%s at %s err = %v, want InvalidScope failure", rejectedRole, scopeType, err)
				}
			}
		}

		// site-custom carries PermStructureSitesRead (org+site, not location).
		if err := validateRoleScopeSupport(roles, "site-custom", string(ScopeSite)); err != nil {
			t.Fatalf("site-custom at site rejected: %v", err)
		}
		err := validateRoleScopeSupport(roles, "site-custom", string(ScopeLocation))
		var failure *middleware.Failure
		if !errors.As(err, &failure) || failure.Code != apierr.InvalidScope {
			t.Fatalf("site-custom at location err = %v, want InvalidScope failure", err)
		}

		// Org-wide ("") allows org-only roles.
		if err := validateRoleScopeSupport(roles, "org-only-custom", ""); err != nil {
			t.Fatalf("org-only-custom at org rejected: %v", err)
		}
	})
}
