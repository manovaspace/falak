package storageobjects

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func sum(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }
func input(op string, data []byte) Upload {
	return Upload{OperationID: op, InputFingerprint: sum(data), SourceModule: "expenses", ResourceType: "attachment", ResourceID: uuid.NewString(), Filename: "receipt.pdf", MediaType: "application/pdf", SHA256: sum(data), SizeBytes: int64(len(data))}
}

func TestValidateMetadata(t *testing.T) {
	valid := input("one", []byte("data"))
	for name, change := range map[string]func(*Upload){
		"zero":           func(u *Upload) { u.SizeBytes = 0 },
		"negative":       func(u *Upload) { u.SizeBytes = -1 },
		"overflow":       func(u *Upload) { u.SizeBytes = math.MaxInt64 },
		"invalid digest": func(u *Upload) { u.SHA256 = strings.Repeat("Z", 64) },
		"empty resource": func(u *Upload) { u.ResourceID = "" },
		"long operation": func(u *Upload) { u.OperationID = strings.Repeat("a", 201) },
		"invalid utf8":   func(u *Upload) { u.Filename = "\xff" },
	} {
		t.Run(name, func(t *testing.T) {
			u := valid
			change(&u)
			if !errors.Is(validate(u), ErrInvalid) {
				t.Fatal("invalid metadata was accepted")
			}
		})
	}
	if err := validate(valid); err != nil {
		t.Fatal(err)
	}
}

func TestTenantAndReaderValidation(t *testing.T) {
	s := New(nil, &fakeObjects{}, nil)
	if _, err := s.Reserve(context.Background(), input("op", []byte("a"))); !errors.Is(err, tenancy.ErrOrgRequired) {
		t.Fatalf("missing tenant = %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), uuid.New())
	u := input("op", []byte("a"))
	if err := s.Upload(ctx, Ticket{Upload: u}, bytes.NewBufferString("a")); !errors.Is(err, ErrInvalid) {
		t.Fatalf("non-seekable reader = %v", err)
	}
	if err := s.Upload(ctx, Ticket{Upload: u}, strings.NewReader("wrong")); !errors.Is(err, ErrInvalid) {
		t.Fatalf("wrong payload = %v", err)
	}
}

type fakeObjects struct {
	mu         sync.Mutex
	data       map[string][]byte
	puts       int
	deletes    int
	failPut    bool
	failDelete bool
	entered    chan struct{}
	release    chan struct{}
}

func (f *fakeObjects) Put(_ context.Context, key string, body io.Reader, size int64, _ string) error {
	if _, ok := body.(io.Seeker); !ok {
		return errors.New("provider requires seekable body")
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return errors.New("provider length mismatch")
	}
	f.mu.Lock()
	f.puts++
	if f.data == nil {
		f.data = map[string][]byte{}
	}
	f.data[key] = data
	fail := f.failPut
	f.mu.Unlock()
	if f.entered != nil {
		close(f.entered)
		<-f.release
	}
	if fail {
		return errors.New("uncertain PUT")
	}
	return nil
}
func (f *fakeObjects) Get(_ context.Context, key string) (io.ReadCloser, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.data[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(v)), nil
}
func (f *fakeObjects) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletes++
	if f.failDelete {
		return errors.New("delete unavailable")
	}
	delete(f.data, key)
	return nil
}
func (*fakeObjects) Ping(context.Context) error { return nil }

type testMeter struct{ failDelete bool }

func (m *testMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, id string, delta int64, eventID string) error {
	if m.failDelete && delta < 0 {
		return errors.New("acknowledgement unavailable")
	}
	return metering.RecordStorageEventTx(ctx, tx, org, id, eventID, delta)
}
func (*testMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, total int64, eventID string) error {
	return metering.SetStorageBaselineTx(ctx, tx, org, eventID, total)
}

type capLimits struct{ max int64 }

func (c capLimits) AdmitTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, meter planlimits.Meter, delta int64, usage planlimits.Usage) error {
	n, err := usage(ctx, tx, org)
	if err != nil {
		return err
	}
	return planlimits.Decide(meter, &c.max, n, delta)
}
func (capLimits) Admit(context.Context, uuid.UUID, planlimits.Meter, int64, planlimits.Usage) error {
	panic("unlocked admission must not run")
}

func environment(t *testing.T, limits planlimits.Limits) (context.Context, *Service, *fakeObjects) {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	objects := &fakeObjects{}
	s := New(db, objects, limits).WithMeter(&testMeter{})
	err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error { return s.InitializeTx(ctx, tx, 1) })
	if err != nil {
		t.Fatal(err)
	}
	return ctx, s, objects
}
func reserve(t *testing.T, ctx context.Context, s *Service, op string) Ticket {
	t.Helper()
	v, err := s.Reserve(ctx, input(op, []byte("data")))
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func upload(t *testing.T, ctx context.Context, s *Service, ticket Ticket) {
	t.Helper()
	if err := s.Upload(ctx, ticket, strings.NewReader("data")); err != nil {
		t.Fatal(err)
	}
}
func retain(t *testing.T, ctx context.Context, s *Service, ticket Ticket) {
	t.Helper()
	err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error {
		return s.RetainTx(ctx, tx, ticket, Reference{ticket.Upload.SourceModule, ticket.Upload.ResourceType, ticket.Upload.ResourceID})
	})
	if err != nil {
		t.Fatal(err)
	}
}
func counts(t *testing.T, ctx context.Context, s *Service, capacity, retained int64) {
	t.Helper()
	id := tenancy.MustOrg(ctx)
	c, err := CapacityUsage(ctx, s.db, id)
	if err != nil || c != capacity {
		t.Fatalf("capacity = %d, %v, want %d", c, err, capacity)
	}
	r, err := Usage(ctx, s.db, id)
	if err != nil || r != retained {
		t.Fatalf("retained = %d, %v, want %d", r, err, retained)
	}
}

