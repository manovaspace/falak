package storageinventory

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/itemlogos"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type fakeSource struct {
	refs  map[uuid.UUID][]Reference
	slugs map[uuid.UUID][]string
}

func (s fakeSource) References(ctx context.Context) ([]Reference, error) {
	return s.refs[tenancy.MustOrg(ctx)], nil
}
func (s fakeSource) LogoSlugs(ctx context.Context) ([]string, error) {
	return s.slugs[tenancy.MustOrg(ctx)], nil
}

type fakeProvider map[string][]byte

func (p fakeProvider) Head(_ context.Context, key string) (storage.ObjectInfo, error) {
	v, ok := p[key]
	if !ok {
		return storage.ObjectInfo{}, storage.ErrNotFound
	}
	return storage.ObjectInfo{Key: key, SizeBytes: int64(len(v)), MediaType: "application/pdf"}, nil
}
func (p fakeProvider) Get(_ context.Context, key string) (io.ReadCloser, error) {
	v, ok := p[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(v)), nil
}
func (p fakeProvider) List(_ context.Context, _, _ string, _ int32) (storage.ObjectPage, error) {
	page := storage.ObjectPage{}
	for k, v := range p {
		page.Objects = append(page.Objects, storage.ObjectInfo{Key: k, SizeBytes: int64(len(v))})
	}
	return page, nil
}
func (fakeProvider) Put(context.Context, string, io.Reader, int64, string) error {
	return errors.New("reconciliation must never upload")
}
func (fakeProvider) Delete(context.Context, string) error {
	return errors.New("reconciliation must never delete")
}
func (fakeProvider) Ping(context.Context) error { return nil }

type fakeRegistry struct {
	initialized bool
	objects     []storageobjects.Object
	imports     int
}

func (r *fakeRegistry) Initialized(context.Context) (bool, error) { return r.initialized, nil }
func (r *fakeRegistry) ListObjects(_ context.Context, after uuid.UUID, _ int32) ([]storageobjects.Object, error) {
	if after != uuid.Nil {
		return nil, nil
	}
	return r.objects, nil
}
func (r *fakeRegistry) ImportTx(context.Context, *sql.Tx, string, storageobjects.Upload) (storageobjects.Ticket, error) {
	r.imports++
	return storageobjects.Ticket{}, nil
}
func (r *fakeRegistry) InitializeTx(context.Context, *sql.Tx, int32) error { return nil }
func digest(b []byte) string                                               { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func ref(key string) Reference {
	return Reference{Key: key, Module: "expenses", ResourceType: "entry", ResourceID: uuid.NewString(), Filename: "receipt.pdf", MediaType: "application/pdf", RecordedBytes: 1}
}

func TestReportUsesProviderBytesAndBoundedChecksum(t *testing.T) {
	id := uuid.New()
	source := fakeSource{refs: map[uuid.UUID][]Reference{id: {ref("old-key")}}}
	r := Reconciler{Source: source, Registry: &fakeRegistry{}, Objects: fakeProvider{"old-key": []byte("receipt")}}
	report, err := r.Run(context.Background(), []uuid.UUID{id}, nil, false)
	if err != nil || len(report.Blockers) != 1 || !strings.Contains(report.Blockers[0], "metadata differs") {
		t.Fatalf("report = %+v, %v", report, err)
	}
	object := report.Tenants[0].Objects[0]
	if object.Bytes != 7 || object.SHA256 != digest([]byte("receipt")) || !object.SizeDiffers || object.Key != "old-key" {
		t.Fatalf("inspection = %+v", object)
	}
	report, err = r.Run(context.Background(), []uuid.UUID{id}, nil, true)
	if err != nil || len(report.Blockers) == 0 {
		t.Fatalf("metadata mismatch apply = %+v, %v", report, err)
	}
	r.MaxObjectBytes = 3
	report, err = r.Run(context.Background(), []uuid.UUID{id}, nil, false)
	if err != nil || len(report.Blockers) == 0 {
		t.Fatalf("oversized object = %+v, %v", report, err)
	}
}

func TestApplyBlocksMissingUnknownAndSharedObjects(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	for _, test := range []struct {
		name     string
		source   fakeSource
		objects  fakeProvider
		orgs     []uuid.UUID
		contains string
	}{
		{"missing", fakeSource{refs: map[uuid.UUID][]Reference{a: {ref("missing")}}}, fakeProvider{}, []uuid.UUID{a}, "missing referenced"},
		{"unknown", fakeSource{}, fakeProvider{"orphan": []byte("data")}, []uuid.UUID{a}, "unidentified"},
		{"shared", fakeSource{slugs: map[uuid.UUID][]string{a: {"rice"}, b: {"rice"}}}, fakeProvider{itemlogos.Key("rice"): []byte("svg")}, []uuid.UUID{a, b}, "shared legacy"},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := &fakeRegistry{}
			r := Reconciler{Source: test.source, Registry: registry, Objects: test.objects}
			report, err := r.Run(context.Background(), test.orgs, nil, true)
			if err != nil || !strings.Contains(strings.Join(report.Blockers, " "), test.contains) || registry.imports != 0 {
				t.Fatalf("blocked apply = %+v, %v, imports %d", report, err, registry.imports)
			}
		})
	}
}

