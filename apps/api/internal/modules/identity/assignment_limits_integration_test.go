package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestAssignmentExpiryWithFixedClockAndExpiryJob(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	if err := h.store.TouchSubject(ctx, "temp-worker"); err != nil {
		t.Fatal(err)
	}

	baseTime := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	expiresAt := baseTime.Add(1 * time.Hour)
	clock := baseTime

	authzStore := NewPostgresAuthorizationStore(h.db)
	authzStore.Now = func() time.Time { return clock }
	authorizer, err := NewAuthorizerWithScopes(authzStore, iamContainment{})
	if err != nil {
		t.Fatal(err)
	}

	created, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject:      "temp-worker",
		Role:         string(RoleCashier),
		ExpiresAt:    &expiresAt,
		ActorSubject: "iam-admin",
	})
	if err != nil {
		t.Fatalf("CreateRoleAssignmentEntry: %v", err)
	}
	if created.ExpiresAt == nil || !created.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("created.ExpiresAt = %v, want %v", created.ExpiresAt, expiresAt)
	}

	principal := authorization.Principal{Subject: "temp-worker", OrgID: testutil.OrgID.String()}
	resource := authorization.Resource{OrgID: testutil.OrgID.String()}

	// Before expiry: allowed.
	dec, err := authorizer.Check(ctx, principal, PermFinanceEntriesWriteOwn, resource)
	if err != nil || !dec.Allowed {
		t.Fatalf("Check before expiry = %+v, err=%v; want allowed", dec, err)
	}

	// Just before expiry: still allowed.
	clock = expiresAt.Add(-time.Second)
	dec, err = authorizer.Check(ctx, principal, PermFinanceEntriesWriteOwn, resource)
	if err != nil || !dec.Allowed {
		t.Fatalf("Check 1s before expiry = %+v, err=%v; want allowed", dec, err)
	}

	// Exactly at expires_at (clock >= expires_at): denied immediately.
	clock = expiresAt
	dec, err = authorizer.Check(ctx, principal, PermFinanceEntriesWriteOwn, resource)
	if err != nil || dec.Allowed {
		t.Fatalf("Check at expires_at = %+v, err=%v; want denied", dec, err)
	}

	// Daily expiry job writes exactly one assignment.expired audit row and is idempotent.
	count, err := h.store.ExpireAssignments(context.Background(), expiresAt)
	if err != nil {
		t.Fatalf("ExpireAssignments #1: %v", err)
	}
	if count != 1 {
		t.Fatalf("ExpireAssignments #1 count = %d, want 1", count)
	}
	rows := auditRows(t, h, AuditActionAssignmentExpired, created.ID.String())
	if len(rows) != 1 {
		t.Fatalf("assignment.expired audit rows = %d, want 1", len(rows))
	}
	if rows[0].actorSubject != AuditActorSystemExpiry {
		t.Fatalf("audit actor = %q, want %q", rows[0].actorSubject, AuditActorSystemExpiry)
	}

	// Re-run at later time: idempotent, 0 new rows.
	count2, err := h.store.ExpireAssignments(context.Background(), expiresAt.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("ExpireAssignments #2: %v", err)
	}
	if count2 != 0 {
		t.Fatalf("ExpireAssignments #2 count = %d, want 0", count2)
	}
	rows2 := auditRows(t, h, AuditActionAssignmentExpired, created.ID.String())
	if len(rows2) != 1 {
		t.Fatalf("assignment.expired audit rows after re-run = %d, want 1", len(rows2))
	}

	// Runner RunOnce expires newly expired grants.
	expiresAt2 := expiresAt.Add(2 * time.Hour)
	if err := h.store.TouchSubject(ctx, "temp-worker-2"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CreateRoleAssignmentEntry(ctx, CreateRoleAssignmentInput{
		Subject:      "temp-worker-2",
		Role:         string(RoleStaff),
		ExpiresAt:    &expiresAt2,
		ActorSubject: "iam-admin",
	}); err != nil {
		t.Fatal(err)
	}
	runner := NewExpiryRunner(h.store, 24*time.Hour, nil)
	runner.now = func() time.Time { return expiresAt2.Add(time.Minute) }
	runCount, err := runner.RunOnce(context.Background())
	if err != nil || runCount != 1 {
		t.Fatalf("ExpiryRunner.RunOnce = (%d, %v), want (1, nil)", runCount, err)
	}
}

