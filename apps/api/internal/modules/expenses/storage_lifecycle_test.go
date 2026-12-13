package expenses

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/receiptimage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func receiptPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 60, B: 20, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestFinanceNormalizationChecksIncomingChecksum(t *testing.T) {
	env := newAttachmentTestEnvWithLifecycle(t, nil, true)
	created := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]any{"title": "image"})
	if created.StatusCode != http.StatusCreated {
		t.Fatal(created.StatusCode)
	}
	draft := decodeAttResponse[draftWithAttJSON](t, created)
	raw := receiptPNG(t)
	res := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/attachments", map[string]string{"sha256": sha256Hex(raw)}, "file", "camera.png", raw)
	if res.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		t.Fatalf("upload=%d %s", res.StatusCode, b)
	}
	att := decodeAttResponse[attJSON](t, res)
	normalized, err := receiptimage.Normalize(context.Background(), "camera.png", raw, defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	if att.OriginalFilename != "camera.jpg" || att.MediaType != "image/jpeg" || att.SizeBytes != int64(len(normalized.Contents)) || att.SHA256 == nil || *att.SHA256 != normalized.SHA256 {
		t.Fatalf("stored metadata=%+v", att)
	}
	res = env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/attachments", map[string]string{"sha256": strings.Repeat("0", 64)}, "file", "camera.png", raw)
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid checksum status=%d", res.StatusCode)
	}
}

