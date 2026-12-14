package people

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func TestPeopleContextAuthHelpers(t *testing.T) {
	orgID := uuid.NewString()
	siteA := uuid.New()
	siteB := uuid.New()

	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	store.SetAssignments(orgID, "site-mgr-a", []authorization.Assignment{
		{OrgID: orgID, Subject: "site-mgr-a", RoleKey: string(identity.RoleSiteManager), Scope: identity.SiteScope(siteA.String())},
	})
	store.SetAssignments(orgID, "accountant", []authorization.Assignment{
		{OrgID: orgID, Subject: "accountant", RoleKey: string(identity.RoleAccountant)},
	})
	store.SetAssignments(orgID, "admin", []authorization.Assignment{
		{OrgID: orgID, Subject: "admin", RoleKey: string(identity.RoleAdmin)},
	})
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	authz := authorization.NewRBAC(catalog, store)

	samplePayslip := Payslip{
		ID:           uuid.New(),
		Period:       "1405-08",
		EmployeeID:   "emp-1",
		PartyID:      uuid.New(),
		EngagementID: uuid.New(),
		Status:       PayslipApproved,
		Version:      2,
		GrossMinor:   1000,
		NetMinor:     900,
	}
	fractionalItems := []FractionalItem{
		{Source: "base", ID: "emp-1", Field: "amount", Value: "12345"},
	}

	// Missing authorization context fails closed across payslip masking and work-log site checks.
	if _, isState := payslipMutationResponse(context.Background(), samplePayslip).(payslipStateJSON); !isState {
		t.Fatal("payslipMutationResponse(background) did not redact to payslipStateJSON")
	}
	if got := fractionalItemsResponse(context.Background(), fractionalItems); len(got) != 1 || got[0].Value != "" {
		t.Fatalf("fractionalItemsResponse(background) = %+v, want redacted value", got)
	}
	if hasWorkLogSitePermission(context.Background(), siteA) {
		t.Fatal("hasWorkLogSitePermission(background) = true, want false")
	}
	if sites, err := workLogSitesFor(context.Background()); err != nil || sites.All || len(sites.SiteIDs) != 0 {
		t.Fatalf("workLogSitesFor(background) = (%+v, %v), want All=false and empty SiteIDs", sites, err)
	}

	// Empty subject fails closed even when an authorizer is attached.
	emptySubjectCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{OrgID: orgID})
	if _, isState := payslipMutationResponse(emptySubjectCtx, samplePayslip).(payslipStateJSON); !isState {
		t.Fatal("payslipMutationResponse(empty subject) did not redact to payslipStateJSON")
	}
	if got := fractionalItemsResponse(emptySubjectCtx, fractionalItems); len(got) != 1 || got[0].Value != "" {
		t.Fatalf("fractionalItemsResponse(empty subject) = %+v, want redacted value", got)
	}
	if hasWorkLogSitePermission(emptySubjectCtx, siteA) {
		t.Fatal("hasWorkLogSitePermission(empty subject) = true, want false")
	}
	if sites, err := workLogSitesFor(emptySubjectCtx); err != nil || sites.All || len(sites.SiteIDs) != 0 {
		t.Fatalf("workLogSitesFor(empty subject) = (%+v, %v), want All=false and empty SiteIDs", sites, err)
	}

	// Site-scoped site_manager: work_logs.record at siteA only; no people.payroll.read so payslip/fractional stay redacted.
	mgrCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "site-mgr-a", OrgID: orgID})
	if !hasWorkLogSitePermission(mgrCtx, siteA) {
		t.Fatal("hasWorkLogSitePermission(site-mgr-a, siteA) = false, want true")
	}
	if hasWorkLogSitePermission(mgrCtx, siteB) {
		t.Fatal("hasWorkLogSitePermission(site-mgr-a, siteB) = true, want false")
	}
	sites, err := workLogSitesFor(mgrCtx)
	if err != nil || sites.All || len(sites.SiteIDs) != 1 || sites.SiteIDs[0] != siteA {
		t.Fatalf("workLogSitesFor(site-mgr-a) = (%+v, %v), want [%s]", sites, err, siteA)
	}
	if _, isState := payslipMutationResponse(mgrCtx, samplePayslip).(payslipStateJSON); !isState {
		t.Fatal("payslipMutationResponse(site-mgr-a) did not redact to payslipStateJSON")
	}
	if got := fractionalItemsResponse(mgrCtx, fractionalItems); len(got) != 1 || got[0].Value != "" {
		t.Fatalf("fractionalItemsResponse(site-mgr-a) = %+v, want redacted value", got)
	}

	// Accountant: lacks people.work_logs.record and people.payroll.read.
	accCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "accountant", OrgID: orgID})
	if hasWorkLogSitePermission(accCtx, siteA) {
		t.Fatal("hasWorkLogSitePermission(accountant, siteA) = true, want false")
	}
	if sites, err := workLogSitesFor(accCtx); err != nil || sites.All || len(sites.SiteIDs) != 0 {
		t.Fatalf("workLogSitesFor(accountant) = (%+v, %v), want empty", sites, err)
	}

	// Admin: org-wide work_logs.record and people.payroll.read.
	adminCtx := identity.WithAuthorization(context.Background(), authz, authorization.Principal{Subject: "admin", OrgID: orgID})
	if !hasWorkLogSitePermission(adminCtx, siteA) || !hasWorkLogSitePermission(adminCtx, siteB) {
		t.Fatal("hasWorkLogSitePermission(admin) = false, want true for all sites")
	}
	if sites, err := workLogSitesFor(adminCtx); err != nil || !sites.All {
		t.Fatalf("workLogSitesFor(admin) = (%+v, %v), want All=true", sites, err)
	}
	if detail, isDetail := payslipMutationResponse(adminCtx, samplePayslip).(payslipDetailJSON); !isDetail || detail.NetMinorUnits != "900" {
		t.Fatalf("payslipMutationResponse(admin) = %#v, want full payslipDetailJSON", payslipMutationResponse(adminCtx, samplePayslip))
	}
	if got := fractionalItemsResponse(adminCtx, fractionalItems); len(got) != 1 || got[0].Value != "12345" {
		t.Fatalf("fractionalItemsResponse(admin) = %+v, want unmasked value 12345", got)
	}
}

