package people

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func openStore(t *testing.T) *Store {
	t.Helper()
	store, _ := openStoreWithLedger(t)
	return store
}

// openStoreWithLedger returns a store whose finance port is a fake the test can inspect.
func openStoreWithLedger(t *testing.T) (*Store, *fakeFinanceLedger) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ledger := &fakeFinanceLedger{}
	return NewStore(db).WithParties(testPartyPort{store: parties.NewPostgresStore(db)}).WithFinance(ledger), ledger
}

func orgCtx(org uuid.UUID) context.Context { return tenancy.WithOrg(context.Background(), org) }

func TestStoreVersionsAndOptimisticConcurrency(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	ctx := orgCtx(org)

	if _, ok, err := store.Get(ctx); err != nil || ok {
		t.Fatalf("Get before any save = ok %v, %v; want none", ok, err)
	}
	first, err := store.Put(ctx, 0, []byte(validDoc), "manager-1")
	if err != nil || first.Version != 1 {
		t.Fatalf("first Put = %+v, %v; want version 1", first, err)
	}
	got, ok, err := store.Get(ctx)
	if err != nil || !ok || got.Version != 1 || got.UpdatedBy != "manager-1" {
		t.Fatalf("Get = %+v, %v, %v", got, ok, err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(got.Data, &decoded); err != nil || decoded["schemaVersion"] != float64(1) {
		t.Fatalf("stored document = %s, %v", got.Data, err)
	}

	second, err := store.Put(ctx, 1, []byte(validDoc), "manager-2")
	if err != nil || second.Version != 2 {
		t.Fatalf("second Put = %+v, %v; want version 2", second, err)
	}

	// A stale write is refused and changes nothing.
	var conflict *ErrVersionConflict
	if _, err := store.Put(ctx, 1, []byte(`{"schemaVersion":1,"employees":[],"categories":[],"evaluations":[]}`), "manager-1"); !asConflict(err, &conflict) || conflict.Current != 2 {
		t.Fatalf("stale Put err = %v, want a conflict at version 2", err)
	}
	// Creating again when a document exists is also a conflict.
	if _, err := store.Put(ctx, 0, []byte(validDoc), "manager-1"); !asConflict(err, &conflict) || conflict.Current != 2 {
		t.Fatalf("re-create err = %v, want a conflict at version 2", err)
	}
	// Updating a document that was never created is a conflict at version 0.
	if _, err := store.Put(orgCtx(uuid.New()), 3, []byte(validDoc), "manager-1"); !asConflict(err, &conflict) || conflict.Current != 0 {
		t.Fatalf("update of a missing document err = %v, want a conflict at version 0", err)
	}
	after, _, _ := store.Get(ctx)
	if after.Version != 2 || after.UpdatedBy != "manager-2" {
		t.Fatalf("document after refused writes = %+v", after)
	}
}

func asConflict(err error, target **ErrVersionConflict) bool {
	if c, ok := err.(*ErrVersionConflict); ok {
		*target = c
		return true
	}
	return false
}

func TestStoreIsolatesOrganizations(t *testing.T) {
	store := openStore(t)
	orgA, orgB := uuid.New(), uuid.New()
	if _, err := store.Put(orgCtx(orgA), 0, []byte(validDoc), "a"); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.Get(orgCtx(orgB)); err != nil || ok {
		t.Fatalf("organization B sees organization A's records: ok=%v err=%v", ok, err)
	}
	if _, err := store.Put(orgCtx(orgB), 1, []byte(validDoc), "b"); err == nil {
		t.Fatal("organization B updated organization A's document")
	}
}

func TestConcurrentSavesHaveOneWinnerPerVersion(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	if _, err := store.Put(ctx, 0, []byte(validDoc), "seed"); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := store.Put(ctx, 1, []byte(validDoc), "racer")
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	wins := 0
	for err := range results {
		if err == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("%d concurrent saves of version 1 succeeded, want exactly 1", wins)
	}
}

// fakeStore lets the handler tests run without a database.
type fakeStore struct {
	state   State
	exists  bool
	getErr  error
	putErr  error
	lastPut struct {
		expected int64
		data     string
		actor    string
	}
}

func (f *fakeStore) Get(context.Context) (State, bool, error) { return f.state, f.exists, f.getErr }
func (f *fakeStore) Put(_ context.Context, expected int64, data []byte, actor string) (State, error) {
	f.lastPut.expected, f.lastPut.data, f.lastPut.actor = expected, string(data), actor
	if f.putErr != nil {
		return State{}, f.putErr
	}
	f.state = State{Version: expected + 1, Data: data, UpdatedBy: actor}
	f.exists = true
	return f.state, nil
}

func handlerApp(store Persister) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	// Authentication is exercised by the route and contract tests; here the
	// handler logic is what matters, so the permission middleware is absent.
	app.Get("/api/v1/people/state", Handler{Store: store}.get)
	app.Put("/api/v1/people/state", Handler{Store: store}.put)
	return app
}

func do(t *testing.T, app *fiber.App, method, body string) (*http.Response, string) {
	t.Helper()
	request := httptest.NewRequest(method, "/api/v1/people/state", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	return response, string(data)
}

func TestHandlerGetBeforeAndAfterTheFirstSave(t *testing.T) {
	store := &fakeStore{}
	app := handlerApp(store)

	response, body := do(t, app, http.MethodGet, "")
	if response.StatusCode != http.StatusOK || body != `{"version":0,"state":null}` {
		t.Fatalf("GET before any save = %d %s", response.StatusCode, body)
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("cache-control = %q, payroll data must not be cached", response.Header.Get("Cache-Control"))
	}

	request := `{"version":0,"state":` + validDoc + `}`
	response, body = do(t, app, http.MethodPut, request)
	if response.StatusCode != http.StatusOK || !strings.Contains(body, `"version":1`) {
		t.Fatalf("PUT = %d %s", response.StatusCode, body)
	}
	if store.lastPut.expected != 0 || store.lastPut.data != validDoc {
		t.Fatalf("store received %+v", store.lastPut)
	}
	response, body = do(t, app, http.MethodGet, "")
	if response.StatusCode != http.StatusOK || !strings.Contains(body, `"version":1`) || !strings.Contains(body, "Ahmad") {
		t.Fatalf("GET after save = %d %s", response.StatusCode, body)
	}
}

func TestHandlerRefusesBadRequestsAndMapsConflicts(t *testing.T) {
	store := &fakeStore{putErr: &ErrVersionConflict{Current: 7}}
	app := handlerApp(store)

	response, body := do(t, app, http.MethodPut, `{"version":3,"state":`+validDoc+`}`)
	var envelope middleware.ErrorResponse
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusConflict || envelope.Error != "version_conflict" || envelope.Message == "" || envelope.RequestID == "" || envelope.Details["current_version"] != float64(7) {
		t.Fatalf("conflict = %d %s", response.StatusCode, body)
	}

	for code, request := range map[string]string{
		"invalid_body":          `nope`,
		"invalid_people_record": `{"version":0,"state":{"schemaVersion":9}}`,
		"fractional_toman":      `{"version":0,"state":{"schemaVersion":1,"employees":[{"id":"a","name":"A","baseWageToman":1000.5,"allowances":{},"deductions":{},"active":true}],"categories":[],"evaluations":[]}}`,
	} {
		response, body := do(t, handlerApp(&fakeStore{}), http.MethodPut, request)
		var envelope middleware.ErrorResponse
		if err := json.Unmarshal([]byte(body), &envelope); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != http.StatusBadRequest || envelope.Error != code || envelope.Message == "" || envelope.RequestID == "" {
			t.Fatalf("%s: status = %d, body %s; want 400 %s with message and requestId", code, response.StatusCode, body, code)
		}
	}

	for name, request := range map[string]string{
		"not json":         `nope`,
		"negative version": `{"version":-1,"state":` + validDoc + `}`,
		"no state":         `{"version":0}`,
		"invalid state":    `{"version":0,"state":{"schemaVersion":9}}`,
		"state is a list":  `{"version":0,"state":[]}`,
	} {
		if response, body := do(t, handlerApp(&fakeStore{}), http.MethodPut, request); response.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, body %s; want 400", name, response.StatusCode, body)
		}
	}

	if response, _ := do(t, handlerApp(nil), http.MethodGet, ""); response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unwired GET status = %d, want 503", response.StatusCode)
	}
}

