package entitlements_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// subscribeLite gives a fresh organization the lite plan (inventory only).
func subscribeLite(t *testing.T, store *entitlements.PostgresStore, orgID uuid.UUID) {
	t.Helper()
	createLitePlan(t, store)
	if _, err := store.SetSubscription(context.Background(), orgID, "lite", entitlements.SubscriptionActive, "operator:tester", ""); err != nil {
		t.Fatalf("subscribe to lite: %v", err)
	}
}

func statusOf(t *testing.T, store *entitlements.PostgresStore, orgID uuid.UUID, module entitlements.Module) entitlements.ModuleStatus {
	t.Helper()
	statuses, err := store.ModuleStatuses(context.Background(), orgID)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range statuses {
		if status.Key == module {
			return status
		}
	}
	t.Fatalf("no launcher entry for %s", module)
	return entitlements.ModuleStatus{}
}

// latestOutboxEvent returns the newest outbox envelope for a subject.
func latestOutboxEvent(t *testing.T, db *sql.DB, subject string) messagebus.Envelope {
	t.Helper()
	var raw string
	if err := db.QueryRow(`SELECT envelope::text FROM public.outbox_events
		WHERE subject = $1 ORDER BY id DESC LIMIT 1`, subject).Scan(&raw); err != nil {
		t.Fatalf("read %s outbox event: %v", subject, err)
	}
	env, err := messagebus.UnmarshalEnvelope([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func TestModuleStatusesReportStateAndOpenRequest(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	subscribeLite(t, store, orgID)
	if err := store.Enable(ctx, orgID, entitlements.ModuleInventory, "operator:tester"); err != nil {
		t.Fatal(err)
	}

	if got := statusOf(t, store, orgID, entitlements.ModuleInventory).State; got != entitlements.StateEnabled {
		t.Fatalf("inventory state = %q, want enabled", got)
	}
	finance := statusOf(t, store, orgID, entitlements.ModuleFinance)
	if finance.State != entitlements.StateNotInPlan || finance.Request != nil {
		t.Fatalf("finance before a request = %+v, want not_in_plan without request", finance)
	}

	request, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", " for the close ")
	if err != nil {
		t.Fatal(err)
	}
	finance = statusOf(t, store, orgID, entitlements.ModuleFinance)
	if finance.Request == nil || finance.Request.ID != request.ID {
		t.Fatalf("finance request after create = %+v, want request %s", finance.Request, request.ID)
	}
	if request.Note != "for the close" {
		t.Fatalf("stored note = %q, want trimmed", request.Note)
	}

	// An upgrade makes the module available but leaves the request open: the
	// console resolves requests, not the plan change.
	if _, err := store.SetSubscription(ctx, orgID, "pilot", entitlements.SubscriptionActive, "operator:tester", ""); err != nil {
		t.Fatal(err)
	}
	finance = statusOf(t, store, orgID, entitlements.ModuleFinance)
	if finance.State != entitlements.StateAvailable {
		t.Fatalf("finance after upgrade = %q, want available", finance.State)
	}
	if finance.Request == nil {
		t.Fatal("upgrade closed the open request")
	}
}

func TestOneOpenRequestPerModule(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	subscribeLite(t, store, orgID)

	first, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-2", ""); !errors.Is(err, entitlements.ErrRequestExists) {
		t.Fatalf("second open request error = %v, want ErrRequestExists", err)
	}
	if _, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModulePeople, "member-2", ""); err != nil {
		t.Fatalf("request for another module: %v", err)
	}

	if _, err := store.CancelModuleRequest(ctx, orgID, entitlements.ModuleFinance, first.ID, "member-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", ""); err != nil {
		t.Fatalf("request again after cancel: %v", err)
	}
}

func TestRequestForAModuleInPlanIsRefused(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	if _, err := store.SetSubscription(ctx, orgID, "pilot", entitlements.SubscriptionActive, "operator:tester", ""); err != nil {
		t.Fatal(err)
	}

	if _, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleInventory, "member-1", ""); !errors.Is(err, entitlements.ErrModuleInPlan) {
		t.Fatalf("request for an in-plan module error = %v, want ErrModuleInPlan", err)
	}
	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM entitlements.module_requests WHERE org_id=$1`, orgID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Fatalf("module_requests rows after refused request = %d, want 0", rows)
	}
}

// An organization without a subscription has no plan, so every module is
// outside it and a request is allowed.
func TestRequestWithoutSubscriptionIsAllowed(t *testing.T) {
	_, store := openEntitlementStore(t)
	if _, err := store.CreateModuleRequest(context.Background(), uuid.New(), entitlements.ModuleInventory, "member-1", ""); err != nil {
		t.Fatalf("request without a subscription: %v", err)
	}
}

func TestRequestNoteAndActorAreChecked(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	if _, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", strings.Repeat("x", 501)); !errors.Is(err, entitlements.ErrInvalidRequest) {
		t.Fatalf("long note error = %v, want ErrInvalidRequest", err)
	}
	if _, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "  ", ""); !errors.Is(err, entitlements.ErrInvalidRequest) {
		t.Fatalf("blank requester error = %v, want ErrInvalidRequest", err)
	}
}

func TestRequestWritesAuditAndOutboxRows(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	subscribeLite(t, store, orgID)

	request, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", "need expenses")
	if err != nil {
		t.Fatal(err)
	}

	var actor, targetID, after string
	if err := db.QueryRow(`SELECT actor_subject, target_id, after::text FROM identity.iam_audit
		WHERE org_id=$1 AND action='module.requested'`, orgID).Scan(&actor, &targetID, &after); err != nil {
		t.Fatalf("read module.requested audit row: %v", err)
	}
	if actor != "member-1" || targetID != "finance" || !strings.Contains(after, request.ID.String()) {
		t.Fatalf("module.requested audit = %q %q %s", actor, targetID, after)
	}

	env := latestOutboxEvent(t, db, entitlements.SubjectModuleRequested)
	var payload struct {
		OrgID       string `json:"org_id"`
		Module      string `json:"module"`
		RequestedBy string `json:"requested_by"`
		Note        string `json:"note"`
	}
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.OrgID != orgID.String() || payload.Module != "finance" || payload.RequestedBy != "member-1" || payload.Note != "need expenses" {
		t.Fatalf("falak.module.requested payload = %+v", payload)
	}

	if _, err := store.CancelModuleRequest(ctx, orgID, entitlements.ModuleFinance, request.ID, "member-1"); err != nil {
		t.Fatal(err)
	}
	var cancelled int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action='module.request_cancelled' AND target_id='finance'`, orgID).Scan(&cancelled); err != nil {
		t.Fatal(err)
	}
	if cancelled != 1 {
		t.Fatalf("module.request_cancelled rows = %d, want 1", cancelled)
	}
}