func TestAssignmentLimitsDefaultsClearAndCombination(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteID := uuid.New().String()

	// 1. Permission catalog marks SupportsAmountLimit on the 3 money-moving permissions.
	permResp := h.request(t, http.MethodGet, "/api/v1/iam/permissions", "iam-admin", nil)
	iamStatus(t, permResp, http.StatusOK)
	groups := iamDecode[[]IAMPermissionGroup](t, permResp)
	supportMap := make(map[string]bool)
	for _, g := range groups {
		for _, p := range g.Permissions {
			if p.SupportsAmountLimit {
				supportMap[p.Key] = true
			}
		}
	}
	for _, wantKey := range []string{
		string(PermFinanceEntriesWrite),
		string(PermFinanceEntriesWriteOwn),
		string(PermFinancePaymentsRecord),
	} {
		if !supportMap[wantKey] {
			t.Fatalf("permission %s missing supports_amount_limit=true", wantKey)
		}
	}
	if len(supportMap) != 3 {
		t.Fatalf("supports_amount_limit permissions = %v, want exactly 3", supportMap)
	}

	// 2. Cashier inherits the organization default (100000000 by seed) when
	// max_amount_minor_units is omitted. The explicit value stays absent.
	h.tokens["cashier-def"] = h.token(t, "cashier-def", testutil.OrgID)
	resp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", map[string]any{
		"subject": "cashier-def",
		"role":    "cashier",
		"scope":   map[string]any{"type": "site", "id": siteID},
		"reason":  "cashier test",
	})
	iamStatus(t, resp, http.StatusCreated)
	defAssign := iamDecode[IAMAssignment](t, resp)
	if defAssign.MaxAmountSource != "org_default" || defAssign.MaxAmountMinorUnits != nil {
		t.Fatalf("cashier default source = %q explicit = %v, want org_default without explicit value", defAssign.MaxAmountSource, defAssign.MaxAmountMinorUnits)
	}
	if defAssign.EffectiveMaxAmountMinorUnits == nil || *defAssign.EffectiveMaxAmountMinorUnits != 100_000_000 {
		t.Fatalf("cashier default effective = %v, want 100000000", defAssign.EffectiveMaxAmountMinorUnits)
	}

	// 3. Explicit null at create makes cashier unlimited.
	resp = h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", map[string]any{
		"subject":                "cashier-unlim",
		"role":                   "cashier",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"max_amount_minor_units": nil,
		"reason":                 "cashier test",
	})
	iamStatus(t, resp, http.StatusCreated)
	unlimAssign := iamDecode[IAMAssignment](t, resp)
	if unlimAssign.MaxAmountMinorUnits != nil {
		t.Fatalf("cashier explicit null max_amount_minor_units = %v, want nil", *unlimAssign.MaxAmountMinorUnits)
	}

	// 4. PATCH /api/v1/iam/assignments/:id updates and clears limit & expiry.
	exp := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	patchResp := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+defAssign.ID, "iam-admin", map[string]any{
		"expires_at":             exp.Format(time.RFC3339),
		"max_amount_minor_units": 250_000_000,
		"reason":                 "cashier test",
	})
	iamStatus(t, patchResp, http.StatusOK)
	patched := iamDecode[IAMAssignment](t, patchResp)
	if patched.MaxAmountMinorUnits == nil || *patched.MaxAmountMinorUnits != 250_000_000 {
		t.Fatalf("patched max_amount_minor_units = %v, want 250000000", patched.MaxAmountMinorUnits)
	}
	if patched.ExpiresAt == nil || !patched.ExpiresAt.Equal(exp) {
		t.Fatalf("patched expires_at = %v, want %v", patched.ExpiresAt, exp)
	}

	// Clear both via PATCH with explicit nulls.
	clearResp := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+defAssign.ID, "iam-admin", map[string]any{
		"expires_at":             nil,
		"max_amount_minor_units": nil,
		"reason":                 "cashier test",
	})
	iamStatus(t, clearResp, http.StatusOK)
	cleared := iamDecode[IAMAssignment](t, clearResp)
	if cleared.MaxAmountMinorUnits != nil || cleared.ExpiresAt != nil {
		t.Fatalf("cleared assignment = %+v, want nil limit and expiry", cleared)
	}
	if len(auditRows(t, h, AuditActionAssignmentUpdated, defAssign.ID)) != 2 {
		t.Fatalf("expected 2 assignment.updated audit rows")
	}

	// 5. Combination: user holding limited + unlimited on same scope is unlimited; two limited take max.
	createRoleResp := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-admin", roleInput{
		Key:         "writer_custom",
		Name:        "Writer Custom",
		Permissions: []string{string(PermFinanceEntriesWriteOwn)},
	})
	iamStatus(t, createRoleResp, http.StatusCreated)
	_ = createRoleResp.Body.Close()

	// Combo user: cashier (50M) + writer_custom (120M) -> max is 120M.
	resp = h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", map[string]any{
		"subject":                "combo-user",
		"role":                   "cashier",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"max_amount_minor_units": 50_000_000,
		"reason":                 "cashier test",
	})
	iamStatus(t, resp, http.StatusCreated)
	_ = resp.Body.Close()
	resp = h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", map[string]any{
		"subject":                "combo-user",
		"role":                   "writer_custom",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"max_amount_minor_units": 120_000_000,
	})
	iamStatus(t, resp, http.StatusCreated)
	writerAssign := iamDecode[IAMAssignment](t, resp)

	authorizer, err := NewAuthorizerWithScopes(NewPostgresAuthorizationStore(h.db), iamContainment{})
	if err != nil {
		t.Fatal(err)
	}
	resolver := authorizer.(AmountLimitResolver)
	principal := authorization.Principal{Subject: "combo-user", OrgID: testutil.OrgID.String()}
	resource := authorization.Resource{OrgID: testutil.OrgID.String(), Scopes: []authorization.Scope{SiteScope(siteID)}}

	allowed, unlimited, limit, err := resolver.ResolveMaxAmountLimit(ctx, principal, PermFinanceEntriesWriteOwn, resource)
	if err != nil || !allowed || unlimited || limit == nil || limit.Int64() != 120_000_000 {
		t.Fatalf("combo finite limit = (allowed=%v, unlimited=%v, limit=%v, err=%v), want 120000000", allowed, unlimited, limit, err)
	}

	// Clear limit on writer_custom -> user now holds 50M + unlimited -> unlimited.
	clearWriter := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+writerAssign.ID, "iam-admin", map[string]any{
		"max_amount_minor_units": nil,
	})
	iamStatus(t, clearWriter, http.StatusOK)
	_ = clearWriter.Body.Close()

	allowed, unlimited, limit, err = resolver.ResolveMaxAmountLimit(ctx, principal, PermFinanceEntriesWriteOwn, resource)
	if err != nil || !allowed || !unlimited || limit != nil {
		t.Fatalf("combo with unlimited = (allowed=%v, unlimited=%v, limit=%v, err=%v), want unlimited", allowed, unlimited, limit, err)
	}
}

