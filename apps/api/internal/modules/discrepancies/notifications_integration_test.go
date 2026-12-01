package discrepancies_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// buildWiredHarness constructs a full test harness with both discrepancies and notifications wired.
func buildWiredHarness(t *testing.T) (*discrepancyHarness, *notifications.PostgresStore, *provisioning.Store) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"disc-test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	access := identity.NewPostgresAccessStore(db)
	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), nil)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	auth := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: access, Roles: identity.NewClient(access)},
		Authorizer:  authorizer,
		Evaluator:   evaluator,
	}

	notifStore := notifications.NewPostgresStore(db)
	store := discrepancies.NewPostgresStore(db).WithNotifications(
		httpapi.NewDiscrepancyNotifierPort(notifStore),
		httpapi.NewDiscrepancyRecipientPort(access),
	)
	structureStore := structure.NewPostgresStore(db)
	provStore := provisioning.NewStore(db, nil, "")

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	api := app.Group("/api/v1")
	discrepancies.Handler{Store: store, Auth: auth}.RegisterRoutes(api)
	notifications.Handler{Store: notifStore, Auth: auth}.RegisterRoutes(api)

	return &discrepancyHarness{
		db:             db,
		store:          store,
		structureStore: structureStore,
		app:            app,
		access:         access,
		key:            key,
	}, notifStore, provStore
}

func unreadFor(t *testing.T, store *notifications.PostgresStore, orgID uuid.UUID, subject string) []notifications.Notification {
	t.Helper()
	res, err := store.List(tenancy.WithOrg(context.Background(), orgID), subject, notifications.ListFilter{
		UnreadOnly: true,
		Page:       1,
		PageSize:   100,
	})
	if err != nil {
		t.Fatalf("list notifications for %s: %v", subject, err)
	}
	return res.Items
}

func TestDiscrepancyOpenNotifiesOnlySiteResolvers(t *testing.T) {
	h, notifStore, _ := buildWiredHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := h.structureStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "Branch B",
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Member 1: can resolve at Site A.
	h.grantRole(t, testutil.OrgID, "resolver-site-a", "role_site_a",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	// Member 2: can resolve ONLY at Site B -> must receive NOTHING.
	h.grantRole(t, testutil.OrgID, "resolver-site-b", "role_site_b",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteB.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	// Member 3: org-wide resolver -> may resolve at Site A -> must be notified.
	h.grantRole(t, testutil.OrgID, "resolver-org", "role_org",
		nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	// Member 4: read-only at Site A (no discrepancies.resolve) -> must receive NOTHING.
	h.grantRole(t, testutil.OrgID, "reader-site-a", "role_reader_a",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
	)
	// Member 5: expired resolver at Site A -> must receive NOTHING.
	if err := h.access.TouchSubject(ctx, "expired-site-a"); err != nil {
		t.Fatal(err)
	}
	past := time.Now().UTC().Add(-time.Hour)
	if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject:      "expired-site-a",
		Role:         "role_site_a",
		ScopeType:    string(identity.ScopeSite),
		ScopeID:      siteA.ID.String(),
		ExpiresAt:    &past,
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}

	disc, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "900",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	if got := unreadFor(t, notifStore, testutil.OrgID, "resolver-site-a"); len(got) != 1 || got[0].Link == nil || got[0].Link.ID != disc.ID {
		t.Fatalf("resolver-site-a notifications = %+v, want 1 linked to %s", got, disc.ID)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "resolver-org"); len(got) != 1 || got[0].Link == nil || got[0].Link.ID != disc.ID {
		t.Fatalf("resolver-org notifications = %+v, want 1 linked to %s", got, disc.ID)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "resolver-site-b"); len(got) != 0 {
		t.Fatalf("resolver-site-b notifications = %+v, want 0", got)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "reader-site-a"); len(got) != 0 {
		t.Fatalf("reader-site-a notifications = %+v, want 0", got)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "expired-site-a"); len(got) != 0 {
		t.Fatalf("expired-site-a notifications = %+v, want 0", got)
	}

	// Rolled-back OpenTx must leave zero phantom notifications.
	tx, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "200",
		Actual:     "100",
		Unit:       "IRR",
	}); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	_ = tx.Rollback()

	if got := unreadFor(t, notifStore, testutil.OrgID, "resolver-site-a"); len(got) != 1 {
		t.Fatalf("rolled-back OpenTx leaked notification: got %d, want 1", len(got))
	}
}

