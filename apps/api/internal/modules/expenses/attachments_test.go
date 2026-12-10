package expenses

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

type fakeAttachmentStore struct {
	Store

	lastInsert *AttachmentInsert
	lastUpdate *AttachmentUpdate
}

func (s *fakeAttachmentStore) GetCheque(_ context.Context, id uuid.UUID) (Cheque, error) {
	return Cheque{ID: id.String(), Purpose: ChequePurposePayment}, nil
}

func (s *fakeAttachmentStore) Entry(_ context.Context, id string) (Entry, error) {
	return Entry{
		ID:              id,
		RecordStatus:    "posted",
		UploaderSubject: "test-subject",
	}, nil
}

func (s *fakeAttachmentStore) CountAttachments(context.Context, string, uuid.UUID) (int, error) {
	return 0, nil
}

func (s *fakeAttachmentStore) AdmitStorage(context.Context, int64) error {
	return nil
}

func (s *fakeAttachmentStore) AddAttachment(_ context.Context, insert AttachmentInsert, _ bool) (Attachment, error) {
	copyInsert := insert
	s.lastInsert = &copyInsert
	return Attachment{
		ID:               insert.ID.String(),
		OwnerType:        insert.OwnerType,
		OwnerID:          insert.OwnerID.String(),
		Kind:             insert.Kind,
		Caption:          insert.Caption,
		OriginalFilename: insert.OriginalFilename,
		MediaType:        insert.MediaType,
		SizeBytes:        insert.SizeBytes,
		SHA256:           insert.SHA256,
		Position:         insert.Position,
		CreatedAt:        time.Unix(0, 0).UTC(),
		CreatedBySubject: insert.CreatedBySubject,
	}, nil
}

func (s *fakeAttachmentStore) UpdateAttachment(_ context.Context, update AttachmentUpdate, _ bool) (Attachment, error) {
	copyUpdate := update
	s.lastUpdate = &copyUpdate
	kind := AttachmentKindOther
	if update.Kind != nil {
		kind = *update.Kind
	}
	return Attachment{
		ID:        update.ID.String(),
		OwnerType: update.OwnerType,
		OwnerID:   update.OwnerID.String(),
		Kind:      kind,
		CreatedAt: time.Unix(0, 0).UTC(),
	}, nil
}

func TestValidAttachmentKindForOwner(t *testing.T) {
	chequeAllowed := []string{
		AttachmentKindReceipt,
		AttachmentKindOther,
		AttachmentKindNonPaymentCertificate,
		AttachmentKindFrontPhoto,
		AttachmentKindBackPhoto,
		AttachmentKindSayadScreenshot,
	}
	for _, kind := range chequeAllowed {
		if !validAttachmentKindForOwner(AttachmentOwnerCheque, kind) {
			t.Errorf("validAttachmentKindForOwner(cheque, %q) = false, want true", kind)
		}
	}

	chequeRejected := []string{"", "unknown", "invoice", "FRONT_PHOTO", "sayad"}
	for _, kind := range chequeRejected {
		if validAttachmentKindForOwner(AttachmentOwnerCheque, kind) {
			t.Errorf("validAttachmentKindForOwner(cheque, %q) = true, want false", kind)
		}
	}

	for _, kind := range []string{AttachmentKindReceipt, AttachmentKindOther} {
		if !validAttachmentKindForOwner(AttachmentOwnerEntry, kind) {
			t.Errorf("validAttachmentKindForOwner(entry, %q) = false, want true", kind)
		}
	}

	entryRejected := []string{
		"",
		"unknown",
		AttachmentKindNonPaymentCertificate,
		AttachmentKindFrontPhoto,
		AttachmentKindBackPhoto,
		AttachmentKindSayadScreenshot,
	}
	for _, kind := range entryRejected {
		if validAttachmentKindForOwner(AttachmentOwnerEntry, kind) {
			t.Errorf("validAttachmentKindForOwner(entry, %q) = true, want false", kind)
		}
	}
}

