package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type capManifestPermissionDTO struct {
	Scope     string   `json:"scope"`
	Sites     []string `json:"sites,omitempty"`
	Locations []string `json:"locations,omitempty"`
	MaxAmount *int64   `json:"max_amount,omitempty"`
}

type capManifestDTO struct {
	OrgID       string                              `json:"org_id"`
	Version     string                              `json:"version"`
	Modules     []string                            `json:"modules"`
	Permissions map[string]capManifestPermissionDTO `json:"permissions"`
	Fields      map[string]string                   `json:"fields"`
}

type capModuleState struct {
	mu      sync.Mutex
	enabled map[uuid.UUID][]string
}

func (s *capModuleState) list(_ context.Context, orgID uuid.UUID) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	mods := s.enabled[orgID]
	out := make([]string, len(mods))
	copy(out, mods)
	return out, nil
}

func (s *capModuleState) set(orgID uuid.UUID, mods ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(mods))
	copy(out, mods)
	s.enabled[orgID] = out
}

type capHarness struct {
	app        *fiber.App
	db         *sql.DB
	store      *PostgresAccessStore
	authorizer authorization.Authorizer
	modules    *capModuleState
	key        *rsa.PrivateKey
	tokens     map[string]string
}

func newCapHarness(t *testing.T, withModules bool) capHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresAccessStore(db)
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("seed system roles: %v", err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"cap-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := NewAuthorizerWithScopes(NewPostgresAuthorizationStore(db), iamContainment{})
	if err != nil {
		t.Fatal(err)
	}

	modState := &capModuleState{enabled: map[uuid.UUID][]string{
		testutil.OrgID: {"inventory", "finance", "people", "sales"},
	}}
	var modLister ModuleLister
	var switchable []string
	if withModules {
		modLister = modState.list
		switchable = []string{"inventory", "finance", "people", "sales"}
	}

	repo := Repository{
		Store:             store,
		Modules:           modLister,
		SwitchableModules: switchable,
		Locations:         iamLocations{},
		Sites:             iamSites{},
		ScopeContainment:  iamContainment{},
		Evaluator:         evaluator,
	}
	authenticator := Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  repo,
		Authorizer:  authorizer,
		Evaluator:   evaluator,
		States:      NewPostgresAccessStates(db),
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	v1 := app.Group("/api/v1")
	AuthHandler{
		Authenticator: authenticator,
		Modules:       modLister,
	}.Register(v1)
	RegisterIAM(v1, authenticator, repo)

	return capHarness{
		app:        app,
		db:         db,
		store:      store,
		authorizer: authorizer,
		modules:    modState,
		key:        key,
		tokens:     make(map[string]string),
	}
}

func (h capHarness) sign(t *testing.T, subject string, org uuid.UUID) string {
	t.Helper()
	tok, err := orbittoken.SignAccessTokenWithOrg(h.key, "cap-key", subject, org.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	h.tokens[subject] = tok
	return tok
}

func (h capHarness) requestToken(t *testing.T, method, path, token string, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func (h capHarness) getCapabilities(t *testing.T, token string) (capManifestDTO, map[string]any, string) {
	t.Helper()
	resp := h.requestToken(t, http.MethodGet, "/api/v1/me/capabilities", token, nil)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/me/capabilities status = %d, want 200; body = %s", resp.StatusCode, string(raw))
	}
	var dto capManifestDTO
	if err := json.Unmarshal(raw, &dto); err != nil {
		t.Fatalf("decode manifest: %v; body = %s", err, string(raw))
	}
	var rawMap map[string]any
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		t.Fatalf("decode raw manifest: %v", err)
	}
	return dto, rawMap, resp.Header.Get("X-Capabilities-Version")
}