type recordingGate struct {
	contexts []context.Context
	subjects []string
	hasAuth  []bool
}

func (g *recordingGate) record(ctx context.Context) {
	g.contexts = append(g.contexts, ctx)
	g.subjects = append(g.subjects, identity.ContextSubject(ctx))
	g.hasAuth = append(g.hasAuth, identity.HasAuthorization(ctx))
}

func (g *recordingGate) CheckEntryPermission(ctx context.Context, _ authorization.Permission) error {
	g.record(ctx)
	return nil
}

func (g *recordingGate) CheckPayslipPayment(ctx context.Context, _ uuid.UUID, _ int64, _ string) error {
	g.record(ctx)
	return nil
}

func (g *recordingGate) CheckPayslipPaymentVoid(ctx context.Context, _ uuid.UUID) error {
	g.record(ctx)
	return nil
}

func TestPaymentGateReceivesAuthorizationContext(t *testing.T) {
	org := uuid.New()
	perms := map[authorization.Permission]bool{
		identity.PermPeopleManage:      true,
		identity.PermPeoplePayrollRead: true,
	}
	auth := identity.Authenticator{
		Verifier:    permTokenVerifier{subject: "payroll-admin", org: org.String()},
		Repository:  identity.Repository{Roles: permRoles{}},
		Authorizer:  permChecker{granted: perms},
		FallbackOrg: org,
	}
	gate := &recordingGate{}
	payslips := &fakePayslips{paid: true}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Store: &fakeStore{}, Payslips: payslips, PaymentGate: gate, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))

	id := uuid.NewString()
	accountID := uuid.NewString()
	partyID := uuid.NewString()

	cases := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodPost, "/api/v1/people/payslips/" + id + "/approve", `{"version":1}`, http.StatusOK},
		{http.MethodPost, "/api/v1/people/payslips/" + id + "/void", `{"version":1,"reason":"duplicate"}`, http.StatusOK},
		{http.MethodPost, "/api/v1/people/payslips/" + id + "/pay", fmt.Sprintf(`{"version":1,"money_account_id":%q,"method":"bank_transfer"}`, accountID), http.StatusOK},
		{http.MethodPost, "/api/v1/people/payslips/" + id + "/payment/void", `{"version":1,"reason":"wrong account"}`, http.StatusOK},
		{http.MethodPost, "/api/v1/people/advances", fmt.Sprintf(`{"party_id":%q,"amount_minor_units":"1000","money_account_id":%q,"method":"bank_transfer"}`, partyID, accountID), http.StatusCreated},
		{http.MethodPut, "/api/v1/people/payslips/" + id + "/advance-settlement", `{"version":1,"amount_minor_units":"500"}`, http.StatusOK},
	}
	for _, tc := range cases {
		status, body := payslipRequest(t, app, tc.method, tc.path, tc.body)
		if status != tc.want {
			t.Fatalf("%s %s = %d %s, want %d", tc.method, tc.path, status, body, tc.want)
		}
	}
	// approve(1) + void(1) + pay(1) + void-payment(1) + recordAdvance(2) + setAdvanceSettlement(1) = 7 gate calls.
	if len(gate.contexts) != 7 {
		t.Fatalf("gate calls = %d, want 7", len(gate.contexts))
	}
	for i := range gate.contexts {
		if !gate.hasAuth[i] || gate.subjects[i] != "payroll-admin" {
			t.Fatalf("gate call %d: hasAuth=%t subject=%q, want true and payroll-admin", i, gate.hasAuth[i], gate.subjects[i])
		}
	}
}