func TestFinanceLifecycleRetainsAndRetiresDraftObjects(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	lifecycle := storageobjects.New(env.db, env.objects, nil)
	tx, err := database.BeginTx(ctx, env.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := lifecycle.InitializeTx(ctx, tx, 1); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	env.store.WithObjectLifecycle(lifecycle)
	title := "draft"
	id := uuid.New()
	if err := env.store.InsertDraft(ctx, DraftInsert{ID: id.String(), Title: &title, UploaderSubject: "test"}); err != nil {
		t.Fatal(err)
	}
	ticket, output, err := uploadManaged(ctx, lifecycle, "proof.pdf", []byte("%PDF-1.7\ndata"), defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	checksum := output.SHA256
	att, err := env.store.AddAttachment(ctx, AttachmentInsert{ID: uuid.New(), OwnerType: AttachmentOwnerEntry, OwnerID: id, Kind: AttachmentKindReceipt, ObjectKey: ticket.ObjectKey, OriginalFilename: output.Filename, MediaType: output.MediaType, SizeBytes: int64(len(output.Contents)), SHA256: &checksum, CreatedBySubject: "test"}, true)
	if err != nil {
		t.Fatal(err)
	}
	assertUsage := func(want int64) {
		t.Helper()
		got, err := storageobjects.Usage(ctx, env.db, testOrgID())
		if err != nil || got != want {
			t.Fatalf("usage=%d %v want=%d", got, err, want)
		}
	}
	assertUsage(int64(len(output.Contents)))
	if _, err := env.store.RemoveAttachment(ctx, AttachmentOwnerEntry, id, uuid.MustParse(att.ID), "test", true); err != nil {
		t.Fatal(err)
	}
	assertUsage(int64(len(output.Contents)))
	if len(env.objects.objects) != 1 {
		t.Fatal("draft deletion removed provider bytes before worker acknowledgement")
	}
	if n, err := lifecycle.ProcessDeletes(ctx, 10); err != nil || n != 1 {
		t.Fatalf("deletes=%d %v", n, err)
	}
	assertUsage(0)
}

func testOrgID() uuid.UUID { return testutil.OrgID }

func requireFinanceStatus(t *testing.T, res *http.Response, want int) {
	t.Helper()
	if res.StatusCode != want {
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		t.Fatalf("status=%d want=%d body=%s", res.StatusCode, want, body)
	}
}

func TestFinanceInitialUploadMetadata(t *testing.T) {
	for _, path := range []string{"/api/v1/entries", "/api/v1/expenses"} {
		for _, pdf := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/pdf=%t", path, pdf), func(t *testing.T) {
				env := newAttachmentTestEnvWithLifecycle(t, nil, true)
				ctx := tenancy.WithOrg(context.Background(), testOrgID())
				filename, raw := "camera.png", receiptPNG(t)
				if pdf {
					filename, raw = "evidence.pdf", []byte("%PDF-1.7\noriginal evidence\n")
				}
				out, err := receiptimage.Normalize(ctx, filename, raw, defaultMaxUpload)
				if err != nil {
					t.Fatal(err)
				}
				fields := map[string]string{"type": "out", "category_id": "c1111111-1111-1111-1111-111111111111", "amount": "12000", "sha256": sha256Hex(raw), "idempotency_key": "initial-upload"}
				res := env.uploadMultipart(t, "admin", http.MethodPost, path, fields, "file", filename, raw)
				requireFinanceStatus(t, res, http.StatusCreated)
				created := decodeAttResponse[struct {
					ID string `json:"id"`
				}](t, res)
				atts, err := loadOwnerAttachments(ctx, env.db, testOrgID(), created.ID)
				if err != nil || len(atts) != 1 {
					t.Fatalf("attachments=%+v err=%v", atts, err)
				}
				att := atts[0]
				if att.OriginalFilename != out.Filename || att.MediaType != out.MediaType || att.SizeBytes != int64(len(out.Contents)) || att.SHA256 == nil || *att.SHA256 != out.SHA256 {
					t.Fatalf("attachment=%+v normalized=%+v", att, out)
				}
				if !bytes.Equal(env.objects.objects[att.ObjectKey], out.Contents) || (pdf && !bytes.Equal(out.Contents, raw)) {
					t.Fatal("stored bytes differ")
				}
				obj, err := env.store.lifecycle.Lookup(ctx, att.ObjectKey)
				if err != nil || !obj.Retained || obj.Ticket.Upload.ResourceID != att.ID {
					t.Fatalf("registry=%+v err=%v attachment=%s", obj, err, att.ID)
				}
				wantFingerprint := sha256Hex([]byte(filename + "\x00" + http.DetectContentType(raw) + "\x00" + sha256Hex(raw)))
				if path == "/api/v1/expenses" {
					_, requestHash, _, err := env.store.ExpenseByCreationKey(ctx, "initial-upload")
					if err != nil {
						t.Fatal(err)
					}
					wantFingerprint = sha256Hex([]byte(wantFingerprint + "\x00" + requestHash))
				}
				if obj.Ticket.Upload.InputFingerprint != wantFingerprint {
					t.Fatalf("fingerprint=%s want=%s", obj.Ticket.Upload.InputFingerprint, wantFingerprint)
				}
				if path == "/api/v1/expenses" {
					replay := env.uploadMultipart(t, "admin", http.MethodPost, path, fields, "file", filename, raw)
					requireFinanceStatus(t, replay, http.StatusCreated)
					replayed := decodeAttResponse[struct {
						ID string `json:"id"`
					}](t, replay)
					if replayed.ID != created.ID || len(env.objects.objects) != 1 {
						t.Fatal("replay created another expense or object")
					}
				}
			})
		}
	}
}

