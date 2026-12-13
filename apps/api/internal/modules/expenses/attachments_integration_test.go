package expenses

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type attachmentTestEnv struct {
	db      *sql.DB
	app     *fiber.App
	store   *PostgresStore
	objects *memoryObjectStore
	siteA   uuid.UUID
	tokens  map[string]string
}

type attJSON struct {
	ID               string    `json:"id"`
	OwnerType        string    `json:"owner_type"`
	OwnerID          string    `json:"owner_id"`
	Kind             string    `json:"kind"`
	Caption          *string   `json:"caption"`
	OriginalFilename string    `json:"original_filename"`
	MediaType        string    `json:"media_type"`
	SizeBytes        int64     `json:"size_bytes"`
	SHA256           *string   `json:"sha256"`
	Position         int       `json:"position"`
	CreatedAt        time.Time `json:"created_at"`
	CreatedBySubject string    `json:"created_by_subject"`
}

type entryWithAttJSON struct {
	Entry
	Attachments     []attJSON `json:"attachments"`
	AttachmentCount int       `json:"attachment_count"`
	HasReceipt      bool      `json:"has_receipt"`
}

type draftWithAttJSON struct {
	ExpenseDraft
	Attachments     []attJSON `json:"attachments"`
	AttachmentCount int       `json:"attachment_count"`
	HasReceipt      bool      `json:"has_receipt"`
}

type entryPageWithAttJSON struct {
	Items []entryWithAttJSON `json:"items"`
	Total int                `json:"total"`
}

func newAttachmentTestEnv(t *testing.T, storageLimit *int64) *attachmentTestEnv {
	t.Helper()
	return newAttachmentTestEnvWithLifecycle(t, storageLimit, false)
}

