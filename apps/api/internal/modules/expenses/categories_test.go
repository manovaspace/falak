package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/fieldconfig"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestCategoryNatureAndCoreFieldToggles(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,'cat-manager','admin') ON CONFLICT DO NOTHING`, testutil.OrgID); err != nil {
		t.Fatalf("assign role: %v", err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	defer jwksServer.Close()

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
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}
	token, err := orbittoken.SignAccessToken(key, "test-key", "cat-manager", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	partyStore := parties.NewPostgresStore(db)
	store := newTestExpenseStore(db).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore})
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	siteStore := structure.NewPostgresStore(db)
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   objects,
		Sites:     testStructureSiteReader{store: siteStore},
		Parties:   testPartyPort{store: partyStore},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	reqJSON := func(method, path, body string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	requireCode := func(res *http.Response, wantStatus int, wantCode apierr.Code) {
		t.Helper()
		defer func() { _ = res.Body.Close() }()
		raw, _ := io.ReadAll(res.Body)
		if res.StatusCode != wantStatus {
			t.Fatalf("status = %d, want %d; body = %s", res.StatusCode, wantStatus, raw)
		}
		if wantCode != "" {
			var env struct {
				Error apierr.Code `json:"error"`
			}
			if err := json.Unmarshal(raw, &env); err != nil {
				t.Fatalf("decode error envelope: %v; body = %s", err, raw)
			}
			if env.Error != wantCode {
				t.Fatalf("error code = %q, want %q; body = %s", env.Error, wantCode, raw)
			}
		}
	}

	// 1. Validate all 10 closed natures and opposite entry directions, plus invalid rejection.
	t.Run("ten closed natures and invalid nature rejection", func(t *testing.T) {
		natures := AllNatures()
		if len(natures) != 10 {
			t.Fatalf("len(AllNatures()) = %d, want 10", len(natures))
		}
		for _, n := range natures {
			normal, opposite, ok := NormalDirection(n)
			if !ok || (normal != "in" && normal != "out") || opposite == normal {
				t.Fatalf("NormalDirection(%q) = (%q, %q, %v)", n, normal, opposite, ok)
			}
			body, _ := json.Marshal(map[string]any{
				"name_fa": "دسته " + string(n),
				"name_en": "Cat " + string(n),
				"nature":  string(n),
			})
			res := reqJSON(http.MethodPost, "/api/v1/expense-categories", string(body))
			if res.StatusCode != http.StatusCreated {
				raw, _ := io.ReadAll(res.Body)
				_ = res.Body.Close()
				t.Fatalf("create nature %s status = %d, body = %s", n, res.StatusCode, raw)
			}
			created := decodeCategory(t, res)
			if created.Nature != n || created.Depth != 1 {
				t.Fatalf("created category = %+v, want nature=%q depth=1", created, n)
			}
		}

		bad := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"نامعتبر","name_en":"Bad Nature","nature":"refunds"}`)
		requireCode(bad, http.StatusBadRequest, apierr.ExpenseCategoryInvalidNature)
	})

	// 2. Validate max depth 3, parent inheritance, and creation override.
	t.Run("max depth 3, parent inheritance and override", func(t *testing.T) {
		rootRes := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"ریشه","name_en":"Tree Root","nature":"operating","standard_category_code":"rent"}`)
		if rootRes.StatusCode != http.StatusCreated {
			t.Fatalf("create root status = %d", rootRes.StatusCode)
		}
		root := decodeCategory(t, rootRes)
		if root.Depth != 1 || root.Nature != NatureOperating || root.StandardCategoryCode == nil || *root.StandardCategoryCode != "rent" {
			t.Fatalf("unexpected root: %+v", root)
		}

		// Unknown standard_category_code is refused.
		badStd := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"کد غلط","name_en":"Bad Std","standard_category_code":"nonexistent_code"}`)
		requireCode(badStd, http.StatusBadRequest, apierr.ExpenseCategoryInvalidStandardCode)

		// Level 2 omits nature -> inherits parent's nature ("operating").
		child2Res := reqJSON(http.MethodPost, "/api/v1/expense-categories", fmt.Sprintf(`{"name_fa":"سطح دو","name_en":"Tree Level 2","parent_id":%q}`, root.ID))
		if child2Res.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(child2Res.Body)
			t.Fatalf("create level 2 status = %d, body = %s", child2Res.StatusCode, raw)
		}
		child2 := decodeCategory(t, child2Res)
		if child2.Depth != 2 || child2.Nature != NatureOperating || child2.ParentID == nil || *child2.ParentID != root.ID {
			t.Fatalf("unexpected level 2 child: %+v", child2)
		}

		// Level 3 explicitly overrides nature -> "tax".
		child3Res := reqJSON(http.MethodPost, "/api/v1/expense-categories", fmt.Sprintf(`{"name_fa":"سطح سه","name_en":"Tree Level 3","parent_id":%q,"nature":"tax"}`, child2.ID))
		if child3Res.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(child3Res.Body)
			t.Fatalf("create level 3 status = %d, body = %s", child3Res.StatusCode, raw)
		}
		child3 := decodeCategory(t, child3Res)
		if child3.Depth != 3 || child3.Nature != NatureTax {
			t.Fatalf("unexpected level 3 child: %+v", child3)
		}

		// Level 4 is refused with max depth error.
		child4Res := reqJSON(http.MethodPost, "/api/v1/expense-categories", fmt.Sprintf(`{"name_fa":"سطح چهار","name_en":"Tree Level 4","parent_id":%q}`, child3.ID))
		requireCode(child4Res, http.StatusBadRequest, apierr.ExpenseCategoryMaxDepth)

		// Reparenting root under its own descendant is refused (cycle).
		cycleRes := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+root.ID, fmt.Sprintf(`{"parent_id":%q}`, child2.ID))
		requireCode(cycleRes, http.StatusBadRequest, apierr.ExpenseCategoryInvalidParent)

		// Reparenting a depth-1 subtree of height 2 under another depth-1 parent would exceed depth 3.
		otherRootRes := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"ریشه دوم","name_en":"Other Root","nature":"operating"}`)
		otherRoot := decodeCategory(t, otherRootRes)
		deepMoveRes := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+root.ID, fmt.Sprintf(`{"parent_id":%q}`, otherRoot.ID))
		requireCode(deepMoveRes, http.StatusBadRequest, apierr.ExpenseCategoryMaxDepth)
	})

	// 3. Immutable nature once referenced by a draft or posted expense + before/after audit log.
	t.Run("immutable nature once used by entry and audit log", func(t *testing.T) {
		catRes := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"قفل طبیعت","name_en":"Lockable Nature","nature":"operating"}`)
		cat := decodeCategory(t, catRes)

		// Before any entry references it, nature can still be updated and writes before/after audit.
		updUnused := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+cat.ID, `{"nature":"assets","name_en":"Lockable Assets"}`)
		if updUnused.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(updUnused.Body)
			t.Fatalf("update unused category status = %d, body = %s", updUnused.StatusCode, raw)
		}
		updated := decodeCategory(t, updUnused)
		if updated.Nature != NatureAssets || updated.NameEN != "Lockable Assets" {
			t.Fatalf("unexpected updated category: %+v", updated)
		}

		// Verify before/after audit row was recorded on expenses.expense_audit.
		var beforeRaw, afterRaw []byte
		var actor string
		if err := db.QueryRowContext(ctx, `
			SELECT actor_subject, before, after
			FROM expenses.expense_audit
			WHERE org_id = $1 AND target_type = 'expense_category' AND target_id = $2 AND action = 'category.updated'
			ORDER BY created_at DESC LIMIT 1`,
			testutil.OrgID, cat.ID,
		).Scan(&actor, &beforeRaw, &afterRaw); err != nil {
			t.Fatalf("query category audit: %v", err)
		}
		if actor != "cat-manager" {
			t.Fatalf("audit actor = %q, want cat-manager", actor)
		}
		var beforeCat, afterCat ExpenseCategory
		if err := json.Unmarshal(beforeRaw, &beforeCat); err != nil {
			t.Fatalf("decode audit before: %v", err)
		}
		if err := json.Unmarshal(afterRaw, &afterCat); err != nil {
			t.Fatalf("decode audit after: %v", err)
		}
		if beforeCat.Nature != NatureOperating || afterCat.Nature != NatureAssets || beforeCat.NameEN != "Lockable Nature" || afterCat.NameEN != "Lockable Assets" {
			t.Fatalf("audit before/after mismatch: before=%+v after=%+v", beforeCat, afterCat)
		}

		// Create a draft referencing the category -> nature is now locked.
		draftRes := reqJSON(http.MethodPost, "/api/v1/expenses/drafts", fmt.Sprintf(`{"category_id":%q}`, cat.ID))
		if draftRes.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(draftRes.Body)
			t.Fatalf("create draft status = %d, body = %s", draftRes.StatusCode, raw)
		}
		_ = draftRes.Body.Close()

		lockedRes := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+cat.ID, `{"nature":"operating"}`)
		requireCode(lockedRes, http.StatusConflict, apierr.ExpenseCategoryNatureLocked)

		// Sending the same nature in a patch (no nature change) still succeeds and audits.
		sameNatureRes := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+cat.ID, `{"nature":"assets","name_fa":"قفل شده"}`)
		if sameNatureRes.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(sameNatureRes.Body)
			t.Fatalf("same-nature patch status = %d, body = %s", sameNatureRes.StatusCode, raw)
		}
		_ = sameNatureRes.Body.Close()

		// Also verify CategoryUsageChecker extension hook (#493 seam) locks an otherwise unused category.
		unusedCatRes := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"قلاب ورودی","name_en":"Hooked Entry Cat","nature":"operating"}`)
		unusedCat := decodeCategory(t, unusedCatRes)
		hookedStore := newTestExpenseStore(db).WithCategoryUsageChecker(fakeCategoryUsageChecker{inUseID: uuid.MustParse(unusedCat.ID)})
		if _, err := hookedStore.UpdateExpenseCategory(ctx, ExpenseCategoryUpdate{
			ID:     uuid.MustParse(unusedCat.ID),
			Actor:  "cat-manager",
			Nature: ptrNature(NatureStaff),
		}); !errors.Is(err, ErrExpenseCategoryNatureLocked) {
			t.Fatalf("hooked store err = %v, want ErrExpenseCategoryNatureLocked", err)
		}
	})

	// 4. Validate all 6 core-field toggles on create and draft post.
	t.Run("six core-field toggles on create and post", func(t *testing.T) {
		// Enable expense_lines_enabled so item_lines toggle tests can pass valid lines.
		saveCfg := reqJSON(http.MethodPut, "/api/v1/expenses/field-config", `{"expense_lines_enabled":true,"fields":[]}`)
		if saveCfg.StatusCode != http.StatusOK {
			t.Fatalf("save field-config status = %d", saveCfg.StatusCode)
		}
		_ = saveCfg.Body.Close()

		// Create supporting provider and read default site.
		provRes := reqJSON(http.MethodPost, "/api/v1/providers", `{"name":"تامین‌کننده تست"}`)
		if provRes.StatusCode != http.StatusCreated {
			t.Fatalf("create provider status = %d", provRes.StatusCode)
		}
		var prov Provider
		_ = json.NewDecoder(provRes.Body).Decode(&prov)
		_ = provRes.Body.Close()

		sites, err := siteStore.ListSites(ctx, false)
		if err != nil || len(sites) == 0 {
			t.Fatalf("list sites: %v (len=%d)", err, len(sites))
		}
		siteID := sites[0].ID.String()
		personID := uuid.NewString()

		postMultipart := func(path string, fields map[string]string, withFile bool) *http.Response {
			t.Helper()
			var buf bytes.Buffer
			mw := multipart.NewWriter(&buf)
			for k, v := range fields {
				if err := mw.WriteField(k, v); err != nil {
					t.Fatal(err)
				}
			}
			if withFile {
				fw, err := mw.CreateFormFile("file", "receipt.png")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := fw.Write(receiptPNG(t)); err != nil {
					t.Fatal(err)
				}
			}
			_ = mw.Close()
			req := httptest.NewRequest(http.MethodPost, path, &buf)
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", mw.FormDataContentType())
			res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			return res
		}

		type toggleCase struct {
			field     string
			extra     map[string]string
			withFile  bool
			jsonExtra map[string]any
		}
		cases := []toggleCase{
			{
				field:     "counterparty",
				extra:     map[string]string{"provider_id": prov.ID},
				jsonExtra: map[string]any{"provider_id": prov.ID},
			},
			{
				field:     "site",
				extra:     map[string]string{"site_id": siteID},
				jsonExtra: map[string]any{"site_id": siteID},
			},
			{
				field:     "item_lines",
				extra:     map[string]string{"lines": `[{"description":"Item","quantity":1,"unit_price":100,"total_price":100}]`},
				jsonExtra: map[string]any{"lines": []map[string]any{{"description": "Item", "quantity": 1, "unit_price": 100, "total_price": 100}}},
			},
			{
				field:    "attachment",
				withFile: true,
			},
		}

		for _, tc := range cases {
			t.Run(tc.field, func(t *testing.T) {
				reqPayload, _ := json.Marshal(map[string]any{
					"name_fa":       "الزام " + tc.field,
					"name_en":       "Req " + tc.field,
					"nature":        "operating",
					"field_toggles": map[string]string{tc.field: "required"},
				})
				reqCat := decodeCategory(t, reqJSON(http.MethodPost, "/api/v1/expense-categories", string(reqPayload)))

				hidPayload, _ := json.Marshal(map[string]any{
					"name_fa":       "مخفی " + tc.field,
					"name_en":       "Hid " + tc.field,
					"nature":        "operating",
					"field_toggles": map[string]string{tc.field: "hidden"},
				})
				hidCat := decodeCategory(t, reqJSON(http.MethodPost, "/api/v1/expense-categories", string(hidPayload)))

				// Create: missing required field -> 400 expense_core_field_required.
				resMissing := postMultipart("/api/v1/expenses", map[string]string{"category_id": reqCat.ID, "amount": "1000"}, false)
				requireCode(resMissing, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

				// Create: supplied required field -> 201 Created.
				withFields := map[string]string{"category_id": reqCat.ID, "amount": "1000"}
				for k, v := range tc.extra {
					withFields[k] = v
				}
				resOK := postMultipart("/api/v1/expenses", withFields, tc.withFile)
				if resOK.StatusCode != http.StatusCreated {
					raw, _ := io.ReadAll(resOK.Body)
					_ = resOK.Body.Close()
					t.Fatalf("create with required %s status = %d, body = %s", tc.field, resOK.StatusCode, raw)
				}
				_ = resOK.Body.Close()

				// Create: supplied hidden field -> 400 expense_core_field_hidden.
				hidFields := map[string]string{"category_id": hidCat.ID, "amount": "1000"}
				for k, v := range tc.extra {
					hidFields[k] = v
				}
				resHidBad := postMultipart("/api/v1/expenses", hidFields, tc.withFile)
				requireCode(resHidBad, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)

				// Create: omitted hidden field -> 201 Created.
				resHidOK := postMultipart("/api/v1/expenses", map[string]string{"category_id": hidCat.ID, "amount": "1000"}, false)
				if resHidOK.StatusCode != http.StatusCreated {
					raw, _ := io.ReadAll(resHidOK.Body)
					_ = resHidOK.Body.Close()
					t.Fatalf("create with omitted hidden %s status = %d, body = %s", tc.field, resHidOK.StatusCode, raw)
				}
				_ = resHidOK.Body.Close()

				// Draft post: missing required field -> 400 expense_core_field_required.
				d1Res := reqJSON(http.MethodPost, "/api/v1/expenses/drafts", fmt.Sprintf(`{"category_id":%q,"amount":"2000"}`, reqCat.ID))
				var d1 ExpenseDraft
				_ = json.NewDecoder(d1Res.Body).Decode(&d1)
				_ = d1Res.Body.Close()

				var postMissing *http.Response
				if tc.withFile {
					postMissing = postMultipart("/api/v1/expenses/drafts/"+d1.ID+"/post", map[string]string{}, false)
				} else {
					postMissing = reqJSON(http.MethodPost, "/api/v1/expenses/drafts/"+d1.ID+"/post", `{}`)
				}
				requireCode(postMissing, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

				// Draft post: supplied required field -> 200 OK.
				var postOK *http.Response
				if tc.withFile {
					postOK = postMultipart("/api/v1/expenses/drafts/"+d1.ID+"/post", map[string]string{}, true)
				} else {
					bodyBytes, _ := json.Marshal(tc.jsonExtra)
					postOK = reqJSON(http.MethodPost, "/api/v1/expenses/drafts/"+d1.ID+"/post", string(bodyBytes))
				}
				if postOK.StatusCode != http.StatusOK {
					raw, _ := io.ReadAll(postOK.Body)
					_ = postOK.Body.Close()
					t.Fatalf("post draft with required %s status = %d, body = %s", tc.field, postOK.StatusCode, raw)
				}
				_ = postOK.Body.Close()

				// Draft post: supplied hidden field -> 400 expense_core_field_hidden.
				d2Res := reqJSON(http.MethodPost, "/api/v1/expenses/drafts", fmt.Sprintf(`{"category_id":%q,"amount":"2000"}`, hidCat.ID))
				var d2 ExpenseDraft
				_ = json.NewDecoder(d2Res.Body).Decode(&d2)
				_ = d2Res.Body.Close()

				var postHidBad *http.Response
				if tc.withFile {
					postHidBad = postMultipart("/api/v1/expenses/drafts/"+d2.ID+"/post", map[string]string{}, true)
				} else {
					bodyBytes, _ := json.Marshal(tc.jsonExtra)
					postHidBad = reqJSON(http.MethodPost, "/api/v1/expenses/drafts/"+d2.ID+"/post", string(bodyBytes))
				}
				requireCode(postHidBad, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)
			})
		}

		t.Run("person and period required and hidden toggles are enforced", func(t *testing.T) {
			personParty, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
				Kind:         parties.KindPerson,
				DisplayName:  "پرسنل تست",
				Roles:        []parties.RoleInput{{Role: parties.RoleStaff}},
				ActorSubject: "test",
			})
			if err != nil {
				t.Fatalf("create person party: %v", err)
			}
			_ = personID

			reqPayload, _ := json.Marshal(map[string]any{
				"name_fa":       "پرسنل و دوره",
				"name_en":       "Person And Period Required",
				"nature":        "staff",
				"field_toggles": map[string]string{"person": "required", "period": "required"},
			})
			cat := decodeCategory(t, reqJSON(http.MethodPost, "/api/v1/expense-categories", string(reqPayload)))
			if cat.FieldToggles.Person != FieldRequired || cat.FieldToggles.Period != FieldRequired {
				t.Fatalf("unexpected field_toggles stored: %+v", cat.FieldToggles)
			}

			// Entry create without person_party_id or period -> 400 expense_core_field_required.
			missingRes := reqJSON(http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{
				"type":"out","category_id":%q,"amount":"1500","occurred_at":"2026-11-20T10:00:00Z"
			}`, cat.ID))
			requireCode(missingRes, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

			// Entry create missing period only -> 400 expense_core_field_required.
			missingPeriodRes := reqJSON(http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{
				"type":"out","category_id":%q,"amount":"1500","occurred_at":"2026-11-20T10:00:00Z",
				"person_party_id":%q
			}`, cat.ID, personParty.ID.String()))
			requireCode(missingPeriodRes, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

			// Entry create with both person_party_id and period -> 201 Created.
			okRes := reqJSON(http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{
				"type":"out","category_id":%q,"amount":"1500","occurred_at":"2026-11-20T10:00:00Z",
				"person_party_id":%q,"period_from":"2026-11-01","period_to":"2026-11-30"
			}`, cat.ID, personParty.ID.String()))
			if okRes.StatusCode != http.StatusCreated {
				raw, _ := io.ReadAll(okRes.Body)
				_ = okRes.Body.Close()
				t.Fatalf("create entry with person and period status = %d, want 201; body = %s", okRes.StatusCode, raw)
			}
			_ = okRes.Body.Close()

			// Hidden person / period rejects supplied fields.
			hidPayload, _ := json.Marshal(map[string]any{
				"name_fa":       "مخفی پرسنل و دوره",
				"name_en":       "Person And Period Hidden",
				"nature":        "operating",
				"field_toggles": map[string]string{"person": "hidden", "period": "hidden"},
			})
			hidCat := decodeCategory(t, reqJSON(http.MethodPost, "/api/v1/expense-categories", string(hidPayload)))

			hidPersonRes := reqJSON(http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{
				"type":"out","category_id":%q,"amount":"1800","occurred_at":"2026-11-20T10:00:00Z",
				"person_party_id":%q
			}`, hidCat.ID, personParty.ID.String()))
			requireCode(hidPersonRes, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)

			hidPeriodRes := reqJSON(http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{
				"type":"out","category_id":%q,"amount":"1800","occurred_at":"2026-11-20T10:00:00Z",
				"period_from":"2026-11-01","period_to":"2026-11-30"
			}`, hidCat.ID))
			requireCode(hidPeriodRes, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)

			hidOKRes := reqJSON(http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{
				"type":"out","category_id":%q,"amount":"1800","occurred_at":"2026-11-20T10:00:00Z"
			}`, hidCat.ID))
			if hidOKRes.StatusCode != http.StatusCreated {
				raw, _ := io.ReadAll(hidOKRes.Body)
				_ = hidOKRes.Body.Close()
				t.Fatalf("create entry with hidden person/period omitted status = %d, want 201; body = %s", hidOKRes.StatusCode, raw)
			}
			_ = hidOKRes.Body.Close()

			var colCount int
			if err := db.QueryRowContext(ctx, `
				SELECT count(*)
				FROM information_schema.columns
				WHERE table_schema = 'expenses' AND table_name = 'expenses'
				  AND column_name IN ('person_party_id', 'period_from', 'period_to')`,
			).Scan(&colCount); err != nil {
				t.Fatalf("check expenses columns: %v", err)
			}
			if colCount != 3 {
				t.Fatalf("expected 3 person/period columns on expenses.expenses, got %d", colCount)
			}
		})
	})

	// 4b. Validate PUT behavior when toggles change to hidden or required after creation.
	t.Run("update hidden only blocks setting a value while required checks resulting state", func(t *testing.T) {
		provRes := reqJSON(http.MethodPost, "/api/v1/providers", `{"name":"تامین‌کننده ویرایش"}`)
		if provRes.StatusCode != http.StatusCreated {
			t.Fatalf("create provider status = %d", provRes.StatusCode)
		}
		var prov Provider
		_ = json.NewDecoder(provRes.Body).Decode(&prov)
		_ = provRes.Body.Close()

		sites, err := siteStore.ListSites(ctx, false)
		if err != nil || len(sites) == 0 {
			t.Fatalf("list sites: %v (len=%d)", err, len(sites))
		}
		siteID := sites[0].ID.String()

		catRes := reqJSON(http.MethodPost, "/api/v1/expense-categories", `{
			"name_fa":"ویرایش با مخفی",
			"name_en":"Edit Hidden Transition",
			"nature":"operating"
		}`)
		if catRes.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(catRes.Body)
			_ = catRes.Body.Close()
			t.Fatalf("create category status = %d, body = %s", catRes.StatusCode, raw)
		}
		cat := decodeCategory(t, catRes)

		// Create expense with an attached file, provider, and site while toggles are optional.
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("category_id", cat.ID)
		_ = mw.WriteField("amount", "5000")
		_ = mw.WriteField("title", "Original Title")
		_ = mw.WriteField("provider_id", prov.ID)
		_ = mw.WriteField("site_id", siteID)
		fw, err := mw.CreateFormFile("file", "receipt.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(receiptPNG(t)); err != nil {
			t.Fatal(err)
		}
		_ = mw.Close()
		createReq := httptest.NewRequest(http.MethodPost, "/api/v1/expenses", &buf)
		createReq.Header.Set("Authorization", "Bearer "+token)
		createReq.Header.Set("Content-Type", mw.FormDataContentType())
		createRes, err := app.Test(createReq, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		rawCreate, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		if createRes.StatusCode != http.StatusCreated {
			t.Fatalf("create expense status = %d, body = %s", createRes.StatusCode, rawCreate)
		}
		var created Expense
		if err := json.Unmarshal(rawCreate, &created); err != nil {
			t.Fatalf("decode expense: %v", err)
		}

		// Admin later hides attachment, counterparty, and site on the category.
		patchCat := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+cat.ID, `{
			"field_toggles":{"attachment":"hidden","counterparty":"hidden","site":"hidden"}
		}`)
		if patchCat.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(patchCat.Body)
			_ = patchCat.Body.Close()
			t.Fatalf("patch category toggles status = %d, body = %s", patchCat.StatusCode, raw)
		}
		_ = patchCat.Body.Close()

		// PUT changing only title must succeed even though expense still has file, provider, and site.
		putTitle := reqJSON(http.MethodPut, "/api/v1/expenses/"+created.ID, `{"title":"Renamed Title"}`)
		rawPutTitle, _ := io.ReadAll(putTitle.Body)
		_ = putTitle.Body.Close()
		if putTitle.StatusCode != http.StatusOK {
			t.Fatalf("PUT title with hidden attachment/provider/site status = %d, want 200; body = %s", putTitle.StatusCode, rawPutTitle)
		}
		var afterTitle Expense
		if err := json.Unmarshal(rawPutTitle, &afterTitle); err != nil {
			t.Fatalf("decode updated expense: %v", err)
		}
		if afterTitle.Title == nil || *afterTitle.Title != "Renamed Title" {
			t.Fatalf("updated title = %v, want Renamed Title", afterTitle.Title)
		}

		// PUT setting a provider when counterparty is hidden is refused with 400 expense_core_field_hidden.
		putSetProv := reqJSON(http.MethodPut, "/api/v1/expenses/"+created.ID, fmt.Sprintf(`{"provider_id":%q}`, prov.ID))
		requireCode(putSetProv, http.StatusBadRequest, apierr.ExpenseCoreFieldHidden)

		// Clearing provider when counterparty is hidden succeeds.
		putClearProv := reqJSON(http.MethodPut, "/api/v1/expenses/"+created.ID, `{"provider_id":null}`)
		if putClearProv.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(putClearProv.Body)
			_ = putClearProv.Body.Close()
			t.Fatalf("PUT clearing hidden provider status = %d, want 200; body = %s", putClearProv.StatusCode, raw)
		}
		_ = putClearProv.Body.Close()

		// Switching counterparty to required enforces the resulting value after the edit.
		patchReq := reqJSON(http.MethodPatch, "/api/v1/expense-categories/"+cat.ID, `{
			"field_toggles":{"counterparty":"required"}
		}`)
		if patchReq.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(patchReq.Body)
			_ = patchReq.Body.Close()
			t.Fatalf("patch category required status = %d, body = %s", patchReq.StatusCode, raw)
		}
		_ = patchReq.Body.Close()

		putStillMissing := reqJSON(http.MethodPut, "/api/v1/expenses/"+created.ID, `{"title":"Still Missing Provider"}`)
		requireCode(putStillMissing, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)

		putRestoreProv := reqJSON(http.MethodPut, "/api/v1/expenses/"+created.ID, fmt.Sprintf(`{"provider_id":%q}`, prov.ID))
		if putRestoreProv.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(putRestoreProv.Body)
			_ = putRestoreProv.Body.Close()
			t.Fatalf("PUT supplying required provider status = %d, want 200; body = %s", putRestoreProv.StatusCode, raw)
		}
		_ = putRestoreProv.Body.Close()

		putClearRequired := reqJSON(http.MethodPut, "/api/v1/expenses/"+created.ID, `{"provider_id":null}`)
		requireCode(putClearRequired, http.StatusBadRequest, apierr.ExpenseCoreFieldRequired)
	})

	// 5. Validate max 10 custom fields per organization (API + DB check constraint).
	t.Run("max 10 custom fields per organization", func(t *testing.T) {
		ten := make([]FieldDefinition, 0, fieldconfig.MaxCustomFieldsPerOrg)
		for i := 1; i <= fieldconfig.MaxCustomFieldsPerOrg; i++ {
			ten = append(ten, FieldDefinition{
				Key:   fmt.Sprintf("custom_%d", i),
				Label: fmt.Sprintf("Custom %d", i),
				Type:  "string",
			})
		}
		tenBody, _ := json.Marshal(OrgFieldConfig{ExpenseLinesEnabled: true, Fields: ten})
		res10 := reqJSON(http.MethodPut, "/api/v1/expenses/field-config", string(tenBody))
		if res10.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(res10.Body)
			_ = res10.Body.Close()
			t.Fatalf("10 custom fields status = %d, want 200; body = %s", res10.StatusCode, raw)
		}
		_ = res10.Body.Close()

		eleven := append(ten, FieldDefinition{Key: "custom_11", Label: "Custom 11", Type: "string"})
		elevenBody, _ := json.Marshal(OrgFieldConfig{ExpenseLinesEnabled: true, Fields: eleven})
		res11 := reqJSON(http.MethodPut, "/api/v1/expenses/field-config", string(elevenBody))
		requireCode(res11, http.StatusBadRequest, apierr.ExpenseFieldConfigInvalid)

		// Also verify DB constraint directly rejects 11 fields.
		elevenRaw, _ := json.Marshal(eleven)
		if _, err := db.ExecContext(ctx, `UPDATE expenses.org_field_configs SET fields = $2::jsonb WHERE org_id = $1`, testutil.OrgID, string(elevenRaw)); err == nil {
			t.Fatal("expected DB check constraint to reject 11 custom fields")
		}
	})
}

