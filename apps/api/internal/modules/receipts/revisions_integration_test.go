package receipts

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

// revisionErrorCode reads the stable error code from a failed response.
func revisionErrorCode(t *testing.T, response *http.Response) string {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var envelope struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	return envelope.Error
}

func TestReceiptRevisionsEditConflictAndRestore(t *testing.T) {
	server := newReceiptTestServer(t)
	created := server.upload(t, receiptFields("paper towels", "2026-10-10T06:00:00+03:30", "first"), "first.pdf", []byte("%PDF-1.7\nrevisions"))
	if created.StatusCode != fiber.StatusCreated {
		t.Fatalf("upload status = %d", created.StatusCode)
	}
	receipt := decodeReceipt(t, created)
	if receipt.Version != 1 {
		t.Fatalf("new receipt version = %d, want 1", receipt.Version)
	}
	base := "/api/v1/receipts/" + receipt.ID

	// A new receipt has its created revision as revision 1.
	listed := server.request(t, http.MethodGet, base+"/revisions", "", "")
	if listed.StatusCode != fiber.StatusOK {
		t.Fatalf("list status = %d", listed.StatusCode)
	}
	var history pagination.Result[Revision]
	if err := json.NewDecoder(listed.Body).Decode(&history); err != nil {
		t.Fatal(err)
	}
	_ = listed.Body.Close()
	if history.Total != 1 || len(history.Items) != 1 || history.Items[0].Revision != 1 || history.Items[0].Action != "created" {
		t.Fatalf("history = %+v", history)
	}

	// An edit from the current version appends revision 2.
	edit := server.request(t, http.MethodPut, base, `{"title":"paper towels v2","expected_version":1}`, "application/json")
	if edit.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(edit.Body)
		t.Fatalf("edit status = %d, body = %s", edit.StatusCode, body)
	}
	edited := decodeReceipt(t, edit)
	if edited.Version != 2 || edited.Title == nil || *edited.Title != "paper towels v2" {
		t.Fatalf("edited receipt = %+v", edited)
	}

	// A stale edit is refused and leaves the receipt unchanged.
	stale := server.request(t, http.MethodPut, base, `{"title":"stale","expected_version":1}`, "application/json")
	if stale.StatusCode != fiber.StatusConflict || revisionErrorCode(t, stale) != "receipt_version_conflict" {
		t.Fatalf("stale edit status = %d, want 409 receipt_version_conflict", stale.StatusCode)
	}

	// An edit that changes nothing appends no revision.
	noop := server.request(t, http.MethodPut, base, `{"title":"paper towels v2","expected_version":2}`, "application/json")
	if noop.StatusCode != fiber.StatusOK {
		t.Fatalf("no-op edit status = %d", noop.StatusCode)
	}
	if version := decodeReceipt(t, noop).Version; version != 2 {
		t.Fatalf("no-op edit version = %d, want 2", version)
	}

	// The single-revision read carries the snapshot and the changes of revision 2.
	single := server.request(t, http.MethodGet, base+"/revisions/2", "", "")
	if single.StatusCode != fiber.StatusOK {
		t.Fatalf("revision 2 status = %d", single.StatusCode)
	}
	var detail Revision
	if err := json.NewDecoder(single.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	_ = single.Body.Close()
	if detail.Action != "updated" || detail.Snapshot == nil || len(detail.Changes) != 1 || detail.Changes[0].Field != "title" {
		t.Fatalf("revision 2 = %+v", detail)
	}

	// Restoring revision 1 appends revision 3 that names the revision it copied.
	restore := server.request(t, http.MethodPost, base+"/revisions/1/restore", `{"expected_version":2}`, "application/json")
	if restore.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(restore.Body)
		t.Fatalf("restore status = %d, body = %s", restore.StatusCode, body)
	}
	restored := decodeReceipt(t, restore)
	if restored.Version != 3 || restored.Title == nil || *restored.Title != "paper towels" {
		t.Fatalf("restored receipt = %+v", restored)
	}
	third := server.request(t, http.MethodGet, base+"/revisions/3", "", "")
	var restoredRevision Revision
	if err := json.NewDecoder(third.Body).Decode(&restoredRevision); err != nil {
		t.Fatal(err)
	}
	_ = third.Body.Close()
	if restoredRevision.Action != "restored" || restoredRevision.RestoredFrom == nil || *restoredRevision.RestoredFrom != 1 {
		t.Fatalf("revision 3 = %+v", restoredRevision)
	}

	// A revision the receipt does not have is 404.
	missing := server.request(t, http.MethodGet, base+"/revisions/99", "", "")
	if missing.StatusCode != fiber.StatusNotFound || revisionErrorCode(t, missing) != "receipt_revision_not_found" {
		t.Fatalf("missing revision status = %d, want 404 receipt_revision_not_found", missing.StatusCode)
	}
}
