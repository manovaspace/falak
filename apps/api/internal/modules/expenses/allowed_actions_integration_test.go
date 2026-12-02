package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type allowedActionsTestEnv struct {
	db         *sql.DB
	app        *fiber.App
	store      *PostgresStore
	periods    *stubPeriodChecker
	siteA      uuid.UUID
	siteB      uuid.UUID
	catID      string
	supplierID uuid.UUID
	cashBoxA   uuid.UUID
	cashBoxB   uuid.UUID
	tokens     map[string]string
}

func newAllowedActionsTestEnv(t *testing.T) *allowedActionsTestEnv {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("SyncSystemRoles: %v", err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(db)
	siteA, err := siteStore.DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := siteStore.CreateSite(orgCtx, structure.CreateSiteInput{Name: "شعبه دوم", Type: structure.SiteBranch})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})
	supplier, err := partyStore.CreateParty(orgCtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده تست", Roles: []parties.RoleInput{{Role: parties.RoleSupplier}}, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}

	accessStore := identity.NewPostgresAccessStore(db)
	if err := accessStore.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:  "finance_reader",
		Name: "Finance Reader",
		Permissions: []authorization.Permission{
			identity.PermFinanceEntriesRead,
			identity.PermFinanceAccountsRead,
			identity.PermFinanceHistoryRead,
		},
	}, "setup"); err != nil {
		t.Fatalf("create finance_reader role: %v", err)
	}

	// Use CreateRoleAssignmentEntry for cashier so default 10,000,000 Toman (100,000,000 minor) limit applies.
	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"aa-owner", string(identity.RoleOwner), "", ""},
		{"aa-admin", string(identity.RoleAdmin), "", ""},
		{"aa-site-mgr-a", string(identity.RoleSiteManager), string(identity.ScopeSite), siteA.ID.String()},
		{"aa-accountant", string(identity.RoleAccountant), "", ""},
		{"aa-cashier-a1", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String()},
		{"aa-cashier-a2", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String()},
		{"aa-supervisor", string(identity.RoleSupervisor), string(identity.ScopeSite), siteA.ID.String()},
		{"aa-staff", string(identity.RoleStaff), "", ""},
		{"aa-reader", "finance_reader", "", ""},
	} {
		if err := accessStore.TouchSubject(orgCtx, assign.subject); err != nil {
			t.Fatalf("touch %s: %v", assign.subject, err)
		}
		if _, err := accessStore.CreateRoleAssignmentEntry(orgCtx, identity.CreateRoleAssignmentInput{
			Subject:      assign.subject,
			Role:         assign.role,
			ScopeType:    assign.scopeType,
			ScopeID:      assign.scopeID,
			ActorSubject: "setup",
		}); err != nil {
			t.Fatalf("assign %s: %v", assign.subject, err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"aa-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	t.Cleanup(jwksServer.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwksServer.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(db))
	if err != nil {
		t.Fatal(err)
	}
	authenticator := identity.Authenticator{
		FallbackOrg: testutil.OrgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Store: accessStore},
		Authorizer:  authorizer,
	}

	periods := &stubPeriodChecker{}
	store := newTestExpenseStore(db).
		WithPeriodChecker(periods).
		WithPartySync(partyStore).
		WithPartyReader(testPartyPort{store: partyStore})

	cat, err := store.InsertExpenseCategory(orgCtx, ExpenseCategoryInsert{
		Slug: "aa-operating", NameFA: "عملیاتی", NameEN: "Operating",
		Nature: ptrCategoryNature(NatureOperating), SortOrder: 1, Actor: "setup",
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	cashBoxA, err := store.InsertMoneyAccount(orgCtx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق شعبه اول", SiteID: &siteA.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create cashBoxA: %v", err)
	}
	cashBoxB, err := store.InsertMoneyAccount(orgCtx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق شعبه دوم", SiteID: &siteB.ID, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create cashBoxB: %v", err)
	}

	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	sign := func(subject string) string {
		tok, signErr := orbittoken.SignAccessToken(key, "aa-key", subject, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}

	return &allowedActionsTestEnv{
		db:         db,
		app:        app,
		store:      store,
		periods:    periods,
		siteA:      siteA.ID,
		siteB:      siteB.ID,
		catID:      cat.ID,
		supplierID: supplier.ID,
		cashBoxA:   uuid.MustParse(cashBoxA.ID),
		cashBoxB:   uuid.MustParse(cashBoxB.ID),
		tokens: map[string]string{
			"owner":        sign("aa-owner"),
			"admin":        sign("aa-admin"),
			"site_manager": sign("aa-site-mgr-a"),
			"accountant":   sign("aa-accountant"),
			"cashier":      sign("aa-cashier-a1"),
			"cashier2":     sign("aa-cashier-a2"),
			"supervisor":   sign("aa-supervisor"),
			"staff":        sign("aa-staff"),
			"reader":       sign("aa-reader"),
		},
	}
}

func (e *allowedActionsTestEnv) req(t *testing.T, who, method, path, body, contentType string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Authorization", "Bearer "+e.tokens[who])
	res, err := e.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (e *allowedActionsTestEnv) reqJSON(t *testing.T, who, method, path string, payload any) *http.Response {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return e.req(t, who, method, path, string(raw), "application/json")
}

func decodeRawJSONMap(t *testing.T, res *http.Response) map[string]json.RawMessage {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode JSON map (%s): %v", raw, err)
	}
	return out
}

func assertAllowedActionsField(t *testing.T, m map[string]json.RawMessage) []string {
	t.Helper()
	raw, ok := m["allowed_actions"]
	if !ok {
		t.Fatalf("response missing allowed_actions key: %v", m)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" || !strings.HasPrefix(trimmed, "[") {
		t.Fatalf("allowed_actions must serialize as JSON array (never null), got %s", trimmed)
	}
	var actions []string
	if err := json.Unmarshal(raw, &actions); err != nil {
		t.Fatalf("unmarshal allowed_actions (%s): %v", trimmed, err)
	}
	return actions
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	slices.Sort(out)
	return out
}

func TestEntryAllowedActionsPerRoleAndState(t *testing.T) {
	env := newAllowedActionsTestEnv(t)

	// Helper to create a posted out entry on siteA.
	createOutEntry := func(who string, amount string, occurredAt time.Time) (string, int) {
		res := env.reqJSON(t, who, http.MethodPost, "/api/v1/entries", map[string]any{
			"type":                  "out",
			"category_id":           env.catID,
			"amount":                amount,
			"site_id":               env.siteA.String(),
			"money_account_id":      env.cashBoxA.String(),
			"counterparty_party_id": env.supplierID.String(),
			"title":                 "Test entry " + amount,
			"occurred_at":           occurredAt.UTC().Format(time.RFC3339),
		})
		if res.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("create entry status=%d body=%s", res.StatusCode, raw)
		}
		m := decodeRawJSONMap(t, res)
		var id string
		var version int
		_ = json.Unmarshal(m["id"], &id)
		_ = json.Unmarshal(m["version"], &version)
		return id, version
	}

	now := time.Now().UTC().Truncate(time.Second)

	// 1. Per-role table test for an unpaid posted out entry on siteA (within cashier limit: 100,000 Toman).
	allEntryActions := []string{"edit", "pay", "attach", "restore", "override_rate", "void"}
	roleExpectations := []struct {
		role        string
		canRead     bool
		wantActions []string
	}{
		{role: "owner", canRead: true, wantActions: []string{"attach", "edit", "override_rate", "pay", "restore", "void"}},
		{role: "admin", canRead: true, wantActions: []string{"attach", "edit", "override_rate", "pay", "restore", "void"}},
		{role: "site_manager", canRead: true, wantActions: []string{"attach", "edit", "override_rate", "pay", "void"}},
		{role: "accountant", canRead: true, wantActions: []string{"attach", "edit", "override_rate", "pay", "restore", "void"}},
		{role: "reader", canRead: true, wantActions: []string{}},
		{role: "supervisor", canRead: false},
		{role: "staff", canRead: false},
	}

	for _, tc := range roleExpectations {
		t.Run("role_"+tc.role, func(t *testing.T) {
			entryID, ver := createOutEntry("admin", "100000", now)

			getRes := env.req(t, tc.role, http.MethodGet, "/api/v1/entries/"+entryID, "", "")
			if !tc.canRead {
				_ = getRes.Body.Close()
				if getRes.StatusCode != http.StatusForbidden {
					t.Fatalf("%s GET /entries/:id = %d, want 403", tc.role, getRes.StatusCode)
				}
				return
			}
			if getRes.StatusCode != http.StatusOK {
				raw, _ := io.ReadAll(getRes.Body)
				_ = getRes.Body.Close()
				t.Fatalf("%s GET /entries/:id = %d, body=%s", tc.role, getRes.StatusCode, raw)
			}
			got := assertAllowedActionsField(t, decodeRawJSONMap(t, getRes))
			if !slices.Equal(sortedCopy(got), sortedCopy(tc.wantActions)) {
				t.Fatalf("%s GET /entries/:id allowed_actions = %v, want %v", tc.role, got, tc.wantActions)
			}

			// Verify /entries list matches detail allowed_actions.
			listRes := env.req(t, tc.role, http.MethodGet, "/api/v1/entries?page_size=50", "", "")
			if listRes.StatusCode != http.StatusOK {
				t.Fatalf("%s GET /entries = %d", tc.role, listRes.StatusCode)
			}
			listMap := decodeRawJSONMap(t, listRes)
			var items []map[string]json.RawMessage
			_ = json.Unmarshal(listMap["items"], &items)
			var foundInList bool
			for _, it := range items {
				var id string
				_ = json.Unmarshal(it["id"], &id)
				if id == entryID {
					foundInList = true
					listActions := assertAllowedActionsField(t, it)
					if !slices.Equal(sortedCopy(listActions), sortedCopy(tc.wantActions)) {
						t.Fatalf("%s list allowed_actions = %v, want %v", tc.role, listActions, tc.wantActions)
					}
				}
			}
			if !foundInList {
				t.Fatalf("%s did not find entry %s in GET /entries", tc.role, entryID)
			}

			// Verify /expenses/:id and /expenses list carry allowed_actions.
			expRes := env.req(t, tc.role, http.MethodGet, "/api/v1/expenses/"+entryID, "", "")
			if expRes.StatusCode != http.StatusOK {
				t.Fatalf("%s GET /expenses/:id = %d", tc.role, expRes.StatusCode)
			}
			expActions := assertAllowedActionsField(t, decodeRawJSONMap(t, expRes))
			for _, required := range []string{"edit", "void", "pay", "attach", "restore"} {
				if slices.Contains(tc.wantActions, required) != slices.Contains(expActions, required) {
					t.Fatalf("%s GET /expenses/:id allowed_actions=%v mismatch for %q vs want %v", tc.role, expActions, required, tc.wantActions)
				}
			}
			expListRes := env.req(t, tc.role, http.MethodGet, "/api/v1/expenses?page_size=50", "", "")
			if expListRes.StatusCode != http.StatusOK {
				t.Fatalf("%s GET /expenses = %d", tc.role, expListRes.StatusCode)
			}
			expListMap := decodeRawJSONMap(t, expListRes)
			var expListItems []map[string]json.RawMessage
			_ = json.Unmarshal(expListMap["items"], &expListItems)
			for _, it := range expListItems {
				var id string
				_ = json.Unmarshal(it["id"], &id)
				if id == entryID {
					la := assertAllowedActionsField(t, it)
					if !slices.Equal(sortedCopy(la), sortedCopy(expActions)) {
						t.Fatalf("%s GET /expenses list allowed_actions=%v, want %v", tc.role, la, expActions)
					}
				}
			}

			// Exercise every non-void action first, then void last so all listed actions succeed and omitted ones are refused.
			callAction := func(action string) int {
				switch action {
				case "edit":
					res := env.reqJSON(t, tc.role, http.MethodPut, "/api/v1/entries/"+entryID, map[string]any{
						"title":            "Edited by " + tc.role,
						"expected_version": ver,
					})
					defer func() { _ = res.Body.Close() }()
					if res.StatusCode == http.StatusOK {
						ver++
					}
					return res.StatusCode
				case "attach":
					var buf bytes.Buffer
					mw := multipart.NewWriter(&buf)
					fw, _ := mw.CreateFormFile("file", "receipt.png")
					_, _ = fw.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde\x00\x00\x00\x0cIDATx\x9cc\xf8\x0f\x00\x00\x01\x01\x00\x05\x18\xd8N\x00\x00\x00\x00IEND\xaeB`\x82"))
					_ = mw.Close()
					res := env.req(t, tc.role, http.MethodPost, "/api/v1/entries/"+entryID+"/attachments", buf.String(), mw.FormDataContentType())
					_ = res.Body.Close()
					return res.StatusCode
				case "override_rate":
					res := env.reqJSON(t, tc.role, http.MethodPut, "/api/v1/entries/"+entryID+"/valuations/USD", map[string]any{
						"rate_in_irr": "600000",
						"reason":      "manual check",
					})
					defer func() { _ = res.Body.Close() }()
					if res.StatusCode == http.StatusOK {
						ver++
					}
					return res.StatusCode
				case "restore":
					res := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/expenses/"+entryID+"/revisions/1/restore", map[string]any{
						"expected_version": ver,
					})
					defer func() { _ = res.Body.Close() }()
					if res.StatusCode == http.StatusOK {
						ver++
					}
					return res.StatusCode
				case "pay":
					// Pay on a second unpaid entry? No, test pay on a fresh unpaid entry or test void BEFORE pay!
					// If we test void first on a separate entry, or pay last after void on a separate entry:
					payEntryID, _ := createOutEntry("admin", "100000", now)
					res := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/expenses/"+payEntryID+"/payments", map[string]any{
						"amount": "50000",
						"method": "cash",
					})
					_ = res.Body.Close()
					return res.StatusCode
				case "void":
					res := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/entries/"+entryID+"/void", map[string]any{
						"expected_version": ver,
						"reason":           "test void",
					})
					_ = res.Body.Close()
					return res.StatusCode
				default:
					t.Fatalf("unknown action %s", action)
					return 0
				}
			}

			for _, action := range allEntryActions {
				status := callAction(action)
				listed := slices.Contains(got, action)
				if listed {
					if status < 200 || status >= 300 {
						t.Fatalf("role=%s action=%s was in allowed_actions %v, but endpoint returned %d", tc.role, action, got, status)
					}
				} else {
					if status < 400 || status >= 500 {
						t.Fatalf("role=%s action=%s was NOT in allowed_actions %v, but endpoint returned %d", tc.role, action, got, status)
					}
				}
			}
		})
	}

	// 2. Cashier own vs other entry, and within vs exceeding amount limit (10M Toman = 100M minor units).
	t.Run("cashier own, other, and amount limit", func(t *testing.T) {
		ownWithinID, ownVer := createOutEntry("cashier", "5000000", now)
		ownOverCashierID := uuid.New()
		if err := env.store.InsertEntry(tenancy.WithOrg(context.Background(), testutil.OrgID), EntryInsert{
			ID:               ownOverCashierID,
			Type:             EntryTypeOut,
			CategoryID:       uuid.MustParse(env.catID),
			EnteredAmount:    "15000000",
			AmountMinorUnits: "150000000",
			OccurredAt:       now,
			SiteID:           &env.siteA,
			UploaderSubject:  "aa-cashier-a1",
		}); err != nil {
			t.Fatalf("insert over-limit entry for cashier: %v", err)
		}
		otherCashierID, _ := createOutEntry("cashier2", "200000", now)

		// Cashier sees ownWithinID with ["attach", "edit"].
		res1 := env.req(t, "cashier", http.MethodGet, "/api/v1/entries/"+ownWithinID, "", "")
		if res1.StatusCode != http.StatusOK {
			t.Fatalf("cashier GET own within limit = %d", res1.StatusCode)
		}
		a1 := assertAllowedActionsField(t, decodeRawJSONMap(t, res1))
		if !slices.Equal(sortedCopy(a1), []string{"attach", "edit"}) {
			t.Fatalf("cashier own within limit allowed_actions = %v, want [attach edit]", a1)
		}
		editOK := env.reqJSON(t, "cashier", http.MethodPut, "/api/v1/entries/"+ownWithinID, map[string]any{
			"title": "Updated within limit", "expected_version": ownVer,
		})
		_ = editOK.Body.Close()
		if editOK.StatusCode != http.StatusOK {
			t.Fatalf("cashier PUT own within limit = %d, want 200", editOK.StatusCode)
		}

		// Cashier sees ownOverCashierID WITHOUT "edit" (only "attach"), and PUT fails with 403 amount_limit_exceeded.
		resOver := env.req(t, "cashier", http.MethodGet, "/api/v1/entries/"+ownOverCashierID.String(), "", "")
		if resOver.StatusCode != http.StatusOK {
			t.Fatalf("cashier GET own over limit = %d", resOver.StatusCode)
		}
		aOver := assertAllowedActionsField(t, decodeRawJSONMap(t, resOver))
		if !slices.Equal(sortedCopy(aOver), []string{"attach"}) {
			t.Fatalf("cashier own over limit allowed_actions = %v, want [attach]", aOver)
		}
		editRefused := env.reqJSON(t, "cashier", http.MethodPut, "/api/v1/entries/"+ownOverCashierID.String(), map[string]any{
			"title": "Blocked over limit", "expected_version": 1,
		})
		requireEntryError(t, editRefused, http.StatusForbidden, apierr.AmountLimitExceeded)

		// Another user's entry is NOT visible to cashier (404 on GET, excluded from list).
		otherGet := env.req(t, "cashier", http.MethodGet, "/api/v1/entries/"+otherCashierID, "", "")
		_ = otherGet.Body.Close()
		if otherGet.StatusCode != http.StatusNotFound {
			t.Fatalf("cashier GET other user entry = %d, want 404", otherGet.StatusCode)
		}
		listRes := env.req(t, "cashier", http.MethodGet, "/api/v1/entries?page_size=50", "", "")
		listMap := decodeRawJSONMap(t, listRes)
		var items []map[string]json.RawMessage
		_ = json.Unmarshal(listMap["items"], &items)
		for _, it := range items {
			var id string
			_ = json.Unmarshal(it["id"], &id)
			if id == otherCashierID {
				t.Fatalf("cashier list leaked another user's entry %s", otherCashierID)
			}
		}
	})

	// 3. Voided entry lists no write actions; closed period removes edit/void/restore; active payment removes void.
	t.Run("voided, closed period, and active payment guards", func(t *testing.T) {
		entryID, _ := createOutEntry("admin", "200000", now)

		// Pay 50,000 on entryID -> "void" must disappear from allowed_actions, and POST /void returns 409!
		payRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/"+entryID+"/payments", map[string]any{
			"amount": "50000",
			"method": "cash",
		})
		if payRes.StatusCode != http.StatusCreated {
			t.Fatalf("pay status = %d", payRes.StatusCode)
		}
		_ = payRes.Body.Close()

		paidGet := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+entryID, "", "")
		paidActions := assertAllowedActionsField(t, decodeRawJSONMap(t, paidGet))
		if slices.Contains(paidActions, "void") {
			t.Fatalf("entry with active payment still listed void: %v", paidActions)
		}
		voidPaidRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries/"+entryID+"/void", map[string]any{"reason": "blocked"})
		_ = voidPaidRes.Body.Close()
		if voidPaidRes.StatusCode != http.StatusConflict {
			t.Fatalf("void entry with active payment = %d, want 409", voidPaidRes.StatusCode)
		}

		// Closed period removes edit, void, restore!
		octTime := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
		closedEntryID, _ := createOutEntry("admin", "300000", octTime)
		env.periods.setClosed(func(at time.Time) bool {
			return at.Before(time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC))
		})
		t.Cleanup(func() { env.periods.setClosed(nil) })

		closedGet := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+closedEntryID, "", "")
		closedActions := assertAllowedActionsField(t, decodeRawJSONMap(t, closedGet))
		for _, blocked := range []string{"edit", "void", "restore"} {
			if slices.Contains(closedActions, blocked) {
				t.Fatalf("closed period entry still listed %q: %v", blocked, closedActions)
			}
		}
		for _, path := range []struct {
			method, path string
			body         map[string]any
		}{
			{http.MethodPut, "/api/v1/entries/" + closedEntryID, map[string]any{"title": "closed", "expected_version": 1}},
			{http.MethodPost, "/api/v1/entries/" + closedEntryID + "/void", map[string]any{"reason": "closed"}},
			{http.MethodPost, "/api/v1/expenses/" + closedEntryID + "/revisions/1/restore", map[string]any{"expected_version": 1}},
		} {
			r := env.reqJSON(t, "admin", path.method, path.path, path.body)
			requireEntryError(t, r, http.StatusForbidden, apierr.PeriodClosed)
		}

		// Voided entry lists NO write actions ([]).
		env.periods.setClosed(nil)
		voidableID, _ := createOutEntry("admin", "100000", now)
		vRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries/"+voidableID+"/void", map[string]any{
			"expected_version": 1, "reason": "mistake",
		})
		if vRes.StatusCode != http.StatusOK {
			t.Fatalf("void status = %d", vRes.StatusCode)
		}
		vActions := assertAllowedActionsField(t, decodeRawJSONMap(t, vRes))
		if len(vActions) != 0 {
			t.Fatalf("voided entry allowed_actions = %v, want []", vActions)
		}
		voidGet := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+voidableID, "", "")
		voidGetActions := assertAllowedActionsField(t, decodeRawJSONMap(t, voidGet))
		if len(voidGetActions) != 0 {
			t.Fatalf("GET voided entry allowed_actions = %v, want []", voidGetActions)
		}
	})
}

func TestDraftAllowedActionsPerRole(t *testing.T) {
	env := newAllowedActionsTestEnv(t)

	roleExpectations := []struct {
		role        string
		canRead     bool
		wantActions []string
	}{
		{role: "owner", canRead: true, wantActions: []string{"attach", "delete", "edit", "post"}},
		{role: "admin", canRead: true, wantActions: []string{"attach", "delete", "edit", "post"}},
		{role: "site_manager", canRead: true, wantActions: []string{"attach", "delete", "edit", "post"}},
		{role: "accountant", canRead: true, wantActions: []string{"attach", "delete", "edit", "post"}},
		{role: "reader", canRead: true, wantActions: []string{}},
		{role: "supervisor", canRead: false},
		{role: "staff", canRead: false},
	}

	for _, tc := range roleExpectations {
		t.Run("role_"+tc.role, func(t *testing.T) {
			dRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
				"title":       "Role draft",
				"category_id": env.catID,
				"amount":      "100000",
				"site_id":     env.siteA.String(),
			})
			if dRes.StatusCode != http.StatusCreated {
				t.Fatalf("create draft = %d", dRes.StatusCode)
			}
			dm := decodeRawJSONMap(t, dRes)
			var draftID string
			_ = json.Unmarshal(dm["id"], &draftID)

			getRes := env.req(t, tc.role, http.MethodGet, "/api/v1/expenses/drafts/"+draftID, "", "")
			if !tc.canRead {
				_ = getRes.Body.Close()
				if getRes.StatusCode != http.StatusForbidden {
					t.Fatalf("%s GET draft = %d, want 403", tc.role, getRes.StatusCode)
				}
				return
			}
			got := assertAllowedActionsField(t, decodeRawJSONMap(t, getRes))
			if !slices.Equal(sortedCopy(got), sortedCopy(tc.wantActions)) {
				t.Fatalf("%s draft allowed_actions = %v, want %v", tc.role, got, tc.wantActions)
			}

			// List parity check.
			listRes := env.req(t, tc.role, http.MethodGet, "/api/v1/expenses/drafts", "", "")
			listMap := decodeRawJSONMap(t, listRes)
			var items []map[string]json.RawMessage
			_ = json.Unmarshal(listMap["items"], &items)
			for _, it := range items {
				var id string
				_ = json.Unmarshal(it["id"], &id)
				if id == draftID {
					la := assertAllowedActionsField(t, it)
					if !slices.Equal(sortedCopy(la), sortedCopy(tc.wantActions)) {
						t.Fatalf("%s draft list allowed_actions = %v, want %v", tc.role, la, tc.wantActions)
					}
				}
			}

			// Test edit, attach, post, delete.
			editRes := env.reqJSON(t, tc.role, http.MethodPut, "/api/v1/expenses/drafts/"+draftID, map[string]any{"title": "Updated"})
			_ = editRes.Body.Close()
			if slices.Contains(got, "edit") != (editRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s PUT draft = %d vs allowed=%v", tc.role, editRes.StatusCode, got)
			}

			var attBuf bytes.Buffer
			mw := multipart.NewWriter(&attBuf)
			fw, _ := mw.CreateFormFile("file", "draft.png")
			_, _ = fw.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde\x00\x00\x00\x0cIDATx\x9cc\xf8\x0f\x00\x00\x01\x01\x00\x05\x18\xd8N\x00\x00\x00\x00IEND\xaeB`\x82"))
			_ = mw.Close()
			attRes := env.req(t, tc.role, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/attachments", attBuf.String(), mw.FormDataContentType())
			_ = attRes.Body.Close()
			if slices.Contains(got, "attach") != (attRes.StatusCode >= 200 && attRes.StatusCode < 300) {
				t.Fatalf("%s POST draft/attachments = %d vs allowed=%v", tc.role, attRes.StatusCode, got)
			}

			postRes := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", map[string]any{})
			_ = postRes.Body.Close()
			if slices.Contains(got, "post") != (postRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s POST draft/post = %d vs allowed=%v", tc.role, postRes.StatusCode, got)
			}

			// Create a fresh draft for delete check.
			d2Res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
				"title": "Del draft", "site_id": env.siteA.String(),
			})
			var d2ID string
			_ = json.Unmarshal(decodeRawJSONMap(t, d2Res)["id"], &d2ID)
			delRes := env.req(t, tc.role, http.MethodDelete, "/api/v1/expenses/drafts/"+d2ID, "", "")
			_ = delRes.Body.Close()
			if slices.Contains(got, "delete") != (delRes.StatusCode == http.StatusNoContent) {
				t.Fatalf("%s DELETE draft = %d vs allowed=%v", tc.role, delRes.StatusCode, got)
			}
		})
	}

	// Cashier own draft vs other draft + closed period on draft.
	t.Run("cashier own draft and closed period", func(t *testing.T) {
		octTime := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
		cRes := env.reqJSON(t, "cashier", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
			"title":       "Cashier draft",
			"category_id": env.catID,
			"amount":      "100000",
			"site_id":     env.siteA.String(),
			"purchase_at": octTime.Format(time.RFC3339),
		})
		if cRes.StatusCode != http.StatusCreated {
			t.Fatalf("cashier create draft = %d", cRes.StatusCode)
		}
		var cDraftID string
		_ = json.Unmarshal(decodeRawJSONMap(t, cRes)["id"], &cDraftID)

		getOwn := env.req(t, "cashier", http.MethodGet, "/api/v1/expenses/drafts/"+cDraftID, "", "")
		ownActions := assertAllowedActionsField(t, decodeRawJSONMap(t, getOwn))
		if !slices.Equal(sortedCopy(ownActions), []string{"attach", "delete", "edit", "post"}) {
			t.Fatalf("cashier own draft actions = %v", ownActions)
		}

		// Close Oct period -> post is removed while edit/attach/delete remain.
		env.periods.setClosed(func(at time.Time) bool {
			return at.Before(time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC))
		})
		defer env.periods.setClosed(nil)

		closedGet := env.req(t, "cashier", http.MethodGet, "/api/v1/expenses/drafts/"+cDraftID, "", "")
		closedActions := assertAllowedActionsField(t, decodeRawJSONMap(t, closedGet))
		if !slices.Equal(sortedCopy(closedActions), []string{"attach", "delete", "edit"}) {
			t.Fatalf("closed period draft actions = %v, want [attach delete edit]", closedActions)
		}
		postRefused := env.reqJSON(t, "cashier", http.MethodPost, "/api/v1/expenses/drafts/"+cDraftID+"/post", map[string]any{})
		requireEntryError(t, postRefused, http.StatusForbidden, apierr.PeriodClosed)

		// Another user's draft is not visible to cashier2.
		otherGet := env.req(t, "cashier2", http.MethodGet, "/api/v1/expenses/drafts/"+cDraftID, "", "")
		_ = otherGet.Body.Close()
		if otherGet.StatusCode != http.StatusNotFound {
			t.Fatalf("cashier2 GET other draft = %d, want 404", otherGet.StatusCode)
		}
	})
}

func TestPaymentAllowedActionsPerRole(t *testing.T) {
	env := newAllowedActionsTestEnv(t)

	roleExpectations := []struct {
		role        string
		canRead     bool
		wantActions []string
	}{
		{role: "owner", canRead: true, wantActions: []string{"allocate", "void"}},
		{role: "admin", canRead: true, wantActions: []string{"allocate", "void"}},
		{role: "site_manager", canRead: true, wantActions: []string{"allocate", "void"}},
		{role: "accountant", canRead: true, wantActions: []string{"allocate", "void"}},
		{role: "reader", canRead: true, wantActions: []string{}},
		{role: "cashier", canRead: false},
		{role: "supervisor", canRead: false},
		{role: "staff", canRead: false},
	}

	// Create an open entry on siteA to allocate against.
	eRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":                  "out",
		"category_id":           env.catID,
		"amount":                "5000000",
		"site_id":               env.siteA.String(),
		"counterparty_party_id": env.supplierID.String(),
	})
	if eRes.StatusCode != http.StatusCreated {
		t.Fatalf("create entry = %d", eRes.StatusCode)
	}
	var entryID string
	_ = json.Unmarshal(decodeRawJSONMap(t, eRes)["id"], &entryID)

	for _, tc := range roleExpectations {
		t.Run("role_"+tc.role, func(t *testing.T) {
			pRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/payments", map[string]any{
				"direction":             "out",
				"money_account_id":      env.cashBoxA.String(),
				"amount":                "100000",
				"method":                "cash",
				"counterparty_party_id": env.supplierID.String(),
			})
			if pRes.StatusCode != http.StatusCreated {
				t.Fatalf("create payment = %d", pRes.StatusCode)
			}
			var payID string
			_ = json.Unmarshal(decodeRawJSONMap(t, pRes)["id"], &payID)

			getRes := env.req(t, tc.role, http.MethodGet, "/api/v1/payments/"+payID, "", "")
			if !tc.canRead {
				_ = getRes.Body.Close()
				if getRes.StatusCode != http.StatusForbidden {
					t.Fatalf("%s GET payment = %d, want 403", tc.role, getRes.StatusCode)
				}
				return
			}
			got := assertAllowedActionsField(t, decodeRawJSONMap(t, getRes))
			if !slices.Equal(sortedCopy(got), sortedCopy(tc.wantActions)) {
				t.Fatalf("%s payment allowed_actions = %v, want %v", tc.role, got, tc.wantActions)
			}

			allocRes := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/payments/"+payID+"/allocations", map[string]any{
				"allocations": []map[string]any{{"entry_id": entryID, "amount": "50000"}},
			})
			_ = allocRes.Body.Close()
			if slices.Contains(got, "allocate") != (allocRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s allocate status=%d vs allowed=%v", tc.role, allocRes.StatusCode, got)
			}

			voidRes := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/payments/"+payID+"/void", map[string]any{
				"reason": "test void",
			})
			_ = voidRes.Body.Close()
			if slices.Contains(got, "void") != (voidRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s void status=%d vs allowed=%v", tc.role, voidRes.StatusCode, got)
			}
		})
	}

	t.Run("voided payment and closed period and cross-site allocation", func(t *testing.T) {
		octTime := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
		// Entry on siteB.
		eBRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
			"type":                  "out",
			"category_id":           env.catID,
			"amount":                "100000",
			"site_id":               env.siteB.String(),
			"counterparty_party_id": env.supplierID.String(),
		})
		var entryBID string
		_ = json.Unmarshal(decodeRawJSONMap(t, eBRes)["id"], &entryBID)

		// Fully allocated payment on siteA cashbox allocated to siteB entry -> siteA manager cannot void!
		pCrossRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/payments", map[string]any{
			"direction":             "out",
			"money_account_id":      env.cashBoxA.String(),
			"amount":                "100000",
			"method":                "cash",
			"counterparty_party_id": env.supplierID.String(),
			"paid_at":               octTime.Format(time.RFC3339),
			"allocations":           []map[string]any{{"entry_id": entryBID, "amount": "100000"}},
		})
		if pCrossRes.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(pCrossRes.Body)
			_ = pCrossRes.Body.Close()
			t.Fatalf("create cross payment = %d body=%s", pCrossRes.StatusCode, raw)
		}
		var crossPayID string
		_ = json.Unmarshal(decodeRawJSONMap(t, pCrossRes)["id"], &crossPayID)

		// Fully allocated -> no "allocate"; cross-site entryB -> siteA site_manager has no "void" either!
		mgrGet := env.req(t, "site_manager", http.MethodGet, "/api/v1/payments/"+crossPayID, "", "")
		mgrActions := assertAllowedActionsField(t, decodeRawJSONMap(t, mgrGet))
		if len(mgrActions) != 0 {
			t.Fatalf("site_manager cross-site fully-allocated payment allowed_actions = %v, want []", mgrActions)
		}
		mgrVoid := env.reqJSON(t, "site_manager", http.MethodPost, "/api/v1/payments/"+crossPayID+"/void", map[string]any{"reason": "blocked"})
		_ = mgrVoid.Body.Close()
		if mgrVoid.StatusCode != http.StatusForbidden {
			t.Fatalf("site_manager void cross-site payment = %d, want 403", mgrVoid.StatusCode)
		}

		// Admin sees ["void"] (no "allocate" since fully allocated).
		admGet := env.req(t, "admin", http.MethodGet, "/api/v1/payments/"+crossPayID, "", "")
		admActions := assertAllowedActionsField(t, decodeRawJSONMap(t, admGet))
		if !slices.Equal(admActions, []string{"void"}) {
			t.Fatalf("admin fully allocated payment allowed_actions = %v, want [void]", admActions)
		}

		// Close Oct period -> admin loses "void" too.
		env.periods.setClosed(func(at time.Time) bool {
			return at.Before(time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC))
		})
		closedGet := env.req(t, "admin", http.MethodGet, "/api/v1/payments/"+crossPayID, "", "")
		closedActions := assertAllowedActionsField(t, decodeRawJSONMap(t, closedGet))
		if len(closedActions) != 0 {
			t.Fatalf("closed period payment allowed_actions = %v, want []", closedActions)
		}
		env.periods.setClosed(nil)

		// Void payment -> allowed_actions becomes [].
		vRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/payments/"+crossPayID+"/void", map[string]any{"reason": "voided"})
		if vRes.StatusCode != http.StatusOK {
			t.Fatalf("void payment = %d", vRes.StatusCode)
		}
		vActions := assertAllowedActionsField(t, decodeRawJSONMap(t, vRes))
		if len(vActions) != 0 {
			t.Fatalf("voided payment allowed_actions = %v, want []", vActions)
		}
	})
}