func TestCancelOnlyAnOpenRequestOfTheModule(t *testing.T) {
	_, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	subscribeLite(t, store, orgID)
	request, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", "")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.CancelModuleRequest(ctx, orgID, entitlements.ModulePeople, request.ID, "member-1"); !errors.Is(err, entitlements.ErrRequestNotFound) {
		t.Fatalf("cancel under another module = %v, want ErrRequestNotFound", err)
	}
	if _, err := store.CancelModuleRequest(ctx, orgID, entitlements.ModuleFinance, request.ID, "member-1"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := store.CancelModuleRequest(ctx, orgID, entitlements.ModuleFinance, request.ID, "member-1"); !errors.Is(err, entitlements.ErrRequestNotFound) {
		t.Fatalf("second cancel = %v, want ErrRequestNotFound", err)
	}
}

// Resolving a request records the decision and never changes the plan or the
// switch: the console calls SetSubscription and Enable for that.
func TestResolveRecordsDecisionWithoutChangingThePlan(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx := context.Background()
	orgID := uuid.New()
	subscribeLite(t, store, orgID)

	approved, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModuleFinance, "member-1", "")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := store.ResolveModuleRequest(ctx, orgID, approved.ID, true, "operator:tester", "approved for the trial")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != entitlements.RequestApproved || resolved.ResolvedBy != "operator:tester" || resolved.ResolvedAt == nil {
		t.Fatalf("resolved request = %+v, want approved by operator:tester", resolved)
	}

	subscription, err := store.GetSubscription(ctx, orgID)
	if err != nil || subscription == nil || subscription.PlanKey != "lite" {
		t.Fatalf("plan after approval = %+v, %v; want still lite", subscription, err)
	}
	if mustEnabled(t, store, orgID, entitlements.ModuleFinance) {
		t.Fatal("approval enabled finance by itself")
	}

	env := latestOutboxEvent(t, db, entitlements.SubjectModuleRequestResolved)
	var payload struct {
		Status         string `json:"status"`
		ResolvedBy     string `json:"resolved_by"`
		ResolutionNote string `json:"resolution_note"`
	}
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Status != "approved" || payload.ResolvedBy != "operator:tester" || payload.ResolutionNote != "approved for the trial" {
		t.Fatalf("falak.module.request_resolved payload = %+v", payload)
	}
	var audits int
	if err := db.QueryRow(`SELECT COUNT(*) FROM identity.iam_audit WHERE org_id=$1 AND action='module.request_resolved' AND target_id='finance'`, orgID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("module.request_resolved rows = %d, want 1", audits)
	}

	declined, err := store.CreateModuleRequest(ctx, orgID, entitlements.ModulePeople, "member-2", "")
	if err != nil {
		t.Fatal(err)
	}
	if decision, err := store.ResolveModuleRequest(ctx, orgID, declined.ID, false, "operator:tester", "not this quarter"); err != nil || decision.Status != entitlements.RequestDeclined {
		t.Fatalf("decline = %+v, %v; want declined", decision, err)
	}
	if _, err := store.ResolveModuleRequest(ctx, orgID, approved.ID, true, "operator:tester", ""); !errors.Is(err, entitlements.ErrRequestNotFound) {
		t.Fatalf("resolve a closed request = %v, want ErrRequestNotFound", err)
	}
}