func TestExpenseCategoryReadPermissionNatureLockedAndSingleGet(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}

	// Custom roles isolating each single permission.
	customRoles := map[string]string{
		"cat-manage-only":   string(identity.PermFinanceCategoriesManage),
		"cat-read-only":     string(identity.PermFinanceCategoriesRead),
		"entries-read-only": string(identity.PermFinanceEntriesRead),
	}
	for roleKey, perm := range customRoles {
		if _, err := db.Exec(`INSERT INTO identity.roles (org_id, key, name, system) VALUES ($1, $2, $2, FALSE) ON CONFLICT (org_id, key) DO NOTHING`, testutil.OrgID, roleKey); err != nil {
			t.Fatalf("insert custom role %s: %v", roleKey, err)
		}
		if _, err := db.Exec(`DELETE FROM identity.role_permissions WHERE org_id = $1 AND role_key = $2`, testutil.OrgID, roleKey); err != nil {
			t.Fatalf("clear role perms %s: %v", roleKey, err)
		}
		if _, err := db.Exec(`INSERT INTO identity.role_permissions (org_id, role_key, permission) VALUES ($1, $2, $3)`, testutil.OrgID, roleKey, perm); err != nil {
			t.Fatalf("insert role perm %s: %v", roleKey, err)
		}
	}

	for _, assign := range []struct{ subject, role string }{
		{"u-admin", string(identity.RoleAdmin)},
		{"u-site-mgr", string(identity.RoleSiteManager)},
		{"u-cashier", string(identity.RoleCashier)},
		{"u-cat-manage", "cat-manage-only"},
		{"u-cat-read", "cat-read-only"},
		{"u-entries-read", "entries-read-only"},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testutil.OrgID, assign.subject, assign.role); err != nil {
			t.Fatalf("assign %s: %v", assign.subject, err)
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keySet := orbittoken.KeySet{"test-key": &key.PublicKey}
	jwksServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keySet.Document())
	}))
	defer jwksServer.Close()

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
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}

	sign := func(subject string) string {
		t.Helper()
		tok, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	store := newTestExpenseStore(db)
	app := newTestApp()
	Handler{
		Store:     store,
		Storage:   &memoryObjectStore{objects: make(map[string][]byte)},
		MaxUpload: 10 << 20,
		Auth:      authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	reqAs := func(subject, method, path, body string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+sign(subject))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	// Create an unused category with u-cat-manage.
	createRes := reqAs("u-cat-manage", http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"برق و گاز","name_en":"Utilities Lock Test","nature":"operating"}`)
	if createRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(createRes.Body)
		_ = createRes.Body.Close()
		t.Fatalf("create category status = %d, want 201; body = %s", createRes.StatusCode, raw)
	}
	cat := decodeCategory(t, createRes)
	if cat.NatureLocked {
		t.Fatalf("new unused category must have nature_locked=false, got true")
	}

	// 1. User with ONLY finance.categories.manage gets 200 on list and single GET.
	for _, path := range []string{"/api/v1/expense-categories", "/api/v1/expense-categories?include_inactive=true", "/api/v1/expense-categories/" + cat.ID} {
		res := reqAs("u-cat-manage", http.MethodGet, path, "")
		if res.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("u-cat-manage GET %s = %d, want 200; body = %s", path, res.StatusCode, raw)
		}
		_ = res.Body.Close()
	}

	// 2. User with ONLY finance.categories.read gets 200 on list and single GET, 403 on create/update.
	listRes := reqAs("u-cat-read", http.MethodGet, "/api/v1/expense-categories", "")
	if listRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(listRes.Body)
		_ = listRes.Body.Close()
		t.Fatalf("u-cat-read list = %d, want 200; body = %s", listRes.StatusCode, raw)
	}
	list := decodeCategories(t, listRes)
	var foundInList *ExpenseCategory
	for i := range list {
		if list[i].ID == cat.ID {
			foundInList = &list[i]
			break
		}
	}
	if foundInList == nil || foundInList.NatureLocked {
		t.Fatalf("expected category %s in list with nature_locked=false, got %+v", cat.ID, foundInList)
	}

	getRes := reqAs("u-cat-read", http.MethodGet, "/api/v1/expense-categories/"+cat.ID, "")
	if getRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(getRes.Body)
		_ = getRes.Body.Close()
		t.Fatalf("u-cat-read single GET = %d, want 200; body = %s", getRes.StatusCode, raw)
	}
	gotSingle := decodeCategory(t, getRes)
	if gotSingle.ID != cat.ID || gotSingle.NatureLocked {
		t.Fatalf("u-cat-read single GET = %+v, want id=%s nature_locked=false", gotSingle, cat.ID)
	}

	for _, writeReq := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"رد","name_en":"Denied Create","nature":"operating"}`},
		{http.MethodPatch, "/api/v1/expense-categories/" + cat.ID, `{"name_en":"Denied Update"}`},
		{http.MethodGet, "/api/v1/expense-categories?include_inactive=true", ""},
	} {
		res := reqAs("u-cat-read", writeReq.method, writeReq.path, writeReq.body)
		if res.StatusCode != http.StatusForbidden {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("u-cat-read %s %s = %d, want 403; body = %s", writeReq.method, writeReq.path, res.StatusCode, raw)
		}
		_ = res.Body.Close()
	}

	// 3. User with ONLY finance.entries.read gets 403 on categories list and single GET.
	for _, path := range []string{"/api/v1/expense-categories", "/api/v1/expense-categories/" + cat.ID} {
		res := reqAs("u-entries-read", http.MethodGet, path, "")
		if res.StatusCode != http.StatusForbidden {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("u-entries-read GET %s = %d, want 403; body = %s", path, res.StatusCode, raw)
		}
		_ = res.Body.Close()
	}

	// System roles: site_manager has finance.entries.read -> granted finance.categories.read; cashier has neither -> 403.
	siteMgrRes := reqAs("u-site-mgr", http.MethodGet, "/api/v1/expense-categories/"+cat.ID, "")
	if siteMgrRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(siteMgrRes.Body)
		_ = siteMgrRes.Body.Close()
		t.Fatalf("u-site-mgr single GET = %d, want 200; body = %s", siteMgrRes.StatusCode, raw)
	}
	_ = siteMgrRes.Body.Close()

	cashierRes := reqAs("u-cashier", http.MethodGet, "/api/v1/expense-categories", "")
	if cashierRes.StatusCode != http.StatusForbidden {
		raw, _ := io.ReadAll(cashierRes.Body)
		_ = cashierRes.Body.Close()
		t.Fatalf("u-cashier GET list = %d, want 403; body = %s", cashierRes.StatusCode, raw)
	}
	_ = cashierRes.Body.Close()

	// 4. Unknown id returns 404 expense_category_not_found; invalid id returns 400 invalid_id.
	unknownID := uuid.New().String()
	notFoundRes := reqAs("u-cat-read", http.MethodGet, "/api/v1/expense-categories/"+unknownID, "")
	if notFoundRes.StatusCode != http.StatusNotFound {
		raw, _ := io.ReadAll(notFoundRes.Body)
		_ = notFoundRes.Body.Close()
		t.Fatalf("unknown id GET = %d, want 404; body = %s", notFoundRes.StatusCode, raw)
	}
	_ = notFoundRes.Body.Close()

	badIDRes := reqAs("u-cat-read", http.MethodGet, "/api/v1/expense-categories/not-a-uuid", "")
	if badIDRes.StatusCode != http.StatusBadRequest {
		raw, _ := io.ReadAll(badIDRes.Body)
		_ = badIDRes.Body.Close()
		t.Fatalf("invalid id GET = %d, want 400; body = %s", badIDRes.StatusCode, raw)
	}
	_ = badIDRes.Body.Close()

	// 5. After one entry references the category, nature_locked becomes true in list, single GET, and PATCH.
	entryRes := reqAs("u-admin", http.MethodPost, "/api/v1/entries", fmt.Sprintf(`{"type":"out","category_id":%q,"amount":"50000","title":"Electricity bill"}`, cat.ID))
	if entryRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(entryRes.Body)
		_ = entryRes.Body.Close()
		t.Fatalf("create entry status = %d, want 201; body = %s", entryRes.StatusCode, raw)
	}
	_ = entryRes.Body.Close()

	lockedSingleRes := reqAs("u-cat-read", http.MethodGet, "/api/v1/expense-categories/"+cat.ID, "")
	if lockedSingleRes.StatusCode != http.StatusOK {
		t.Fatalf("locked single GET status = %d, want 200", lockedSingleRes.StatusCode)
	}
	lockedSingle := decodeCategory(t, lockedSingleRes)
	if !lockedSingle.NatureLocked {
		t.Fatalf("expected nature_locked=true after entry uses category, got false")
	}

	lockedListRes := reqAs("u-cat-read", http.MethodGet, "/api/v1/expense-categories", "")
	if lockedListRes.StatusCode != http.StatusOK {
		t.Fatalf("locked list GET status = %d, want 200", lockedListRes.StatusCode)
	}
	lockedList := decodeCategories(t, lockedListRes)
	var foundLocked *ExpenseCategory
	for i := range lockedList {
		if lockedList[i].ID == cat.ID {
			foundLocked = &lockedList[i]
			break
		}
	}
	if foundLocked == nil || !foundLocked.NatureLocked {
		t.Fatalf("expected nature_locked=true in list response, got %+v", foundLocked)
	}

	patchSameNature := reqAs("u-cat-manage", http.MethodPatch, "/api/v1/expense-categories/"+cat.ID, `{"name_en":"Utilities Locked"}`)
	if patchSameNature.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchSameNature.Body)
		_ = patchSameNature.Body.Close()
		t.Fatalf("patch name on locked category status = %d, want 200; body = %s", patchSameNature.StatusCode, raw)
	}
	patchedCat := decodeCategory(t, patchSameNature)
	if !patchedCat.NatureLocked {
		t.Fatalf("expected patched category to return nature_locked=true, got false")
	}

	// CategoryUsageChecker hook also makes Categories and Category report nature_locked=true.
	hookUnusedRes := reqAs("u-cat-manage", http.MethodPost, "/api/v1/expense-categories", `{"name_fa":"دسته قلاب","name_en":"Hooked Cat","nature":"operating"}`)
	if hookUnusedRes.StatusCode != http.StatusCreated {
		t.Fatalf("create hook category status = %d", hookUnusedRes.StatusCode)
	}
	hookUnused := decodeCategory(t, hookUnusedRes)
	hookedStore := newTestExpenseStore(db).WithCategoryUsageChecker(fakeCategoryUsageChecker{inUseID: uuid.MustParse(hookUnused.ID)})
	hookedSingle, err := hookedStore.Category(ctx, uuid.MustParse(hookUnused.ID))
	if err != nil || !hookedSingle.NatureLocked {
		t.Fatalf("hookedStore.Category() = (%+v, %v), want nature_locked=true", hookedSingle, err)
	}
	hookedList, err := hookedStore.Categories(ctx, false)
	if err != nil {
		t.Fatalf("hookedStore.Categories() err = %v", err)
	}
	foundHooked := false
	for _, item := range hookedList {
		if item.ID == hookUnused.ID {
			foundHooked = item.NatureLocked
			break
		}
	}
	if !foundHooked {
		t.Fatalf("expected hookedStore.Categories() to report nature_locked=true for %s", hookUnused.ID)
	}
}