func TestAssignmentLimitsDelegationCanGrant(t *testing.T) {
	h := newIAMHarness(t)
	siteID := uuid.New().String()
	baseTime := time.Now().UTC().Truncate(time.Second)
	granterExp := baseTime.Add(24 * time.Hour)

	// Create delegator role with iam.assignments.manage + finance.entries.* + structure.sites.read + sales.day_close.*.
	// The cashier template holds parties.names.read, so the delegator must hold it to grant cashier.
	resp := h.request(t, http.MethodPost, "/api/v1/iam/roles", "iam-developer", roleInput{
		Key:         "branch_delegator",
		Name:        "Branch Delegator",
		Permissions: []string{string(PermIAMAssignmentsManage), string(PermFinanceEntriesRead), string(PermFinanceEntriesWrite), string(PermStructureSitesRead), string(PermSalesDayCloseRead), string(PermSalesDayCloseWrite), string(PermSalesDayCloseFinalize), string(PermPartiesNamesRead)},
		Reason:      "create delegator role for test",
	})
	iamStatus(t, resp, http.StatusCreated)
	_ = resp.Body.Close()

	// Grant branch_delegator org-wide with limit 50,000,000 and expiry granterExp.
	resp = h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-developer", map[string]any{
		"subject":                "limited-delegator",
		"role":                   "branch_delegator",
		"expires_at":             granterExp.Format(time.RFC3339),
		"max_amount_minor_units": 50_000_000,
		"reason":                 "assign delegator for test",
	})
	iamStatus(t, resp, http.StatusCreated)
	_ = resp.Body.Close()
	h.tokens["limited-delegator"] = h.token(t, "limited-delegator", testutil.OrgID)

	// 1. Grant cashier with limit 50M and expiry <= granterExp -> allowed (201).
	okResp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "limited-delegator", map[string]any{
		"subject":                "sub-cashier-1",
		"role":                   "cashier",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"expires_at":             granterExp.Format(time.RFC3339),
		"max_amount_minor_units": 50_000_000,
		"reason":                 "delegation test",
	})
	iamStatus(t, okResp, http.StatusCreated)
	subAssign := iamDecode[IAMAssignment](t, okResp)

	// 2. Grant cashier with default limit (100M > 50M) -> 403 role_escalation.
	defResp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "limited-delegator", map[string]any{
		"subject":    "sub-cashier-2",
		"role":       "cashier",
		"scope":      map[string]any{"type": "site", "id": siteID},
		"expires_at": granterExp.Format(time.RFC3339),
		"reason":     "delegation test",
	})
	iamCodeError(t, defResp, http.StatusForbidden, string(apierr.RoleEscalation))

	// 3. Grant cashier with unlimited (explicit null) -> 403 role_escalation.
	unlimResp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "limited-delegator", map[string]any{
		"subject":                "sub-cashier-2",
		"role":                   "cashier",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"expires_at":             granterExp.Format(time.RFC3339),
		"max_amount_minor_units": nil,
		"reason":                 "delegation test",
	})
	iamCodeError(t, unlimResp, http.StatusForbidden, string(apierr.RoleEscalation))

	// 4. Grant cashier with no expiry (omitted) -> 403 role_escalation.
	noExpResp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "limited-delegator", map[string]any{
		"subject":                "sub-cashier-2",
		"role":                   "cashier",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"max_amount_minor_units": 40_000_000,
		"reason":                 "delegation test",
	})
	iamCodeError(t, noExpResp, http.StatusForbidden, string(apierr.RoleEscalation))

	// 5. Grant cashier with later expiry -> 403 role_escalation.
	laterExpResp := h.request(t, http.MethodPost, "/api/v1/iam/assignments", "limited-delegator", map[string]any{
		"subject":                "sub-cashier-2",
		"role":                   "cashier",
		"scope":                  map[string]any{"type": "site", "id": siteID},
		"expires_at":             granterExp.Add(time.Hour).Format(time.RFC3339),
		"max_amount_minor_units": 40_000_000,
		"reason":                 "delegation test",
	})
	iamCodeError(t, laterExpResp, http.StatusForbidden, string(apierr.RoleEscalation))

	// 6. PATCH cannot raise limit above 50M or clear limit/expiry.
	patchHigher := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+subAssign.ID, "limited-delegator", map[string]any{
		"max_amount_minor_units": 50_000_001,
		"reason":                 "delegation test",
	})
	iamCodeError(t, patchHigher, http.StatusForbidden, string(apierr.RoleEscalation))

	patchClearExp := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+subAssign.ID, "limited-delegator", map[string]any{
		"expires_at": nil,
		"reason":     "delegation test",
	})
	iamCodeError(t, patchClearExp, http.StatusForbidden, string(apierr.RoleEscalation))

	// PATCH lowering limit to 20M succeeds.
	patchLower := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+subAssign.ID, "limited-delegator", map[string]any{
		"max_amount_minor_units": 20_000_000,
		"reason":                 "delegation test",
	})
	iamStatus(t, patchLower, http.StatusOK)
	_ = patchLower.Body.Close()

	// 7. Granter without PermFinanceEntriesWrite (e.g. supervisor) cannot PATCH cashier assignment.
	patchDenied := h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+subAssign.ID, "iam-supervisor", map[string]any{
		"max_amount_minor_units": 10_000_000,
		"reason":                 "delegation test",
	})
	if patchDenied.StatusCode != http.StatusForbidden {
		t.Fatalf("supervisor patch status = %d, want 403", patchDenied.StatusCode)
	}
	_ = patchDenied.Body.Close()
}