func TestMoneyAccountAllowedActionsPerRole(t *testing.T) {
	env := newAllowedActionsTestEnv(t)

	roleExpectations := []struct {
		role        string
		canRead     bool
		wantActions []string
	}{
		{role: "owner", canRead: true, wantActions: []string{"edit", "reconcile"}},
		{role: "admin", canRead: true, wantActions: []string{"edit", "reconcile"}},
		{role: "site_manager", canRead: true, wantActions: []string{"reconcile"}},
		{role: "accountant", canRead: true, wantActions: []string{"reconcile"}},
		{role: "reader", canRead: true, wantActions: []string{}},
		{role: "cashier", canRead: false},
		{role: "supervisor", canRead: false},
		{role: "staff", canRead: false},
	}

	for _, tc := range roleExpectations {
		t.Run("role_"+tc.role, func(t *testing.T) {
			getRes := env.req(t, tc.role, http.MethodGet, "/api/v1/money-accounts/"+env.cashBoxA.String(), "", "")
			if !tc.canRead {
				_ = getRes.Body.Close()
				if getRes.StatusCode != http.StatusForbidden {
					t.Fatalf("%s GET money-account = %d, want 403", tc.role, getRes.StatusCode)
				}
				return
			}
			got := assertAllowedActionsField(t, decodeRawJSONMap(t, getRes))
			if !slices.Equal(sortedCopy(got), sortedCopy(tc.wantActions)) {
				t.Fatalf("%s money account allowed_actions = %v, want %v", tc.role, got, tc.wantActions)
			}

			// List parity check.
			listRes := env.req(t, tc.role, http.MethodGet, "/api/v1/money-accounts", "", "")
			defer func() { _ = listRes.Body.Close() }()
			var items []map[string]json.RawMessage
			_ = json.NewDecoder(listRes.Body).Decode(&items)
			for _, it := range items {
				var id string
				_ = json.Unmarshal(it["id"], &id)
				if id == env.cashBoxA.String() {
					la := assertAllowedActionsField(t, it)
					if !slices.Equal(sortedCopy(la), sortedCopy(tc.wantActions)) {
						t.Fatalf("%s money account list allowed_actions = %v, want %v", tc.role, la, tc.wantActions)
					}
				}
			}

			editRes := env.reqJSON(t, tc.role, http.MethodPatch, "/api/v1/money-accounts/"+env.cashBoxA.String(), map[string]any{
				"notes": "edited by " + tc.role,
			})
			_ = editRes.Body.Close()
			if slices.Contains(got, "edit") != (editRes.StatusCode == http.StatusOK) {
				t.Fatalf("%s PATCH money-account = %d vs allowed=%v", tc.role, editRes.StatusCode, got)
			}

			recRes := env.reqJSON(t, tc.role, http.MethodPost, "/api/v1/money-accounts/"+env.cashBoxA.String()+"/reconciliations", map[string]any{
				"counted_balance_minor": 0,
			})
			_ = recRes.Body.Close()
			if slices.Contains(got, "reconcile") != (recRes.StatusCode == http.StatusCreated) {
				t.Fatalf("%s POST reconciliation = %d vs allowed=%v", tc.role, recRes.StatusCode, got)
			}
		})
	}
}