func expectedEffectivePermissions(t *testing.T, roleKey string) []string {
	t.Helper()
	catalog, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	impliesByKey := catalogImpliesMap(catalog)
	var base []authorization.Permission
	for _, r := range SystemRoles() {
		if r.Key == roleKey {
			base = r.Permissions
			break
		}
	}
	if base == nil {
		t.Fatalf("unknown system role %q", roleKey)
	}
	set := make(map[string]struct{})
	for _, raw := range base {
		p := CanonicalPermission(raw)
		if !catalog.Has(p) {
			continue
		}
		set[string(p)] = struct{}{}
		for _, imp := range impliesByKey[p] {
			if catalog.Has(imp) {
				set[string(imp)] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestCapabilityManifestPerDefaultRoleTemplate(t *testing.T) {
	h := newCapHarness(t, true)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteID := uuid.NewString()
	locID := uuid.NewString()

	type roleCase struct {
		name           string
		roleKey        string
		scopeType      string
		scopeID        string
		wantScope      string
		wantSites      []string
		wantLocations  []string
		wantMaxAmounts map[string]int64
	}
	cases := []roleCase{
		{name: "developer", roleKey: string(RoleDeveloper), wantScope: "org"},
		{name: "owner", roleKey: string(RoleOwner), wantScope: "org"},
		{name: "admin", roleKey: string(RoleAdmin), wantScope: "org"},
		{name: "accountant", roleKey: string(RoleAccountant), wantScope: "org"},
		{name: "site_manager", roleKey: string(RoleSiteManager), scopeType: "site", scopeID: siteID, wantScope: "sites", wantSites: []string{siteID}},
		{name: "cashier", roleKey: string(RoleCashier), scopeType: "site", scopeID: siteID, wantScope: "sites", wantSites: []string{siteID}, wantMaxAmounts: map[string]int64{string(PermFinanceEntriesWriteOwn): DefaultCashierMaxAmountMinorUnits}},
		{name: "supervisor_site", roleKey: string(RoleSupervisor), scopeType: "site", scopeID: siteID, wantScope: "sites", wantSites: []string{siteID}},
		{name: "supervisor_location", roleKey: string(RoleSupervisor), scopeType: "location", scopeID: locID, wantScope: "locations", wantLocations: []string{locID}},
		{name: "staff", roleKey: string(RoleStaff), scopeType: "location", scopeID: locID, wantScope: "locations", wantLocations: []string{locID}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			subject := "cap-" + tc.name
			if err := h.store.TouchSubject(ctx, subject); err != nil {
				t.Fatal(err)
			}
			if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
				Subject:      subject,
				Role:         tc.roleKey,
				ScopeType:    tc.scopeType,
				ScopeID:      tc.scopeID,
				ActorSubject: "fixture",
			}); err != nil {
				t.Fatalf("assign %s: %v", tc.name, err)
			}
			tok := h.sign(t, subject, testutil.OrgID)
			manifest, _, headerVer := h.getCapabilities(t, tok)

			if manifest.OrgID != testutil.OrgID.String() {
				t.Fatalf("org_id = %q, want %q", manifest.OrgID, testutil.OrgID.String())
			}
			if manifest.Version == "" {
				t.Fatal("version is empty")
			}
			if headerVer != manifest.Version {
				t.Fatalf("X-Capabilities-Version = %q, want %q", headerVer, manifest.Version)
			}
			wantModules := []string{"finance", "inventory", "people", "sales"}
			if !slices.Equal(manifest.Modules, wantModules) {
				t.Fatalf("modules = %v, want %v", manifest.Modules, wantModules)
			}
			wantFields := expectedFieldsForRole(tc.roleKey, wantModules)
			if !mapsEqual(manifest.Fields, wantFields) {
				t.Fatalf("fields mismatch for %s:\ngot:  %v\nwant: %v", tc.name, manifest.Fields, wantFields)
			}

			wantPerms := expectedEffectivePermissions(t, tc.roleKey)
			gotPerms := make([]string, 0, len(manifest.Permissions))
			for k := range manifest.Permissions {
				gotPerms = append(gotPerms, k)
			}
			sort.Strings(gotPerms)
			if !slices.Equal(gotPerms, wantPerms) {
				t.Fatalf("permissions keys mismatch for %s:\ngot:  %v\nwant: %v", tc.name, gotPerms, wantPerms)
			}

			for _, permKey := range wantPerms {
				capPerm := manifest.Permissions[permKey]
				if capPerm.Scope != tc.wantScope {
					t.Errorf("%s perm %s scope = %q, want %q", tc.name, permKey, capPerm.Scope, tc.wantScope)
				}
				if !slices.Equal(capPerm.Sites, tc.wantSites) {
					t.Errorf("%s perm %s sites = %v, want %v", tc.name, permKey, capPerm.Sites, tc.wantSites)
				}
				if !slices.Equal(capPerm.Locations, tc.wantLocations) {
					t.Errorf("%s perm %s locations = %v, want %v", tc.name, permKey, capPerm.Locations, tc.wantLocations)
				}
				if wantMax, hasMax := tc.wantMaxAmounts[permKey]; hasMax {
					if capPerm.MaxAmount == nil || *capPerm.MaxAmount != wantMax {
						t.Errorf("%s perm %s max_amount = %v, want %d", tc.name, permKey, capPerm.MaxAmount, wantMax)
					}
				} else if capPerm.MaxAmount != nil {
					t.Errorf("%s perm %s max_amount = %d, want nil", tc.name, permKey, *capPerm.MaxAmount)
				}
			}

			// Verify manifest matches the authorizer checks (single source of truth).
			principal := authorization.Principal{Subject: subject, OrgID: testutil.OrgID.String()}
			var scopes []authorization.Scope
			if tc.scopeType != "" {
				scopes = []authorization.Scope{{Type: tc.scopeType, ID: tc.scopeID}}
			}
			for _, spec := range RegisteredPermissions() {
				dec, err := h.authorizer.Check(ctx, principal, spec.Key, authorization.Resource{
					OrgID:  testutil.OrgID.String(),
					Scopes: scopes,
				})
				if err != nil {
					t.Fatal(err)
				}
				_, inManifest := manifest.Permissions[string(spec.Key)]
				if dec.Allowed != inManifest {
					t.Errorf("%s perm %s: authorizer.Check=%v, inManifest=%v", tc.name, spec.Key, dec.Allowed, inManifest)
				}
			}
		})
	}

	t.Run("pending member with no role gets empty permissions and empty fields", func(t *testing.T) {
		if err := h.store.TouchSubject(ctx, "cap-pending"); err != nil {
			t.Fatal(err)
		}
		tok := h.sign(t, "cap-pending", testutil.OrgID)
		manifest, rawMap, headerVer := h.getCapabilities(t, tok)
		if manifest.OrgID != testutil.OrgID.String() || manifest.Version == "" || headerVer != manifest.Version {
			t.Fatalf("unexpected pending manifest header/meta: %+v header=%q", manifest, headerVer)
		}
		if permsRaw, ok := rawMap["permissions"].(map[string]any); !ok || len(permsRaw) != 0 {
			t.Fatalf("pending permissions = %#v, want {}", rawMap["permissions"])
		}
		if fieldsRaw, ok := rawMap["fields"].(map[string]any); !ok || len(fieldsRaw) != 0 {
			t.Fatalf("pending fields = %#v, want {}", rawMap["fields"])
		}
	})
}

func TestCapabilitiesVersionChangesForAffectedMembersOnlyAndHeaderPresent(t *testing.T) {
	h := newCapHarness(t, true)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteA := uuid.NewString()

	for _, sub := range []string{"cap-owner", "cap-alice", "cap-bob", "cap-carol"} {
		if err := h.store.TouchSubject(ctx, sub); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "cap-owner", Role: string(RoleOwner), ActorSubject: "fixture",
	}); err != nil {
		t.Fatal(err)
	}
	aliceAssign, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "cap-alice", Role: string(RoleCashier), ScopeType: "site", ScopeID: siteA, ActorSubject: "fixture",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "cap-bob", Role: string(RoleStaff), ScopeType: "location", ScopeID: uuid.NewString(), ActorSubject: "fixture",
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.store.CreateRoleDefinition(ctx, RoleDefinition{
		Key:         "custom-reader",
		Name:        "Custom Reader",
		Permissions: []authorization.Permission{PermInventoryCatalogRead},
	}, "cap-owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "cap-carol", Role: "custom-reader", ActorSubject: "fixture",
	}); err != nil {
		t.Fatal(err)
	}

	ownerTok := h.sign(t, "cap-owner", testutil.OrgID)
	aliceTok := h.sign(t, "cap-alice", testutil.OrgID)
	bobTok := h.sign(t, "cap-bob", testutil.OrgID)
	carolTok := h.sign(t, "cap-carol", testutil.OrgID)

	aliceInit, _, aliceHdrInit := h.getCapabilities(t, aliceTok)
	bobInit, _, bobHdrInit := h.getCapabilities(t, bobTok)
	carolInit, _, carolHdrInit := h.getCapabilities(t, carolTok)
	if aliceHdrInit != aliceInit.Version || bobHdrInit != bobInit.Version || carolHdrInit != carolInit.Version {
		t.Fatalf("header/manifest mismatch: alice=%q/%q bob=%q/%q carol=%q/%q",
			aliceHdrInit, aliceInit.Version, bobHdrInit, bobInit.Version, carolHdrInit, carolInit.Version)
	}

	// 1. Authenticated responses carry X-Capabilities-Version (200 session, 200 IAM, 403 forbidden, not 401).
	sessResp := h.requestToken(t, http.MethodGet, "/api/v1/auth/session", aliceTok, nil)
	_ = sessResp.Body.Close()
	if sessResp.StatusCode != http.StatusOK {
		t.Fatalf("session status = %d", sessResp.StatusCode)
	}
	if got := sessResp.Header.Get("X-Capabilities-Version"); got != aliceInit.Version {
		t.Fatalf("session X-Capabilities-Version = %q, want %q", got, aliceInit.Version)
	}

	iamResp := h.requestToken(t, http.MethodGet, "/api/v1/iam/roles", ownerTok, nil)
	_ = iamResp.Body.Close()
	if iamResp.StatusCode != http.StatusOK {
		t.Fatalf("iam roles status = %d", iamResp.StatusCode)
	}
	ownerInit, _, _ := h.getCapabilities(t, ownerTok)
	if got := iamResp.Header.Get("X-Capabilities-Version"); got != ownerInit.Version {
		t.Fatalf("iam roles X-Capabilities-Version = %q, want %q", got, ownerInit.Version)
	}

	forbidResp := h.requestToken(t, http.MethodGet, "/api/v1/iam/roles", bobTok, nil)
	_ = forbidResp.Body.Close()
	if forbidResp.StatusCode != http.StatusForbidden {
		t.Fatalf("bob iam roles status = %d, want 403", forbidResp.StatusCode)
	}
	if got := forbidResp.Header.Get("X-Capabilities-Version"); got != bobInit.Version {
		t.Fatalf("403 X-Capabilities-Version = %q, want %q", got, bobInit.Version)
	}

	unauthResp := h.requestToken(t, http.MethodGet, "/api/v1/me/capabilities", "", nil)
	_ = unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d, want 401", unauthResp.StatusCode)
	}
	if got := unauthResp.Header.Get("X-Capabilities-Version"); got != "" {
		t.Fatalf("unauthenticated response unexpectedly had X-Capabilities-Version=%q", got)
	}

	// 2. Updating Alice's assignment limit bumps Alice's version and NOT Bob's or Carol's.
	patchResp := h.requestToken(t, http.MethodPatch, "/api/v1/iam/assignments/"+aliceAssign.ID.String(), ownerTok, map[string]any{
		"max_amount_minor_units": 250_000_000,
		"reason":                 "update cashier limit",
	})
	_ = patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("patch alice assignment status = %d", patchResp.StatusCode)
	}
	aliceAfterLimit, _, aliceHdrAfterLimit := h.getCapabilities(t, aliceTok)
	bobAfterLimit, _, bobHdrAfterLimit := h.getCapabilities(t, bobTok)
	carolAfterLimit, _, _ := h.getCapabilities(t, carolTok)
	if aliceAfterLimit.Version == aliceInit.Version || aliceHdrAfterLimit != aliceAfterLimit.Version {
		t.Fatalf("alice version did not bump on assignment update: before=%q after=%q hdr=%q",
			aliceInit.Version, aliceAfterLimit.Version, aliceHdrAfterLimit)
	}
	if got := aliceAfterLimit.Permissions[string(PermFinanceEntriesWriteOwn)].MaxAmount; got == nil || *got != 250_000_000 {
		t.Fatalf("alice updated max_amount = %v, want 250000000", got)
	}
	if bobAfterLimit.Version != bobInit.Version || bobHdrAfterLimit != bobInit.Version {
		t.Fatalf("bob version changed unexpectedly: before=%q after=%q", bobInit.Version, bobAfterLimit.Version)
	}
	if carolAfterLimit.Version != carolInit.Version {
		t.Fatalf("carol version changed unexpectedly: before=%q after=%q", carolInit.Version, carolAfterLimit.Version)
	}

	// 3. Updating custom role "custom-reader" bumps Carol's version and NOT Alice's or Bob's.
	rolePatchResp := h.requestToken(t, http.MethodPatch, "/api/v1/iam/roles/custom-reader", ownerTok, map[string]any{
		"permissions": []string{string(PermInventoryCatalogRead), string(PermInventoryBalanceRead)},
	})
	_ = rolePatchResp.Body.Close()
	if rolePatchResp.StatusCode != http.StatusOK {
		t.Fatalf("patch custom role status = %d", rolePatchResp.StatusCode)
	}
	carolAfterRole, _, _ := h.getCapabilities(t, carolTok)
	aliceAfterRole, _, _ := h.getCapabilities(t, aliceTok)
	bobAfterRole, _, _ := h.getCapabilities(t, bobTok)
	if carolAfterRole.Version == carolInit.Version {
		t.Fatalf("carol version did not bump after custom role change: %q", carolAfterRole.Version)
	}
	if aliceAfterRole.Version != aliceAfterLimit.Version || bobAfterRole.Version != bobInit.Version {
		t.Fatalf("non-holder version changed after role update: alice=%q/%q bob=%q/%q",
			aliceAfterLimit.Version, aliceAfterRole.Version, bobInit.Version, bobAfterRole.Version)
	}

	// 4. Changing org modules bumps version and updates modules & permissions.
	h.modules.set(testutil.OrgID, "inventory", "people", "sales")
	aliceAfterMod, _, aliceHdrAfterMod := h.getCapabilities(t, aliceTok)
	if aliceAfterMod.Version == aliceAfterRole.Version || aliceHdrAfterMod != aliceAfterMod.Version {
		t.Fatalf("alice version did not bump on module disable: before=%q after=%q", aliceAfterRole.Version, aliceAfterMod.Version)
	}
	if slices.Contains(aliceAfterMod.Modules, "finance") {
		t.Fatalf("modules still contains disabled finance: %v", aliceAfterMod.Modules)
	}
	if _, ok := aliceAfterMod.Permissions[string(PermFinanceEntriesWriteOwn)]; ok {
		t.Fatal("disabled finance permission still present in manifest")
	}
	if _, ok := aliceAfterMod.Permissions[string(PermStructureSitesRead)]; !ok {
		t.Fatal("core structure.sites.read missing when finance is disabled")
	}

	// 5. Granting and revoking an assignment via IAM HTTP API bumps only the target member's version.
	bobBeforeGrant, _, _ := h.getCapabilities(t, bobTok)
	siteB := uuid.NewString()
	grantResp := h.requestToken(t, http.MethodPost, "/api/v1/iam/assignments", ownerTok, map[string]any{
		"subject": "cap-alice",
		"role":    string(RoleCashier),
		"scope":   map[string]string{"type": "site", "id": siteB},
		"reason":  "add siteB cashier",
	})
	grantRaw, _ := io.ReadAll(grantResp.Body)
	_ = grantResp.Body.Close()
	if grantResp.StatusCode != http.StatusCreated {
		t.Fatalf("grant alice siteB status = %d; body = %s", grantResp.StatusCode, string(grantRaw))
	}
	var granted struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(grantRaw, &granted); err != nil {
		t.Fatal(err)
	}
	aliceAfterGrant, _, aliceHdrAfterGrant := h.getCapabilities(t, aliceTok)
	bobAfterGrant, _, _ := h.getCapabilities(t, bobTok)
	if aliceAfterGrant.Version == aliceAfterMod.Version || aliceHdrAfterGrant != aliceAfterGrant.Version {
		t.Fatalf("alice version did not bump on grant: before=%q after=%q hdr=%q",
			aliceAfterMod.Version, aliceAfterGrant.Version, aliceHdrAfterGrant)
	}
	if bobAfterGrant.Version != bobBeforeGrant.Version {
		t.Fatalf("bob version changed on alice grant: before=%q after=%q", bobBeforeGrant.Version, bobAfterGrant.Version)
	}

	delResp := h.requestToken(t, http.MethodDelete, "/api/v1/iam/assignments/"+granted.ID+"?reason=cleanup", ownerTok, nil)
	_ = delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke alice siteB status = %d, want 204", delResp.StatusCode)
	}
	aliceAfterRevoke, _, aliceHdrAfterRevoke := h.getCapabilities(t, aliceTok)
	bobAfterRevoke, _, _ := h.getCapabilities(t, bobTok)
	if aliceAfterRevoke.Version != aliceAfterMod.Version || aliceHdrAfterRevoke != aliceAfterMod.Version {
		t.Fatalf("alice version after revoke = %q (hdr=%q), want restored %q",
			aliceAfterRevoke.Version, aliceHdrAfterRevoke, aliceAfterMod.Version)
	}
	if bobAfterRevoke.Version != bobAfterGrant.Version {
		t.Fatalf("bob version changed on alice revoke: before=%q after=%q", bobAfterGrant.Version, bobAfterRevoke.Version)
	}

	// 6. Expired assignments stop applying and bump version; suspended members get 403.
	future := time.Now().UTC().Add(time.Hour)
	expEntry, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject:      "cap-bob",
		Role:         string(RoleAccountant),
		ExpiresAt:    &future,
		ActorSubject: "fixture",
	})
	if err != nil {
		t.Fatal(err)
	}
	bobWithTemp, _, _ := h.getCapabilities(t, bobTok)
	if bobWithTemp.Version == bobAfterRevoke.Version {
		t.Fatalf("bob version did not bump with temporary accountant grant")
	}
	if _, ok := bobWithTemp.Permissions[string(PermReportsRead)]; !ok {
		t.Fatal("expected temporary accountant reports.read permission")
	}
	if _, err := h.db.ExecContext(ctx, `UPDATE identity.role_assignments SET expires_at = now() - interval '1 minute' WHERE id = $1`, expEntry.ID); err != nil {
		t.Fatal(err)
	}
	bobExpired, _, _ := h.getCapabilities(t, bobTok)
	if bobExpired.Version != bobAfterRevoke.Version {
		t.Fatalf("bob version after expiry = %q, want %q", bobExpired.Version, bobAfterRevoke.Version)
	}
	if _, ok := bobExpired.Permissions[string(PermReportsRead)]; ok {
		t.Fatal("expired accountant permission still present in manifest")
	}

	if !writeMembershipInOrg(t, h.db, testutil.OrgID, "cap-bob", MembershipSuspended, time.Now().UTC()) {
		t.Fatal("failed to suspend cap-bob")
	}
	suspResp := h.requestToken(t, http.MethodGet, "/api/v1/me/capabilities", bobTok, nil)
	_ = suspResp.Body.Close()
	if suspResp.StatusCode != http.StatusForbidden {
		t.Fatalf("suspended member capabilities status = %d, want 403", suspResp.StatusCode)
	}
}

