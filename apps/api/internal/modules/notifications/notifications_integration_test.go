package notifications_test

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
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type notifHarness struct {
	db    *sql.DB
	store *notifications.PostgresStore
	app   *fiber.App
	key   *rsa.PrivateKey
}

func newNotifHarness(t *testing.T) *notifHarness {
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
	keys := orbittoken.KeySet{"notif-test-key": &key.PublicKey}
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

	store := notifications.NewPostgresStore(db)
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	api := app.Group("/api/v1")
	notifications.Handler{Store: store, Auth: auth}.RegisterRoutes(api)
	return &notifHarness{
		db:    db,
		store: store,
		app:   app,
		key:   key,
	}
}

func (h *notifHarness) token(t *testing.T, orgID uuid.UUID, subject string) string {
	t.Helper()
	tok, err := orbittoken.SignAccessTokenWithOrg(h.key, "notif-test-key", subject, orgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func (h *notifHarness) do(t *testing.T, method, path, tok string, body any) *http.Response {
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
	resp, err := h.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeJSON[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestNotificationsSubjectAndTenantIsolation(t *testing.T) {
	h := newNotifHarness(t)
	orgA := testutil.OrgID
	orgB := uuid.New()
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	discID1 := uuid.New()
	discID2 := uuid.New()
	discIDB := uuid.New()

	// Create 2 notifications for alice in orgA, 1 for bob in orgA, 1 for alice in orgB.
	n, err := h.store.Notify(ctxA, notifications.CreateInput{
		RecipientSubjects: []string{"alice", "bob"},
		Kind:              "discrepancy_opened",
		TitleKey:          "notifications.discrepancy.opened",
		Params:            map[string]any{"discrepancy_id": discID1.String()},
		Link:              &refs.Ref{Module: "discrepancies", Type: "discrepancy", ID: discID1},
	})
	if err != nil || n != 2 {
		t.Fatalf("Notify alice+bob = (%d, %v), want (2, nil)", n, err)
	}
	// Small sleep so created_at ordering is deterministic.
	time.Sleep(5 * time.Millisecond)
	n, err = h.store.Notify(ctxA, notifications.CreateInput{
		RecipientSubjects: []string{"alice"},
		Kind:              "discrepancy_assigned",
		TitleKey:          "notifications.discrepancy.assigned",
		Params:            map[string]any{"discrepancy_id": discID2.String()},
		Link:              &refs.Ref{Module: "discrepancies", Type: "discrepancy", ID: discID2},
	})
	if err != nil || n != 1 {
		t.Fatalf("Notify alice second = (%d, %v), want (1, nil)", n, err)
	}
	n, err = h.store.Notify(ctxB, notifications.CreateInput{
		RecipientSubjects: []string{"alice"},
		Kind:              "discrepancy_opened",
		TitleKey:          "notifications.discrepancy.opened",
		Params:            map[string]any{"discrepancy_id": discIDB.String()},
		Link:              &refs.Ref{Module: "discrepancies", Type: "discrepancy", ID: discIDB},
	})
	if err != nil || n != 1 {
		t.Fatalf("Notify alice orgB = (%d, %v), want (1, nil)", n, err)
	}

	aliceOrgATok := h.token(t, orgA, "alice")
	bobOrgATok := h.token(t, orgA, "bob")
	aliceOrgBTok := h.token(t, orgB, "alice")

	// Alice in orgA sees only her 2 notifications in orgA (newest first while both unread).
	listResp := h.do(t, http.MethodGet, "/api/v1/me/notifications", aliceOrgATok, nil)
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("alice list status = %d, want 200", listResp.StatusCode)
	}
	aliceList := decodeJSON[notifications.ListResult](t, listResp)
	if aliceList.Total != 2 || aliceList.UnreadCount != 2 || len(aliceList.Items) != 2 {
		t.Fatalf("alice orgA list = %+v, want total=2 unread=2 len=2", aliceList)
	}
	if aliceList.Items[0].Link == nil || aliceList.Items[0].Link.ID != discID2 {
		t.Fatalf("expected newest notification first (%s), got %+v", discID2, aliceList.Items[0])
	}

	// Bob in orgA sees only his 1 notification in orgA.
	bobResp := h.do(t, http.MethodGet, "/api/v1/me/notifications", bobOrgATok, nil)
	if bobResp.StatusCode != http.StatusOK {
		t.Fatalf("bob list status = %d, want 200", bobResp.StatusCode)
	}
	bobList := decodeJSON[notifications.ListResult](t, bobResp)
	if bobList.Total != 1 || bobList.UnreadCount != 1 || len(bobList.Items) != 1 {
		t.Fatalf("bob orgA list = %+v, want total=1 unread=1 len=1", bobList)
	}
	bobNotifID := bobList.Items[0].ID

	// Alice in orgA cannot mark Bob's notification read (returns 404).
	crossSubjResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/me/notifications/%s/read", bobNotifID), aliceOrgATok, nil)
	if crossSubjResp.StatusCode != http.StatusNotFound {
		t.Fatalf("alice marking bob's notif status = %d, want 404", crossSubjResp.StatusCode)
	}
	crossErr := decodeJSON[middleware.ErrorResponse](t, crossSubjResp)
	if crossErr.Error != string(apierr.NotFound) {
		t.Fatalf("cross-subject error code = %q, want %q", crossErr.Error, apierr.NotFound)
	}

	// Alice in orgB cannot mark Alice's orgA notification read (returns 404).
	aliceOrgANotifID := aliceList.Items[0].ID
	crossOrgResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/me/notifications/%s/read", aliceOrgANotifID), aliceOrgBTok, nil)
	if crossOrgResp.StatusCode != http.StatusNotFound {
		t.Fatalf("alice orgB marking orgA notif status = %d, want 404", crossOrgResp.StatusCode)
	}

	// Alice in orgA marks her newest notification read; unread_count becomes 1,
	// and unread notification now sorts before the read notification.
	readResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/me/notifications/%s/read", aliceOrgANotifID), aliceOrgATok, nil)
	if readResp.StatusCode != http.StatusOK {
		t.Fatalf("alice mark read status = %d, want 200", readResp.StatusCode)
	}
	readNotif := decodeJSON[notifications.Notification](t, readResp)
	if readNotif.ReadAt == nil {
		t.Fatal("expected read_at to be populated after mark-read")
	}

	afterReadResp := h.do(t, http.MethodGet, "/api/v1/me/notifications", aliceOrgATok, nil)
	afterRead := decodeJSON[notifications.ListResult](t, afterReadResp)
	if afterRead.Total != 2 || afterRead.UnreadCount != 1 {
		t.Fatalf("after mark-read list = %+v, want total=2 unread=1", afterRead)
	}
	if afterRead.Items[0].ReadAt != nil || afterRead.Items[0].ID == aliceOrgANotifID {
		t.Fatalf("expected unread notification first, got %+v", afterRead.Items)
	}
	if afterRead.Items[1].ReadAt == nil || afterRead.Items[1].ID != aliceOrgANotifID {
		t.Fatalf("expected read notification second, got %+v", afterRead.Items)
	}

	// Unread count endpoint matches.
	countResp := h.do(t, http.MethodGet, "/api/v1/me/notifications/unread-count", aliceOrgATok, nil)
	if countResp.StatusCode != http.StatusOK {
		t.Fatalf("unread-count status = %d, want 200", countResp.StatusCode)
	}
	countBody := decodeJSON[map[string]int](t, countResp)
	if countBody["unread_count"] != 1 {
		t.Fatalf("unread_count = %d, want 1", countBody["unread_count"])
	}

	// Mark-all read for Alice in orgA updates only her remaining 1 unread notification,
	// leaving Bob in orgA (1 unread) and Alice in orgB (1 unread) untouched.
	readAllResp := h.do(t, http.MethodPost, "/api/v1/me/notifications/read-all", aliceOrgATok, nil)
	if readAllResp.StatusCode != http.StatusOK {
		t.Fatalf("read-all status = %d, want 200", readAllResp.StatusCode)
	}
	readAllBody := decodeJSON[map[string]int](t, readAllResp)
	if readAllBody["updated"] != 1 {
		t.Fatalf("read-all updated = %d, want 1", readAllBody["updated"])
	}

	// Verify Bob in orgA and Alice in orgB still have 1 unread each.
	bobAfter := decodeJSON[notifications.ListResult](t, h.do(t, http.MethodGet, "/api/v1/me/notifications", bobOrgATok, nil))
	if bobAfter.UnreadCount != 1 {
		t.Fatalf("bob unread after alice read-all = %d, want 1", bobAfter.UnreadCount)
	}
	aliceBAfter := decodeJSON[notifications.ListResult](t, h.do(t, http.MethodGet, "/api/v1/me/notifications", aliceOrgBTok, nil))
	if aliceBAfter.UnreadCount != 1 {
		t.Fatalf("alice orgB unread after orgA read-all = %d, want 1", aliceBAfter.UnreadCount)
	}
}