func TestLifecycleReplayAndDeletion(t *testing.T) {
	ctx, s, objects := environment(t, capLimits{max: 4})
	ticket := reserve(t, ctx, s, "one")
	counts(t, ctx, s, 4, 0)
	replay, err := s.Reserve(ctx, ticket.Upload)
	if err != nil || replay.ID != ticket.ID || replay.Created {
		t.Fatalf("replay = %+v, %v", replay, err)
	}
	if err := s.Abandon(ctx, replay); err != nil {
		t.Fatal(err)
	}
	counts(t, ctx, s, 4, 0)
	changed := ticket.Upload
	changed.InputFingerprint = sum([]byte("different"))
	if _, err := s.Reserve(ctx, changed); !errors.Is(err, ErrConflict) {
		t.Fatalf("changed request = %v", err)
	}
	if _, err := s.Reserve(ctx, input("two", []byte("data"))); !errors.Is(err, planlimits.ErrLimitReached) {
		t.Fatalf("capacity admission = %v", err)
	}
	upload(t, ctx, s, ticket)
	upload(t, ctx, s, replay)
	if objects.puts != 1 {
		t.Fatalf("PUT calls = %d", objects.puts)
	}
	retain(t, ctx, s, ticket)
	retain(t, ctx, s, ticket)
	if err := s.Abandon(ctx, ticket); err != nil {
		t.Fatal(err)
	}
	counts(t, ctx, s, 4, 4)
	err = s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error { return s.RetireTx(ctx, tx, ticket.ObjectKey) })
	if err != nil {
		t.Fatal(err)
	}
	counts(t, ctx, s, 4, 4)
	objects.failDelete = true
	if n, err := s.ProcessDeletes(ctx, 2); n != 0 || err == nil {
		t.Fatalf("failed deletion = %d, %v", n, err)
	}
	counts(t, ctx, s, 4, 4)
	objects.failDelete = false
	retryNow(t, ctx, s, ticket)
	if n, err := s.ProcessDeletes(ctx, 2); n != 1 || err != nil {
		t.Fatalf("deletion retry = %d, %v", n, err)
	}
	counts(t, ctx, s, 0, 0)
	if n, err := s.ProcessDeletes(ctx, 2); n != 0 || err != nil {
		t.Fatalf("second cleanup = %d, %v", n, err)
	}
	projection, err := metering.NewPostgresStore(s.db).GetProjection(ctx, ticket.OrgID)
	if err != nil || projection.StorageBytes != 0 {
		t.Fatalf("projection = %+v, %v", projection, err)
	}
}

