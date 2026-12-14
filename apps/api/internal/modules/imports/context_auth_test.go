package imports

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type rbacVerifier struct{ subject, org string }

func (v rbacVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return &orbittoken.AccessClaims{Subject: v.subject, OrgID: v.org}, nil
}

type rbacRoleReader struct {
	roles []authorization.Role
}

func (r rbacRoleReader) Roles(context.Context, string) ([]authorization.Role, error) {
	return r.roles, nil
}

func TestImportsContextAuthHelpers(t *testing.T) {
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	siteA := uuid.New()
	siteB := uuid.New()
	accountID := uuid.New()

	siteBatchA := Batch{ID: uuid.New(), ScopeKind: ScopeSite, SiteID: &siteA}
	siteBatchB := Batch{ID: uuid.New(), ScopeKind: ScopeSite, SiteID: &siteB}
	acctBatch := Batch{ID: uuid.New(), ScopeKind: ScopeAccount, AccountID: &accountID}

	importerRole := authorization.RoleDef{
		Key:         "site-importer",
		Permissions: []authorization.Permission{identity.PermImportsRead, identity.PermImportsReview},
	}
	roles := append(identity.SystemRoles(), importerRole)

	store := memstore.New()
	store.SetRoles(orgID, roles)
	store.SetAssignments(orgID, "importer-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "importer-a", RoleKey: importerRole.Key, Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "cashier-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "cashier-a", RoleKey: string(identity.RoleCashier), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	authz := authorization.NewRBAC(catalog, store)

	// Missing authorization context fails closed across scope and batch/site checks.
	scope, err := siteScopeFor(context.Background(), identity.PermImportsRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 0 {
		t.Fatalf("siteScopeFor(background) = (%+v, %v), want restricted empty", scope, err)
	}
	errMissingSite := requireSitePermission(context.Background(), siteA, identity.PermImportsReview)
	var fMissingSite *apierr.Failure
	if !errors.As(errMissingSite, &fMissingSite) || fMissingSite.Status != 403 || fMissingSite.Reason != "forbidden" || fMissingSite.MissingPermission != string(identity.PermImportsReview) {
		t.Fatalf("requireSitePermission(background) = %#v, want 403 forbidden", errMissingSite)
	}
	errMissingBatch := requireBatchPermission(context.Background(), acctBatch, identity.PermImportsRead)
	var fMissingBatch *apierr.Failure
	if !errors.As(errMissingBatch, &fMissingBatch) || fMissingBatch.Status != 403 || fMissingBatch.Reason != "forbidden" || fMissingBatch.MissingPermission != string(identity.PermImportsRead) {
		t.Fatalf("requireBatchPermission(background, acct) = %#v, want 403 forbidden", errMissingBatch)
	}

	// Site-scoped importer on siteA: siteA allowed, siteB -> 403 "scope", account batch -> 403 "forbidden".
	importerCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "importer-a", OrgID: orgID})
	scope, err = siteScopeFor(importerCtx, identity.PermImportsRead)
	if err != nil || !scope.Restrict || len(scope.SiteIDs) != 1 || scope.SiteIDs[0] != siteA {
		t.Fatalf("siteScopeFor(importer) = (%+v, %v), want [%s]", scope, err, siteA)
	}
	if err := requireBatchPermission(importerCtx, siteBatchA, identity.PermImportsReview); err != nil {
		t.Fatalf("requireBatchPermission(importer, siteA) = %v, want nil", err)
	}
	errSiteB := requireBatchPermission(importerCtx, siteBatchB, identity.PermImportsReview)
	var fSiteB *apierr.Failure
	if !errors.As(errSiteB, &fSiteB) || fSiteB.Status != 403 || fSiteB.Reason != "scope" || fSiteB.MissingPermission != string(identity.PermImportsReview) {
		t.Fatalf("requireBatchPermission(importer, siteB) = %#v, want 403 scope", errSiteB)
	}
	errAcct := requireBatchPermission(importerCtx, acctBatch, identity.PermImportsRead)
	var fAcct *apierr.Failure
	if !errors.As(errAcct, &fAcct) || fAcct.Status != 403 || fAcct.Reason != "forbidden" || fAcct.MissingPermission != string(identity.PermImportsRead) {
		t.Fatalf("requireBatchPermission(importer, account) = %#v, want 403 forbidden", errAcct)
	}

	// Cashier on siteA lacks imports permissions everywhere -> 403 "forbidden" even on siteA.
	cashierCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "cashier-a", OrgID: orgID})
	errCashier := requireSitePermission(cashierCtx, siteA, identity.PermImportsRead)
	var fCashier *apierr.Failure
	if !errors.As(errCashier, &fCashier) || fCashier.Status != 403 || fCashier.Reason != "forbidden" || fCashier.MissingPermission != string(identity.PermImportsRead) {
		t.Fatalf("requireSitePermission(cashier, siteA) = %#v, want 403 forbidden", errCashier)
	}

	// Org-wide admin: unrestricted scope and full access to site and account batches.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	scope, err = siteScopeFor(adminCtx, identity.PermImportsRead)
	if err != nil || scope.Restrict {
		t.Fatalf("siteScopeFor(admin) = (%+v, %v), want unrestricted", scope, err)
	}
	for _, b := range []Batch{siteBatchA, siteBatchB, acctBatch} {
		if err := requireBatchPermission(adminCtx, b, identity.PermImportsReview); err != nil {
			t.Fatalf("requireBatchPermission(admin, %s) = %v, want nil", b.ScopeKind, err)
		}
	}

	// Account-scoped create path (handler.go:208-210): site-scoped importer is refused (403), org-wide admin succeeds (201).
	runCreateAccount := func(subject string) int {
		mem := &memStore{batches: map[uuid.UUID]Batch{}}
		auth := identity.Authenticator{
			Verifier:    rbacVerifier{subject: subject, org: orgID},
			Repository:  identity.Repository{Roles: rbacRoleReader{roles: []authorization.Role{identity.RoleAdmin}}},
			Authorizer:  authz,
			FallbackOrg: uuid.MustParse(orgID),
		}
		app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		Handler{Store: mem, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
		body := `{"idempotency_key":"acct-1","scope_kind":"account","account_id":"` + accountID.String() + `","source_key":"csv","period_start":"2026-12-01","period_end":"2026-12-31","lines":[{"external_id":"x-1"}]}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/imports/batches", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer tok")
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatalf("POST /imports/batches (%s): %v", subject, err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	if code := runCreateAccount("importer-a"); code != http.StatusForbidden {
		t.Fatalf("create account batch as site-scoped importer = %d, want 403", code)
	}
	if code := runCreateAccount("admin"); code != http.StatusCreated {
		t.Fatalf("create account batch as admin = %d, want 201", code)
	}
}