func newAttachmentTestEnvWithLifecycle(t *testing.T, storageLimit *int64, managed bool) *attachmentTestEnv {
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
	partyStore := parties.NewPostgresStore(db).WithSites(testStructureSiteReader{store: siteStore})

	for _, assign := range []struct {
		subject, role, scopeType, scopeID string
	}{
		{"att-admin", "admin", "", ""},
		{"att-cashier-1", "cashier", "site", siteA.ID.String()},
		{"att-cashier-2", "cashier", "site", siteA.ID.String()},
	} {
		if _, err := db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
			testutil.OrgID, assign.subject, assign.role, assign.scopeType, assign.scopeID); err != nil {
			t.Fatalf("assign %s: %v", assign.subject, err)
		}
	}

	var entStore *entitlements.PostgresStore
	if storageLimit != nil {
		entStore = entitlements.NewPostgresStore(db)
		planKey := "att-limit-plan"
		if _, err := entStore.UpsertPlan(context.Background(), entitlements.Plan{
			Key:     planKey,
			NameFa:  "محدود",
			NameEn:  "Limited",
			Modules: []entitlements.Module{entitlements.ModuleFinance},
			Limits:  entitlements.Limits{StorageBytes: storageLimit},
			Active:  true,
		}); err != nil {
			t.Fatalf("upsert plan: %v", err)
		}
		if _, err := entStore.SetSubscription(context.Background(), testutil.OrgID, planKey, "active", "test", "storage limit test"); err != nil {
			t.Fatalf("set subscription: %v", err)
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
		Repository:  identity.Repository{Store: identity.NewPostgresAccessStore(db)},
		Authorizer:  authorizer,
	}

	store := newTestExpenseStore(db).WithPeriodChecker(&stubPeriodChecker{}).WithPartySync(partyStore).WithPartyReader(testPartyPort{store: partyStore})
	if entStore != nil {
		store = store.WithLimits(entStore)
	}
	objects := &memoryObjectStore{objects: make(map[string][]byte)}
	var lifecycle *storageobjects.Service
	if managed {
		lifecycle = storageobjects.New(db, objects, nil)
		if entStore != nil {
			lifecycle = storageobjects.New(db, objects, entStore)
		}
		tx, err := database.BeginTx(orgCtx, db, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := lifecycle.InitializeTx(orgCtx, tx, 1); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		store.WithObjectLifecycle(lifecycle)
	}
	var lifecyclePort ObjectLifecycle
	if lifecycle != nil {
		lifecyclePort = lifecycle
	}
	app := newTestApp()
	Handler{
		Store:           store,
		Storage:         objects,
		ObjectLifecycle: lifecyclePort,
		Sites:           testStructureSiteReader{store: siteStore},
		Parties:         testPartyPort{store: partyStore},
		MaxUpload:       10 << 20,
		Auth:            authenticator,
	}.RegisterRoutes(app.Group("/api/v1"))

	sign := func(subject string) string {
		tok, signErr := orbittoken.SignAccessToken(key, "test-key", subject, time.Now().Add(time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		return tok
	}
	return &attachmentTestEnv{
		db:      db,
		app:     app,
		store:   store,
		objects: objects,
		siteA:   siteA.ID,
		tokens: map[string]string{
			"admin":    sign("att-admin"),
			"cashier1": sign("att-cashier-1"),
			"cashier2": sign("att-cashier-2"),
		},
	}
}

func (e *attachmentTestEnv) req(t *testing.T, who, method, path, body, contentType string) *http.Response {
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

func (e *attachmentTestEnv) reqJSON(t *testing.T, who, method, path string, payload any) *http.Response {
	t.Helper()
	var body string
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = string(raw)
	}
	return e.req(t, who, method, path, body, "application/json")
}

func (e *attachmentTestEnv) uploadMultipart(t *testing.T, who, method, path string, fields map[string]string, fileField, filename string, content []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if filename != "" {
		fw, err := mw.CreateFormFile(fileField, filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+e.tokens[who])
	res, err := e.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func decodeAttResponse[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %T: %v; body=%s", out, err, raw)
	}
	return out
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestAttachmentsDraftPostVoidLifecycle(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// Create a draft.
	draftRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"title":       "multi attachment draft",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "12000",
	})
	if draftRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(draftRes.Body)
		_ = draftRes.Body.Close()
		t.Fatalf("create draft status=%d body=%s", draftRes.StatusCode, raw)
	}
	draft := decodeAttResponse[draftWithAttJSON](t, draftRes)
	if draft.AttachmentCount != 0 || draft.HasReceipt || len(draft.Attachments) != 0 {
		t.Fatalf("initial draft attachment state = count=%d has_receipt=%t len=%d, want 0/false/0",
			draft.AttachmentCount, draft.HasReceipt, len(draft.Attachments))
	}

	// Upload 3 attachments with captions to the draft.
	pdf1 := []byte("%PDF-1.7\natt-one")
	pdf2 := []byte("%PDF-1.7\natt-two")
	pdf3 := []byte("%PDF-1.7\natt-three")
	var atts [3]attJSON
	for i, spec := range []struct {
		name, caption, pos string
		data               []byte
	}{
		{"one.pdf", "Front page", "2", pdf1},
		{"two.pdf", "Second page", "0", pdf2},
		{"three.pdf", "Third page", "1", pdf3},
	} {
		r := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/attachments",
			map[string]string{"caption": spec.caption, "position": spec.pos}, "file", spec.name, spec.data)
		if r.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(r.Body)
			_ = r.Body.Close()
			t.Fatalf("upload draft attachment %d status=%d body=%s", i, r.StatusCode, raw)
		}
		atts[i] = decodeAttResponse[attJSON](t, r)
	}

	if len(env.objects.objects) != 3 {
		t.Fatalf("objects in store = %d, want 3", len(env.objects.objects))
	}

	// Remove one on the draft (atts[2]): hard delete row + object deleted.
	delDraftAtt := env.req(t, "admin", http.MethodDelete, "/api/v1/expenses/drafts/"+draft.ID+"/attachments/"+atts[2].ID, "", "")
	_ = delDraftAtt.Body.Close()
	if delDraftAtt.StatusCode != http.StatusNoContent {
		t.Fatalf("delete draft attachment status = %d, want 204", delDraftAtt.StatusCode)
	}
	if len(env.objects.objects) != 2 {
		t.Fatalf("objects after draft attachment delete = %d, want 2", len(env.objects.objects))
	}

	// Patch caption on atts[0] and verify draft detail + list reflect 2 attachments.
	patchDraftAtt := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/expenses/drafts/"+draft.ID+"/attachments/"+atts[0].ID, map[string]any{
		"caption": "Updated front",
	})
	if patchDraftAtt.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchDraftAtt.Body)
		_ = patchDraftAtt.Body.Close()
		t.Fatalf("patch draft attachment status=%d body=%s", patchDraftAtt.StatusCode, raw)
	}
	_ = patchDraftAtt.Body.Close()

	getDraftRes := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/drafts/"+draft.ID, "", "")
	gotDraft := decodeAttResponse[draftWithAttJSON](t, getDraftRes)
	if gotDraft.AttachmentCount != 2 || !gotDraft.HasReceipt || len(gotDraft.Attachments) != 2 {
		t.Fatalf("draft after delete = count=%d has_receipt=%t len=%d, want 2/true/2",
			gotDraft.AttachmentCount, gotDraft.HasReceipt, len(gotDraft.Attachments))
	}
	if gotDraft.Attachments[0].ID != atts[1].ID || gotDraft.Attachments[1].ID != atts[0].ID {
		t.Fatalf("draft attachment order = [%s, %s], want [%s, %s]",
			gotDraft.Attachments[0].ID, gotDraft.Attachments[1].ID, atts[1].ID, atts[0].ID)
	}

	// Post the draft -> 2 remain with same IDs.
	postRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", nil)
	if postRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(postRes.Body)
		_ = postRes.Body.Close()
		t.Fatalf("post draft status=%d body=%s", postRes.StatusCode, raw)
	}
	_ = postRes.Body.Close()

	getEntryRes := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+draft.ID, "", "")
	if getEntryRes.StatusCode != http.StatusOK {
		t.Fatalf("GET entry after post status=%d", getEntryRes.StatusCode)
	}
	entry := decodeAttResponse[entryWithAttJSON](t, getEntryRes)
	if entry.AttachmentCount != 2 || !entry.HasReceipt || len(entry.Attachments) != 2 {
		t.Fatalf("posted entry attachments = count=%d has_receipt=%t len=%d, want 2/true/2",
			entry.AttachmentCount, entry.HasReceipt, len(entry.Attachments))
	}
	if entry.Attachments[0].ID != atts[1].ID || entry.Attachments[1].ID != atts[0].ID {
		t.Fatalf("posted entry attachment IDs changed after post: got [%s, %s]", entry.Attachments[0].ID, entry.Attachments[1].ID)
	}
	if entry.Attachments[1].Caption == nil || *entry.Attachments[1].Caption != "Updated front" {
		t.Fatalf("caption after post = %v, want Updated front", entry.Attachments[1].Caption)
	}

	// Patch caption to null and check version does not bump.
	patchEntryAtt := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/entries/"+draft.ID+"/attachments/"+atts[0].ID, map[string]any{
		"caption": nil,
	})
	if patchEntryAtt.StatusCode != http.StatusOK {
		t.Fatalf("patch entry attachment status=%d", patchEntryAtt.StatusCode)
	}
	patchedAtt := decodeAttResponse[attJSON](t, patchEntryAtt)
	if patchedAtt.Caption != nil {
		t.Fatalf("caption after null patch = %v, want nil", patchedAtt.Caption)
	}

	// Soft-remove one attachment on posted entry: hidden from list/download, row kept, bytes still counted.
	delEntryAtt := env.req(t, "admin", http.MethodDelete, "/api/v1/entries/"+draft.ID+"/attachments/"+atts[0].ID, "", "")
	_ = delEntryAtt.Body.Close()
	if delEntryAtt.StatusCode != http.StatusNoContent {
		t.Fatalf("delete posted attachment status = %d, want 204", delEntryAtt.StatusCode)
	}
	if len(env.objects.objects) != 2 {
		t.Fatalf("objects after posted soft-remove = %d, want 2 (object kept)", len(env.objects.objects))
	}
	usedBytes, err := StorageBytesUsage(ctx, env.db, testutil.OrgID)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes := int64(len(pdf1) + len(pdf2))
	if usedBytes != wantBytes {
		t.Fatalf("StorageBytesUsage after soft-remove = %d, want %d", usedBytes, wantBytes)
	}

	dlRemoved := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+draft.ID+"/attachments/"+atts[0].ID+"/file", "", "")
	_ = dlRemoved.Body.Close()
	if dlRemoved.StatusCode != http.StatusNotFound {
		t.Fatalf("download soft-removed attachment status = %d, want 404", dlRemoved.StatusCode)
	}

	afterSoft := decodeAttResponse[entryWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+draft.ID, "", ""))
	if afterSoft.Version != 1 || afterSoft.AttachmentCount != 1 || len(afterSoft.Attachments) != 1 {
		t.Fatalf("after soft-remove entry = version=%d count=%d len=%d, want 1/1/1",
			afterSoft.Version, afterSoft.AttachmentCount, len(afterSoft.Attachments))
	}

	// Void the entry and verify adding/patching/deleting attachments returns 409 expense_voided.
	voidRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries/"+draft.ID+"/void", map[string]any{
		"expected_version": 1,
		"reason":           "duplicate bill",
	})
	if voidRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(voidRes.Body)
		_ = voidRes.Body.Close()
		t.Fatalf("void entry status=%d body=%s", voidRes.StatusCode, raw)
	}
	_ = voidRes.Body.Close()

	voidAdd := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+draft.ID+"/attachments", nil, "file", "four.pdf", pdf3)
	if voidCode := revisionErrorCode(t, voidAdd); voidAdd.StatusCode != http.StatusConflict || voidCode != "expense_voided" {
		t.Fatalf("add on voided entry = %d %q, want 409 expense_voided", voidAdd.StatusCode, voidCode)
	}
}

