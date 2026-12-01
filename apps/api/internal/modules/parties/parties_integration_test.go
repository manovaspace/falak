package parties

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type partyTestHarness struct {
	db         *sql.DB
	store      *PostgresStore
	app        *fiber.App
	authorizer authorization.Authorizer
	key        *rsa.PrivateKey
	access     *identity.PostgresAccessStore
}

func newPartyTestHarness(t *testing.T) *partyTestHarness {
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
	keys := orbittoken.KeySet{"party-test-key": &key.PublicKey}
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
	store := NewPostgresStore(db)
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	api := app.Group("/api/v1")
	Handler{Store: store, Auth: auth}.RegisterRoutes(api)
	return &partyTestHarness{
		db:         db,
		store:      store,
		app:        app,
		authorizer: authorizer,
		key:        key,
		access:     access,
	}
}

func (h *partyTestHarness) grantPermissions(t *testing.T, orgID uuid.UUID, subject, roleKey string, perms ...authorization.Permission) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), orgID)
	if err := h.access.TouchSubject(ctx, subject); err != nil {
		t.Fatal(err)
	}
	if err := h.access.CreateRoleDefinition(ctx, identity.RoleDefinition{
		Key:         roleKey,
		Name:        roleKey,
		Permissions: perms,
	}, "test-setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject:      subject,
		Role:         roleKey,
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}
}

