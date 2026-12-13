package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func wizardFixture() *WizardState {
	return &WizardState{Version: 1, EntryType: EntryTypeOut, Step: 2,
		Form:     WizardForm{Amount: "12000", CategoryID: "c1111111-1111-1111-1111-111111111111", Title: "Saved wizard", PurchaseAt: time.Now().UTC().Format(time.RFC3339), PaymentMethod: "cash"},
		Defaults: WizardDefaults{Kind: AttachmentKindReceipt}, Attachments: []WizardAttachmentState{}, ItemLines: []WizardLine{}, Installments: []WizardInstallment{}}
}
func wizardRequireStatus(t *testing.T, res *http.Response, want int) {
	t.Helper()
	if res.StatusCode != want {
		raw, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		t.Fatalf("status=%d want=%d body=%s", res.StatusCode, want, raw)
	}
}
func createWizardTest(t *testing.T, env *attachmentTestEnv, who string, state *WizardState) ExpenseDraft {
	t.Helper()
	res := env.reqJSON(t, who, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{"draft_id": uuid.NewString(), "wizard_state": state})
	wizardRequireStatus(t, res, http.StatusCreated)
	return decodeAttResponse[ExpenseDraft](t, res)
}
func TestWizardDraftPersistenceReplayAndPosting(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	state := wizardFixture()
	attachmentID := uuid.NewString()
	state.Attachments = []WizardAttachmentState{{ID: attachmentID}}
	state.Defaults.Caption = "Saved caption"
	draftID := uuid.NewString()
	create := map[string]any{"draft_id": draftID, "wizard_state": state}
	for i := 0; i < 2; i++ {
		res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", create)
		wizardRequireStatus(t, res, 201)
		draft := decodeAttResponse[ExpenseDraft](t, res)
		if draft.ID != draftID || draft.DraftRevision != 1 || draft.WizardState.Form.Title != state.Form.Title {
			t.Fatalf("draft not preserved: %+v", draft)
		}
	}
	changed := wizardFixture()
	changed.Form.Title = "different"
	res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{"draft_id": draftID, "wizard_state": changed})
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
	res = env.reqJSON(t, "cashier1", http.MethodGet, "/api/v1/expenses/drafts/"+draftID, nil)
	wizardRequireStatus(t, res, 404)
	_ = res.Body.Close()
	upload := map[string]string{"attachment_id": attachmentID, "operation_id": uuid.NewString(), "expected_revision": "1", "caption": state.Defaults.Caption}
	for i := 0; i < 2; i++ {
		res = env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/attachments", upload, "file", "receipt.pdf", []byte("%PDF-1.7\nreceipt"))
		wizardRequireStatus(t, res, 201)
		att := decodeAttResponse[Attachment](t, res)
		if att.ID != attachmentID || att.DraftRevision != 2 {
			t.Fatalf("upload replay: %+v", att)
		}
	}
	if len(env.objects.objects) != 1 {
		t.Fatalf("objects=%d want=1", len(env.objects.objects))
	}
	res = env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/attachments", upload, "file", "receipt.pdf", []byte("%PDF-1.7\nchanged"))
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
	update := map[string]any{"expected_revision": 2, "operation_id": uuid.NewString(), "wizard_state": state}
	for i := 0; i < 2; i++ {
		res = env.reqJSON(t, "admin", http.MethodPut, "/api/v1/expenses/drafts/"+draftID, update)
		wizardRequireStatus(t, res, 200)
		d := decodeAttResponse[ExpenseDraft](t, res)
		if d.DraftRevision != 3 {
			t.Fatalf("revision=%d", d.DraftRevision)
		}
	}
	res = env.reqJSON(t, "admin", http.MethodPut, "/api/v1/expenses/drafts/"+draftID, map[string]any{"expected_revision": 2, "operation_id": uuid.NewString(), "wizard_state": state})
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
	post := map[string]any{"expected_revision": 3, "posting_key": uuid.NewString(), "attachment_ids": []string{attachmentID}}
	for i := 0; i < 2; i++ {
		res = env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", post)
		wizardRequireStatus(t, res, 200)
		entry := decodeAttResponse[Entry](t, res)
		if entry.ID != draftID || len(entry.Attachments) != 1 || entry.Attachments[0].ID != attachmentID {
			t.Fatalf("post changed identity: %+v", entry)
		}
	}
	post["attachment_ids"] = []string{}
	res = env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draftID+"/post", post)
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
	var count int
	if err := env.db.QueryRow(`SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2`, testutil.OrgID, draftID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("revisions=%d want=1", count)
	}
}
func TestWizardConcurrentSaveAndDiscard(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	state := wizardFixture()
	draft := createWizardTest(t, env, "admin", state)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	op := uuid.New()
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rev, err := env.store.mutateWizard(ctx, uuid.MustParse(draft.ID), "att-admin", 1, op, "save", "same", func(context.Context, *sql.Tx, *sqlcgen.Queries, wizardRecord) error { return nil })
			if err != nil {
				failures <- err
			} else if rev != 2 {
				failures <- fmt.Errorf("revision=%d", rev)
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	operation := uuid.NewString()
	path := "/api/v1/expenses/drafts/" + draft.ID + "?expected_revision=2&operation_id=" + operation
	for i := 0; i < 2; i++ {
		res := env.reqJSON(t, "admin", http.MethodDelete, path, nil)
		wizardRequireStatus(t, res, 204)
		_ = res.Body.Close()
	}
	res := env.reqJSON(t, "admin", http.MethodGet, "/api/v1/expenses/drafts/"+draft.ID, nil)
	wizardRequireStatus(t, res, 404)
	_ = res.Body.Close()
	res = env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", map[string]any{"expected_revision": 3, "posting_key": uuid.NewString(), "attachment_ids": []string{}})
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
	res = env.reqJSON(t, "admin", http.MethodGet, "/api/v1/expenses/drafts?wizard=true", nil)
	wizardRequireStatus(t, res, 200)
	page := decodeAttResponse[struct {
		Items []ExpenseDraft `json:"items"`
	}](t, res)
	if len(page.Items) != 0 {
		t.Fatal("discarded draft remained visible")
	}
}
func TestWizardAttachmentManifestAndTombstone(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	state := wizardFixture()
	id := uuid.NewString()
	state.Attachments = []WizardAttachmentState{{ID: id}}
	draft := createWizardTest(t, env, "admin", state)
	path := "/api/v1/expenses/drafts/" + draft.ID
	res := env.reqJSON(t, "admin", http.MethodPost, path+"/post", map[string]any{"expected_revision": 1, "posting_key": uuid.NewString(), "attachment_ids": []string{id}})
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
	fields := map[string]string{"attachment_id": id, "operation_id": uuid.NewString(), "expected_revision": "1"}
	res = env.uploadMultipart(t, "admin", http.MethodPost, path+"/attachments", fields, "file", "proof.pdf", []byte("%PDF-1.7\nproof"))
	wizardRequireStatus(t, res, 201)
	att := decodeAttResponse[Attachment](t, res)
	removal := path + "/attachments/" + id + "?expected_revision=" + strconv.FormatInt(att.DraftRevision, 10) + "&operation_id=" + uuid.NewString()
	for i := 0; i < 2; i++ {
		res = env.reqJSON(t, "admin", http.MethodDelete, removal, nil)
		wizardRequireStatus(t, res, 200)
		_ = res.Body.Close()
	}
	fields["operation_id"] = uuid.NewString()
	fields["expected_revision"] = "3"
	res = env.uploadMultipart(t, "admin", http.MethodPost, path+"/attachments", fields, "file", "proof.pdf", []byte("%PDF-1.7\nproof"))
	wizardRequireStatus(t, res, 409)
	_ = res.Body.Close()
}

func TestWizardPaymentInstallmentsAndReceiveReplay(t *testing.T) {
	f := newAcctScopeFixture(t)
	store := newTestExpenseStore(f.db)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if _, err := store.SaveFieldConfig(ctx, OrgFieldConfig{ExpenseLinesEnabled: true}); err != nil {
		t.Fatal(err)
	}
	state := wizardFixture()
	state.Form.CategoryID = f.category
	state.Form.AccountID = f.accOrg
	state.Form.PaidAmount = "4000"
	state.Form.PaidAt = state.Form.PurchaseAt
	state.InstallmentsEnabled = true
	state.Installments = []WizardInstallment{{ID: "first", DueOn: "2027-01-01", Amount: "6000"}, {ID: "second", DueOn: "2027-02-01", Amount: "6000"}}
	state.ItemLines = []WizardLine{{ID: "line", ItemID: uuid.NewString(), Description: "stock", Quantity: "2", UnitPrice: "6000", ReceiveAllocations: []WizardReceiveAllocation{{ID: "one", LocationID: uuid.NewString(), Quantity: "1"}, {ID: "two", LocationID: uuid.NewString(), Quantity: "1"}}}}
	id := uuid.NewString()
	status, raw := f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts", map[string]any{"draft_id": id, "wizard_state": state})
	if status != 201 {
		t.Fatalf("create=%d %s", status, raw)
	}
	request := map[string]any{"expected_revision": 1, "posting_key": uuid.NewString(), "attachment_ids": []string{}}
	for i := 0; i < 2; i++ {
		status, raw = f.do(acctScopeOrgWriter, http.MethodPost, "/api/v1/expenses/drafts/"+id+"/post", request)
		if status != 200 {
			t.Fatalf("post=%d %s", status, raw)
		}
		var entry Entry
		if err := json.Unmarshal(raw, &entry); err != nil {
			t.Fatal(err)
		}
		if entry.ID != id || len(entry.Payments) != 1 || len(entry.Installments) != 2 || len(entry.Lines) != 1 || len(entry.Lines[0].ReceiveAllocations) != 2 {
			t.Fatalf("financial effects changed: %s", raw)
		}
	}
	for _, check := range []struct {
		query string
		want  int
	}{
		{`SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1 AND expense_id=$2`, 1},
		{`SELECT count(*) FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2`, 2},
		{`SELECT count(*) FROM public.outbox_events WHERE envelope->'payload'->>'expense_id'=$2 AND subject='finance.purchase.posted' AND envelope->'metadata'->>'org_id'=$1::text`, 1},
	} {
		var count int
		if err := f.db.QueryRow(check.query, testutil.OrgID, id).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != check.want {
			t.Fatalf("count=%d want=%d query=%s", count, check.want, check.query)
		}
	}
}
func TestWizardTransferOnlyScopeAndAttachments(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if _, err := env.db.Exec(`DELETE FROM identity.role_permissions WHERE org_id=$1 AND role_key='cashier'`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.db.Exec(`INSERT INTO identity.role_permissions(org_id,role_key,permission) VALUES($1,'cashier','finance.transfers.record')`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	siteStore := structure.NewPostgresStore(env.db)
	siteB, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{Name: "Other site", Type: structure.SiteBranch})
	if err != nil {
		t.Fatal(err)
	}
	from := insertAcctScopeAccount(t, env.store, ctx, &env.siteA, "Source")
	to := insertAcctScopeAccount(t, env.store, ctx, &env.siteA, "Destination")
	outside := insertAcctScopeAccount(t, env.store, ctx, &siteB.ID, "Outside")
	state := wizardFixture()
	state.EntryType = EntryTypeTransfer
	state.Form.CategoryID = ""
	state.Form.AccountID = from
	state.Form.ToMoneyAccountID = to
	draft := createWizardTest(t, env, "cashier1", state)
	path := "/api/v1/expenses/drafts/" + draft.ID
	res := env.reqJSON(t, "cashier1", http.MethodGet, path, nil)
	wizardRequireStatus(t, res, 200)
	_ = res.Body.Close()
	res = env.reqJSON(t, "cashier2", http.MethodGet, path, nil)
	wizardRequireStatus(t, res, 404)
	_ = res.Body.Close()
	bad := *state
	bad.Form.ToMoneyAccountID = outside
	res = env.reqJSON(t, "cashier1", http.MethodPut, path, map[string]any{"expected_revision": 1, "operation_id": uuid.NewString(), "wizard_state": bad})
	wizardRequireStatus(t, res, 403)
	_ = res.Body.Close()
	res = env.reqJSON(t, "cashier1", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{"draft_id": uuid.NewString(), "wizard_state": wizardFixture()})
	wizardRequireStatus(t, res, 403)
	_ = res.Body.Close()
	id := uuid.NewString()
	state.Attachments = []WizardAttachmentState{{ID: id}}
	res = env.reqJSON(t, "cashier1", http.MethodPut, path, map[string]any{"expected_revision": 1, "operation_id": uuid.NewString(), "wizard_state": state})
	wizardRequireStatus(t, res, 200)
	_ = res.Body.Close()
	res = env.uploadMultipart(t, "cashier1", http.MethodPost, path+"/attachments", map[string]string{"attachment_id": id, "operation_id": uuid.NewString(), "expected_revision": "2"}, "file", "transfer.pdf", []byte("%PDF-1.7\ntransfer"))
	wizardRequireStatus(t, res, 201)
	_ = res.Body.Close()
	request := map[string]any{"expected_revision": 3, "posting_key": uuid.NewString(), "attachment_ids": []string{id}}
	for i := 0; i < 2; i++ {
		res = env.reqJSON(t, "cashier1", http.MethodPost, path+"/post", request)
		wizardRequireStatus(t, res, 200)
		posted := decodeAttResponse[Entry](t, res)
		if posted.ID != draft.ID || posted.Type != EntryTypeTransfer {
			t.Fatalf("invalid transfer %+v", posted)
		}
	}
	res = env.reqJSON(t, "cashier1", http.MethodGet, "/api/v1/entries/"+draft.ID+"/attachments/"+id+"/file", nil)
	wizardRequireStatus(t, res, 200)
	_ = res.Body.Close()
}