func TestAttachmentsHasReceiptAndFilter(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)

	// Entry 1: zero attachments -> has_receipt=false.
	e1Res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "1000",
		"title":       "No Receipt Entry",
	})
	e1 := decodeAttResponse[entryWithAttJSON](t, e1Res)
	if e1.HasReceipt || e1.AttachmentCount != 0 {
		t.Fatalf("e1 = has_receipt=%t count=%d, want false/0", e1.HasReceipt, e1.AttachmentCount)
	}

	// Entry 2: only kind=other -> has_receipt=false, attachment_count=1.
	e2Res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "2000",
		"title":       "Other Doc Entry",
	})
	e2 := decodeAttResponse[entryWithAttJSON](t, e2Res)
	upOther := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+e2.ID+"/attachments",
		map[string]string{"kind": "other", "caption": "waybill"}, "file", "waybill.pdf", []byte("%PDF-1.7\nother"))
	if upOther.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(upOther.Body)
		_ = upOther.Body.Close()
		t.Fatalf("upload other status=%d body=%s", upOther.StatusCode, raw)
	}
	_ = upOther.Body.Close()
	e2Got := decodeAttResponse[entryWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+e2.ID, "", ""))
	if e2Got.HasReceipt || e2Got.AttachmentCount != 1 {
		t.Fatalf("e2 with kind=other = has_receipt=%t count=%d, want false/1", e2Got.HasReceipt, e2Got.AttachmentCount)
	}

	// Entry 3: kind=receipt -> has_receipt=true.
	e3Res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "3000",
		"title":       "Receipt Entry",
	})
	e3 := decodeAttResponse[entryWithAttJSON](t, e3Res)
	upRec := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+e3.ID+"/attachments",
		map[string]string{"kind": "receipt", "caption": "Market receipt"}, "file", "market.pdf", []byte("%PDF-1.7\nrec"))
	if upRec.StatusCode != http.StatusCreated {
		t.Fatalf("upload receipt status=%d", upRec.StatusCode)
	}
	_ = upRec.Body.Close()
	e3Got := decodeAttResponse[entryWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+e3.ID, "", ""))
	if !e3Got.HasReceipt || e3Got.AttachmentCount != 1 {
		t.Fatalf("e3 with receipt = has_receipt=%t count=%d, want true/1", e3Got.HasReceipt, e3Got.AttachmentCount)
	}

	// Filter has_receipt=true -> only e3.
	truePage := decodeAttResponse[entryPageWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries?has_receipt=true", "", ""))
	if truePage.Total != 1 || len(truePage.Items) != 1 || truePage.Items[0].ID != e3.ID {
		t.Fatalf("has_receipt=true page = %+v, want only %s", truePage, e3.ID)
	}

	// Filter has_receipt=false -> e1 and e2.
	falsePage := decodeAttResponse[entryPageWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries?has_receipt=false", "", ""))
	if falsePage.Total != 2 || len(falsePage.Items) != 2 {
		t.Fatalf("has_receipt=false page total=%d len=%d, want 2/2", falsePage.Total, len(falsePage.Items))
	}

	// Search q matches attachment caption and filename.
	searchCap := decodeAttResponse[entryPageWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries?q=waybill", "", ""))
	if searchCap.Total != 1 || searchCap.Items[0].ID != e2.ID {
		t.Fatalf("q=waybill = %+v, want e2", searchCap)
	}
}

func TestAttachmentsStorageLimit(t *testing.T) {
	limit := int64(30)
	env := newAttachmentTestEnv(t, &limit)

	entry := decodeAttResponse[entryWithAttJSON](t, env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "1000",
	}))

	small := []byte("%PDF-1.7\n123456") // 15 bytes
	r1 := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+entry.ID+"/attachments", nil, "file", "a.pdf", small)
	if r1.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(r1.Body)
		_ = r1.Body.Close()
		t.Fatalf("first upload status=%d body=%s", r1.StatusCode, raw)
	}
	_ = r1.Body.Close()

	// Next upload is 20 bytes -> total 35 > 30 -> 403 plan_limit_reached, no object written.
	tooBig := []byte("%PDF-1.7\n12345678901") // 20 bytes
	r2 := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+entry.ID+"/attachments", nil, "file", "b.pdf", tooBig)
	raw2, _ := io.ReadAll(r2.Body)
	_ = r2.Body.Close()
	if r2.StatusCode != http.StatusForbidden {
		t.Fatalf("over-limit upload status = %d, want 403; body=%s", r2.StatusCode, raw2)
	}
	var errBody map[string]any
	if err := json.Unmarshal(raw2, &errBody); err != nil {
		t.Fatalf("decode 403 body: %v", err)
	}
	if errBody["error"] != "plan_limit_reached" || errBody["meter"] != string(planlimits.MeterStorageBytes) {
		t.Fatalf("403 plan limit body = %+v, want error=plan_limit_reached meter=storage_bytes", errBody)
	}
	if len(env.objects.objects) != 1 {
		t.Fatalf("objects in store = %d after refused upload, want 1", len(env.objects.objects))
	}
}