func TestMoneyAccountTipBoxOmitsReconcileAllowedAction(t *testing.T) {
	env := newAllowedActionsTestEnv(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	tipBox, err := env.store.InsertMoneyAccount(orgCtx, MoneyAccountInput{
		Kind: KindCashBox, Label: "صندوق انعام شعبه اول", SiteID: &env.siteA, IsTipBox: true, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create tipBox: %v", err)
	}

	roleExpectations := []struct {
		role        string
		wantActions []string
	}{
		{role: "owner", wantActions: []string{"edit"}},
		{role: "admin", wantActions: []string{"edit"}},
		{role: "site_manager", wantActions: []string{}},
		{role: "accountant", wantActions: []string{}},
		{role: "reader", wantActions: []string{}},
	}

	for _, tc := range roleExpectations {
		t.Run("tip_box_"+tc.role, func(t *testing.T) {
			getRes := env.req(t, tc.role, http.MethodGet, "/api/v1/money-accounts/"+tipBox.ID, "", "")
			if getRes.StatusCode != http.StatusOK {
				_ = getRes.Body.Close()
				t.Fatalf("%s GET tip-box = %d, want 200", tc.role, getRes.StatusCode)
			}
			got := assertAllowedActionsField(t, decodeRawJSONMap(t, getRes))
			if slices.Contains(got, "reconcile") {
				t.Fatalf("%s tip-box allowed_actions = %v, must omit reconcile", tc.role, got)
			}
			if !slices.Equal(sortedCopy(got), sortedCopy(tc.wantActions)) {
				t.Fatalf("%s tip-box allowed_actions = %v, want %v", tc.role, got, tc.wantActions)
			}

			listRes := env.req(t, tc.role, http.MethodGet, "/api/v1/money-accounts?is_tip_box=true", "", "")
			defer func() { _ = listRes.Body.Close() }()
			var items []map[string]json.RawMessage
			_ = json.NewDecoder(listRes.Body).Decode(&items)
			var found bool
			for _, it := range items {
				var id string
				_ = json.Unmarshal(it["id"], &id)
				if id == tipBox.ID {
					found = true
					la := assertAllowedActionsField(t, it)
					if slices.Contains(la, "reconcile") || !slices.Equal(sortedCopy(la), sortedCopy(tc.wantActions)) {
						t.Fatalf("%s tip-box list allowed_actions = %v, want %v", tc.role, la, tc.wantActions)
					}
				}
			}
			if !found {
				t.Fatalf("%s tip-box %s missing from list", tc.role, tipBox.ID)
			}
		})
	}
}
