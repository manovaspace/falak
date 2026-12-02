package app_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type offboardingGateway struct {
	mu       sync.Mutex
	requests []string
	status   map[string]string
}

func newOffboardingGateway(t *testing.T) (*offboardingGateway, *httptest.Server) {
	t.Helper()
	g := &offboardingGateway{status: make(map[string]string)}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.requests = append(g.requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		// /api/v1/orgs/{orgID}/members/{subject}[/suspend]
		if len(parts) >= 6 && parts[4] == "members" {
			subj := parts[5]
			switch {
			case r.Method == http.MethodPost && len(parts) == 7 && parts[6] == "suspend":
				g.status[subj] = "suspended"
				_ = json.NewEncoder(w).Encode(map[string]string{"status": "suspended"})
				return
			case r.Method == http.MethodDelete && len(parts) == 6:
				g.status[subj] = "removed"
				_ = json.NewEncoder(w).Encode(map[string]string{"status": "removed"})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return g, srv
}

type offboardingEnv struct {
	app           *fiber.App
	db            *sql.DB
	key           *rsa.PrivateKey
	ctx           context.Context
	accessStore   *identity.PostgresAccessStore
	partyStore    *parties.PostgresStore
	expenseStore  *expenses.PostgresStore
	discrepStore  *discrepancies.PostgresStore
	structureRepo *structure.PostgresStore
	gateway       *offboardingGateway
	adminToken    string
}

func newOffboardingEnv(t *testing.T) *offboardingEnv {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	gateway, gatewaySrv := newOffboardingGateway(t)
	accessStore := identity.NewPostgresAccessStore(db)
	identityClient := identity.NewClient(accessStore)
	structureStore := structure.NewPostgresStore(db)
	inventoryStore := inventory.NewPostgresStore(db, identityClient)
	sitePort := structure.NewPort(structureStore, inventoryStore)
	inventoryStore = inventoryStore.WithSites(modeStructureSites{port: sitePort})
	structureStore = structureStore.WithLocationChecker(inventoryStore)

	authorizer, err := identity.NewAuthorizerWithScopes(
		identity.NewPostgresAuthorizationStore(db),
		httpapi.NewScopeContainmentPort(sitePort),
	)
	if err != nil {
		t.Fatal(err)
	}
	identityClient.Authorizer = authorizer

	partyStore := parties.NewPostgresStore(db).WithSites(modeStructureSites{port: sitePort})
	ratesStore := rates.NewPostgresStore(db)
	expenseStore := expenses.NewPostgresStore(db, identityClient).
		WithPartySync(partyStore).
		WithRates(httpapi.NewRatePort(ratesStore))
	notifStore := notifications.NewPostgresStore(db)
	discrepStore := discrepancies.NewPostgresStore(db).
		WithNotifications(httpapi.NewDiscrepancyNotifierPort(notifStore), httpapi.NewDiscrepancyRecipientPort(accessStore))

	if err := identity.SyncSystemRoles(ctx, db, testutil.OrgID); err != nil {
		t.Fatal(err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"offb-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	deps := httpapi.RouteDependencies{
		Database:          db,
		AuthGateway:       gatewaySrv.URL,
		HTTPClient:        gatewaySrv.Client(),
		ExpenseStore:      expenseStore,
		DiscrepancyStore:  discrepStore,
		AccessStore:       accessStore,
		InventoryStore:    inventoryStore,
		StructureStore:    structureStore,
		PartyStore:        partyStore,
		RatesStore:        ratesStore,
		NotificationStore: notifStore,
		ObjectStore:       &modeObjectStore{objects: map[string][]byte{}},
		ExpenseMax:        1 << 20,
		Authenticator: identity.Authenticator{
			FallbackOrg: testutil.OrgID,
			Verifier:    verifier,
			Repository: identity.Repository{
				Store: accessStore,
				Roles: identityClient,
			},
			Authorizer: authorizer,
			Evaluator:  evaluator,
		},
		Version: versioning.GetCurrentIdentity(),
	}
	router := app.NewRouter(app.ModeAll, app.RouterConfig{
		Context:   context.Background(),
		BodyLimit: 2 << 20,
	}, deps)

	env := &offboardingEnv{
		app:           router,
		db:            db,
		key:           key,
		ctx:           ctx,
		accessStore:   accessStore,
		partyStore:    partyStore,
		expenseStore:  expenseStore,
		discrepStore:  discrepStore,
		structureRepo: structureStore,
		gateway:       gateway,
	}
	env.seedMember(t, "offb-admin", "Offboarding Admin", string(identity.RoleAdmin), "", "")
	env.adminToken = env.tokenFor(t, "offb-admin")
	return env
}

func (e *offboardingEnv) seedMember(t *testing.T, subject, name, roleKey, scopeType, scopeID string) uuid.UUID {
	t.Helper()
	if _, err := e.db.Exec(
		`INSERT INTO identity.access_subjects(subject_id, org_id, display_name)
		 VALUES($1, $2, $3)
		 ON CONFLICT(org_id, subject_id) DO UPDATE SET display_name = EXCLUDED.display_name`,
		subject, testutil.OrgID, name,
	); err != nil {
		t.Fatalf("seed access_subject %s: %v", subject, err)
	}
	if roleKey != "" {
		if scopeType == "" {
			if _, err := e.db.Exec(
				`INSERT INTO identity.role_assignments(org_id, subject, role_key) VALUES($1, $2, $3) ON CONFLICT DO NOTHING`,
				testutil.OrgID, subject, roleKey,
			); err != nil {
				t.Fatalf("seed org grant %s/%s: %v", subject, roleKey, err)
			}
		} else {
			if _, err := e.db.Exec(
				`INSERT INTO identity.role_assignments(org_id, subject, role_key, scope_type, scope_id) VALUES($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
				testutil.OrgID, subject, roleKey, scopeType, scopeID,
			); err != nil {
				t.Fatalf("seed scoped grant %s/%s: %v", subject, roleKey, err)
			}
		}
	}
	partyID, err := e.partyStore.EnsureMemberParty(e.ctx, subject, name, "", "")
	if err != nil {
		t.Fatalf("ensure party %s: %v", subject, err)
	}
	return partyID
}

func (e *offboardingEnv) tokenFor(t *testing.T, subject string) string {
	t.Helper()
	tok, err := orbittoken.SignAccessToken(e.key, "offb-key", subject, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (e *offboardingEnv) do(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Org-ID", testutil.OrgID.String())
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := e.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, raw
}

func decodeChecklist(t *testing.T, raw []byte) identity.OffboardingChecklist {
	t.Helper()
	var out identity.OffboardingChecklist
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode checklist: %v\nbody=%s", err, raw)
	}
	return out
}

func TestOffboardingChecklistAndHandover_CashierPettyCashDraftsAndDiscrepancy(t *testing.T) {
	env := newOffboardingEnv(t)

	siteA, err := env.structureRepo.DefaultSite(env.ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := env.structureRepo.CreateSite(env.ctx, structure.CreateSiteInput{
		Name: "Offboarding Site B " + uuid.NewString()[:8],
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatalf("create siteB: %v", err)
	}

	cashierA := "offb-cashier-a"
	cashierB := "offb-cashier-b"
	cashierOtherSite := "offb-cashier-siteb"
	staffNoFinance := "offb-staff-sitea"
	siteMgrA := "offb-mgr-a"

	cashierAParty := env.seedMember(t, cashierA, "Cashier A", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String())
	cashierBParty := env.seedMember(t, cashierB, "Cashier B", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String())
	_ = env.seedMember(t, cashierOtherSite, "Cashier SiteB", string(identity.RoleCashier), string(identity.ScopeSite), siteB.ID.String())
	_ = env.seedMember(t, staffNoFinance, "Staff SiteA", string(identity.RoleStaff), string(identity.ScopeSite), siteA.ID.String())
	_ = env.seedMember(t, siteMgrA, "Site Manager A", string(identity.RoleSiteManager), string(identity.ScopeSite), siteA.ID.String())

	// Seed 1 active petty-cash account held by cashierA on siteA.
	pettyCash, err := env.expenseStore.InsertMoneyAccount(env.ctx, expenses.MoneyAccountInput{
		Kind:          expenses.KindPettyCash,
		Label:         "صندوق فروشنده‌ی ۱",
		SiteID:        &siteA.ID,
		HolderPartyID: &cashierAParty,
		Currency:      "IRR",
		ActorSubject:  "offb-admin",
	})
	if err != nil {
		t.Fatalf("insert petty cash: %v", err)
	}

	// Seed 2 open drafts created by cashierA on siteA.
	draft1ID := uuid.NewString()
	draft2ID := uuid.NewString()
	title1 := "پیش‌نویس اول"
	title2 := "پیش‌نویس دوم"
	amt := "150000"
	for _, d := range []struct{ id, title string }{
		{draft1ID, title1},
		{draft2ID, title2},
	} {
		t1 := d.title
		siteStr := siteA.ID.String()
		if err := env.expenseStore.InsertDraft(env.ctx, expenses.DraftInsert{
			ID:              d.id,
			Title:           &t1,
			EnteredAmount:   &amt,
			SiteID:          &siteStr,
			Step:            1,
			UploaderSubject: cashierA,
		}); err != nil {
			t.Fatalf("insert draft %s: %v", d.id, err)
		}
	}

	// Acceptance criterion 1 part A: GET checklist shows 3 open items (1 petty cash + 2 drafts).
	siteMgrAToken := env.tokenFor(t, siteMgrA)
	code, raw := env.do(t, siteMgrAToken, http.MethodGet, fmt.Sprintf("/api/v1/iam/members/%s/offboarding", cashierA), nil)
	if code != fiber.StatusOK {
		t.Fatalf("GET offboarding as site manager status = %d, body = %s", code, raw)
	}
	checklist := decodeChecklist(t, raw)
	if checklist.TotalOpen != 3 {
		t.Fatalf("expected total_open = 3, got %d (body=%s)", checklist.TotalOpen, raw)
	}
	if len(checklist.PettyCashAccounts) != 1 || checklist.PettyCashAccounts[0].ID.String() != pettyCash.ID {
		t.Fatalf("unexpected petty cash accounts: %+v", checklist.PettyCashAccounts)
	}
	if len(checklist.Drafts) != 2 {
		t.Fatalf("expected 2 drafts, got %d (%+v)", len(checklist.Drafts), checklist.Drafts)
	}
	if len(checklist.Discrepancies) != 0 {
		t.Fatalf("expected 0 discrepancies initially, got %d", len(checklist.Discrepancies))
	}
	if checklist.Cheques == nil || len(checklist.Cheques) != 0 || checklist.Assets == nil || len(checklist.Assets) != 0 {
		t.Fatalf("expected empty non-nil cheques and assets slices, got cheques=%#v assets=%#v", checklist.Cheques, checklist.Assets)
	}

	// Scope & permission enforcement on handover BEFORE mutating anything:
	// 1. Handover to member in wrong site (siteB only) -> 403 Forbidden.
	code, raw = env.do(t, siteMgrAToken, http.MethodPost, fmt.Sprintf("/api/v1/iam/members/%s/offboarding/handover", cashierA), identity.HandoverOffboardingRequest{
		ToSubject: cashierOtherSite,
		Items:     []identity.HandoverItemRef{{Kind: identity.OffboardingItemDraft, ID: draft1ID}},
	})
	if code != fiber.StatusForbidden {
		t.Fatalf("expected 403 handing over to wrong-site member, got %d (%s)", code, raw)
	}

	// 2. Handover draft to staff without finance write permission -> 403 Forbidden.
	code, raw = env.do(t, siteMgrAToken, http.MethodPost, fmt.Sprintf("/api/v1/iam/members/%s/offboarding/handover", cashierA), identity.HandoverOffboardingRequest{
		ToSubject: staffNoFinance,
		Items:     []identity.HandoverItemRef{{Kind: identity.OffboardingItemDraft, ID: draft1ID}},
	})
	if code != fiber.StatusForbidden {
		t.Fatalf("expected 403 handing over draft to staff without finance perm, got %d (%s)", code, raw)
	}

	// 2b. Handover to unknown member -> 404, and to suspended member -> 409 Conflict.
	code, raw = env.do(t, siteMgrAToken, http.MethodPost, fmt.Sprintf("/api/v1/iam/members/%s/offboarding/handover", cashierA), identity.HandoverOffboardingRequest{
		ToSubject: "non-existent-subject",
		Items:     []identity.HandoverItemRef{{Kind: identity.OffboardingItemDraft, ID: draft1ID}},
	})
	if code != fiber.StatusNotFound {
		t.Fatalf("expected 404 handing over to unknown member, got %d (%s)", code, raw)
	}
	suspendedPeer := "offb-suspended-peer"
	_ = env.seedMember(t, suspendedPeer, "Suspended Peer", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String())
	if _, err := env.db.Exec(
		`INSERT INTO identity.membership_states(org_id, subject, status, status_at) VALUES($1, $2, 'suspended', now())`,
		testutil.OrgID, suspendedPeer,
	); err != nil {
		t.Fatalf("mark suspended peer: %v", err)
	}
	code, raw = env.do(t, siteMgrAToken, http.MethodPost, fmt.Sprintf("/api/v1/iam/members/%s/offboarding/handover", cashierA), identity.HandoverOffboardingRequest{
		ToSubject: suspendedPeer,
		Items:     []identity.HandoverItemRef{{Kind: identity.OffboardingItemDraft, ID: draft1ID}},
	})
	if code != fiber.StatusConflict {
		t.Fatalf("expected 409 handing over to suspended member, got %d (%s)", code, raw)
	}

	// 3. Handover petty cash + 2 drafts to active cashierB on siteA -> 200 OK, zero remaining on cashierA, 3 on cashierB.
	code, raw = env.do(t, siteMgrAToken, http.MethodPost, fmt.Sprintf("/api/v1/iam/members/%s/offboarding/handover", cashierA), identity.HandoverOffboardingRequest{
		ToSubject: cashierB,
		Reason:    "پایان شیفت و تسویه",
		Items: []identity.HandoverItemRef{
			{Kind: identity.OffboardingItemPettyCash, ID: pettyCash.ID},
			{Kind: identity.OffboardingItemDraft, ID: draft1ID},
			{Kind: identity.OffboardingItemDraft, ID: draft2ID},
		},
	})
	if code != fiber.StatusOK {
		t.Fatalf("POST handover status = %d, body = %s", code, raw)
	}
	afterCashierA := decodeChecklist(t, raw)
	if afterCashierA.TotalOpen != 0 {
		t.Fatalf("expected cashierA total_open = 0 after handover, got %d (%s)", afterCashierA.TotalOpen, raw)
	}

	code, raw = env.do(t, siteMgrAToken, http.MethodGet, fmt.Sprintf("/api/v1/iam/members/%s/offboarding", cashierA), nil)
	if code != fiber.StatusOK {
		t.Fatalf("GET cashierA offboarding after handover status = %d, body = %s", code, raw)
	}
	if got := decodeChecklist(t, raw); got.TotalOpen != 0 {
		t.Fatalf("expected GET cashierA total_open = 0, got %d", got.TotalOpen)
	}

	code, raw = env.do(t, siteMgrAToken, http.MethodGet, fmt.Sprintf("/api/v1/iam/members/%s/offboarding", cashierB), nil)
	if code != fiber.StatusOK {
		t.Fatalf("GET cashierB offboarding after handover status = %d, body = %s", code, raw)
	}
	afterCashierB := decodeChecklist(t, raw)
	if afterCashierB.TotalOpen != 3 || len(afterCashierB.PettyCashAccounts) != 1 || len(afterCashierB.Drafts) != 2 {
		t.Fatalf("expected cashierB to hold 3 items (1 petty cash, 2 drafts), got %+v", afterCashierB)
	}
	pettyCashUUID, err := uuid.Parse(pettyCash.ID)
	if err != nil {
		t.Fatal(err)
	}
	updatedAcc, err := env.expenseStore.MoneyAccount(env.ctx, pettyCashUUID)
	if err != nil {
		t.Fatalf("read petty cash after handover: %v", err)
	}
	if updatedAcc.HolderPartyID == nil || *updatedAcc.HolderPartyID != cashierBParty.String() {
		t.Fatalf("expected petty cash holder_party_id = %s, got %v", cashierBParty, updatedAcc.HolderPartyID)
	}

	// Open & resolved discrepancies: only open discrepancy appears and can be handed over to someone with discrepancies.resolve (siteMgrA).
	discOpen, err := env.discrepStore.Open(env.ctx, discrepancies.OpenInput{
		SiteID:          &siteA.ID,
		Kind:            discrepancies.KindCashOverShort,
		SourceRefs:      []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:        "100000",
		Actual:          "90000",
		Difference:      "10000",
		Unit:            "IRR",
		AssignedRole:    string(identity.RoleCashier),
		AssigneeSubject: &cashierB,
	})
	if err != nil {
		t.Fatalf("open discrepancy: %v", err)
	}
	discDismissed, err := env.discrepStore.Open(env.ctx, discrepancies.OpenInput{
		SiteID:          &siteA.ID,
		Kind:            discrepancies.KindCashOverShort,
		SourceRefs:      []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:        "50000",
		Actual:          "50000",
		Difference:      "0",
		Unit:            "IRR",
		AssignedRole:    string(identity.RoleCashier),
		AssigneeSubject: &cashierB,
	})
	if err != nil {
		t.Fatalf("open 2nd discrepancy: %v", err)
	}
	if _, err := env.discrepStore.Dismiss(env.ctx, discDismissed.ID, discrepancies.DismissInput{Reason: "false alarm"}); err != nil {
		t.Fatalf("dismiss discrepancy: %v", err)
	}

	code, raw = env.do(t, env.adminToken, http.MethodGet, fmt.Sprintf("/api/v1/iam/members/%s/offboarding", cashierB), nil)
	if code != fiber.StatusOK {
		t.Fatalf("GET cashierB with discrepancy status = %d, body = %s", code, raw)
	}
	withDisc := decodeChecklist(t, raw)
	if len(withDisc.Discrepancies) != 1 || withDisc.Discrepancies[0].ID != discOpen.ID {
		t.Fatalf("expected 1 open discrepancy (%s), got %+v", discOpen.ID, withDisc.Discrepancies)
	}

	// Handover open discrepancy to siteMgrA (who holds discrepancies.resolve on siteA).
	code, raw = env.do(t, env.adminToken, http.MethodPost, fmt.Sprintf("/api/v1/iam/members/%s/offboarding/handover", cashierB), identity.HandoverOffboardingRequest{
		ToSubject: siteMgrA,
		Items:     []identity.HandoverItemRef{{Kind: identity.OffboardingItemDiscrepancy, ID: discOpen.ID.String()}},
	})
	if code != fiber.StatusOK {
		t.Fatalf("handover discrepancy status = %d, body = %s", code, raw)
	}
	reassignedDisc, err := env.discrepStore.Get(env.ctx, discOpen.ID)
	if err != nil {
		t.Fatalf("get reassigned discrepancy: %v", err)
	}
	if reassignedDisc.AssigneeSubject == nil || *reassignedDisc.AssigneeSubject != siteMgrA {
		t.Fatalf("expected discrepancy assignee = %s, got %v", siteMgrA, reassignedDisc.AssigneeSubject)
	}

	// Site-B manager (cannot see cashierB on siteA) gets 403 on GET offboarding.
	siteMgrB := "offb-mgr-b"
	_ = env.seedMember(t, siteMgrB, "Site Manager B", string(identity.RoleSiteManager), string(identity.ScopeSite), siteB.ID.String())
	code, _ = env.do(t, env.tokenFor(t, siteMgrB), http.MethodGet, fmt.Sprintf("/api/v1/iam/members/%s/offboarding", cashierB), nil)
	if code != fiber.StatusForbidden {
		t.Fatalf("expected 403 for site-B manager inspecting site-A cashier, got %d", code)
	}
}

func TestOffboardingSuspendAndRemoveWriteRemainingOpenItemsToAudit(t *testing.T) {
	env := newOffboardingEnv(t)

	siteA, err := env.structureRepo.DefaultSite(env.ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}

	cashierSus := "offb-suspend-target"
	cashierRem := "offb-remove-target"
	susParty := env.seedMember(t, cashierSus, "Suspend Cashier", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String())
	remParty := env.seedMember(t, cashierRem, "Remove Cashier", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String())

	susPetty, err := env.expenseStore.InsertMoneyAccount(env.ctx, expenses.MoneyAccountInput{
		Kind:          expenses.KindPettyCash,
		Label:         "صندوق تعلیق",
		SiteID:        &siteA.ID,
		HolderPartyID: &susParty,
		Currency:      "IRR",
		ActorSubject:  "offb-admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	remPetty, err := env.expenseStore.InsertMoneyAccount(env.ctx, expenses.MoneyAccountInput{
		Kind:          expenses.KindPettyCash,
		Label:         "صندوق حذف",
		SiteID:        &siteA.ID,
		HolderPartyID: &remParty,
		Currency:      "IRR",
		ActorSubject:  "offb-admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	remDraftID := uuid.NewString()
	remTitle := "پیش‌نویس باقی‌مانده"
	siteStr := siteA.ID.String()
	if err := env.expenseStore.InsertDraft(env.ctx, expenses.DraftInsert{
		ID:              remDraftID,
		Title:           &remTitle,
		SiteID:          &siteStr,
		Step:            1,
		UploaderSubject: cashierRem,
	}); err != nil {
		t.Fatal(err)
	}

	// Suspend with open petty cash account -> succeeds and records open_items in iam_audit.
	code, raw := env.do(t, env.adminToken, http.MethodPost, fmt.Sprintf("/api/v1/members/%s/suspend", cashierSus), map[string]string{
		"reason": "مرخصی بلندمدت",
	})
	if code != fiber.StatusOK {
		t.Fatalf("suspend with open items status = %d, body = %s", code, raw)
	}
	verifyAuditHasOpenItems(t, env.db, cashierSus, iamaudit.ActionMemberSuspended, 1, susPetty.ID)

	// Remove with open petty cash + open draft -> succeeds and records open_items in iam_audit.
	code, raw = env.do(t, env.adminToken, http.MethodDelete, fmt.Sprintf("/api/v1/members/%s", cashierRem), map[string]string{
		"reason": "پایان همکاری",
	})
	if code != fiber.StatusOK {
		t.Fatalf("remove with open items status = %d, body = %s", code, raw)
	}
	verifyAuditHasOpenItems(t, env.db, cashierRem, iamaudit.ActionMemberRemoved, 2, remPetty.ID, remDraftID)
}

func verifyAuditHasOpenItems(t *testing.T, db *sql.DB, subject, action string, wantTotal int, wantIDs ...string) {
	t.Helper()
	var afterRaw []byte
	err := db.QueryRow(
		`SELECT after FROM identity.iam_audit WHERE org_id = $1 AND action = $2 AND target_id = $3 ORDER BY created_at DESC LIMIT 1`,
		testutil.OrgID, action, subject,
	).Scan(&afterRaw)
	if err != nil {
		t.Fatalf("query iam_audit (%s, %s): %v", action, subject, err)
	}
	var payload struct {
		Subject   string                        `json:"subject"`
		OpenItems identity.OffboardingChecklist `json:"open_items"`
	}
	if err := json.Unmarshal(afterRaw, &payload); err != nil {
		t.Fatalf("unmarshal audit after (%s): %v", afterRaw, err)
	}
	if payload.Subject != subject {
		t.Fatalf("expected audit subject %s, got %s", subject, payload.Subject)
	}
	if payload.OpenItems.TotalOpen != wantTotal {
		t.Fatalf("expected audit open_items.total_open = %d, got %d (%s)", wantTotal, payload.OpenItems.TotalOpen, afterRaw)
	}
	bodyText := string(afterRaw)
	for _, id := range wantIDs {
		if !strings.Contains(bodyText, id) {
			t.Fatalf("expected audit after JSON to contain item ID %s, got %s", id, bodyText)
		}
	}
}