func TestChequeAttachmentKindsHandlerValidation(t *testing.T) {
	chequeID := uuid.NewString()
	entryID := uuid.NewString()
	attID := uuid.NewString()
	pngBytes := []byte("\x89PNG\r\n\x1a\nfake-png-content")

	t.Run("cheque upload accepts new kinds and defaults empty kind", func(t *testing.T) {
		tests := []struct {
			name      string
			sentKind  string
			wantKind  string
			sendField bool
		}{
			{name: "front_photo", sentKind: "front_photo", wantKind: AttachmentKindFrontPhoto, sendField: true},
			{name: "back_photo", sentKind: "back_photo", wantKind: AttachmentKindBackPhoto, sendField: true},
			{name: "sayad_screenshot", sentKind: "sayad_screenshot", wantKind: AttachmentKindSayadScreenshot, sendField: true},
			{name: "normalized whitespace and case", sentKind: "  Front_Photo ", wantKind: AttachmentKindFrontPhoto, sendField: true},
			{name: "non_payment_certificate", sentKind: "non_payment_certificate", wantKind: AttachmentKindNonPaymentCertificate, sendField: true},
			{name: "receipt", sentKind: "receipt", wantKind: AttachmentKindReceipt, sendField: true},
			{name: "other", sentKind: "other", wantKind: AttachmentKindOther, sendField: true},
			{name: "default when omitted", wantKind: AttachmentKindNonPaymentCertificate, sendField: false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				store := &fakeAttachmentStore{}
				objects := &memoryObjectStore{objects: make(map[string][]byte)}
				handler := Handler{Store: store, Storage: objects, MaxUpload: 1 << 20}
				app := newTestApp()
				app.Post("/cheques/:id/attachments", withTestPrincipal(handler.addChequeAttachment))

				fields := map[string]string{}
				if tt.sendField {
					fields["kind"] = tt.sentKind
				}
				contentType, body := multipartUpload(t, fields, "cheque.png", pngBytes)
				req := httptest.NewRequest(http.MethodPost, "/cheques/"+chequeID+"/attachments", bytes.NewReader(body))
				req.Header.Set("Content-Type", contentType)
				res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = res.Body.Close() }()
				raw, _ := io.ReadAll(res.Body)
				if res.StatusCode != http.StatusCreated {
					t.Fatalf("status = %d, want 201; body=%s", res.StatusCode, raw)
				}
				var got Attachment
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Kind != tt.wantKind {
					t.Fatalf("response kind = %q, want %q", got.Kind, tt.wantKind)
				}
				if store.lastInsert == nil || store.lastInsert.Kind != tt.wantKind {
					t.Fatalf("inserted kind = %+v, want %q", store.lastInsert, tt.wantKind)
				}
			})
		}
	})

	t.Run("cheque upload rejects invalid kind", func(t *testing.T) {
		store := &fakeAttachmentStore{}
		objects := &memoryObjectStore{objects: make(map[string][]byte)}
		handler := Handler{Store: store, Storage: objects, MaxUpload: 1 << 20}
		app := newTestApp()
		app.Post("/cheques/:id/attachments", withTestPrincipal(handler.addChequeAttachment))

		contentType, body := multipartUpload(t, map[string]string{"kind": "bogus_kind"}, "cheque.png", pngBytes)
		req := httptest.NewRequest(http.MethodPost, "/cheques/"+chequeID+"/attachments", bytes.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		raw, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body=%s", res.StatusCode, raw)
		}
		var env middleware.ErrorResponse
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("decode error envelope: %v", err)
		}
		if env.Error != string(apierr.InvalidBody) {
			t.Fatalf("error code = %q, want %q", env.Error, apierr.InvalidBody)
		}
		if store.lastInsert != nil || len(objects.objects) != 0 {
			t.Fatalf("expected no store or object write on invalid kind")
		}
	})

	t.Run("cheque patch accepts new kinds and rejects invalid kind", func(t *testing.T) {
		for _, kind := range []string{AttachmentKindFrontPhoto, AttachmentKindBackPhoto, AttachmentKindSayadScreenshot} {
			store := &fakeAttachmentStore{}
			handler := Handler{Store: store}
			app := newTestApp()
			app.Patch("/cheques/:id/attachments/:attachmentId", withTestPrincipal(handler.updateChequeAttachment))

			req := httptest.NewRequest(http.MethodPatch, "/cheques/"+chequeID+"/attachments/"+attID, bytes.NewBufferString(`{"kind":"`+kind+`"}`))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Fatalf("patch kind=%s status=%d, want 200; body=%s", kind, res.StatusCode, raw)
			}
			if store.lastUpdate == nil || store.lastUpdate.Kind == nil || *store.lastUpdate.Kind != kind {
				t.Fatalf("updated kind = %+v, want %q", store.lastUpdate, kind)
			}
		}

		for _, payload := range []string{`{"kind":"invalid_kind"}`, `{"kind":""}`, `{"kind":123}`} {
			store := &fakeAttachmentStore{}
			handler := Handler{Store: store}
			app := newTestApp()
			app.Patch("/cheques/:id/attachments/:attachmentId", withTestPrincipal(handler.updateChequeAttachment))

			req := httptest.NewRequest(http.MethodPatch, "/cheques/"+chequeID+"/attachments/"+attID, bytes.NewBufferString(payload))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if res.StatusCode != http.StatusBadRequest {
				t.Fatalf("patch %s status=%d, want 400; body=%s", payload, res.StatusCode, raw)
			}
			var env middleware.ErrorResponse
			if err := json.Unmarshal(raw, &env); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if env.Error != string(apierr.InvalidBody) {
				t.Fatalf("error code = %q, want %q", env.Error, apierr.InvalidBody)
			}
			if store.lastUpdate != nil {
				t.Fatalf("expected no store update on invalid kind %s", payload)
			}
		}
	})

	t.Run("entry upload and patch reject cheque-only kinds", func(t *testing.T) {
		for _, kind := range []string{AttachmentKindFrontPhoto, AttachmentKindBackPhoto, AttachmentKindSayadScreenshot} {
			store := &fakeAttachmentStore{}
			objects := &memoryObjectStore{objects: make(map[string][]byte)}
			handler := Handler{Store: store, Storage: objects, MaxUpload: 1 << 20}
			app := newTestApp()
			app.Post("/entries/:id/attachments", withTestPrincipal(handler.addEntryAttachment))
			app.Patch("/entries/:id/attachments/:attachmentId", withTestPrincipal(handler.updateEntryAttachment))

			contentType, body := multipartUpload(t, map[string]string{"kind": kind}, "cheque.png", pngBytes)
			postReq := httptest.NewRequest(http.MethodPost, "/entries/"+entryID+"/attachments", bytes.NewReader(body))
			postReq.Header.Set("Content-Type", contentType)
			postRes, err := app.Test(postReq, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			_ = postRes.Body.Close()
			if postRes.StatusCode != http.StatusBadRequest {
				t.Fatalf("entry upload kind=%s status=%d, want 400", kind, postRes.StatusCode)
			}

			patchReq := httptest.NewRequest(http.MethodPatch, "/entries/"+entryID+"/attachments/"+attID, bytes.NewBufferString(`{"kind":"`+kind+`"}`))
			patchReq.Header.Set("Content-Type", "application/json")
			patchRes, err := app.Test(patchReq, fiber.TestConfig{Timeout: 0})
			if err != nil {
				t.Fatal(err)
			}
			_ = patchRes.Body.Close()
			if patchRes.StatusCode != http.StatusBadRequest {
				t.Fatalf("entry patch kind=%s status=%d, want 400", kind, patchRes.StatusCode)
			}
		}
	})
}