func TestDiscrepancyReassignNotifiesNewAssigneeAndRole(t *testing.T) {
	h, notifStore, _ := buildWiredHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := h.structureStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "Branch B",
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatal(err)
	}

	h.grantRole(t, testutil.OrgID, "lead-a", "lead_role",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	h.grantRole(t, testutil.OrgID, "acct-a", "acct_role",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	if err := h.access.TouchSubject(ctx, "acct-b"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject:      "acct-b",
		Role:         "acct_role",
		ScopeType:    string(identity.ScopeSite),
		ScopeID:      siteB.ID.String(),
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.access.TouchSubject(ctx, "cashier-1"); err != nil {
		t.Fatal(err)
	}

	disc, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:       &siteA.ID,
		Kind:         discrepancies.KindCashOverShort,
		AssignedRole: "lead_role",
		SourceRefs:   []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:     "500",
		Actual:       "450",
		Unit:         "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Clear initial open notifications so assertions isolate reassignment notifications.
	for _, s := range []string{"lead-a", "acct-a", "acct-b", "cashier-1"} {
		if _, err := notifStore.MarkAllRead(ctx, s); err != nil {
			t.Fatal(err)
		}
	}

	// Reassign to role "acct_role": notifies acct-a (Site A), not acct-b (Site B), not lead-a.
	newRole := "acct_role"
	updated, err := h.store.Reassign(ctx, disc.ID, discrepancies.ReassignInput{
		AssignedRole: &newRole,
		ActorSubject: "lead-a",
	})
	if err != nil {
		t.Fatalf("Reassign(role) error = %v", err)
	}
	if updated.AssignedRole != "acct_role" || updated.AssigneeSubject != nil {
		t.Fatalf("updated after role reassign = %+v", updated)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "acct-a"); len(got) != 1 || got[0].Link == nil || got[0].Link.ID != disc.ID {
		t.Fatalf("acct-a notifications after role reassign = %+v, want 1", got)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "acct-b"); len(got) != 0 {
		t.Fatalf("acct-b notifications after role reassign = %+v, want 0", got)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "lead-a"); len(got) != 0 {
		t.Fatalf("lead-a notifications after role reassign = %+v, want 0", got)
	}

	// Reassign to specific subject "cashier-1": notifies cashier-1 only.
	subj := "cashier-1"
	updated2, err := h.store.Reassign(ctx, disc.ID, discrepancies.ReassignInput{
		AssigneeSubject: &subj,
		ActorSubject:    "acct-a",
	})
	if err != nil {
		t.Fatalf("Reassign(subject) error = %v", err)
	}
	if updated2.AssigneeSubject == nil || *updated2.AssigneeSubject != "cashier-1" {
		t.Fatalf("updated after subject reassign = %+v", updated2)
	}
	if got := unreadFor(t, notifStore, testutil.OrgID, "cashier-1"); len(got) != 1 || got[0].Link == nil || got[0].Link.ID != disc.ID {
		t.Fatalf("cashier-1 notifications after subject reassign = %+v, want 1", got)
	}
	// acct-a still has only the 1 previous unread notification.
	if got := unreadFor(t, notifStore, testutil.OrgID, "acct-a"); len(got) != 1 {
		t.Fatalf("acct-a unread count = %d, want 1", len(got))
	}

	// Reassigning a closed discrepancy must return ErrAlreadyClosed (and HTTP 409).
	if _, err := h.store.Dismiss(ctx, disc.ID, discrepancies.DismissInput{Reason: "done", ActorSubject: "acct-a"}); err != nil {
		t.Fatal(err)
	}
	resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/reassign", disc.ID), h.token(t, testutil.OrgID, "acct-a"), map[string]any{"assigned_role": "lead_role"})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("reassign closed discrepancy HTTP status = %d, want 409", resp.StatusCode)
	}
	var errEnv middleware.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errEnv); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if errEnv.Error != string(apierr.DiscrepancyAlreadyClosed) {
		t.Fatalf("error code = %q, want %q", errEnv.Error, apierr.DiscrepancyAlreadyClosed)
	}
}

func TestDiscrepancyAgeingJobIsIdempotentPerDay(t *testing.T) {
	h, notifStore, provStore := buildWiredHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	h.grantRole(t, testutil.OrgID, "mgr-a", "mgr_role",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)

	tehranNow := time.Date(2026, 5, 10, 10, 0, 0, 0, businessday.TehranLocation())
	yesterday := tehranNow.AddDate(0, 0, -1)
	today := tehranNow
	tomorrow := tehranNow.AddDate(0, 0, 1)

	overdueDisc, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "900",
		Unit:       "IRR",
		DueOn:      &yesterday,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Due today is NOT overdue yet (due_on < today).
	if _, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "950",
		Unit:       "IRR",
		DueOn:      &today,
	}); err != nil {
		t.Fatal(err)
	}
	// Closed overdue discrepancy must NOT trigger ageing notification.
	closedDisc, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "800",
		Unit:       "IRR",
		DueOn:      &yesterday,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.Dismiss(ctx, closedDisc.ID, discrepancies.DismissInput{Reason: "handled", ActorSubject: "mgr-a"}); err != nil {
		t.Fatal(err)
	}

	if _, err := notifStore.MarkAllRead(ctx, "mgr-a"); err != nil {
		t.Fatal(err)
	}

	runner := discrepancies.NewAgeingRunner(h.store, provStore, 24*time.Hour, nil)
	runner.Now = func() time.Time { return tehranNow }

	// First run on day 1 sends 1 overdue notification.
	sent1, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce(day1 #1) error = %v", err)
	}
	if sent1 != 1 {
		t.Fatalf("RunOnce(day1 #1) sent = %d, want 1", sent1)
	}
	got := unreadFor(t, notifStore, testutil.OrgID, "mgr-a")
	if len(got) != 1 || got[0].Kind != "discrepancy_overdue" || got[0].Link == nil || got[0].Link.ID != overdueDisc.ID {
		t.Fatalf("mgr-a ageing notifications = %+v, want 1 discrepancy_overdue for %s", got, overdueDisc.ID)
	}

	// Second run on the same day must be strictly idempotent (0 new notifications).
	sent2, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce(day1 #2) error = %v", err)
	}
	if sent2 != 0 {
		t.Fatalf("RunOnce(day1 #2) sent = %d, want 0", sent2)
	}
	if got2 := unreadFor(t, notifStore, testutil.OrgID, "mgr-a"); len(got2) != 1 {
		t.Fatalf("mgr-a unread after same-day rerun = %d, want 1", len(got2))
	}

	// Running on the next day sends overdue notifications for both overdueDisc and today's disc.
	runner.Now = func() time.Time { return tomorrow }
	sent3, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce(day2) error = %v", err)
	}
	if sent3 != 2 {
		t.Fatalf("RunOnce(day2) sent = %d, want 2", sent3)
	}
	if got3 := unreadFor(t, notifStore, testutil.OrgID, "mgr-a"); len(got3) != 3 {
		t.Fatalf("mgr-a unread after day2 = %d, want 3", len(got3))
	}
}