func TestAttachmentsChecksumAndCategoryTogglesAndLimit(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)

	// Create category with attachment=required and one with attachment=hidden.
	reqCatRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expense-categories", map[string]any{
		"name_fa":       "دسته اجباری",
		"name_en":       "Required Att Cat",
		"nature":        "operating",
		"field_toggles": map[string]any{"attachment": "required"},
	})
	if reqCatRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(reqCatRes.Body)
		_ = reqCatRes.Body.Close()
		t.Fatalf("create required category status=%d body=%s", reqCatRes.StatusCode, raw)
	}
	reqCat := decodeAttResponse[ExpenseCategory](t, reqCatRes)

	hidCatRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expense-categories", map[string]any{
		"name_fa":       "دسته مخفی",
		"name_en":       "Hidden Att Cat",
		"nature":        "operating",
		"field_toggles": map[string]any{"attachment": "hidden"},
	})
	hidCat := decodeAttResponse[ExpenseCategory](t, hidCatRes)

	// Draft in attachment=required category blocks posting without attachments, succeeds once attached.
	draft := decodeAttResponse[draftWithAttJSON](t, env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{
		"category_id": reqCat.ID,
		"amount":      "5000",
	}))
	badPost := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", nil)
	if code := revisionErrorCode(t, badPost); badPost.StatusCode != http.StatusBadRequest || code != "expense_core_field_required" {
		t.Fatalf("post draft missing required attachment = %d %q, want 400 expense_core_field_required", badPost.StatusCode, code)
	}

	payload := []byte("%PDF-1.7\nchecksum-test")
	goodSum := sha256HexBytes(payload)
	wrongSum := strings.Repeat("0", 64)

	// Wrong client checksum -> 400 attachment_checksum_mismatch and no object written.
	badSha := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/attachments",
		map[string]string{"sha256": wrongSum}, "file", "doc.pdf", payload)
	if code := revisionErrorCode(t, badSha); badSha.StatusCode != http.StatusBadRequest || code != "attachment_checksum_mismatch" {
		t.Fatalf("wrong sha256 = %d %q, want 400 attachment_checksum_mismatch", badSha.StatusCode, code)
	}
	if len(env.objects.objects) != 0 {
		t.Fatalf("objects after checksum mismatch = %d, want 0", len(env.objects.objects))
	}

	// Matching checksum succeeds and persists sha256.
	goodUp := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/attachments",
		map[string]string{"sha256": goodSum}, "file", "doc.pdf", payload)
	if goodUp.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(goodUp.Body)
		_ = goodUp.Body.Close()
		t.Fatalf("good sha256 upload status=%d body=%s", goodUp.StatusCode, raw)
	}
	att := decodeAttResponse[attJSON](t, goodUp)
	if att.SHA256 == nil || *att.SHA256 != goodSum {
		t.Fatalf("stored sha256 = %v, want %s", att.SHA256, goodSum)
	}

	okPost := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", nil)
	if okPost.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(okPost.Body)
		_ = okPost.Body.Close()
		t.Fatalf("post draft with attachment status=%d body=%s", okPost.StatusCode, raw)
	}
	_ = okPost.Body.Close()

	// Hidden category refuses attachment upload (400 expense_core_field_hidden).
	hidEntry := decodeAttResponse[entryWithAttJSON](t, env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": hidCat.ID,
		"amount":      "1000",
	}))
	hidUp := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+hidEntry.ID+"/attachments", nil, "file", "hid.pdf", payload)
	if code := revisionErrorCode(t, hidUp); hidUp.StatusCode != http.StatusBadRequest || code != "expense_core_field_hidden" {
		t.Fatalf("upload on hidden category = %d %q, want 400 expense_core_field_hidden", hidUp.StatusCode, code)
	}

	// Max 20 active attachments per owner -> 21st returns 409 attachment_limit_reached.
	limitEntry := decodeAttResponse[entryWithAttJSON](t, env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "1000",
	}))
	for i := 0; i < 20; i++ {
		r := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+limitEntry.ID+"/attachments",
			map[string]string{"position": strconv.Itoa(i)}, "file", "f.pdf", payload)
		if r.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(r.Body)
			_ = r.Body.Close()
			t.Fatalf("upload #%d status=%d body=%s", i+1, r.StatusCode, raw)
		}
		_ = r.Body.Close()
	}
	objBefore21 := len(env.objects.objects)
	r21 := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+limitEntry.ID+"/attachments", nil, "file", "f21.pdf", payload)
	if code := revisionErrorCode(t, r21); r21.StatusCode != http.StatusConflict || code != "attachment_limit_reached" {
		t.Fatalf("21st attachment = %d %q, want 409 attachment_limit_reached", r21.StatusCode, code)
	}
	if len(env.objects.objects) != objBefore21 {
		t.Fatalf("objects increased on 409 attachment_limit_reached: %d -> %d", objBefore21, len(env.objects.objects))
	}
}

