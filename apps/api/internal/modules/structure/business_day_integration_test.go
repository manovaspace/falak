package structure_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func setupStructureIntegrationRouter(t *testing.T, db *sql.DB, orgID uuid.UUID) (*fiber.App, *structure.PostgresStore, structure.Port, func(method, path, subj string, body any) *http.Response) {
	t.Helper()
	ctx := context.Background()

	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleFinance}, "pilot")
	if err := prov.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	authz, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatalf("NewAuthorizer: %v", err)
	}

	store := structure.NewPostgresStore(db)
	port := structure.NewPort(store, nil)

	auth := identity.Authenticator{
		Verifier:   testVerifier{orgID: orgID.String()},
		Repository: identity.Repository{Store: accessStore},
		Authorizer: authz,
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	structure.Handler{Store: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))

	doReq := func(method, path, subj string, body any) *http.Response {
		var raw []byte
		if body != nil {
			var merr error
			raw, merr = json.Marshal(body)
			if merr != nil {
				t.Fatal(merr)
			}
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if subj != "" {
			r.Header.Set("Authorization", "Bearer "+subj)
		}
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		resp, terr := app.Test(r, fiber.TestConfig{Timeout: 0})
		if terr != nil {
			t.Fatal(terr)
		}
		return resp
	}

	return app, store, port, doReq
}