func (h *partyTestHarness) token(t *testing.T, orgID uuid.UUID, subject string) string {
	t.Helper()
	tok, err := orbittoken.SignAccessTokenWithOrg(h.key, "party-test-key", subject, orgID.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (h *partyTestHarness) do(t *testing.T, method, path, tok string, body any) *http.Response {
	t.Helper()
	var buf io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		buf = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, buf)
	if body != nil {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	if tok != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+tok)
	}
	resp, err := h.app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// TestPartyDirectoryTenantIsolation proves RLS isolates parties, roles,
// payment details, engagements, and revisions across organizations under a
// non-owner runtime role.
func TestPartyDirectoryTenantIsolation(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := context.Background()
	orgA := testutil.OrgID
	orgB := uuid.New()
	if err := identity.SyncSystemRoles(ctx, h.db, orgB); err != nil {
		t.Fatal(err)
	}
	ctxA := tenancy.WithOrg(ctx, orgA)
	ctxB := tenancy.WithOrg(ctx, orgB)

	partyA, err := h.store.CreateParty(ctxA, CreatePartyInput{
		Kind:         KindPerson,
		DisplayName:  "Ali Org A",
		NationalCode: strPtr("0012345678"),
		ActorSubject: "actor-a",
		Roles:        []RoleInput{{Role: RoleSupplier}},
	})
	if err != nil {
		t.Fatalf("create party A: %v", err)
	}
	if _, err := h.store.UpdateParty(ctxA, partyA.ID, UpdatePartyInput{
		ExpectedVersion: partyA.Version,
		DisplayName:     strPtr("Ali Org A Updated"),
		ActorSubject:    "actor-a",
	}); err != nil {
		t.Fatalf("update party A: %v", err)
	}
	if _, err := h.store.AddPaymentDetail(ctxA, partyA.ID, PaymentDetailInput{
		Kind:         PaymentKindIBAN,
		Value:        "IR111111111111111111111111",
		ActorSubject: "actor-a",
	}); err != nil {
		t.Fatalf("add payment detail A: %v", err)
	}
	if _, err := h.store.AddEngagement(ctxA, partyA.ID, EngagementInput{
		Type:         EngagementFullTime,
		Position:     strPtr("Chef"),
		ActorSubject: "actor-a",
	}); err != nil {
		t.Fatalf("add engagement A: %v", err)
	}

	partyB, err := h.store.CreateParty(ctxB, CreatePartyInput{
		Kind:         KindOrganization,
		DisplayName:  "Vendor Org B",
		ActorSubject: "actor-b",
		Roles:        []RoleInput{{Role: RoleSupplier}},
	})
	if err != nil {
		t.Fatalf("create party B: %v", err)
	}

	// Pin connection to a non-owner role so FORCE ROW LEVEL SECURITY applies.
	role := "falak_parties_rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	for _, stmt := range []string{
		fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA parties TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON parties.parties, parties.party_roles, parties.party_payment_details, parties.engagements TO "%s"`, role),
		fmt.Sprintf(`GRANT SELECT, INSERT ON parties.party_revisions TO "%s"`, role),
	} {
		if _, err := h.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	t.Cleanup(func() {
		_, _ = h.db.ExecContext(context.Background(), fmt.Sprintf(`DROP OWNED BY "%s"`, role))
		_, _ = h.db.ExecContext(context.Background(), fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role))
	})

	h.db.SetMaxOpenConns(1)
	conn, err := h.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role)); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	t.Cleanup(func() {
		reset, err := h.db.Conn(context.Background())
		if err == nil {
			_, _ = reset.ExecContext(context.Background(), `RESET ROLE`)
			_ = reset.Close()
		}
	})

	// Cross-tenant reads through the store must not see the other org.
	if _, err := h.store.GetParty(ctxB, partyA.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("org B GetParty(partyA) = %v, want ErrNotFound", err)
	}
	listB, totalB, err := h.store.ListParties(ctxB, ListPartiesFilter{Page: 1, PageSize: 50})
	if err != nil || totalB != 1 || len(listB) != 1 || listB[0].ID != partyB.ID {
		t.Fatalf("org B ListParties = (%+v, %d, %v), want only partyB", listB, totalB, err)
	}

	// Direct SQL queries under org B RLS on all 5 tables must see 0 org A rows.
	tx, err := database.BeginTx(ctxB, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, q := range []struct {
		name  string
		query string
	}{
		{"parties", `SELECT COUNT(*) FROM parties.parties WHERE id = $1`},
		{"party_roles", `SELECT COUNT(*) FROM parties.party_roles WHERE party_id = $1`},
		{"party_payment_details", `SELECT COUNT(*) FROM parties.party_payment_details WHERE party_id = $1`},
		{"engagements", `SELECT COUNT(*) FROM parties.engagements WHERE party_id = $1`},
		{"party_revisions", `SELECT COUNT(*) FROM parties.party_revisions WHERE party_id = $1`},
	} {
		var count int
		if err := tx.QueryRowContext(ctxB, q.query, partyA.ID).Scan(&count); err != nil {
			t.Fatalf("query %s under org B RLS: %v", q.name, err)
		}
		if count != 0 {
			t.Fatalf("table %s leaked %d org A rows to org B under RLS", q.name, count)
		}
	}

	// Cross-tenant INSERT under org B RLS must be rejected.
	if _, err := tx.ExecContext(ctxB, `INSERT INTO parties.parties (id, org_id, kind, display_name) VALUES ($1, $2, 'person', 'Cross')`, uuid.New(), orgA); err == nil {
		t.Fatal("cross-tenant INSERT into parties.parties succeeded under RLS")
	}
}

// TestPartyPaymentDetailsAreImmutable proves party_payment_details rows cannot
// be updated in place or deleted, and edits create a new row while deactivating
// the old one.
func TestPartyPaymentDetailsAreImmutable(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	h.grantPermissions(t, testutil.OrgID, "pay-mgr", "pay_manager",
		identity.PermPartiesRead,
		identity.PermPartiesWrite,
		identity.PermPartiesPaymentDetailsManage,
		identity.PermPartiesSensitiveRead,
	)
	tok := h.token(t, testutil.OrgID, "pay-mgr")

	party, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind:         KindSupplierParty(),
		DisplayName:  "Supplier One",
		ActorSubject: "pay-mgr",
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := h.store.AddPaymentDetail(ctx, party.ID, PaymentDetailInput{
		Kind:         PaymentKindCard,
		Value:        "6037991122334455",
		BankCode:     strPtr("BMI"),
		HolderName:   strPtr("Supplier One"),
		IsDefault:    true,
		ActorSubject: "pay-mgr",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Direct SQL UPDATE of value/holder_name or DELETE must be rejected by trigger.
	tx, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE parties.party_payment_details SET value = '9999' WHERE org_id = $1 AND id = $2`, testutil.OrgID, first.ID); err == nil {
		_ = tx.Rollback()
		t.Fatal("in-place UPDATE of party_payment_details.value succeeded, want trigger refusal")
	}
	_ = tx.Rollback()

	tx2, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx2.ExecContext(ctx, `DELETE FROM parties.party_payment_details WHERE org_id = $1 AND id = $2`, testutil.OrgID, first.ID); err == nil {
		_ = tx2.Rollback()
		t.Fatal("DELETE on party_payment_details succeeded, want trigger refusal")
	}
	_ = tx2.Rollback()

	// Edit via HTTP PUT creates a new row and deactivates the old one.
	resp := h.do(t, http.MethodPut, fmt.Sprintf("/api/v1/parties/%s/payment-details/%s", party.ID, first.ID), tok, map[string]any{
		"kind":        "card",
		"value":       "6219861012349876",
		"bank_code":   "Saman",
		"holder_name": "Supplier One",
		"is_default":  true,
	})
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("PUT payment-detail status = %d, body = %s", resp.StatusCode, body)
	}
	var replaced PaymentDetail
	if err := json.NewDecoder(resp.Body).Decode(&replaced); err != nil {
		t.Fatal(err)
	}
	if replaced.ID == first.ID || !replaced.IsActive || replaced.Value != "6219861012349876" {
		t.Fatalf("replaced detail = %+v, want new active row different from %s", replaced, first.ID)
	}

	all, err := h.store.ListPaymentDetails(ctx, party.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("payment details count = %d, want 2 (old deactivated + new active)", len(all))
	}
	var oldFound, newFound bool
	for _, row := range all {
		if row.ID == first.ID {
			oldFound = true
			if row.IsActive || row.Value != "6037991122334455" || row.DeactivatedAt == nil {
				t.Fatalf("old row was mutated or not deactivated: %+v", row)
			}
		}
		if row.ID == replaced.ID {
			newFound = true
			if !row.IsActive {
				t.Fatalf("new row is not active: %+v", row)
			}
		}
	}
	if !oldFound || !newFound {
		t.Fatalf("expected both old and new rows, got %+v", all)
	}

	// Deactivated row cannot be deactivated or modified again.
	tx3, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx3.ExecContext(ctx, `UPDATE parties.party_payment_details SET is_active = true, deactivated_at = NULL WHERE org_id = $1 AND id = $2`, testutil.OrgID, first.ID)
	_ = tx3.Rollback()
	var pgErr *pgconn.PgError
	if err == nil {
		t.Fatal("reactivating deactivated payment detail succeeded, want trigger refusal")
	}
	_ = pgErr
}