func TestAttachmentsOwnScopeAndLegacyAndRestore(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	pdf := []byte("%PDF-1.7\nlegacy-and-own")
	pdf2 := []byte("%PDF-1.7\nsecond-file")

	// .own: cashier1 creates own entry and can attach; cashier2 gets 404.
	c1Entry := decodeAttResponse[entryWithAttJSON](t, env.reqJSON(t, "cashier1", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "5000",
		"site_id":     env.siteA.String(),
	}))
	c1Up := env.uploadMultipart(t, "cashier1", http.MethodPost, "/api/v1/entries/"+c1Entry.ID+"/attachments", nil, "file", "c1.pdf", pdf)
	if c1Up.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(c1Up.Body)
		_ = c1Up.Body.Close()
		t.Fatalf("cashier1 attach to own entry status=%d body=%s", c1Up.StatusCode, raw)
	}
	c1Att := decodeAttResponse[attJSON](t, c1Up)

	c2Up := env.uploadMultipart(t, "cashier2", http.MethodPost, "/api/v1/entries/"+c1Entry.ID+"/attachments", nil, "file", "c2.pdf", pdf)
	_ = c2Up.Body.Close()
	if c2Up.StatusCode != http.StatusNotFound {
		t.Fatalf("cashier2 attach to cashier1 entry status=%d, want 404", c2Up.StatusCode)
	}
	c2Dl := env.req(t, "cashier2", http.MethodGet, "/api/v1/entries/"+c1Entry.ID+"/attachments/"+c1Att.ID+"/file", "", "")
	_ = c2Dl.Body.Close()
	if c2Dl.StatusCode != http.StatusNotFound {
		t.Fatalf("cashier2 download cashier1 attachment status=%d, want 404", c2Dl.StatusCode)
	}

	// Legacy: create via POST /api/v1/expenses with file -> GET /expenses/:id shows filename, GET /expenses/:id/file returns bytes,
	// and GET /entries/:id + /entries/:id/attachments/:attId/file work on the same attachment.
	legRes := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses", map[string]string{
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "7000",
		"title":       "Legacy with file",
	}, "file", "legacy.pdf", pdf)
	if legRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(legRes.Body)
		_ = legRes.Body.Close()
		t.Fatalf("legacy create status=%d body=%s", legRes.StatusCode, raw)
	}
	leg := decodeAttResponse[Expense](t, legRes)
	if leg.OriginalFilename == nil || *leg.OriginalFilename != "legacy.pdf" {
		t.Fatalf("legacy create filename = %v, want legacy.pdf", leg.OriginalFilename)
	}
	legGet := decodeAttResponse[Expense](t, env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+leg.ID, "", ""))
	if legGet.OriginalFilename == nil || *legGet.OriginalFilename != "legacy.pdf" {
		t.Fatalf("GET /expenses/:id filename = %v, want legacy.pdf", legGet.OriginalFilename)
	}
	legDl := env.req(t, "admin", http.MethodGet, "/api/v1/expenses/"+leg.ID+"/file", "", "")
	legBytes, _ := io.ReadAll(legDl.Body)
	_ = legDl.Body.Close()
	if legDl.StatusCode != http.StatusOK || !bytes.Equal(legBytes, pdf) {
		t.Fatalf("GET /expenses/:id/file status=%d len=%d, want 200 len=%d", legDl.StatusCode, len(legBytes), len(pdf))
	}

	legEntry := decodeAttResponse[entryWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+leg.ID, "", ""))
	if len(legEntry.Attachments) != 1 || legEntry.Attachments[0].OriginalFilename != "legacy.pdf" {
		t.Fatalf("GET /entries/:id on legacy expense attachments = %+v", legEntry.Attachments)
	}
	newDl := env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+leg.ID+"/attachments/"+legEntry.Attachments[0].ID+"/file", "", "")
	newBytes, _ := io.ReadAll(newDl.Body)
	_ = newDl.Body.Close()
	if newDl.StatusCode != http.StatusOK || !bytes.Equal(newBytes, pdf) {
		t.Fatalf("GET /entries/:id/attachments/:attId/file status=%d bytes match=%t", newDl.StatusCode, bytes.Equal(newBytes, pdf))
	}

	// Restore leaves attachments untouched (ADR-083): add second attachment, edit entry, restore rev 1, verify both attachments identical.
	secondUp := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+leg.ID+"/attachments",
		map[string]string{"caption": "keep me", "kind": "other", "position": "1"}, "file", "second.pdf", pdf2)
	if secondUp.StatusCode != http.StatusCreated {
		t.Fatalf("add second attachment status=%d", secondUp.StatusCode)
	}
	_ = secondUp.Body.Close()
	beforeRestore := decodeAttResponse[entryWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+leg.ID, "", ""))
	if len(beforeRestore.Attachments) != 2 {
		t.Fatalf("beforeRestore attachments = %d, want 2", len(beforeRestore.Attachments))
	}

	editRes := env.reqJSON(t, "admin", http.MethodPut, "/api/v1/entries/"+leg.ID, map[string]any{
		"expected_version": 1,
		"title":            "Edited title",
		"amount":           "8500",
	})
	if editRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(editRes.Body)
		_ = editRes.Body.Close()
		t.Fatalf("edit entry status=%d body=%s", editRes.StatusCode, raw)
	}
	_ = editRes.Body.Close()

	restoreRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/"+leg.ID+"/revisions/1/restore", map[string]any{
		"expected_version": 2,
	})
	if restoreRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(restoreRes.Body)
		_ = restoreRes.Body.Close()
		t.Fatalf("restore revision 1 status=%d body=%s", restoreRes.StatusCode, raw)
	}
	_ = restoreRes.Body.Close()

	afterRestore := decodeAttResponse[entryWithAttJSON](t, env.req(t, "admin", http.MethodGet, "/api/v1/entries/"+leg.ID, "", ""))
	if len(afterRestore.Attachments) != 2 ||
		afterRestore.Attachments[0].ID != beforeRestore.Attachments[0].ID ||
		afterRestore.Attachments[1].ID != beforeRestore.Attachments[1].ID ||
		*afterRestore.Attachments[1].Caption != "keep me" ||
		afterRestore.Attachments[1].Kind != "other" {
		t.Fatalf("attachments mutated by restore: before=%+v after=%+v", beforeRestore.Attachments, afterRestore.Attachments)
	}

	// Legacy draft create with file -> replace with file -> remove_file=true -> delete draft with multiple attachments cleans all objects.
	objsBeforeDraft := len(env.objects.objects)
	dLeg := decodeAttResponse[draftWithAttJSON](t, env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts",
		map[string]string{"title": "legacy draft"}, "file", "d1.pdf", pdf))
	if dLeg.OriginalFilename == nil || *dLeg.OriginalFilename != "d1.pdf" || dLeg.AttachmentCount != 1 || !dLeg.HasReceipt {
		t.Fatalf("legacy draft create = %+v", dLeg)
	}
	if len(env.objects.objects) != objsBeforeDraft+1 {
		t.Fatalf("objects after legacy draft create = %d, want %d", len(env.objects.objects), objsBeforeDraft+1)
	}
	dRep := decodeAttResponse[draftWithAttJSON](t, env.uploadMultipart(t, "admin", http.MethodPut, "/api/v1/expenses/drafts/"+dLeg.ID,
		map[string]string{"title": "legacy draft replaced"}, "file", "d2.pdf", pdf2))
	if dRep.OriginalFilename == nil || *dRep.OriginalFilename != "d2.pdf" || dRep.AttachmentCount != 1 {
		t.Fatalf("legacy draft replace = %+v", dRep)
	}
	if len(env.objects.objects) != objsBeforeDraft+1 {
		t.Fatalf("objects after legacy draft replace = %d, want %d (old object deleted)", len(env.objects.objects), objsBeforeDraft+1)
	}
	dRem := decodeAttResponse[draftWithAttJSON](t, env.reqJSON(t, "admin", http.MethodPut, "/api/v1/expenses/drafts/"+dLeg.ID, map[string]any{"remove_file": true}))
	if dRem.OriginalFilename != nil || dRem.AttachmentCount != 0 || dRem.HasReceipt {
		t.Fatalf("legacy draft remove_file = %+v", dRem)
	}
	if len(env.objects.objects) != objsBeforeDraft {
		t.Fatalf("objects after remove_file = %d, want %d", len(env.objects.objects), objsBeforeDraft)
	}

	// Upload two attachments to the draft and delete the draft -> both objects cleaned up.
	for _, fname := range []string{"multi1.pdf", "multi2.pdf"} {
		r := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+dLeg.ID+"/attachments", nil, "file", fname, pdf)
		if r.StatusCode != http.StatusCreated {
			t.Fatalf("upload %s status=%d", fname, r.StatusCode)
		}
		_ = r.Body.Close()
	}
	if len(env.objects.objects) != objsBeforeDraft+2 {
		t.Fatalf("objects before deleteDraft = %d, want %d", len(env.objects.objects), objsBeforeDraft+2)
	}
	delD := env.req(t, "admin", http.MethodDelete, "/api/v1/expenses/drafts/"+dLeg.ID, "", "")
	_ = delD.Body.Close()
	if delD.StatusCode != http.StatusNoContent {
		t.Fatalf("deleteDraft status=%d, want 204", delD.StatusCode)
	}
	if len(env.objects.objects) != objsBeforeDraft {
		t.Fatalf("objects after deleteDraft = %d, want %d (all draft attachment objects deleted)", len(env.objects.objects), objsBeforeDraft)
	}
}