func TestResolveNeedsAnActor(t *testing.T) {
	_, store := openEntitlementStore(t)
	orgID := uuid.New()
	if _, err := store.ResolveModuleRequest(context.Background(), orgID, uuid.New(), true, " ", ""); !errors.Is(err, entitlements.ErrInvalidRequest) {
		t.Fatalf("resolve without actor = %v, want ErrInvalidRequest", err)
	}
}

// A request is tenant data: a non-owner role sees only its own organization's
// requests. The check runs in a rolled-back transaction, as the subscription
// visibility test does.
func TestModuleRequestsAreInvisibleAcrossOrganizations(t *testing.T) {
	db, store := openEntitlementStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Both organizations have no subscription, so finance is outside their plan
	// and a request is allowed for each.
	orgA := uuid.New()
	orgB := uuid.New()
	for _, org := range []uuid.UUID{orgA, orgB} {
		if _, err := store.CreateModuleRequest(ctx, org, entitlements.ModuleFinance, "member-1", ""); err != nil {
			t.Fatalf("request for %s: %v", org, err)
		}
	}

	// The row checks run on one connection in a transaction that is rolled back
	// before the console reader is called, so the reader can use the pool.
	checkRowVisibility(ctx, t, db, orgA, orgB)

	// The console reader is the one cross-tenant path, and it sees both.
	all, err := store.ListModuleRequests(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[uuid.UUID]bool{}
	for _, request := range all {
		seen[request.OrgID] = true
	}
	if !seen[orgA] || !seen[orgB] {
		t.Fatalf("ListModuleRequests missed an organization: %v", seen)
	}
}

func checkRowVisibility(ctx context.Context, t *testing.T, db *sql.DB, orgA, orgB uuid.UUID) {
	t.Helper()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	role := "falak_req_it_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, statement := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA entitlements TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT ON entitlements.module_requests TO "%s"`, role),
		fmt.Sprintf(`SET LOCAL ROLE "%s"`, role),
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	for _, tc := range []struct {
		name string
		org  uuid.UUID
	}{{"organization A sees its own request", orgA}, {"organization B sees no request of A", orgB}} {
		if _, err := tx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, tc.org.String()); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM entitlements.module_requests`).Scan(&count); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if count != 1 {
			t.Fatalf("%s: rows = %d, want 1", tc.name, count)
		}
	}
}