func TestWorkLogHandlersFailClosedWithoutAuthorizer(t *testing.T) {
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	org := uuid.New()
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "legacy-admin", org: org.String()},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Evaluator:   evaluator, // Evaluator-only: middleware leaves c.Context() without Authorizer.
		FallbackOrg: org,
	}
	workLogs := &fakeWorkLogs{}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{WorkLogs: workLogs, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))

	siteID := uuid.New()
	recordBody := fmt.Sprintf(`{"engagement_id":%q,"party_id":%q,"site_id":%q,"log_date":"2026-06-03","minutes":60}`,
		uuid.New(), uuid.New(), siteID)
	if status, body := siteRequest(t, app, http.MethodPost, "/api/v1/people/work-logs", recordBody); status != http.StatusForbidden {
		t.Fatalf("POST /work-logs without Authorizer = %d %s, want 403", status, body)
	}
	if status, body := siteRequest(t, app, http.MethodGet, "/api/v1/people/work-logs?period=1405-03", ""); status != http.StatusOK {
		t.Fatalf("GET /work-logs without Authorizer = %d %s, want 200", status, body)
	}
	if len(workLogs.listSites) != 1 || workLogs.listSites[0].All || len(workLogs.listSites[0].SiteIDs) != 0 {
		t.Fatalf("GET /work-logs without Authorizer passed sites %+v, want All=false empty", workLogs.listSites)
	}
	if status, body := siteRequest(t, app, http.MethodPost, "/api/v1/people/work-logs/"+uuid.NewString()+"/void", `{"reason":"typo"}`); status != http.StatusForbidden {
		t.Fatalf("POST /work-logs/:id/void without Authorizer = %d %s, want 403", status, body)
	} else {
		var envelope map[string]any
		if err := json.Unmarshal([]byte(body), &envelope); err != nil || envelope["error"] != "forbidden" {
			t.Fatalf("void error envelope = %s, want error=forbidden", body)
		}
	}
}