func TestFinanceAttachmentLookupUsesSingleConnection(t *testing.T) {
	env := newAttachmentTestEnv(t, nil)
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	lifecycle := initializeFinanceLifecycle(t, env)
	id := uuid.New()
	if err := env.store.InsertDraft(ctx, DraftInsert{ID: id.String(), UploaderSubject: "test"}); err != nil {
		t.Fatal(err)
	}
	ticket, out, err := uploadManaged(ctx, lifecycle, "proof.pdf", []byte("%PDF-1.7\nproof"), defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	env.db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	att, err := env.store.AddAttachment(ctx, AttachmentInsert{ID: uuid.New(), OwnerType: AttachmentOwnerEntry, OwnerID: id, Kind: AttachmentKindReceipt, ObjectKey: ticket.ObjectKey, OriginalFilename: out.Filename, MediaType: out.MediaType, SizeBytes: int64(len(out.Contents)), SHA256: &out.SHA256, CreatedBySubject: "test"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if att.ID != ticket.Upload.ResourceID {
		t.Fatalf("attachment=%s registry=%s", att.ID, ticket.Upload.ResourceID)
	}
}

func initializeFinanceLifecycle(t *testing.T, env *attachmentTestEnv) *storageobjects.Service {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	lifecycle := storageobjects.New(env.db, env.objects, nil)
	tx, err := database.BeginTx(ctx, env.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := lifecycle.InitializeTx(ctx, tx, 1); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	env.store.WithObjectLifecycle(lifecycle)
	return lifecycle
}

func TestFinanceDraftPostRetainsEvidenceWithoutCharge(t *testing.T) {
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	raw := receiptPNG(t)
	out, err := receiptimage.Normalize(ctx, "camera.png", raw, defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	limit := int64(len(out.Contents))
	env := newAttachmentTestEnvWithLifecycle(t, &limit, true)
	res := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", map[string]string{"title": "draft evidence", "category_id": "c1111111-1111-1111-1111-111111111111", "amount": "12000"}, "file", "camera.png", raw)
	requireFinanceStatus(t, res, http.StatusCreated)
	draft := decodeAttResponse[draftWithAttJSON](t, res)
	if len(draft.Attachments) != 1 {
		t.Fatalf("attachments=%+v", draft.Attachments)
	}
	before, err := storageobjects.Usage(ctx, env.db, testOrgID())
	if err != nil || before != draft.Attachments[0].SizeBytes {
		t.Fatalf("usage=%d err=%v", before, err)
	}
	post := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/post", nil)
	requireFinanceStatus(t, post, http.StatusOK)
	_ = post.Body.Close()
	after, err := storageobjects.Usage(ctx, env.db, testOrgID())
	if err != nil || after != before {
		t.Fatalf("post usage=%d want=%d err=%v", after, before, err)
	}
	removed := env.req(t, "admin", http.MethodDelete, "/api/v1/entries/"+draft.ID+"/attachments/"+draft.Attachments[0].ID, "", "")
	requireFinanceStatus(t, removed, http.StatusNoContent)
	_ = removed.Body.Close()
	lifecycle := env.store.lifecycle.(*storageobjects.Service)
	if n, err := lifecycle.ProcessDeletes(ctx, 10); err != nil || n != 0 {
		t.Fatalf("posted evidence deletions=%d err=%v", n, err)
	}
	atts, err := loadOwnerAttachments(ctx, env.db, testOrgID(), draft.ID)
	if err != nil || len(atts) != 0 {
		t.Fatalf("active attachments=%+v err=%v", atts, err)
	}
	objects, err := lifecycle.ListObjects(ctx, uuid.Nil, 10)
	if err != nil || len(objects) != 1 || !objects[0].Retained || objects[0].Ticket.State != "retained" || len(env.objects.objects) != 1 {
		t.Fatalf("retained objects=%+v err=%v", objects, err)
	}
	after, err = storageobjects.Usage(ctx, env.db, testOrgID())
	if err != nil || after != before {
		t.Fatalf("removed evidence usage=%d want=%d err=%v", after, before, err)
	}
}

func TestFinanceDraftReplacementAndDeletionRetireObjects(t *testing.T) {
	for _, action := range []string{"replace", "remove", "delete"} {
		t.Run(action, func(t *testing.T) {
			env := newAttachmentTestEnvWithLifecycle(t, nil, true)
			ctx := tenancy.WithOrg(context.Background(), testOrgID())
			pdf := []byte("%PDF-1.7\ndraft evidence")
			res := env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", nil, "file", "first.pdf", pdf)
			requireFinanceStatus(t, res, http.StatusCreated)
			draft := decodeAttResponse[draftWithAttJSON](t, res)
			path := "/api/v1/expenses/drafts/" + draft.ID
			var changed *http.Response
			switch action {
			case "replace":
				changed = env.uploadMultipart(t, "admin", http.MethodPut, path, nil, "file", "second.pdf", pdf)
			case "remove":
				changed = env.reqJSON(t, "admin", http.MethodPut, path, map[string]any{"remove_file": true})
			case "delete":
				changed = env.req(t, "admin", http.MethodDelete, path, "", "")
			}
			wantStatus := http.StatusOK
			if action == "delete" {
				wantStatus = http.StatusNoContent
			}
			requireFinanceStatus(t, changed, wantStatus)
			_ = changed.Body.Close()
			lifecycle := env.store.lifecycle.(*storageobjects.Service)
			if n, err := lifecycle.ProcessDeletes(ctx, 10); err != nil || n != 1 {
				t.Fatalf("deletions=%d err=%v", n, err)
			}
			wantUsage := int64(0)
			if action == "replace" {
				wantUsage = int64(len(pdf))
			}
			usage, err := storageobjects.Usage(ctx, env.db, testOrgID())
			if err != nil || usage != wantUsage {
				t.Fatalf("usage=%d want=%d err=%v", usage, wantUsage, err)
			}
		})
	}
}

func TestFinanceManagedUploadFailureReturnsUnavailable(t *testing.T) {
	for _, path := range []string{"/api/v1/entries", "/api/v1/expenses", "/api/v1/expenses/drafts"} {
		t.Run(path, func(t *testing.T) {
			env := newAttachmentTestEnvWithLifecycle(t, nil, true)
			env.objects.failPut = true
			res := env.uploadMultipart(t, "admin", http.MethodPost, path, map[string]string{"type": "out", "category_id": "c1111111-1111-1111-1111-111111111111", "amount": "12000"}, "file", "proof.pdf", []byte("%PDF-1.7\nproof"))
			requireFinanceStatus(t, res, http.StatusServiceUnavailable)
			_ = res.Body.Close()
			ctx := tenancy.WithOrg(context.Background(), testOrgID())
			objects, err := env.store.lifecycle.(*storageobjects.Service).ListObjects(ctx, uuid.Nil, 10)
			if err != nil || len(objects) != 1 || objects[0].Ticket.State != "quarantined" {
				t.Fatalf("objects=%+v err=%v", objects, err)
			}
		})
	}
}

type financeBlockedObjects struct {
	*memoryObjectStore
	entered chan struct{}
	release chan struct{}
	puts    int
}

func (s *financeBlockedObjects) Put(ctx context.Context, key string, body io.Reader, size int64, mediaType string) error {
	s.puts++
	close(s.entered)
	select {
	case <-s.release:
		return s.memoryObjectStore.Put(ctx, key, body, size, mediaType)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestFinanceConcurrentStableUploadCreatesOneObject(t *testing.T) {
	env := newAttachmentTestEnvWithLifecycle(t, nil, true)
	objects := &financeBlockedObjects{memoryObjectStore: env.objects, entered: make(chan struct{}), release: make(chan struct{})}
	lifecycle := storageobjects.New(env.db, objects, nil)
	ctx, cancel := context.WithTimeout(tenancy.WithOrg(context.Background(), testOrgID()), 10*time.Second)
	defer cancel()
	ctx = withFinanceUploadIdentity(ctx, "finance:concurrent-test", uuid.New(), "same request")
	data := []byte("%PDF-1.7\nconcurrent evidence")
	type result struct {
		ticket storageobjects.Ticket
		err    error
	}
	done := make(chan result, 1)
	go func() {
		ticket, _, err := uploadManaged(ctx, lifecycle, "proof.pdf", data, defaultMaxUpload)
		done <- result{ticket, err}
	}()
	select {
	case <-objects.entered:
	case <-ctx.Done():
		t.Fatal("first upload did not enter provider")
	}
	_, _, err := uploadManaged(ctx, lifecycle, "proof.pdf", data, defaultMaxUpload)
	var failure *apierr.Failure
	if !errors.As(err, &failure) || failure.Status != http.StatusServiceUnavailable {
		close(objects.release)
		<-done
		t.Fatalf("concurrent retry error=%v", err)
	}
	close(objects.release)
	first := <-done
	if first.err != nil {
		t.Fatal(first.err)
	}
	replayed, _, err := uploadManaged(ctx, lifecycle, "proof.pdf", data, defaultMaxUpload)
	if err != nil || replayed.ObjectKey != first.ticket.ObjectKey || objects.puts != 1 || len(env.objects.objects) != 1 {
		t.Fatalf("retry=%+v err=%v puts=%d", replayed, err, objects.puts)
	}
	// A second request cannot abandon the successful request's object.
	abandonManaged(ctx, lifecycle, replayed)
	state, err := lifecycle.Lookup(ctx, first.ticket.ObjectKey)
	if err != nil || state.Ticket.State != "uploaded" {
		t.Fatalf("replay cleanup state=%+v err=%v", state, err)
	}
}

func TestFinanceReplayPrecedesChangedNormalizationPolicy(t *testing.T) {
	env := newAttachmentTestEnvWithLifecycle(t, nil, true)
	res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", nil)
	requireFinanceStatus(t, res, http.StatusCreated)
	draft := decodeAttResponse[draftWithAttJSON](t, res)
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	id, operation := uuid.New(), uuid.NewString()
	scopedOperation := "finance:attachment:" + sha256Hex([]byte("entry:"+draft.ID+":att-admin:"+operation))
	fingerprint := sha256Hex([]byte(id.String() + "\x00receipt\x00\x000"))
	ctx = withFinanceUploadIdentity(ctx, scopedOperation, id, fingerprint)
	// Simulate a source accepted by an older policy but refused by this policy.
	raw := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 2}
	if _, err := receiptimage.Normalize(ctx, "camera.jpg", raw, defaultMaxUpload); err == nil {
		t.Fatal("source must fail the current normalization policy")
	}
	ctx = context.WithValue(ctx, rawFileContextKey{}, rawFileIdentity{"camera.jpg", "image/jpeg", sha256Hex(raw)})
	original, err := receiptimage.Normalize(ctx, "camera.png", receiptPNG(t), defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	ticket, out, err := uploadManaged(ctx, env.store.lifecycle, "camera.jpg", original.Contents, defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	_, err = env.store.AddAttachment(ctx, AttachmentInsert{ID: id, OwnerType: AttachmentOwnerEntry, OwnerID: uuid.MustParse(draft.ID), Kind: AttachmentKindReceipt, ObjectKey: ticket.ObjectKey, OriginalFilename: out.Filename, MediaType: out.MediaType, SizeBytes: ticket.Upload.SizeBytes, SHA256: &out.SHA256, CreatedBySubject: "att-admin"}, true)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{"operation_id": operation, "attachment_id": id.String()}
	res = env.uploadMultipart(t, "admin", http.MethodPost, "/api/v1/expenses/drafts/"+draft.ID+"/attachments", fields, "file", "camera.jpg", raw)
	requireFinanceStatus(t, res, http.StatusCreated)
	replayed := decodeAttResponse[attJSON](t, res)
	if replayed.ID != id.String() || replayed.SizeBytes != ticket.Upload.SizeBytes || replayed.SHA256 == nil || *replayed.SHA256 != out.SHA256 || len(env.objects.objects) != 1 {
		t.Fatalf("stored replay changed: %+v", replayed)
	}
}

func TestFinanceReservedReplayRejectsChangedStoredBytes(t *testing.T) {
	env := newAttachmentTestEnvWithLifecycle(t, nil, true)
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	id := uuid.New()
	ctx = withFinanceUploadIdentity(ctx, "finance:reserved-policy-test", id, "metadata")
	raw := rawFileIdentity{"camera.png", "image/png", sha256Hex([]byte("raw source"))}
	ctx = context.WithValue(ctx, rawFileContextKey{}, raw)
	fingerprint := sha256Hex([]byte(sha256Hex([]byte(raw.filename+"\x00"+raw.mediaType+"\x00"+raw.checksum)) + "\x00metadata"))
	_, err := env.store.lifecycle.Reserve(ctx, storageobjects.Upload{OperationID: "finance:reserved-policy-test", InputFingerprint: fingerprint, SourceModule: "expenses", ResourceType: "attachment", ResourceID: id.String(), Filename: "camera.jpg", MediaType: "image/jpeg", SizeBytes: 4, SHA256: sha256Hex([]byte("old!")), NormalizerVersion: "receipt-old"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = uploadManaged(ctx, env.store.lifecycle, "camera.jpg", []byte("new output"), defaultMaxUpload)
	var failure *apierr.Failure
	if !errors.As(err, &failure) || failure.Status != http.StatusConflict || len(env.objects.objects) != 0 {
		t.Fatalf("reserved replay wrote changed bytes: err=%v objects=%d", err, len(env.objects.objects))
	}
}

func TestFinanceManagedReplayPreservesStoredMetadata(t *testing.T) {
	env := newAttachmentTestEnvWithLifecycle(t, nil, true)
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	ctx = context.WithValue(ctx, rawFileContextKey{}, rawFileIdentity{"camera.png", "image/png", sha256Hex([]byte("original image"))})
	ctx = withFinanceUploadIdentity(ctx, "finance:test-replay", uuid.New(), "metadata")
	first, _, err := uploadManaged(ctx, env.store.lifecycle, "camera.jpg", []byte("stored normalization v1"), defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	second, output, err := uploadManaged(ctx, env.store.lifecycle, "changed-name.jpg", []byte("normalization v2 has different bytes"), defaultMaxUpload)
	if err != nil {
		t.Fatal(err)
	}
	if first.ObjectKey != second.ObjectKey || second.Created || first.Upload != second.Upload || output.Filename != first.Upload.Filename || output.SHA256 != first.Upload.SHA256 {
		t.Fatalf("replay metadata changed: first=%+v second=%+v output=%+v", first, second, output)
	}
	if len(env.objects.objects) != 1 || !bytes.Equal(env.objects.objects[first.ObjectKey], []byte("stored normalization v1")) {
		t.Fatal("replay changed provider bytes")
	}
	changed := context.WithValue(ctx, rawFileContextKey{}, rawFileIdentity{"camera.png", "image/png", sha256Hex([]byte("changed original"))})
	_, _, err = uploadManaged(changed, env.store.lifecycle, "camera.jpg", []byte("stored normalization v1"), defaultMaxUpload)
	var failure *apierr.Failure
	if !errors.As(err, &failure) || failure.Status != http.StatusConflict {
		t.Fatalf("changed input error=%v", err)
	}
}

type financeFailMetadataOnce struct {
	Store
	fail bool
}

func (s *financeFailMetadataOnce) InsertExpense(ctx context.Context, in ExpenseInsert) error {
	if s.fail {
		s.fail = false
		return errors.New("injected metadata failure")
	}
	return s.Store.InsertExpense(ctx, in)
}

func TestFinanceLegacyCreateRecoversUploadedObject(t *testing.T) {
	data := []byte("%PDF-1.7\noriginal evidence")
	limit := int64(len(data))
	env := newAttachmentTestEnvWithLifecycle(t, &limit, true)
	store := &financeFailMetadataOnce{Store: env.store, fail: true}
	app := NewExpenseCreationApplication(store, env.objects).WithObjectLifecycle(env.store.lifecycle)
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	input := CreateExpenseInput{CategoryID: "c1111111-1111-1111-1111-111111111111", EnteredAmount: "12000", AmountMinorUnits: "120000", PurchaseAt: time.Now().UTC(), UploaderSubject: "att-admin", OriginalFilename: "proof.pdf", MediaType: "application/pdf", Contents: data, RawContents: data, RawFilename: "proof.pdf", RawMediaType: "application/pdf", IdempotencyKey: "metadata-recovery"}
	if _, err := app.Create(ctx, input); err == nil {
		t.Fatal("metadata failure succeeded")
	}
	lifecycle := env.store.lifecycle.(*storageobjects.Service)
	pending, err := lifecycle.ListObjects(ctx, uuid.Nil, 10)
	if err != nil || len(pending) != 1 || pending[0].Ticket.State != "uploaded" {
		t.Fatalf("recoverable object=%+v err=%v", pending, err)
	}
	// Simulate a normalization upgrade before the metadata retry.
	input.Contents = []byte("new normalized output")
	input.OriginalFilename = "renamed.pdf"
	created, err := app.Create(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	atts, err := loadOwnerAttachments(ctx, env.db, testOrgID(), created.ID)
	if err != nil || len(atts) != 1 || atts[0].OriginalFilename != "proof.pdf" || atts[0].SizeBytes != limit || atts[0].SHA256 == nil || *atts[0].SHA256 != sha256Hex(data) || len(env.objects.objects) != 1 {
		t.Fatalf("recovered metadata=%+v err=%v", atts, err)
	}
	used, err := storageobjects.Usage(ctx, env.db, testOrgID())
	if err != nil || used != limit {
		t.Fatalf("usage=%d err=%v", used, err)
	}
}

func TestFinanceAttachmentStableReplayAtQuota(t *testing.T) {
	raw := []byte("%PDF-1.7\nstable evidence")
	limit := int64(len(raw))
	env := newAttachmentTestEnvWithLifecycle(t, &limit, true)
	res := env.reqJSON(t, "admin", http.MethodPost, "/api/v1/expenses/drafts", nil)
	requireFinanceStatus(t, res, http.StatusCreated)
	draft := decodeAttResponse[draftWithAttJSON](t, res)
	path := "/api/v1/expenses/drafts/" + draft.ID + "/attachments"
	id := uuid.NewString()
	fields := map[string]string{"operation_id": uuid.NewString(), "attachment_id": id, "kind": "receipt"}
	res = env.uploadMultipart(t, "admin", http.MethodPost, path, fields, "file", "proof.pdf", raw)
	requireFinanceStatus(t, res, http.StatusCreated)
	first := decodeAttResponse[attJSON](t, res)
	res = env.uploadMultipart(t, "admin", http.MethodPost, path, fields, "file", "proof.pdf", raw)
	requireFinanceStatus(t, res, http.StatusCreated)
	second := decodeAttResponse[attJSON](t, res)
	if first.ID != id || second.ID != first.ID || len(env.objects.objects) != 1 {
		t.Fatalf("replay created another attachment: first=%+v second=%+v", first, second)
	}
	ctx := tenancy.WithOrg(context.Background(), testOrgID())
	used, err := storageobjects.Usage(ctx, env.db, testOrgID())
	if err != nil || used != limit {
		t.Fatalf("usage=%d err=%v want=%d", used, err, limit)
	}
	fields["caption"] = "changed metadata"
	res = env.uploadMultipart(t, "admin", http.MethodPost, path, fields, "file", "proof.pdf", raw)
	requireFinanceStatus(t, res, http.StatusConflict)
	_ = res.Body.Close()
	if n, err := env.store.lifecycle.(*storageobjects.Service).ProcessDeletes(ctx, 10); err != nil || n != 0 || len(env.objects.objects) != 1 {
		t.Fatalf("replay cleanup deleted evidence: count=%d err=%v", n, err)
	}
}

func TestFinanceCreateHashUsesOriginalIdentity(t *testing.T) {
	input := CreateExpenseInput{OriginalFilename: "camera.jpg", MediaType: "image/jpeg", Contents: []byte("normalized-v1"), RawContents: []byte("original-image"), RawFilename: "camera.png", RawMediaType: "image/png"}
	first, err := createRequestHash(input, true, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	input.Contents = []byte("normalized-v2")
	second, err := createRequestHash(input, true, nil, nil, nil)
	if err != nil || second != first {
		t.Fatalf("normalizer changed replay identity: %v", err)
	}
	input.RawContents = []byte("different-original")
	third, err := createRequestHash(input, true, nil, nil, nil)
	if err != nil || third == first {
		t.Fatalf("different original reused replay identity: %v", err)
	}
}