type capContainmentMap struct {
	locToSite map[uuid.UUID]uuid.UUID
}

func (m capContainmentMap) LocationSite(_ context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	siteID, ok := m.locToSite[locationID]
	return siteID, ok, nil
}

func (m capContainmentMap) LocationsBySite(_ context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for locID, sID := range m.locToSite {
		if sID == siteID {
			out = append(out, locID)
		}
	}
	return out, nil
}

func TestCapabilityManifestCollapsesContainedLocationsIntoSites(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	siteA := uuid.New()
	locInside := uuid.New()
	locOutside := uuid.New()
	containment := capContainmentMap{
		locToSite: map[uuid.UUID]uuid.UUID{
			locInside:  siteA,
			locOutside: uuid.New(),
		},
	}
	authorizer, err := NewAuthorizerWithScopes(NewPostgresAuthorizationStore(db), containment)
	if err != nil {
		t.Fatal(err)
	}
	resolver := authorizer.(CapabilitiesResolver)
	store := NewPostgresAccessStore(db)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := store.TouchSubject(ctx, "cap-contain"); err != nil {
		t.Fatal(err)
	}
	for _, assign := range []CreateRoleAssignmentInput{
		{Subject: "cap-contain", Role: string(RoleSupervisor), ScopeType: "site", ScopeID: siteA.String(), ActorSubject: "fixture"},
		{Subject: "cap-contain", Role: string(RoleStaff), ScopeType: "location", ScopeID: locInside.String(), ActorSubject: "fixture"},
		{Subject: "cap-contain", Role: string(RoleStaff), ScopeType: "location", ScopeID: locOutside.String(), ActorSubject: "fixture"},
	} {
		if _, err := store.CreateRoleAssignmentEntry(ctx, assign); err != nil {
			t.Fatal(err)
		}
	}

	manifest, err := resolver.CapabilityManifest(
		ctx,
		authorization.Principal{Subject: "cap-contain", OrgID: testutil.OrgID.String()},
		[]string{"inventory"},
		[]string{"inventory"},
	)
	if err != nil {
		t.Fatal(err)
	}
	writeCap, ok := manifest.Permissions[string(PermInventoryWrite)]
	if !ok {
		t.Fatal("missing inventory.write permission")
	}
	if writeCap.Scope != "sites" {
		t.Fatalf("inventory.write scope = %q, want sites", writeCap.Scope)
	}
	if !slices.Equal(writeCap.Sites, []string{siteA.String()}) {
		t.Fatalf("inventory.write sites = %v, want [%s]", writeCap.Sites, siteA.String())
	}
	if !slices.Equal(writeCap.Locations, []string{locOutside.String()}) {
		t.Fatalf("inventory.write locations = %v, want [%s] (covered locInside should be collapsed)", writeCap.Locations, locOutside.String())
	}
}