func TestBusinessDayCutoffSettingsAndSiteOverridesIntegration(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgID := uuid.New()
	_, store, port, doReq := setupStructureIntegrationRouter(t, db, orgID)
	orgCtx := tenancy.WithOrg(context.Background(), orgID)

	sites, err := store.ListSites(orgCtx, true)
	if err != nil || len(sites) == 0 {
		t.Fatalf("ListSites: (%+v, %v)", sites, err)
	}
	defaultSite := sites[0]

	// Grant manager (owner) and site-scoped reader (site A only) via identity store.
	accessStore := identity.NewPostgresAccessStore(db)
	if _, err := accessStore.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
		Subject:      "mgr-1",
		Role:         string(identity.RoleOwner),
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatalf("grant owner: %v", err)
	}
	if err := accessStore.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "site-viewer",
		Name:        "Site Viewer",
		Permissions: []authorization.Permission{identity.PermStructureSitesRead},
	}, "test-setup"); err != nil {
		t.Fatalf("create site-viewer role: %v", err)
	}
	if _, err := accessStore.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
		Subject:      "site-reader-1",
		Role:         "site-viewer",
		ScopeType:    string(identity.ScopeSite),
		ScopeID:      defaultSite.ID.String(),
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatalf("grant site-viewer: %v", err)
	}

	// 1. Default org cut-off is 04:00 when unset; site without override uses org cut-off.
	resp := doReq(http.MethodGet, "/api/v1/structure/settings", "site-reader-1", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("site-reader GET /structure/settings status = %d, want 200", resp.StatusCode)
	}
	var settings structure.OrgSettings
	if err := json.NewDecoder(resp.Body).Decode(&settings); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if settings.BusinessDayCutoff != "04:00" {
		t.Fatalf("default org cutoff = %q, want 04:00", settings.BusinessDayCutoff)
	}
	if cutoff, err := port.BusinessDayCutoff(orgCtx, defaultSite.ID); err != nil || cutoff != 4*time.Hour {
		t.Fatalf("port.BusinessDayCutoff(defaultSite) = (%v, %v), want (4h, nil)", cutoff, err)
	}

	// Site-scoped reader cannot mutate org settings or site cutoff -> 403.
	if resp := doReq(http.MethodPatch, "/api/v1/structure/settings", "site-reader-1", map[string]string{"business_day_cutoff": "05:00"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("site-reader PATCH /structure/settings status = %d, want 403", resp.StatusCode)
	}
	if resp := doReq(http.MethodPatch, "/api/v1/structure/sites/"+defaultSite.ID.String(), "site-reader-1", map[string]string{"business_day_cutoff": "05:00"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("site-reader PATCH /structure/sites/:id status = %d, want 403", resp.StatusCode)
	}

	// 2. Changing org cut-off via PATCH /api/v1/structure/settings persists and writes an audit row.
	resp = doReq(http.MethodPatch, "/api/v1/structure/settings", "mgr-1", map[string]string{"business_day_cutoff": "05:00"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH /structure/settings status = %d, want 200", resp.StatusCode)
	}
	_ = resp.Body.Close()

	if cutoff, err := port.BusinessDayCutoff(orgCtx, defaultSite.ID); err != nil || cutoff != 5*time.Hour {
		t.Fatalf("port.BusinessDayCutoff(defaultSite) after org update = (%v, %v), want (5h, nil)", cutoff, err)
	}

	var orgAuditCount int
	var beforeJSON, afterJSON string
	if err := db.QueryRowContext(orgCtx, `
		SELECT count(*), COALESCE(min(before::text), ''), COALESCE(min(after::text), '')
		FROM identity.iam_audit
		WHERE org_id = $1 AND actor_subject = 'mgr-1' AND action = $2 AND target_id = $3`,
		orgID, iamaudit.ActionStructureSettingsUpdated, orgID.String()).Scan(&orgAuditCount, &beforeJSON, &afterJSON); err != nil {
		t.Fatalf("query org settings audit: %v", err)
	}
	if orgAuditCount != 1 || !strings.Contains(beforeJSON, `"04:00"`) || !strings.Contains(afterJSON, `"05:00"`) {
		t.Fatalf("org settings audit = (count=%d, before=%s, after=%s), want 1 row 04:00 -> 05:00", orgAuditCount, beforeJSON, afterJSON)
	}

	// 3. Create site with cutoff override via POST /api/v1/structure/sites -> overrides org cutoff + writes audit row.
	resp = doReq(http.MethodPost, "/api/v1/structure/sites", "mgr-1", map[string]any{
		"name":                "سلمان",
		"type":                "branch",
		"business_day_cutoff": "02:00",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /structure/sites with cutoff status = %d, want 201", resp.StatusCode)
	}
	var salman structure.Site
	if err := json.NewDecoder(resp.Body).Decode(&salman); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if salman.BusinessDayCutoff == nil || *salman.BusinessDayCutoff != "02:00" {
		t.Fatalf("created site cutoff = %v, want 02:00", salman.BusinessDayCutoff)
	}
	if cutoff, err := port.BusinessDayCutoff(orgCtx, salman.ID); err != nil || cutoff != 2*time.Hour {
		t.Fatalf("port.BusinessDayCutoff(salman) = (%v, %v), want (2h, nil)", cutoff, err)
	}

	tehran := businessday.TehranLocation()
	tue0130 := time.Date(2026, time.November, 24, 1, 30, 0, 0, tehran)
	tue0430 := time.Date(2026, time.November, 24, 4, 30, 0, 0, tehran)
	// salman has 02:00 cutoff -> 04:30 Tuesday is Tuesday; defaultSite uses org 05:00 -> 04:30 Tuesday is Monday.
	if got, err := port.BusinessDateForSite(orgCtx, salman.ID, tue0430); err != nil || got != businessday.NewDate(2026, time.November, 24) {
		t.Fatalf("BusinessDateForSite(salman, 04:30) = (%s, %v), want 2026-11-24", got, err)
	}
	if got, err := port.BusinessDateForSite(orgCtx, defaultSite.ID, tue0430); err != nil || got != businessday.NewDate(2026, time.November, 23) {
		t.Fatalf("BusinessDateForSite(defaultSite, 04:30) = (%s, %v), want 2026-11-23", got, err)
	}
	if got, err := port.BusinessDateForSite(orgCtx, salman.ID, tue0130); err != nil || got != businessday.NewDate(2026, time.November, 23) {
		t.Fatalf("BusinessDateForSite(salman, 01:30) = (%s, %v), want 2026-11-23", got, err)
	}

	// 4. Rename-only PATCH preserves existing business_day_cutoff.
	resp = doReq(http.MethodPatch, "/api/v1/structure/sites/"+salman.ID.String(), "mgr-1", map[string]any{"name": "شعبه سلمان"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename-only PATCH status = %d, want 200", resp.StatusCode)
	}
	var renamed structure.Site
	if err := json.NewDecoder(resp.Body).Decode(&renamed); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if renamed.Name != "شعبه سلمان" || renamed.BusinessDayCutoff == nil || *renamed.BusinessDayCutoff != "02:00" {
		t.Fatalf("rename-only PATCH result = %+v, want name=شعبه سلمان cutoff=02:00", renamed)
	}

	// 5. Update site cutoff via PATCH /api/v1/structure/sites/:id writes audit row; clearing with null falls back to org cutoff + writes audit row.
	resp = doReq(http.MethodPatch, "/api/v1/structure/sites/"+salman.ID.String(), "mgr-1", map[string]any{"business_day_cutoff": "06:00"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("set site cutoff PATCH status = %d, want 200", resp.StatusCode)
	}
	_ = resp.Body.Close()
	if cutoff, err := port.BusinessDayCutoff(orgCtx, salman.ID); err != nil || cutoff != 6*time.Hour {
		t.Fatalf("port.BusinessDayCutoff(salman) after PATCH = (%v, %v), want (6h, nil)", cutoff, err)
	}

	resp = doReq(http.MethodPatch, "/api/v1/structure/sites/"+salman.ID.String(), "mgr-1", map[string]any{"business_day_cutoff": nil})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("clear site cutoff PATCH status = %d, want 200", resp.StatusCode)
	}
	var cleared structure.Site
	if err := json.NewDecoder(resp.Body).Decode(&cleared); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if cleared.BusinessDayCutoff != nil {
		t.Fatalf("cleared site cutoff = %v, want nil", *cleared.BusinessDayCutoff)
	}
	if cutoff, err := port.BusinessDayCutoff(orgCtx, salman.ID); err != nil || cutoff != 5*time.Hour {
		t.Fatalf("port.BusinessDayCutoff(salman) after clear = (%v, %v), want org fallback (5h, nil)", cutoff, err)
	}

	var siteAuditCount int
	if err := db.QueryRowContext(orgCtx, `
		SELECT count(*)
		FROM identity.iam_audit
		WHERE org_id = $1 AND actor_subject = 'mgr-1' AND action = $2 AND target_id = $3`,
		orgID, iamaudit.ActionSiteBusinessDayCutoffUpdated, salman.ID.String()).Scan(&siteAuditCount); err != nil {
		t.Fatalf("query site cutoff audit: %v", err)
	}
	// Created with 02:00 (1) + updated to 06:00 (2) + cleared to null (3).
	if siteAuditCount != 3 {
		t.Fatalf("site cutoff audit count = %d, want 3", siteAuditCount)
	}

	// Unknown site returns ErrNotFound on Port.BusinessDayCutoff.
	if _, err := port.BusinessDayCutoff(orgCtx, uuid.New()); !errors.Is(err, structure.ErrNotFound) {
		t.Fatalf("BusinessDayCutoff(unknown) err = %v, want ErrNotFound", err)
	}
	// Invalid cutoff on site PATCH returns 400 invalid_business_day_cutoff.
	resp = doReq(http.MethodPatch, "/api/v1/structure/sites/"+salman.ID.String(), "mgr-1", map[string]any{"business_day_cutoff": "25:00"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid site cutoff PATCH status = %d, want 400", resp.StatusCode)
	}
	var errEnv middleware.ErrorResponse
	_ = json.NewDecoder(resp.Body).Decode(&errEnv)
	_ = resp.Body.Close()
	if errEnv.Error != string(apierr.InvalidBusinessDayCutoff) {
		t.Fatalf("error code = %q, want %q", errEnv.Error, apierr.InvalidBusinessDayCutoff)
	}
}

func TestOrgSettingsTenancyIsolationIntegration(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgA := uuid.New()
	orgB := uuid.New()
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	store := structure.NewPostgresStore(db)
	if _, err := store.UpdateOrgSettings(ctxA, structure.UpdateOrgSettingsInput{
		BusinessDayCutoff: "02:30",
		ActorSubject:      "actor-a",
	}); err != nil {
		t.Fatalf("UpdateOrgSettings(orgA): %v", err)
	}

	// Org B must still see default 04:00, not Org A's 02:30.
	gotB, err := store.GetOrgSettings(ctxB)
	if err != nil {
		t.Fatalf("GetOrgSettings(orgB): %v", err)
	}
	if gotB.BusinessDayCutoff != "04:00" {
		t.Fatalf("orgB cutoff = %q, want default 04:00", gotB.BusinessDayCutoff)
	}

	// Also prove PostgreSQL RLS enforces tenant_isolation on structure.org_settings under a non-owner runtime role.
	role := "falak_settings_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`CREATE ROLE %q NOLOGIN`, role)); err != nil {
		t.Fatalf("create role: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(fmt.Sprintf(`DROP OWNED BY %q`, role))
		_, _ = db.Exec(fmt.Sprintf(`DROP ROLE IF EXISTS %q`, role))
	})
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`GRANT USAGE ON SCHEMA structure TO %q`, role)); err != nil {
		t.Fatalf("grant schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON structure.org_settings TO %q`, role)); err != nil {
		t.Fatalf("grant table: %v", err)
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE %q`, role)); err != nil {
		t.Fatalf("SET ROLE: %v", err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `RESET ROLE`) }()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgB.String()); err != nil {
		t.Fatal(err)
	}
	var visible int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM structure.org_settings`).Scan(&visible); err != nil {
		t.Fatalf("select org_settings under RLS: %v", err)
	}
	if visible != 0 {
		t.Fatalf("orgB sees %d rows in structure.org_settings, want 0", visible)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO structure.org_settings (org_id, business_day_cutoff) VALUES ($1, '03:00:00')`, orgA); err == nil {
		t.Fatal("cross-tenant insert into structure.org_settings succeeded under RLS")
	} else if !strings.Contains(strings.ToLower(err.Error()), "row-level security") {
		t.Fatalf("cross-tenant insert err = %v, want row-level security violation", err)
	}
}