func retryNow(t *testing.T, ctx context.Context, s *Service, ticket Ticket) {
	t.Helper()
	_, err := s.db.ExecContext(ctx, `UPDATE storageobjects.objects SET delete_after = now() WHERE org_id = $1 AND id = $2`, ticket.OrgID, ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeletionAcknowledgementRetry(t *testing.T) {
	ctx, s, objects := environment(t, nil)
	meter := &testMeter{}
	s.WithMeter(meter)
	ticket := reserve(t, ctx, s, "one")
	upload(t, ctx, s, ticket)
	retain(t, ctx, s, ticket)
	if err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error { return s.RetireTx(ctx, tx, ticket.ObjectKey) }); err != nil {
		t.Fatal(err)
	}
	meter.failDelete = true
	if n, err := s.ProcessDeletes(ctx, 1); n != 0 || err == nil {
		t.Fatalf("failed ack = %d, %v", n, err)
	}
	counts(t, ctx, s, 4, 4)
	row, err := sqlcgen.New(s.db).GetStorageOperation(ctx, sqlcgen.GetStorageOperationParams{OrgID: ticket.OrgID, OperationID: "one"})
	if err != nil || !row.DeleteClaim.Valid {
		t.Fatalf("claim did not survive: %+v, %v", row, err)
	}
	meter.failDelete = false
	retryNow(t, ctx, s, ticket)
	if n, err := s.ProcessDeletes(ctx, 1); n != 1 || err != nil {
		t.Fatalf("retry ack = %d, %v", n, err)
	}
	if objects.deletes != 2 {
		t.Fatalf("DELETE calls = %d", objects.deletes)
	}
	counts(t, ctx, s, 0, 0)
}

func TestFailedUploadRemainsQuarantined(t *testing.T) {
	ctx, s, objects := environment(t, nil)
	ticket := reserve(t, ctx, s, "one")
	objects.failPut = true
	if err := s.Upload(ctx, ticket, strings.NewReader("data")); !errors.Is(err, ErrQuarantined) {
		t.Fatalf("failed upload = %v", err)
	}
	if err := s.Abandon(ctx, ticket); err != nil {
		t.Fatal(err)
	}
	if err := s.Upload(ctx, ticket, strings.NewReader("data")); !errors.Is(err, ErrQuarantined) {
		t.Fatalf("quarantine replay = %v", err)
	}
	if objects.puts != 1 {
		t.Fatalf("PUT calls = %d", objects.puts)
	}
	counts(t, ctx, s, 4, 0)
	if n, err := s.ProcessDeletes(ctx, 1); n != 0 || err != nil {
		t.Fatalf("quarantine cleanup = %d, %v", n, err)
	}
}

func TestConcurrentReservationAcrossServices(t *testing.T) {
	ctx, s, _ := environment(t, capLimits{max: 4})
	other := New(s.db, s.objects, capLimits{max: 4})
	start := make(chan struct{})
	results := make(chan error, 2)
	for i, service := range []*Service{s, other} {
		go func(i int, service *Service) {
			<-start
			_, err := service.Reserve(ctx, input(string(rune('a'+i)), []byte("data")))
			results <- err
		}(i, service)
	}
	close(start)
	wins, refusals := 0, 0
	for range 2 {
		err := <-results
		if err == nil {
			wins++
		} else if errors.Is(err, planlimits.ErrLimitReached) {
			refusals++
		} else {
			t.Fatal(err)
		}
	}
	if wins != 1 || refusals != 1 {
		t.Fatalf("wins=%d refusals=%d", wins, refusals)
	}
	counts(t, ctx, s, 4, 0)
}

func TestLateUploadCannotAttachAfterQuarantine(t *testing.T) {
	ctx, s, objects := environment(t, nil)
	objects.entered, objects.release = make(chan struct{}), make(chan struct{})
	ticket := reserve(t, ctx, s, "one")
	result := make(chan error, 1)
	go func() { result <- s.Upload(ctx, ticket, strings.NewReader("data")) }()
	<-objects.entered
	if err := s.Upload(ctx, ticket, strings.NewReader("data")); !errors.Is(err, ErrInProgress) {
		t.Fatalf("concurrent upload = %v", err)
	}
	if err := s.Abandon(ctx, ticket); err != nil {
		t.Fatal(err)
	}
	close(objects.release)
	if err := <-result; !errors.Is(err, ErrQuarantined) {
		t.Fatalf("late PUT = %v", err)
	}
	err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error {
		return s.RetainTx(ctx, tx, ticket, Reference{ticket.Upload.SourceModule, ticket.Upload.ResourceType, ticket.Upload.ResourceID})
	})
	if !errors.Is(err, ErrState) {
		t.Fatalf("attach quarantine = %v", err)
	}
	counts(t, ctx, s, 4, 0)
}

func TestRollbackTenantAndUninitialized(t *testing.T) {
	ctx, s, _ := environment(t, nil)
	ticket := reserve(t, ctx, s, "one")
	upload(t, ctx, s, ticket)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RetainTx(ctx, tx, ticket, Reference{ticket.Upload.SourceModule, ticket.Upload.ResourceType, ticket.Upload.ResourceID}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	counts(t, ctx, s, 4, 0)
	otherCtx := tenancy.WithOrg(ctx, uuid.New())
	if _, err := s.Reserve(otherCtx, ticket.Upload); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("uninitialized = %v", err)
	}
	if err := s.Upload(otherCtx, ticket, strings.NewReader("data")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant upload = %v", err)
	}
	if _, err := Usage(otherCtx, s.db, ticket.OrgID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant counter = %v", err)
	}
	if err := s.Abandon(otherCtx, ticket); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant abandon = %v", err)
	}
}

func TestImportAndInitializationAreAtomic(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), uuid.New())
	s := New(db, &fakeObjects{}, nil).WithMeter(&testMeter{})
	in := input("legacy-one", []byte("data"))
	if err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error {
		first, err := s.ImportTx(ctx, tx, "receipts/legacy", in)
		if err != nil {
			return err
		}
		second, err := s.ImportTx(ctx, tx, "receipts/legacy", in)
		if err != nil {
			return err
		}
		if first.ID != second.ID {
			t.Fatal("import duplicated object")
		}
		return s.InitializeTx(ctx, tx, 1)
	}); err != nil {
		t.Fatal(err)
	}
	counts(t, ctx, s, 4, 4)
	if err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error { return s.InitializeTx(ctx, tx, 1) }); err != nil {
		t.Fatal(err)
	}
	projection, err := metering.NewPostgresStore(s.db).GetProjection(ctx, tenancy.MustOrg(ctx))
	if err != nil || projection.StorageBytes != 4 {
		t.Fatalf("baseline = %+v, %v", projection, err)
	}
	if ready, err := s.Initialized(ctx); err != nil || !ready {
		t.Fatalf("initialized = %t, %v", ready, err)
	}
}