type fakeCategoryUsageChecker struct {
	inUseID uuid.UUID
}

func (f fakeCategoryUsageChecker) CategoryInUseTx(_ context.Context, _ *sql.Tx, _ uuid.UUID, categoryID uuid.UUID) (bool, error) {
	return categoryID == f.inUseID, nil
}

func ptrNature(n CategoryNature) *CategoryNature { return &n }

func TestRestaurantTemplateToggles(t *testing.T) {
	tpl := RestaurantTemplate()
	if len(tpl) != 38 {
		t.Fatalf("len(RestaurantTemplate()) = %d, want 38", len(tpl))
	}
	byCode := make(map[string]CoreFieldToggles, len(tpl))
	for _, item := range tpl {
		byCode[item.StandardCode] = item.Toggles
	}
	want := map[string]CoreFieldToggles{
		"sales_correction":    {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"ingredients":         {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"food_ingredients":    {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"meat_poultry":        {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"bread":               {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"produce":             {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"beverages":           {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"packaging":           {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"salary":              {Counterparty: FieldHidden, Person: FieldRequired, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"overtime_bonus":      {Counterparty: FieldHidden, Person: FieldRequired, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"employer_insurance":  {Counterparty: FieldHidden, Person: FieldRequired, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"staff_meals":         {Counterparty: FieldOptional, Person: FieldRequired, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"rent":                {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"utilities":           {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"water":               {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"electricity":         {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"gas":                 {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"logistics":           {Counterparty: FieldOptional, Person: FieldOptional, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"repairs_maintenance": {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"cleaning_supplies":   {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"consumables":         {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"rd":                  {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"marketing":           {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"bank_platform_fees":  {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"services":            {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"property_insurance":  {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"other":               {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"other_income":        {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"income_tax":          {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"municipal_levies":    {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"equipment":           {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"renovation_interior": {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldOptional, Attachment: FieldOptional, Period: FieldHidden},
		"owner_withdrawal":    {Counterparty: FieldHidden, Person: FieldRequired, Site: FieldHidden, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"owner_contribution":  {Counterparty: FieldHidden, Person: FieldRequired, Site: FieldHidden, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"deposit_lease":       {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"loan":                {Counterparty: FieldOptional, Person: FieldHidden, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldOptional},
		"staff_advance":       {Counterparty: FieldHidden, Person: FieldRequired, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldOptional, Period: FieldHidden},
		"tips":                {Counterparty: FieldHidden, Person: FieldOptional, Site: FieldOptional, ItemLines: FieldHidden, Attachment: FieldHidden, Period: FieldHidden},
	}
	for code, expected := range want {
		got, ok := byCode[code]
		if !ok {
			t.Fatalf("missing template category %q", code)
		}
		if got != expected {
			t.Errorf("%s toggles = %+v, want %+v", code, got, expected)
		}
	}
}