// testPartyPort is the same adaptation the composition root uses, against a
// real parties store.
type testPartyPort struct{ store *parties.PostgresStore }

func (p testPartyPort) SyncEmployee(ctx context.Context, tx *sql.Tx, in EmployeeParty) (EmployeeLink, error) {
	input := parties.EmployeePartySync{
		DisplayName:  in.Profile.DisplayName(),
		Position:     in.Profile.PositionLabel(),
		Subject:      in.Profile.Subject,
		IsActive:     in.Profile.Active,
		ActorSubject: in.ActorSubject,
	}
	if in.Link != nil {
		partyID, engagementID := in.Link.PartyID, in.Link.EngagementID
		input.PartyID = &partyID
		input.EngagementID = &engagementID
	}
	link, err := p.store.SyncEmployeePartyTx(ctx, tx, input)
	if errors.Is(err, parties.ErrEmployeeSubjectLinked) {
		return EmployeeLink{}, ErrEmployeeSubjectLinked
	}
	if err != nil {
		return EmployeeLink{}, err
	}
	return EmployeeLink{EmployeeID: in.Profile.ID, PartyID: link.PartyID, EngagementID: link.EngagementID}, nil
}

func (p testPartyPort) DeactivateEmployee(ctx context.Context, tx *sql.Tx, link EmployeeLink, actor string) error {
	return p.store.DeactivateEmployeePartyTx(ctx, tx, parties.EmployeePartyLink{PartyID: link.PartyID, EngagementID: link.EngagementID}, actor)
}

// fakeFinanceLedger stands in for the finance module in People's own tests: it
// hands out entry and payment ids and records the calls. The real ledger is
// exercised with a real finance store in the app package tests.
type fakeFinanceLedger struct {
	posted, paid, voided, paymentsVoided int
	// voidJudged counts the after-commit steps of entry voids that have run.
	voidJudged int
	lastPost   PayslipEntryPost
	lastPay    PayslipPaymentPost
}

func (f *fakeFinanceLedger) PostEntry(_ context.Context, _ *sql.Tx, in PayslipEntryPost) (uuid.UUID, error) {
	f.posted++
	f.lastPost = in
	return uuid.New(), nil
}

func (f *fakeFinanceLedger) PayEntry(_ context.Context, _ *sql.Tx, in PayslipPaymentPost) (uuid.UUID, error) {
	f.paid++
	f.lastPay = in
	return uuid.New(), nil
}

func (f *fakeFinanceLedger) VoidEntry(context.Context, *sql.Tx, uuid.UUID, string, string) (func(), error) {
	f.voided++
	return func() { f.voidJudged++ }, nil
}

func (f *fakeFinanceLedger) VoidPayment(context.Context, *sql.Tx, uuid.UUID, string, string) error {
	f.paymentsVoided++
	return nil
}