func expectedFieldsForRole(roleKey string, modules []string) map[string]string {
	hasMod := func(name string) bool {
		return slices.Contains(modules, name)
	}
	var rolePerms []authorization.Permission
	for _, r := range SystemRoles() {
		if r.Key == roleKey {
			rolePerms = r.Permissions
			break
		}
	}
	hasPerm := func(p authorization.Permission) bool {
		return slices.Contains(rolePerms, p)
	}
	// Resolve implied permissions via catalog (e.g. people.manage -> people.payroll.read).
	if hasPerm(PermPeopleManage) {
		rolePerms = append(rolePerms, PermPeoplePayrollRead)
	}

	out := make(map[string]string)
	if hasMod("inventory") {
		state := "hidden"
		if hasPerm(PermInventoryCostRead) {
			if hasPerm(PermInventoryCatalogManage) {
				state = "editable"
			} else {
				state = "read_only"
			}
		}
		out["inventory.items.cost"] = state
		out["inventory.supplier_prices"] = state
	}
	// parties is core (always enabled)
	ncState := "hidden"
	if hasPerm(PermPartiesRead) {
		switch {
		case !hasPerm(PermPartiesSensitiveRead):
			ncState = "masked"
		case hasPerm(PermPartiesWrite):
			ncState = "editable"
		default:
			ncState = "read_only"
		}
	}
	out["parties.national_code"] = ncState

	payState := "hidden"
	if hasPerm(PermPartiesRead) || hasPerm(PermFinanceAccountsRead) {
		switch {
		case !hasPerm(PermPartiesSensitiveRead):
			payState = "masked"
		case hasPerm(PermPartiesPaymentDetailsManage) || hasPerm(PermFinanceAccountsManage):
			payState = "editable"
		default:
			payState = "read_only"
		}
	}
	out["parties.card_number"] = payState
	out["parties.iban"] = payState

	if hasMod("people") {
		state := "hidden"
		if hasPerm(PermPeoplePayrollRead) {
			if hasPerm(PermPeopleManage) {
				state = "editable"
			} else {
				state = "read_only"
			}
		}
		out["people.payroll"] = state
	}
	if hasMod("finance") {
		state := "hidden"
		if hasPerm(PermPeoplePayrollRead) && (hasPerm(PermFinanceEntriesRead) || hasPerm(PermFinanceEntriesReadOwn)) {
			if hasPerm(PermFinanceEntriesWrite) {
				state = "editable"
			} else {
				state = "read_only"
			}
		}
		out["finance.payroll_entries"] = state
	}
	if hasMod("assets") {
		state := "hidden"
		if hasPerm(authorization.Permission("assets.cost.read")) {
			if hasPerm(authorization.Permission("assets.write")) {
				state = "editable"
			} else {
				state = "read_only"
			}
		}
		out["assets.cost"] = state
	}
	return out
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestCapabilityManifestFieldsModuleGatingAndVersionBump(t *testing.T) {
	h := newCapHarness(t, true)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := h.store.TouchSubject(ctx, "cap-mod-admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject: "cap-mod-admin", Role: string(RoleAdmin), ActorSubject: "fixture",
	}); err != nil {
		t.Fatal(err)
	}
	tok := h.sign(t, "cap-mod-admin", testutil.OrgID)

	h.modules.set(testutil.OrgID, "finance", "sales")
	manifest, _, _ := h.getCapabilities(t, tok)
	if _, ok := manifest.Fields["inventory.items.cost"]; ok {
		t.Fatalf("inventory.items.cost present when inventory disabled: %v", manifest.Fields)
	}
	if _, ok := manifest.Fields["people.payroll"]; ok {
		t.Fatalf("people.payroll present when people disabled: %v", manifest.Fields)
	}
	if manifest.Fields["finance.payroll_entries"] != "hidden" {
		t.Fatalf("finance.payroll_entries = %q, want hidden when people module disabled", manifest.Fields["finance.payroll_entries"])
	}
	if manifest.Fields["parties.national_code"] != "editable" {
		t.Fatalf("parties.national_code = %q, want editable", manifest.Fields["parties.national_code"])
	}

	// Verify resolveFieldCapabilities handles assets module when M5 is enabled.
	enabledWithAssets, switchableWithAssets := buildModuleSets(
		[]string{"finance", "inventory", "people", "assets"},
		[]string{"finance", "inventory", "people", "assets"},
	)
	fieldsWithAssets := resolveFieldCapabilities(map[string]PermissionCapability{
		"assets.cost.read": {Scope: "org"},
	}, enabledWithAssets, switchableWithAssets)
	if fieldsWithAssets["assets.cost"] != "read_only" {
		t.Fatalf("assets.cost = %q, want read_only", fieldsWithAssets["assets.cost"])
	}
}