func TestChequeAttachmentKindsIntegration(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteStore := structure.NewPostgresStore(env.db)
	partyStore := parties.NewPostgresStore(env.db).WithSites(testStructureSiteReader{store: siteStore})
	supplier, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده چک", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create party: %v", err)
	}
	bank, err := env.store.InsertMoneyAccount(ctx, MoneyAccountInput{
		Kind: KindBankAccount, Label: "حساب چک تست", SiteID: &env.siteA, Currency: "IRR", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("create money account: %v", err)
	}

	chequeRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/cheques", map[string]any{
		"direction":          "issued",
		"sayad_id":           "1111000011110099",
		"serial":             "ATT-1231",
		"bank_code":          "SAMAN",
		"money_account_id":   bank.ID,
		"payee_party_id":     supplier.ID.String(),
		"amount_minor_units": 1000000,
		"issue_date":         "2026-12-01",
		"due_date":           "2026-12-10",
	})
	if chequeRes.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(chequeRes.Body)
		_ = chequeRes.Body.Close()
		t.Fatalf("create cheque status=%d body=%s", chequeRes.StatusCode, raw)
	}
	ch := decodeAttResponse[Cheque](t, chequeRes)

	specs := []struct {
		kind     string
		filename string
		caption  string
		data     []byte
	}{
		{AttachmentKindFrontPhoto, "front.png", "تصویر روی چک", receiptPNG(t)},
		{AttachmentKindBackPhoto, "back.jpg", "تصویر پشت چک", receiptPNG(t)},
		{AttachmentKindSayadScreenshot, "sayad.png", "اسکرین‌شات صیاد", receiptPNG(t)},
	}

	uploaded := make([]attJSON, 0, len(specs))
	for i, spec := range specs {
		res := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/cheques/"+ch.ID+"/attachments",
			map[string]string{
				"kind":     spec.kind,
				"caption":  spec.caption,
				"position": strconv.Itoa(i),
			}, "file", spec.filename, spec.data)
		if res.StatusCode != http.StatusCreated {
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			t.Fatalf("upload cheque attachment kind=%s status=%d body=%s", spec.kind, res.StatusCode, raw)
		}
		att := decodeAttResponse[attJSON](t, res)
		if att.OwnerType != AttachmentOwnerCheque || att.OwnerID != ch.ID || att.Kind != spec.kind {
			t.Fatalf("uploaded attachment = %+v, want owner=%s/%s kind=%s", att, AttachmentOwnerCheque, ch.ID, spec.kind)
		}
		uploaded = append(uploaded, att)

		dlRes := env.req(t, "admin", http.MethodGet, "/api/v1/cheques/"+ch.ID+"/attachments/"+att.ID+"/file", "", "")
		gotBytes, _ := io.ReadAll(dlRes.Body)
		_ = dlRes.Body.Close()
		normalized, err := normalizeFile(context.Background(), spec.filename, spec.data, defaultMaxUpload)
		if err != nil {
			t.Fatal(err)
		}
		if dlRes.StatusCode != http.StatusOK || !bytes.Equal(gotBytes, normalized.Contents) {
			t.Fatalf("download kind=%s status=%d bytesMatch=%t", spec.kind, dlRes.StatusCode, bytes.Equal(gotBytes, normalized.Contents))
		}
	}

	// Verify persisted kinds are returned when loading the cheque.
	getChequeRes := env.req(t, "admin", http.MethodGet, "/api/v1/cheques/"+ch.ID, "", "")
	if getChequeRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(getChequeRes.Body)
		_ = getChequeRes.Body.Close()
		t.Fatalf("GET cheque status=%d body=%s", getChequeRes.StatusCode, raw)
	}
	gotCheque := decodeAttResponse[Cheque](t, getChequeRes)
	if len(gotCheque.Attachments) != len(specs) {
		t.Fatalf("cheque attachments len = %d, want %d", len(gotCheque.Attachments), len(specs))
	}
	for i, spec := range specs {
		if gotCheque.Attachments[i].ID != uploaded[i].ID || gotCheque.Attachments[i].Kind != spec.kind {
			t.Fatalf("cheque attachment[%d] = (%s, %s), want (%s, %s)",
				i, gotCheque.Attachments[i].ID, gotCheque.Attachments[i].Kind, uploaded[i].ID, spec.kind)
		}
	}

	// PATCH kind across the new cheque attachment kinds succeeds in PostgreSQL.
	patchRes := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/cheques/"+ch.ID+"/attachments/"+uploaded[0].ID, map[string]any{
		"kind": AttachmentKindSayadScreenshot,
	})
	if patchRes.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchRes.Body)
		_ = patchRes.Body.Close()
		t.Fatalf("patch cheque attachment kind status=%d body=%s", patchRes.StatusCode, raw)
	}
	patched := decodeAttResponse[attJSON](t, patchRes)
	if patched.Kind != AttachmentKindSayadScreenshot {
		t.Fatalf("patched kind = %q, want %q", patched.Kind, AttachmentKindSayadScreenshot)
	}

	// Invalid kind on cheque POST and PATCH is still rejected.
	badPost := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/cheques/"+ch.ID+"/attachments",
		map[string]string{"kind": "invalid_kind"}, "file", "bad.png", specs[0].data)
	if code := revisionErrorCode(t, badPost); badPost.StatusCode != http.StatusBadRequest || code != "invalid_body" {
		t.Fatalf("cheque invalid kind upload = %d %q, want 400 invalid_body", badPost.StatusCode, code)
	}

	badPatch := env.reqJSON(t, "admin", http.MethodPatch, "/api/v1/cheques/"+ch.ID+"/attachments/"+uploaded[1].ID, map[string]any{
		"kind": "invalid_kind",
	})
	if code := revisionErrorCode(t, badPatch); badPatch.StatusCode != http.StatusBadRequest || code != "invalid_body" {
		t.Fatalf("cheque invalid kind patch = %d %q, want 400 invalid_body", badPatch.StatusCode, code)
	}

	// Entry attachments must still reject cheque-only kinds.
	entryRes := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/entries", map[string]any{
		"type":        "out",
		"category_id": "c1111111-1111-1111-1111-111111111111",
		"amount":      "1000",
		"title":       "Entry attachment kind check",
	})
	entry := decodeAttResponse[entryWithAttJSON](t, entryRes)
	for _, chequeOnlyKind := range []string{AttachmentKindFrontPhoto, AttachmentKindBackPhoto, AttachmentKindSayadScreenshot} {
		badEntryAtt := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/entries/"+entry.ID+"/attachments",
			map[string]string{"kind": chequeOnlyKind}, "file", "photo.png", specs[0].data)
		if code := revisionErrorCode(t, badEntryAtt); badEntryAtt.StatusCode != http.StatusBadRequest || code != "invalid_body" {
			t.Fatalf("entry upload kind=%s = %d %q, want 400 invalid_body", chequeOnlyKind, badEntryAtt.StatusCode, code)
		}
	}
}
