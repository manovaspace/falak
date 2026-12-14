package inventory

import (
	"bytes"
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
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestReasonsStoreCRUD(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := testContext()
	store := newTestStore(db)

	slug := "expired-chicken"
	reason, err := store.SaveReason(ctx, uuid.Nil, models.ReasonInput{
		Slug:    &slug,
		NameFa:  "مرغ تاریخ گذشته",
		Type:    "waste",
		IsOther: false,
	})
	if err != nil {
		t.Fatalf("save reason: %v", err)
	}
	if reason.ID == uuid.Nil || reason.NameEn != "مرغ تاریخ گذشته" || !reason.IsActive {
		t.Fatalf("unexpected saved reason: %+v", reason)
	}

	// Update reason
	updatedName := "مرغ فاسد شده"
	updated, err := store.SaveReason(ctx, reason.ID, models.ReasonInput{
		Slug:    &slug,
		NameFa:  updatedName,
		Type:    "waste",
		IsOther: false,
	})
	if err != nil {
		t.Fatalf("update reason: %v", err)
	}
	if updated.NameFa != updatedName || updated.NameEn != updatedName {
		t.Fatalf("expected updated name %q, got %q", updatedName, updated.NameFa)
	}

	// Query reasons
	reasons, err := store.GetReasons(ctx, pagination.Params{Page: 1, PageSize: 10}, ReasonFilters{Type: "waste"})
	if err != nil {
		t.Fatalf("get reasons: %v", err)
	}
	if reasons.Total < 1 {
		t.Fatalf("expected at least 1 waste reason, got %d", reasons.Total)
	}

	// ActiveReasonExists before deactivation
	activeExists, err := store.ActiveReasonExists(ctx, slug, "waste")
	if err != nil || !activeExists {
		t.Fatalf("ActiveReasonExists(%q, waste) = (%v, %v), want (true, nil)", slug, activeExists, err)
	}
	idExists, err := store.ActiveReasonExists(ctx, reason.ID.String(), "waste")
	if err != nil || !idExists {
		t.Fatalf("ActiveReasonExists(%s, waste) = (%v, %v), want (true, nil)", reason.ID, idExists, err)
	}
	wrongType, err := store.ActiveReasonExists(ctx, slug, "consume")
	if err != nil || wrongType {
		t.Fatalf("ActiveReasonExists(%q, consume) = (%v, %v), want (false, nil)", slug, wrongType, err)
	}

	// Deactivate
	if err := store.SetReasonActive(ctx, reason.ID, false); err != nil {
		t.Fatalf("deactivate reason: %v", err)
	}
	active := true
	activeReasons, err := store.GetReasons(ctx, pagination.Params{Page: 1, PageSize: 10}, ReasonFilters{IsActive: &active})
	if err != nil {
		t.Fatalf("get active reasons: %v", err)
	}
	for _, r := range activeReasons.Items {
		if r.ID == reason.ID {
			t.Fatalf("deactivated reason %s appeared in active list", reason.ID)
		}
	}

	// ActiveReasonExists after deactivation
	inactiveExists, err := store.ActiveReasonExists(ctx, slug, "waste")
	if err != nil || inactiveExists {
		t.Fatalf("ActiveReasonExists(%q, waste) after deactivation = (%v, %v), want (false, nil)", slug, inactiveExists, err)
	}
}

func TestRBACEndpointScopingAndProtection(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	ctx := testContext()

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
	if err := identity.SyncSystemRoles(context.Background(), db, testutil.OrgID); err != nil {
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

	app := newErrorEnvelopeApp()
	store := newTestStore(db)
	handler := NewHandler(store)
	handler.RegisterRoutes(app, authenticator)

	// Seed roles for staff, supervisor, admin
	for _, role := range []string{"staff", "supervisor", "admin"} {
		subject := role + "-subject"
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, testOrg, subject, role); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, subject, testOrg); err != nil {
			t.Fatal(err)
		}
	}

	tokens := make(map[string]string)
	for _, subject := range []string{"staff-subject", "supervisor-subject", "admin-subject"} {
		raw, err := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		tokens[subject] = raw
	}

	request := func(method, path, subject string, body []byte) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if subject != "" {
			req.Header.Set("Authorization", "Bearer "+tokens[subject])
		}
		if len(body) > 0 {
			req.Header.Set("Content-Type", fiber.MIMEApplicationJSON)
		}
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	// 1. Balance Endpoint Protection: Staff blocked, Supervisor & Admin allowed
	resStaffBal := request(http.MethodGet, "/api/v1/balances", "staff-subject", nil)
	if resStaffBal.StatusCode != fiber.StatusForbidden {
		t.Fatalf("staff GET /api/v1/balances = %d, want 403", resStaffBal.StatusCode)
	}
	_ = resStaffBal.Body.Close()

	resSupBal := request(http.MethodGet, "/api/v1/balances", "supervisor-subject", nil)
	if resSupBal.StatusCode != fiber.StatusOK {
		t.Fatalf("supervisor GET /api/v1/balances = %d, want 200", resSupBal.StatusCode)
	}
	_ = resSupBal.Body.Close()

	resAdminBal := request(http.MethodGet, "/api/v1/balances", "admin-subject", nil)
	if resAdminBal.StatusCode != fiber.StatusOK {
		t.Fatalf("admin GET /api/v1/balances = %d, want 200", resAdminBal.StatusCode)
	}
	_ = resAdminBal.Body.Close()

	// 2. Adjust Batch: Staff blocked with 403 Forbidden
	adjustReq := models.MovementBatchRequest{
		RequestID: uuid.New(),
		Action:    "adjust",
		Entries: []models.MovementBatchEntry{
			{
				ItemID:        uuid.New(),
				LocationID:    uuidPointer(uuid.New()),
				PhysicalCount: floatPointer(10),
			},
		},
	}
	adjustBody, _ := json.Marshal(adjustReq)
	resStaffAdjust := request(http.MethodPost, "/api/v1/movements/batches", "staff-subject", adjustBody)
	if resStaffAdjust.StatusCode != fiber.StatusForbidden {
		t.Fatalf("staff adjust batch = %d, want 403", resStaffAdjust.StatusCode)
	}
	_ = resStaffAdjust.Body.Close()

	// 3. Movement Scoping:
	// Insert test movements for staff-subject and supervisor-subject
	var catID uuid.UUID
	_ = db.QueryRowContext(ctx, `SELECT id FROM categories LIMIT 1`).Scan(&catID)
	locID := uuid.New()
	siteID := ensureDefaultSite(t, ctx, db)
	_, _ = db.ExecContext(ctx, `INSERT INTO locations (id,site_id,code,name_fa,name_en,type,path,org_id) VALUES ($1,$3,'TEST-LOC','مکان','Loc','STORE',text2ltree('loc_test'),$2)`, locID, testOrg, siteID)
	itemID := uuid.New()
	_, _ = db.ExecContext(ctx, `INSERT INTO items (id,category_id,sku,name_fa,name_en,unit,storage_requirement,org_id) VALUES ($1,$2,'TEST-SKU','کالا','Item','kg','ambient',$3)`, itemID, catID, testOrg)

	_, _ = db.ExecContext(ctx, `INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,operator_id,operator_name,org_id)
		VALUES
		($1,$2,$3,'INBOUND',10,'staff-subject','Staff User',$5),
		($4,$2,$3,'INBOUND',20,'supervisor-subject','Supervisor User',$5)`,
		uuid.New(), itemID, locID, uuid.New(), testOrg)

	// Staff listing movements with operator_id=supervisor-subject: returns no rows
	resStaffOther := request(http.MethodGet, "/api/v1/movements?operator_id=supervisor-subject", "staff-subject", nil)
	if resStaffOther.StatusCode != fiber.StatusOK {
		t.Fatalf("staff GET /api/v1/movements?operator_id=supervisor-subject = %d, want 200", resStaffOther.StatusCode)
	}
	var staffOtherPage pagination.Result[MovementOperation]
	_ = json.NewDecoder(resStaffOther.Body).Decode(&staffOtherPage)
	_ = resStaffOther.Body.Close()
	if staffOtherPage.Total != 0 {
		t.Fatalf("staff movements filtered by supervisor-subject total = %d, want 0", staffOtherPage.Total)
	}

	// Staff listing movements without operator_id: returns only staff-subject movements
	resStaffMov := request(http.MethodGet, "/api/v1/movements", "staff-subject", nil)
	if resStaffMov.StatusCode != fiber.StatusOK {
		t.Fatalf("staff GET /api/v1/movements = %d, want 200", resStaffMov.StatusCode)
	}
	var staffPage pagination.Result[MovementOperation]
	_ = json.NewDecoder(resStaffMov.Body).Decode(&staffPage)
	_ = resStaffMov.Body.Close()
	if staffPage.Total != 1 {
		t.Fatalf("staff movements total = %d, want 1", staffPage.Total)
	}
	if staffPage.Items[0].OperatorID != "staff-subject" {
		t.Fatalf("staff movements returned operator = %s, want staff-subject", staffPage.Items[0].OperatorID)
	}

	// Supervisor listing movements without operator_id: returns all movements (movements.read.all)
	resSupMov := request(http.MethodGet, "/api/v1/movements", "supervisor-subject", nil)
	if resSupMov.StatusCode != fiber.StatusOK {
		t.Fatalf("supervisor GET /api/v1/movements = %d, want 200", resSupMov.StatusCode)
	}
	var supPage pagination.Result[MovementOperation]
	_ = json.NewDecoder(resSupMov.Body).Decode(&supPage)
	_ = resSupMov.Body.Close()
	if supPage.Total != 2 {
		t.Fatalf("supervisor movements total = %d, want 2", supPage.Total)
	}

	// Supervisor listing movements WITH operator_id=staff-subject: allowed
	resSupFilter := request(http.MethodGet, "/api/v1/movements?operator_id=staff-subject", "supervisor-subject", nil)
	if resSupFilter.StatusCode != fiber.StatusOK {
		t.Fatalf("supervisor GET /api/v1/movements with filter = %d, want 200", resSupFilter.StatusCode)
	}
	var supFilterPage pagination.Result[MovementOperation]
	_ = json.NewDecoder(resSupFilter.Body).Decode(&supFilterPage)
	_ = resSupFilter.Body.Close()
	if supFilterPage.Total != 1 || supFilterPage.Items[0].OperatorID != "staff-subject" {
		t.Fatalf("supervisor filtered movements total = %d, want 1 for staff-subject", supFilterPage.Total)
	}

	// Admin listing movements without operator_id: returns all movements
	resAdminMov := request(http.MethodGet, "/api/v1/movements", "admin-subject", nil)
	if resAdminMov.StatusCode != fiber.StatusOK {
		t.Fatalf("admin GET /api/v1/movements = %d, want 200", resAdminMov.StatusCode)
	}
	var adminPage pagination.Result[MovementOperation]
	_ = json.NewDecoder(resAdminMov.Body).Decode(&adminPage)
	_ = resAdminMov.Body.Close()
	if adminPage.Total != 2 {
		t.Fatalf("admin movements total = %d, want 2", adminPage.Total)
	}

	// 4. Reasons HTTP CRUD
	// Create Reason as Admin (catalog manage)
	createReasonBody := []byte(`{"name_fa":"سوخته","type":"waste","is_other":false}`)
	resCreateReason := request(http.MethodPost, "/api/v1/reasons", "admin-subject", createReasonBody)
	if resCreateReason.StatusCode != fiber.StatusCreated {
		t.Fatalf("admin POST /api/v1/reasons = %d, want 201", resCreateReason.StatusCode)
	}
	var createdReason models.Reason
	_ = json.NewDecoder(resCreateReason.Body).Decode(&createdReason)
	_ = resCreateReason.Body.Close()

	// Staff creating Reason -> 403 Forbidden
	resStaffCreateReason := request(http.MethodPost, "/api/v1/reasons", "staff-subject", createReasonBody)
	if resStaffCreateReason.StatusCode != fiber.StatusForbidden {
		t.Fatalf("staff POST /api/v1/reasons = %d, want 403", resStaffCreateReason.StatusCode)
	}
	_ = resStaffCreateReason.Body.Close()

	// Staff reading Reasons -> 200 OK
	resStaffGetReasons := request(http.MethodGet, "/api/v1/reasons", "staff-subject", nil)
	if resStaffGetReasons.StatusCode != fiber.StatusOK {
		t.Fatalf("staff GET /api/v1/reasons = %d, want 200", resStaffGetReasons.StatusCode)
	}
	_ = resStaffGetReasons.Body.Close()

	// Update Reason
	updateReasonBody := []byte(`{"name_fa":"بسیار سوخته","type":"waste","is_other":false}`)
	resUpdateReason := request(http.MethodPut, fmt.Sprintf("/api/v1/reasons/%s", createdReason.ID), "admin-subject", updateReasonBody)
	if resUpdateReason.StatusCode != fiber.StatusOK {
		t.Fatalf("admin PUT /api/v1/reasons = %d, want 200", resUpdateReason.StatusCode)
	}
	_ = resUpdateReason.Body.Close()

	// Patch Reason active
	patchActiveBody := []byte(`{"active":false}`)
	resPatchActive := request(http.MethodPatch, fmt.Sprintf("/api/v1/reasons/%s/active", createdReason.ID), "admin-subject", patchActiveBody)
	if resPatchActive.StatusCode != fiber.StatusNoContent {
		t.Fatalf("admin PATCH /api/v1/reasons/:id/active = %d, want 204", resPatchActive.StatusCode)
	}
	_ = resPatchActive.Body.Close()
}

func floatPointer(f float64) *float64 { return &f }