func TestInitializedInventoryRecognizesDeletionTombstones(t *testing.T) {
	id := uuid.New()
	key := "objects/" + id.String() + "/deleted"
	registry := &fakeRegistry{initialized: true, objects: []storageobjects.Object{{Ticket: storageobjects.Ticket{ID: uuid.New(), ObjectKey: key, State: "deleted", Upload: storageobjects.Upload{SourceModule: "itemlogos", ResourceID: "rice"}}}}}
	r := Reconciler{Source: fakeSource{slugs: map[uuid.UUID][]string{id: {"rice"}}}, Registry: registry, Objects: fakeProvider{}}
	report, err := r.Run(context.Background(), []uuid.UUID{id}, nil, false)
	if err != nil || len(report.Blockers) != 0 {
		t.Fatalf("deleted logo = %+v, %v", report, err)
	}
	r.Objects = fakeProvider{key: []byte("late bytes")}
	report, err = r.Run(context.Background(), []uuid.UUID{id}, nil, true)
	if err != nil || !strings.Contains(strings.Join(report.Blockers, " "), "still present") {
		t.Fatalf("restored tombstone = %+v, %v", report, err)
	}
}

type testMeter struct{}

func (testMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, object string, delta int64, event string) error {
	return metering.RecordStorageEventTx(ctx, tx, id, object, event, delta)
}
func (testMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, total int64, event string) error {
	return metering.SetStorageBaselineTx(ctx, tx, id, event, total)
}

func TestApplyBaselineRepeatAndPendingDeletion(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	id := testutil.OrgID
	ctx := tenancy.WithOrg(context.Background(), id)
	objects := fakeProvider{"legacy-receipt": []byte("data")}
	registry := storageobjects.New(db, objects, nil).WithMeter(testMeter{})
	sourceReference := ref("legacy-receipt")
	sourceReference.RecordedBytes = 4
	source := fakeSource{refs: map[uuid.UUID][]Reference{id: {sourceReference}}}
	r := Reconciler{DB: db, Source: source, Registry: registry, Objects: objects}
	for i := 0; i < 2; i++ {
		report, err := r.Run(ctx, []uuid.UUID{id}, nil, true)
		if err != nil || len(report.Blockers) != 0 {
			t.Fatalf("apply %d = %+v, %v", i, report, err)
		}
		if report.Tenants[0].Applied != (i == 0) {
			t.Fatalf("apply %d flag = %t", i, report.Tenants[0].Applied)
		}
	}
	usage, err := storageobjects.Usage(ctx, db, id)
	if err != nil || usage != 4 {
		t.Fatalf("usage = %d, %v", usage, err)
	}
	var projected int64
	if err := db.QueryRowContext(ctx, `SELECT value FROM metering.org_usage_projections WHERE org_id=$1 AND meter='storage_bytes'`, id).Scan(&projected); err != nil || projected != 4 {
		t.Fatalf("baseline = %d, %v", projected, err)
	}
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.RetireTx(ctx, tx, "legacy-receipt"); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	source.refs[id] = nil
	r.Source = source
	report, err := r.Run(ctx, []uuid.UUID{id}, nil, true)
	if err != nil || len(report.Blockers) != 0 {
		t.Fatalf("pending deletion = %+v, %v", report, err)
	}
	usage, err = storageobjects.Usage(ctx, db, id)
	if err != nil || usage != 4 {
		t.Fatalf("pending bytes = %d, %v", usage, err)
	}
}