// TestPartiesSensitiveFieldsMaskedWithoutPermission verifies callers without
// parties.sensitive.read receive last-4 masked national_code, card, and iban
// across lists, details, payment details, revisions, CSV exports, and Describer.
func TestPartiesSensitiveFieldsMaskedWithoutPermission(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	h.grantPermissions(t, testutil.OrgID, "reader-masked", "masked_reader",
		identity.PermPartiesRead,
	)
	h.grantPermissions(t, testutil.OrgID, "reader-full", "full_reader",
		identity.PermPartiesRead,
		identity.PermPartiesSensitiveRead,
	)
	maskedTok := h.token(t, testutil.OrgID, "reader-masked")
	fullTok := h.token(t, testutil.OrgID, "reader-full")

	created, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind:         KindPerson,
		DisplayName:  "Reza Sensitive",
		NationalCode: strPtr("0088771234"),
		ActorSubject: "setup",
		Roles:        []RoleInput{{Role: RoleStaff}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.UpdateParty(ctx, created.ID, UpdatePartyInput{
		ExpectedVersion: created.Version,
		NationalCode:    strPtr("0099885678"),
		ActorSubject:    "setup",
	}); err != nil {
		t.Fatal(err)
	}
	cardDetail, err := h.store.AddPaymentDetail(ctx, created.ID, PaymentDetailInput{
		Kind:         PaymentKindCard,
		Value:        "6037991122334321",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	ibanDetail, err := h.store.AddPaymentDetail(ctx, created.ID, PaymentDetailInput{
		Kind:         PaymentKindIBAN,
		Value:        "IR820540102680020817909876",
		ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. List endpoint
	listResp := h.do(t, http.MethodGet, "/api/v1/parties", maskedTok, nil)
	defer func() { _ = listResp.Body.Close() }()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("masked list status = %d", listResp.StatusCode)
	}
	var listBody struct {
		Items []Party `json:"items"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&listBody); err != nil {
		t.Fatal(err)
	}
	if len(listBody.Items) != 1 || listBody.Items[0].NationalCode == nil || *listBody.Items[0].NationalCode != "****5678" {
		t.Fatalf("masked list national_code = %+v, want ****5678", listBody.Items)
	}

	// 2. Detail endpoint
	detailResp := h.do(t, http.MethodGet, "/api/v1/parties/"+created.ID.String(), maskedTok, nil)
	defer func() { _ = detailResp.Body.Close() }()
	var detailBody Party
	if err := json.NewDecoder(detailResp.Body).Decode(&detailBody); err != nil {
		t.Fatal(err)
	}
	if detailBody.NationalCode == nil || *detailBody.NationalCode != "****5678" {
		t.Fatalf("masked detail national_code = %v, want ****5678", detailBody.NationalCode)
	}
	if len(detailBody.PaymentDetails) != 2 {
		t.Fatalf("payment details len = %d, want 2", len(detailBody.PaymentDetails))
	}
	for _, pd := range detailBody.PaymentDetails {
		switch pd.Kind {
		case PaymentKindCard:
			if pd.Value != "****4321" {
				t.Fatalf("masked card = %q, want ****4321", pd.Value)
			}
		case PaymentKindIBAN:
			if pd.Value != "****9876" {
				t.Fatalf("masked iban = %q, want ****9876", pd.Value)
			}
		}
	}

	// 3. Payment details endpoint
	pdResp := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/parties/%s/payment-details", created.ID), maskedTok, nil)
	defer func() { _ = pdResp.Body.Close() }()
	var pdList []PaymentDetail
	if err := json.NewDecoder(pdResp.Body).Decode(&pdList); err != nil {
		t.Fatal(err)
	}
	for _, pd := range pdList {
		if pd.Kind == PaymentKindCard && pd.Value != "****4321" {
			t.Fatalf("payment-details endpoint leaked card %q", pd.Value)
		}
		if pd.Kind == PaymentKindIBAN && pd.Value != "****9876" {
			t.Fatalf("payment-details endpoint leaked iban %q", pd.Value)
		}
	}

	// 4. Revisions endpoint
	revsResp := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/parties/%s/revisions", created.ID), maskedTok, nil)
	defer func() { _ = revsResp.Body.Close() }()
	var revList []Revision
	if err := json.NewDecoder(revsResp.Body).Decode(&revList); err != nil {
		t.Fatal(err)
	}
	if len(revList) < 2 {
		t.Fatalf("revisions len = %d, want >= 2", len(revList))
	}
	rev2Resp := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/parties/%s/revisions/2", created.ID), maskedTok, nil)
	defer func() { _ = rev2Resp.Body.Close() }()
	var rev2 Revision
	if err := json.NewDecoder(rev2Resp.Body).Decode(&rev2); err != nil {
		t.Fatal(err)
	}
	if rev2.Snapshot["national_code"] != "****5678" {
		t.Fatalf("revision 2 snapshot national_code = %v, want ****5678", rev2.Snapshot["national_code"])
	}
	for _, ch := range rev2.Changes {
		if ch.Field == "national_code" && (ch.Before != "****1234" || ch.After != "****5678") {
			t.Fatalf("revision 2 national_code change = %+v, want ****1234 -> ****5678", ch)
		}
	}

	// 5. CSV export endpoint
	expResp := h.do(t, http.MethodGet, "/api/v1/parties/export.csv", maskedTok, nil)
	defer func() { _ = expResp.Body.Close() }()
	if expResp.StatusCode != http.StatusOK {
		t.Fatalf("export status = %d", expResp.StatusCode)
	}
	csvBytes, _ := io.ReadAll(expResp.Body)
	csvText := strings.TrimPrefix(string(csvBytes), "\xef\xbb\xbf")
	if strings.Contains(csvText, "0099885678") || strings.Contains(csvText, "6037991122334321") || strings.Contains(csvText, "IR820540102680020817909876") {
		t.Fatalf("masked CSV export leaked raw sensitive value:\n%s", csvText)
	}
	records, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil || len(records) < 2 {
		t.Fatalf("parse CSV export failed (%v): %s", err, csvText)
	}
	if !strings.Contains(csvText, "****5678") || !strings.Contains(csvText, "****4321") || !strings.Contains(csvText, "****9876") {
		t.Fatalf("masked CSV export missing last-4 masked values:\n%s", csvText)
	}

	// 6. Describer.DescribeMany
	describeRefs := []refs.Ref{
		{Module: "parties", Type: "party", ID: created.ID, Version: 2},
		{Module: "parties", Type: "payment_detail", ID: cardDetail.ID, Version: 0},
		{Module: "parties", Type: "payment_detail", ID: ibanDetail.ID, Version: 0},
	}
	maskedCtx := identity.WithAuthorization(ctx, h.authorizer, authorization.Principal{
		Subject: "reader-masked", OrgID: testutil.OrgID.String(),
	})
	maskedSummaries, err := h.store.DescribeMany(maskedCtx, describeRefs)
	if err != nil {
		t.Fatalf("masked DescribeMany: %v", err)
	}
	for _, s := range maskedSummaries {
		if !s.Accessible {
			t.Fatalf("masked caller with parties.read should access summary: %+v", s)
		}
		if strings.Contains(s.Label, "0099885678") || strings.Contains(s.Label, "6037991122334321") || strings.Contains(s.Label, "IR820540102680020817909876") {
			t.Fatalf("Describer leaked sensitive value to masked caller: %+v", s)
		}
	}
	if !strings.Contains(maskedSummaries[1].Label, "****4321") || !strings.Contains(maskedSummaries[2].Label, "****9876") {
		t.Fatalf("Describer payment_detail labels = %q, %q; want ****4321 and ****9876", maskedSummaries[1].Label, maskedSummaries[2].Label)
	}

	// 7. Caller WITH parties.sensitive.read gets unmasked values everywhere.
	fullDetailResp := h.do(t, http.MethodGet, "/api/v1/parties/"+created.ID.String(), fullTok, nil)
	defer func() { _ = fullDetailResp.Body.Close() }()
	var fullDetail Party
	if err := json.NewDecoder(fullDetailResp.Body).Decode(&fullDetail); err != nil {
		t.Fatal(err)
	}
	if fullDetail.NationalCode == nil || *fullDetail.NationalCode != "0099885678" {
		t.Fatalf("unmasked national_code = %v, want 0099885678", fullDetail.NationalCode)
	}
	fullCtx := identity.WithAuthorization(ctx, h.authorizer, authorization.Principal{
		Subject: "reader-full", OrgID: testutil.OrgID.String(),
	})
	fullSummaries, err := h.store.DescribeMany(fullCtx, describeRefs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fullSummaries[1].Label, "6037991122334321") || !strings.Contains(fullSummaries[2].Label, "IR820540102680020817909876") {
		t.Fatalf("unmasked Describer labels = %q, %q", fullSummaries[1].Label, fullSummaries[2].Label)
	}
}

// TestPartyOptimisticConcurrencyRolesAndMerge covers optimistic locking
// (version_conflict), role add/remove, merge (parties.merge), and endpoint
// permission enforcement.
func TestPartyOptimisticConcurrencyRolesAndMerge(t *testing.T) {
	h := newPartyTestHarness(t)
	h.grantPermissions(t, testutil.OrgID, "writer", "party_writer",
		identity.PermPartiesRead,
		identity.PermPartiesWrite,
	)
	h.grantPermissions(t, testutil.OrgID, "merger", "party_merger",
		identity.PermPartiesRead,
		identity.PermPartiesWrite,
		identity.PermPartiesMerge,
		identity.PermPartiesPaymentDetailsManage,
		identity.PermPartiesSensitiveRead,
	)
	writerTok := h.token(t, testutil.OrgID, "writer")
	mergerTok := h.token(t, testutil.OrgID, "merger")

	// Writer cannot add payment details (requires parties.payment_details.manage).
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	target, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindPerson, DisplayName: "Target Person", ActorSubject: "setup",
		Roles: []RoleInput{{Role: RoleStaff}},
	})
	if err != nil {
		t.Fatal(err)
	}
	source, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindPerson, DisplayName: "Duplicate Supplier", Mobile: strPtr("+989120001122"),
		ActorSubject: "setup",
		Roles:        []RoleInput{{Role: RoleSupplier}},
		PaymentDetails: []PaymentDetailInput{{
			Kind: PaymentKindCard, Value: "6037991100001111", IsDefault: true, ActorSubject: "setup",
		}},
		Engagements: []EngagementInput{{Type: EngagementContractor, Label: strPtr("Temp")}},
	})
	if err != nil {
		t.Fatal(err)
	}

	denyPD := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/payment-details", target.ID), writerTok, map[string]any{
		"kind": "card", "value": "6037990000002222",
	})
	_ = denyPD.Body.Close()
	if denyPD.StatusCode != http.StatusForbidden {
		t.Fatalf("add payment detail without manage perm = %d, want 403", denyPD.StatusCode)
	}

	// Writer cannot merge without parties.merge.
	denyMerge := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/merge", target.ID), writerTok, map[string]any{
		"source_party_id": source.ID,
	})
	_ = denyMerge.Body.Close()
	if denyMerge.StatusCode != http.StatusForbidden {
		t.Fatalf("merge without parties.merge = %d, want 403", denyMerge.StatusCode)
	}

	// Add and remove role.
	addRoleResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/roles", target.ID), writerTok, map[string]any{
		"role": "customer",
	})
	_ = addRoleResp.Body.Close()
	if addRoleResp.StatusCode != http.StatusCreated {
		t.Fatalf("add role status = %d, want 201", addRoleResp.StatusCode)
	}
	delRoleResp := h.do(t, http.MethodDelete, fmt.Sprintf("/api/v1/parties/%s/roles/customer", target.ID), writerTok, nil)
	_ = delRoleResp.Body.Close()
	if delRoleResp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete role status = %d, want 204", delRoleResp.StatusCode)
	}

	// Sending stale expected_version=1 after role mutations triggers 409 conflict.
	staleResp := h.do(t, http.MethodPatch, fmt.Sprintf("/api/v1/parties/%s", target.ID), writerTok, map[string]any{
		"expected_version": 1,
		"display_name":     "Stale Name",
	})
	_ = staleResp.Body.Close()
	if staleResp.StatusCode != http.StatusConflict {
		t.Fatalf("stale update status = %d, want 409", staleResp.StatusCode)
	}

	// Fresh update succeeds, then merge consolidates source into target.
	current, err := h.store.GetParty(ctx, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	updateResp := h.do(t, http.MethodPatch, fmt.Sprintf("/api/v1/parties/%s", target.ID), writerTok, map[string]any{
		"expected_version": current.Version,
		"display_name":     "Target Updated",
	})
	_ = updateResp.Body.Close()
	if updateResp.StatusCode != http.StatusOK {
		t.Fatalf("fresh update status = %d, want 200", updateResp.StatusCode)
	}

	mergeResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/merge", target.ID), mergerTok, map[string]any{
		"source_party_id": source.ID,
	})
	defer func() { _ = mergeResp.Body.Close() }()
	if mergeResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(mergeResp.Body)
		t.Fatalf("merge status = %d, body = %s", mergeResp.StatusCode, body)
	}
	var merged Party
	if err := json.NewDecoder(mergeResp.Body).Decode(&merged); err != nil {
		t.Fatal(err)
	}
	if len(merged.Roles) != 2 || len(merged.PaymentDetails) != 1 || len(merged.Engagements) != 1 {
		t.Fatalf("merged children = roles:%d pds:%d engagements:%d, want 2/1/1", len(merged.Roles), len(merged.PaymentDetails), len(merged.Engagements))
	}
	reloadedSource, err := h.store.GetParty(ctx, source.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloadedSource.IsActive {
		t.Fatalf("source party remained active after merge")
	}
}

func KindSupplierParty() PartyKind { return KindOrganization }

func strPtr(s string) *string { return &s }

// TestPartyRolesActiveOnTehranDate verifies PartyRoles excludes roles that ended
// before today or start after today in Asia/Tehran, while keeping roles whose
// until date is today.
func TestPartyRolesActiveOnTehranDate(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	var yesterday, today, tomorrow string
	if err := h.db.QueryRowContext(ctx, `
		SELECT ((now() AT TIME ZONE 'Asia/Tehran')::date - 1)::text,
		       (now() AT TIME ZONE 'Asia/Tehran')::date::text,
		       ((now() AT TIME ZONE 'Asia/Tehran')::date + 1)::text
	`).Scan(&yesterday, &today, &tomorrow); err != nil {
		t.Fatal(err)
	}

	mixed, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind:         KindPerson,
		DisplayName:  "Role Window Party",
		ActorSubject: "setup",
		Roles: []RoleInput{
			{Role: RoleOwner, Until: &yesterday},
			{Role: RoleStaff},
			{Role: RoleSupplier, Since: &tomorrow},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	endingToday, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind:         KindPerson,
		DisplayName:  "Ending Today Owner",
		ActorSubject: "setup",
		Roles:        []RoleInput{{Role: RoleOwner, Until: &today}},
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := h.store.PartyRoles(ctx, []uuid.UUID{mixed.ID, endingToday.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(got[mixed.ID]) != 1 || got[mixed.ID][0] != RoleStaff {
		t.Fatalf("PartyRoles(mixed) = %v, want [staff]", got[mixed.ID])
	}
	if len(got[endingToday.ID]) != 1 || got[endingToday.ID][0] != RoleOwner {
		t.Fatalf("PartyRoles(endingToday) = %v, want [owner]", got[endingToday.ID])
	}
}