func TestInviteAssignmentLimitsAndExpiry(t *testing.T) {
	db := testutil.OpenPostgres(t)
	db.SetMaxOpenConns(8)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	store := NewPostgresAccessStore(db)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := store.TouchSubject(orgCtx, "inv-admin"); err != nil {
		t.Fatal(err)
	}
	if err := store.ReplaceAssignment(orgCtx, ReplaceAssignmentInput{
		Subject: "inv-admin", Roles: []string{"admin"}, ActorSubject: "setup", CanManageAdmins: true,
	}); err != nil {
		t.Fatal(err)
	}

	gateway, gwServer := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/invites", http.StatusOK, `{"invites":[]}`)
	gateway.reply("POST "+memberOrgPath+"/invites", http.StatusOK, `{
		"invite":{"id":"inv-lim-1","org_id":"`+testutil.OrgID.String()+`","email":"cashier@example.test","role":"member","status":"pending","expires_at":"2026-12-10T00:00:00Z"},
		"token":"tok-lim-1"
	}`)
	gateway.reply("POST /api/v1/public/invites/preview", http.StatusOK, `{"org_id":"`+testutil.OrgID.String()+`"}`)
	gateway.reply("POST /api/v1/public/invites/accept", http.StatusCreated, `{
		"user_id":"accepted-cashier-1","org_id":"`+testutil.OrgID.String()+`","invite_id":"inv-lim-1","role":"member","identifier":"cashier@example.test"
	}`)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"inv-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := NewAuthorizer(NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	auth := Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  Repository{Store: store},
		Authorizer:  authorizer,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	v1 := app.Group("/api/v1")
	MembersHandler{GatewayURL: gwServer.URL, Client: gwServer.Client(), Store: store}.Register(v1, auth)
	InvitesHandler{
		GatewayURL:    gwServer.URL,
		Client:        gwServer.Client(),
		Authenticator: auth,
		Store:         store,
		Provisioner:   noopProvisioner{},
	}.Register(v1)

	adminTok, err := orbittoken.SignAccessTokenWithOrg(key, "inv-key", "inv-admin", testutil.OrgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	roleExp := time.Date(2027, 2, 1, 12, 0, 0, 0, time.UTC)
	createBody, _ := json.Marshal(map[string]any{
		"email":                  "cashier@example.test",
		"tier":                   "member",
		"role":                   "cashier",
		"expires_at":             roleExp.Format(time.RFC3339),
		"max_amount_minor_units": 75_000_000,
		"reason":                 "cashier invite",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/members/invites", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create invite status=%d body=%s, want 201", resp.StatusCode, raw)
	}
	var created createInviteResponse
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}
	if created.Invite.MaxAmountMinorUnits == nil || *created.Invite.MaxAmountMinorUnits != 75_000_000 {
		t.Fatalf("invite max_amount_minor_units = %v, want 75000000", created.Invite.MaxAmountMinorUnits)
	}
	if created.Invite.RoleExpiresAt == nil || !created.Invite.RoleExpiresAt.Equal(roleExp) {
		t.Fatalf("invite role_expires_at = %v, want %v", created.Invite.RoleExpiresAt, roleExp)
	}

	// Accept the invite -> assignment inherits expires_at & max_amount_minor_units.
	acceptBody, _ := json.Marshal(map[string]any{"token": "tok-lim-1", "display_name": "Invited Cashier"})
	acceptReq := httptest.NewRequest(http.MethodPost, "/api/v1/public/invites/accept", bytes.NewReader(acceptBody))
	acceptReq.Header.Set("Content-Type", "application/json")
	acceptResp, err := app.Test(acceptReq, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	_ = acceptResp.Body.Close()
	if acceptResp.StatusCode != http.StatusCreated {
		t.Fatalf("accept invite status = %d, want 201", acceptResp.StatusCode)
	}

	entries, err := store.ListRoleAssignmentEntries(orgCtx, "accepted-cashier-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("accepted entries = %+v, want 1", entries)
	}
	if entries[0].MaxAmountMinorUnits == nil || *entries[0].MaxAmountMinorUnits != 75_000_000 {
		t.Fatalf("accepted max_amount_minor_units = %v, want 75000000", entries[0].MaxAmountMinorUnits)
	}
	if entries[0].ExpiresAt == nil || !entries[0].ExpiresAt.Equal(roleExp) {
		t.Fatalf("accepted expires_at = %v, want %v", entries[0].ExpiresAt, roleExp)
	}
}
