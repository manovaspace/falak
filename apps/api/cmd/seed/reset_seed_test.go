package main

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
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantdata"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/storageinventory"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type seedTestObject struct {
	body      []byte
	mediaType string
}

type seedTestProvider struct {
	data     map[string]seedTestObject
	putCalls int
	delCalls int
}

func (p *seedTestProvider) Head(_ context.Context, key string) (storage.ObjectInfo, error) {
	obj, ok := p.data[key]
	if !ok {
		return storage.ObjectInfo{}, storage.ErrNotFound
	}
	return storage.ObjectInfo{Key: key, SizeBytes: int64(len(obj.body)), MediaType: obj.mediaType}, nil
}

func (p *seedTestProvider) Get(_ context.Context, key string) (io.ReadCloser, error) {
	obj, ok := p.data[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(obj.body)), nil
}

func (p *seedTestProvider) List(_ context.Context, _, _ string, _ int32) (storage.ObjectPage, error) {
	page := storage.ObjectPage{Objects: make([]storage.ObjectInfo, 0, len(p.data))}
	for key, obj := range p.data {
		page.Objects = append(page.Objects, storage.ObjectInfo{Key: key, SizeBytes: int64(len(obj.body)), MediaType: obj.mediaType})
	}
	return page, nil
}

func (p *seedTestProvider) Put(context.Context, string, io.Reader, int64, string) error {
	p.putCalls++
	return errors.New("seed reset test: unexpected upload")
}

func (p *seedTestProvider) Delete(context.Context, string) error {
	p.delCalls++
	return errors.New("seed reset test: unexpected delete")
}

func (*seedTestProvider) Ping(context.Context) error { return nil }

type seedTestMeter struct{}

func (seedTestMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, object string, delta int64, event string) error {
	return metering.RecordStorageEventTx(ctx, tx, id, object, event, delta)
}

func (seedTestMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, total int64, event string) error {
	return metering.SetStorageBaselineTx(ctx, tx, id, event, total)
}

func seedTestLogoKey(slug string) string { return "item-logos/" + slug + ".svg" }

func seedTestLogoBody(slug string) []byte {
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg"><title>` + slug + `</title></svg>`)
}

func seedTestCount(t *testing.T, db *sql.DB, ctx context.Context, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		t.Fatalf("count query %q: %v", query, err)
	}
	return n
}

func seedTestSnapshot(t *testing.T, db *sql.DB, ctx context.Context, orgID uuid.UUID) map[string]int {
	t.Helper()
	queries := map[string]string{
		"sites":                        `SELECT count(*) FROM structure.sites WHERE org_id=$1`,
		"inventory_items":              `SELECT count(*) FROM inventory.items WHERE org_id=$1`,
		"inventory_locations":          `SELECT count(*) FROM inventory.locations WHERE org_id=$1`,
		"inventory_movements":          `SELECT count(*) FROM inventory.stock_movements WHERE org_id=$1`,
		"inventory_reasons":            `SELECT count(*) FROM inventory.reasons WHERE org_id=$1`,
		"expenses":                     `SELECT count(*) FROM expenses.expenses WHERE org_id=$1`,
		"expense_providers":            `SELECT count(*) FROM expenses.providers WHERE org_id=$1`,
		"expense_lines":                `SELECT count(*) FROM expenses.expense_lines WHERE org_id=$1`,
		"expense_categories":           `SELECT count(*) FROM expenses.expense_categories WHERE org_id=$1`,
		"expense_accounts":             `SELECT count(*) FROM expenses.accounts WHERE org_id=$1`,
		"expense_attachments":          `SELECT count(*) FROM expenses.attachments WHERE org_id=$1`,
		"expense_revisions":            `SELECT count(*) FROM expenses.expense_revisions WHERE org_id=$1`,
		"expense_audit":                `SELECT count(*) FROM expenses.expense_audit WHERE org_id=$1`,
		"expense_cheques":              `SELECT count(*) FROM expenses.cheques WHERE org_id=$1`,
		"expense_reconciliations":      `SELECT count(*) FROM expenses.reconciliations WHERE org_id=$1`,
		"expense_entry_allocations":    `SELECT count(*) FROM expenses.entry_allocations WHERE org_id=$1`,
		"sales_channels":               `SELECT count(*) FROM sales.channels WHERE org_id=$1`,
		"sales_day_closes":             `SELECT count(*) FROM sales.day_closes WHERE org_id=$1`,
		"sales_day_close_revisions":    `SELECT count(*) FROM sales.day_close_revisions WHERE org_id=$1`,
		"sales_tip_payouts":            `SELECT count(*) FROM sales.tip_payouts WHERE org_id=$1`,
		"asset_classes":                `SELECT count(*) FROM assets.asset_classes WHERE org_id=$1`,
		"assets":                       `SELECT count(*) FROM assets.assets WHERE org_id=$1`,
		"asset_counts":                 `SELECT count(*) FROM assets.asset_counts WHERE org_id=$1`,
		"asset_drafts":                 `SELECT count(*) FROM assets.asset_drafts WHERE org_id=$1`,
		"people_employee_parties":      `SELECT count(*) FROM people.employee_parties WHERE org_id=$1`,
		"people_work_logs":             `SELECT count(*) FROM people.work_logs WHERE org_id=$1`,
		"people_payslips":              `SELECT count(*) FROM people.payslips WHERE org_id=$1`,
		"people_payslip_revisions":     `SELECT count(*) FROM people.payslip_revisions WHERE org_id=$1`,
		"people_advance_settlements":   `SELECT count(*) FROM people.payslip_advance_settlements WHERE org_id=$1`,
		"people_org_state":             `SELECT count(*) FROM people.org_state WHERE org_id=$1`,
		"discrepancies":                `SELECT count(*) FROM discrepancies.discrepancies WHERE org_id=$1`,
		"discrepancy_history":          `SELECT count(*) FROM discrepancies.discrepancy_history WHERE org_id=$1`,
		"discrepancy_unit_conversions": `SELECT count(*) FROM discrepancies.supplier_unit_conversions WHERE org_id=$1`,
		"import_batches":               `SELECT count(*) FROM imports.batches WHERE org_id=$1`,
		"ledger_journal_entries":       `SELECT count(*) FROM ledger.journal_entries WHERE org_id=$1`,
		"ledger_fiscal_periods":        `SELECT count(*) FROM ledger.fiscal_periods WHERE org_id=$1`,
		"notifications":                `SELECT count(*) FROM notifications.notifications WHERE org_id=$1`,
		"parties":                      `SELECT count(*) FROM parties.parties WHERE org_id=$1`,
		"rates_rate_quotes":            `SELECT count(*) FROM rates.rate_quotes`,
		"itemlogos_mappings":           `SELECT count(*) FROM itemlogos.objects WHERE org_id=$1 AND object_key IS NOT NULL`,
		"storage_registry_rows":        `SELECT count(*) FROM storageobjects.objects WHERE org_id=$1`,
		"storage_itemlogo_rows":        `SELECT count(*) FROM storageobjects.objects WHERE org_id=$1 AND source_module='itemlogos'`,
		"storage_accounts":             `SELECT count(*) FROM storageobjects.org_accounts WHERE org_id=$1`,
		"metering_storage_events":      `SELECT count(*) FROM metering.processed_events WHERE org_id=$1 AND meter='storage_bytes'`,
		"metering_storage_projections": `SELECT count(*) FROM metering.org_usage_projections WHERE org_id=$1 AND meter='storage_bytes'`,
	}
	result := make(map[string]int, len(queries))
	for name, query := range queries {
		var args []any
		if name != "rates_rate_quotes" {
			args = []any{orgID}
		}
		result[name] = seedTestCount(t, db, ctx, query, args...)
	}
	return result
}

func seedTestBuildProvider(t *testing.T, db *sql.DB, ctx context.Context, orgID uuid.UUID) *seedTestProvider {
	t.Helper()
	provider := &seedTestProvider{data: map[string]seedTestObject{}}
	type attachmentRow struct {
		key       string
		mediaType string
		size      int64
	}
	rows, err := db.QueryContext(ctx, `
		SELECT object_key, media_type, size_bytes
		FROM expenses.attachments
		WHERE org_id=$1
		ORDER BY object_key`, orgID)
	if err != nil {
		t.Fatalf("list seed attachments: %v", err)
	}
	var attachments []attachmentRow
	for rows.Next() {
		var row attachmentRow
		var size sql.NullInt64
		if err := rows.Scan(&row.key, &row.mediaType, &size); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		row.size = size.Int64
		if !size.Valid || size.Int64 <= 0 {
			_ = rows.Close()
			t.Fatalf("attachment %s has invalid size %+v", row.key, size)
		}
		attachments = append(attachments, row)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	_ = rows.Close()
	for _, row := range attachments {
		var body []byte
		switch {
		case strings.Contains(strings.ToLower(row.mediaType), "pdf"):
			body = paddedPDF(int(row.size))
		case strings.Contains(strings.ToLower(row.mediaType), "jpeg"), strings.Contains(strings.ToLower(row.mediaType), "jpg"):
			body = paddedJPEG(int(row.size))
		default:
			t.Fatalf("attachment %s has unsupported placeholder media type %q", row.key, row.mediaType)
		}
		if int64(len(body)) != row.size {
			t.Fatalf("attachment %s placeholder size = %d, want %d", row.key, len(body), row.size)
		}
		provider.data[row.key] = seedTestObject{body: body, mediaType: row.mediaType}
	}

	logoRows, err := db.QueryContext(ctx, `
		SELECT slug, object_key
		FROM itemlogos.objects
		WHERE org_id=$1 AND object_key IS NOT NULL
		ORDER BY slug`, orgID)
	if err != nil {
		t.Fatalf("list itemlogo mappings: %v", err)
	}
	for logoRows.Next() {
		var slug, key string
		if err := logoRows.Scan(&slug, &key); err != nil {
			_ = logoRows.Close()
			t.Fatal(err)
		}
		provider.data[key] = seedTestObject{body: seedTestLogoBody(slug), mediaType: "image/svg+xml"}
	}
	if err := logoRows.Err(); err != nil {
		_ = logoRows.Close()
		t.Fatal(err)
	}
	_ = logoRows.Close()
	return provider
}

func seedTestReconcile(t *testing.T, db *sql.DB, ctx context.Context, orgID uuid.UUID, provider *seedTestProvider) storageinventory.Report {
	t.Helper()
	registry := storageobjects.New(db, provider, nil).WithMeter(seedTestMeter{})
	reconciler := storageinventory.Reconciler{
		DB:       db,
		Source:   storageinventory.NewModuleSources(db, provider),
		Registry: registry,
		Objects:  provider,
	}
	report, err := reconciler.Run(ctx, []uuid.UUID{orgID}, []uuid.UUID{orgID}, true)
	if err != nil {
		t.Fatalf("storage reconcile apply: %v", err)
	}
	if len(report.Blockers) != 0 {
		t.Fatalf("storage reconcile blockers = %v", report.Blockers)
	}
	if len(report.UnknownKeys) != 0 {
		t.Fatalf("storage reconcile unknown keys = %v", report.UnknownKeys)
	}
	if len(report.Tenants) != 1 || !report.Tenants[0].Applied {
		t.Fatalf("storage reconcile report = %+v, want one applied tenant", report)
	}
	if provider.putCalls != 0 || provider.delCalls != 0 {
		t.Fatalf("reconcile mutated provider: puts=%d deletes=%d", provider.putCalls, provider.delCalls)
	}
	return report
}

func seedTestExpectedBytes(provider *seedTestProvider) int64 {
	var total int64
	for _, obj := range provider.data {
		total += int64(len(obj.body))
	}
	return total
}

func TestSeedResetReloadAndStorageBaseline(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := context.Background()
	orgID := testutil.OrgID
	orgCtx := tenancy.WithOrg(ctx, orgID)
	ref := time.Date(2026, 12, 13, 0, 0, 0, 0, tehranLoc())

	if err := runSeed(orgCtx, db, seedOptions{Mode: "full", ReferenceDate: ref}); err != nil {
		t.Fatalf("initial full seed: %v", err)
	}

	// Seed item-logo mappings for every catalog item slug, matching the legacy
	// key layout the demo bucket uses.
	slugRows, err := db.QueryContext(orgCtx, `
		SELECT DISTINCT image_slug FROM inventory.items
		WHERE org_id=$1 AND image_slug IS NOT NULL AND image_slug <> ''
		ORDER BY image_slug`, orgID)
	if err != nil {
		t.Fatalf("list item image slugs: %v", err)
	}
	var slugs []string
	for slugRows.Next() {
		var slug string
		if err := slugRows.Scan(&slug); err != nil {
			_ = slugRows.Close()
			t.Fatal(err)
		}
		slugs = append(slugs, slug)
	}
	if err := slugRows.Err(); err != nil {
		_ = slugRows.Close()
		t.Fatal(err)
	}
	_ = slugRows.Close()
	if len(slugs) == 0 {
		t.Fatal("seeded inventory has no item logo slugs")
	}
	for _, slug := range slugs {
		if _, err := db.ExecContext(orgCtx, `
			INSERT INTO itemlogos.objects (org_id, slug, object_key)
			VALUES ($1, $2, $3)`, orgID, slug, seedTestLogoKey(slug)); err != nil {
			t.Fatalf("insert itemlogo mapping %s: %v", slug, err)
		}
	}

	// Before any reconcile, the tenant has uninitialized storage and no registry.
	before := seedTestSnapshot(t, db, orgCtx, orgID)
	if before["storage_accounts"] != 0 || before["storage_registry_rows"] != 0 {
		t.Fatalf("fresh seed storage state = accounts:%d rows:%d, want 0/0", before["storage_accounts"], before["storage_registry_rows"])
	}
	if before["expenses"] == 0 || before["expense_categories"] == 0 || before["sales_channels"] == 0 {
		t.Fatalf("fresh seed core counts are empty: %+v", before)
	}
	if before["expense_attachments"] == 0 || before["itemlogos_mappings"] == 0 {
		t.Fatalf("fresh seed needs attachments and logo mappings: attachments=%d mappings=%d", before["expense_attachments"], before["itemlogos_mappings"])
	}

	provider := seedTestBuildProvider(t, db, orgCtx, orgID)
	expectedBytes := seedTestExpectedBytes(provider)
	firstReport := seedTestReconcile(t, db, orgCtx, orgID, provider)
	if firstReport.Tenants[0].Bytes != expectedBytes {
		t.Fatalf("reported bytes = %d, want %d", firstReport.Tenants[0].Bytes, expectedBytes)
	}
	if got := seedTestCount(t, db, orgCtx, `SELECT backfill_version FROM storageobjects.org_accounts WHERE org_id=$1`, orgID); got != 1 {
		t.Fatalf("backfill_version after first reconcile = %d, want 1", got)
	}
	if got := seedTestCount(t, db, orgCtx, `SELECT count(*) FROM storageobjects.objects WHERE org_id=$1`, orgID); got != len(provider.data) {
		t.Fatalf("registry rows = %d, want %d", got, len(provider.data))
	}
	if got := seedTestCount(t, db, orgCtx, `SELECT value FROM metering.org_usage_projections WHERE org_id=$1 AND meter='storage_bytes'`, orgID); int64(got) != expectedBytes {
		t.Fatalf("storage projection = %d, want %d", got, expectedBytes)
	}

	// Simulate one managed item-logo upload whose operation ID differs from
	// reconciliation's legacy import. Reset preserves it and a later reconcile
	// must not conflict.
	var managedKey string
	if err := db.QueryRowContext(orgCtx, `
		SELECT object_key FROM storageobjects.objects
		WHERE org_id=$1 AND source_module='itemlogos'
		ORDER BY object_key LIMIT 1`, orgID).Scan(&managedKey); err != nil {
		t.Fatalf("pick managed logo row: %v", err)
	}
	managedFingerprint := hex.EncodeToString(sha256.New().Sum(nil))
	if _, err := db.ExecContext(orgCtx, `
		UPDATE storageobjects.objects
		SET operation_id='itemlogo:managed-reset-test', input_fingerprint=$2
		WHERE org_id=$1 AND object_key=$3`, orgID, managedFingerprint, managedKey); err != nil {
		t.Fatalf("mark managed logo row: %v", err)
	}
	initial := seedTestSnapshot(t, db, orgCtx, orgID)
	if initial["storage_registry_rows"] != len(provider.data) || initial["storage_itemlogo_rows"] != len(slugs) {
		t.Fatalf("initial storage snapshot = %+v, want registry %d and logos %d", initial, len(provider.data), len(slugs))
	}

	// Factory reset then full seed reload.
	resetSvc := &tenantdata.Service{DB: db}
	resetRes, err := resetSvc.Reset(orgCtx, orgID, "seed-reset-test", "integration test reset")
	if err != nil {
		t.Fatalf("tenant factory reset: %v", err)
	}
	if resetRes.Action != "reset" || len(resetRes.Sites) != 1 || resetRes.Sites[0] != "مرکز اصلی" {
		t.Fatalf("reset result = %+v, want initial site مرکز اصلی", resetRes)
	}

	afterReset := seedTestSnapshot(t, db, orgCtx, orgID)
	for name, count := range afterReset {
		switch name {
		case "sites":
			if count != 1 {
				t.Errorf("sites after reset = %d, want 1", count)
			}
		case "itemlogos_mappings":
			if count != len(slugs) {
				t.Errorf("itemlogos mappings after reset = %d, want %d", count, len(slugs))
			}
		case "storage_registry_rows", "storage_itemlogo_rows":
			if count != len(slugs) {
				t.Errorf("%s after reset = %d, want preserved %d logos", name, count, len(slugs))
			}
		case "storage_accounts":
			if count != 1 {
				t.Errorf("storage accounts after reset = %d, want 1 uninitialized account", count)
			}
		case "rates_rate_quotes":
			if count != before["rates_rate_quotes"] {
				t.Errorf("rate quotes after reset = %d, want preserved %d", count, before["rates_rate_quotes"])
			}
		default:
			if count != 0 {
				t.Errorf("%s after reset = %d, want 0", name, count)
			}
		}
	}
	if name := seedTestString(t, db, orgCtx, `SELECT name FROM structure.sites WHERE org_id=$1`, orgID); name != "مرکز اصلی" {
		t.Errorf("initial site after reset = %q, want مرکز اصلی", name)
	}
	if version := seedTestCount(t, db, orgCtx, `SELECT backfill_version FROM storageobjects.org_accounts WHERE org_id=$1`, orgID); version != 0 {
		t.Errorf("backfill_version after reset = %d, want 0", version)
	}
	if backed := seedTestCount(t, db, orgCtx, `SELECT count(*) FROM storageobjects.org_accounts WHERE org_id=$1 AND backfilled_at IS NULL`, orgID); backed != 1 {
		t.Errorf("backfilled_at after reset not cleared: count=%d", backed)
	}
	if op := seedTestString(t, db, orgCtx, `SELECT operation_id FROM storageobjects.objects WHERE org_id=$1 AND object_key=$2`, orgID, managedKey); op != "itemlogo:managed-reset-test" {
		t.Errorf("preserved managed logo operation_id = %q, want itemlogo:managed-reset-test", op)
	}
	if disabled := seedTestCount(t, db, orgCtx, `
		SELECT count(*) FROM pg_trigger
		WHERE tgname LIKE '%append_only%' AND NOT tgisinternal AND tgenabled <> 'O'`); disabled != 0 {
		t.Errorf("append-only triggers not enabled after reset: %d", disabled)
	}
	if totalTriggers := seedTestCount(t, db, orgCtx, `
		SELECT count(*) FROM pg_trigger
		WHERE tgname LIKE '%append_only%' AND NOT tgisinternal`); totalTriggers == 0 {
		t.Error("no append-only triggers found after reset")
	}

	// Reloading full seed after reset must restore the same module coverage.
	if err := runSeed(orgCtx, db, seedOptions{Mode: "full", ReferenceDate: ref}); err != nil {
		t.Fatalf("full seed after reset: %v", err)
	}
	afterReload := seedTestSnapshot(t, db, orgCtx, orgID)
	for name, want := range before {
		if name == "storage_registry_rows" || name == "storage_itemlogo_rows" || name == "storage_accounts" || name == "metering_storage_events" || name == "metering_storage_projections" || strings.HasPrefix(name, "itemlogos_") {
			continue
		}
		if afterReload[name] != want {
			t.Errorf("%s after reset+seed = %d, want initial %d", name, afterReload[name], want)
		}
	}
	if afterReload["itemlogos_mappings"] != len(slugs) {
		t.Errorf("itemlogos mappings after reload = %d, want preserved %d", afterReload["itemlogos_mappings"], len(slugs))
	}

	// A second reconcile applies the reseeded attachments over preserved logo
	// rows and re-establishes the storage baseline from the fresh projection.
	provider2 := seedTestBuildProvider(t, db, orgCtx, orgID)
	expectedBytes2 := seedTestExpectedBytes(provider2)
	secondReport := seedTestReconcile(t, db, orgCtx, orgID, provider2)
	if secondReport.Tenants[0].Bytes != expectedBytes2 {
		t.Fatalf("second reconcile bytes = %d, want %d", secondReport.Tenants[0].Bytes, expectedBytes2)
	}
	if version := seedTestCount(t, db, orgCtx, `SELECT backfill_version FROM storageobjects.org_accounts WHERE org_id=$1`, orgID); version != 1 {
		t.Fatalf("backfill_version after second reconcile = %d, want 1", version)
	}
	if got := seedTestCount(t, db, orgCtx, `SELECT value FROM metering.org_usage_projections WHERE org_id=$1 AND meter='storage_bytes'`, orgID); int64(got) != expectedBytes2 {
		t.Fatalf("second storage projection = %d, want %d", got, expectedBytes2)
	}
	if got := seedTestCount(t, db, orgCtx, `SELECT count(*) FROM storageobjects.objects WHERE org_id=$1`, orgID); got != len(provider2.data) {
		t.Fatalf("registry rows after second reconcile = %d, want %d", got, len(provider2.data))
	}
	if op := seedTestString(t, db, orgCtx, `SELECT operation_id FROM storageobjects.objects WHERE org_id=$1 AND object_key=$2`, orgID, managedKey); op != "itemlogo:managed-reset-test" {
		t.Errorf("managed logo operation_id after second reconcile = %q, want itemlogo:managed-reset-test", op)
	}

	// A third reconcile on an initialized tenant is a no-op.
	thirdRegistry := storageobjects.New(db, provider2, nil).WithMeter(seedTestMeter{})
	third, err := (storageinventory.Reconciler{
		DB:       db,
		Source:   storageinventory.NewModuleSources(db, provider2),
		Registry: thirdRegistry,
		Objects:  provider2,
	}).Run(orgCtx, []uuid.UUID{orgID}, []uuid.UUID{orgID}, true)
	if err != nil || len(third.Blockers) != 0 || len(third.UnknownKeys) != 0 {
		t.Fatalf("third reconcile = %+v, %v", third, err)
	}
	if len(third.Tenants) != 1 || third.Tenants[0].Applied || !third.Tenants[0].Initialized {
		t.Fatalf("third reconcile tenant = %+v, want initialized and not applied", third.Tenants)
	}
}

func seedTestString(t *testing.T, db *sql.DB, ctx context.Context, query string, args ...any) string {
	t.Helper()
	var value string
	if err := db.QueryRowContext(ctx, query, args...).Scan(&value); err != nil {
		t.Fatalf("string query %q: %v", query, err)
	}
	return value
}

func TestSeedAttachmentPlaceholdersExactSizeAndStructure(t *testing.T) {
	for _, size := range []int{15, 16, 17, 20, 100, 237, 180000} {
		body := paddedPDF(size)
		if len(body) != size {
			t.Errorf("paddedPDF(%d) len = %d", size, len(body))
		}
		if !bytes.HasPrefix(body, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(body, []byte("%%EOF\n")) {
			t.Errorf("paddedPDF(%d) missing PDF header/footer", size)
		}
		inner := body[len("%PDF-1.4\n") : len(body)-len("%%EOF\n")]
		for _, line := range bytes.Split(bytes.TrimSuffix(inner, []byte("\n")), []byte("\n")) {
			if len(line) == 0 {
				continue
			}
			if line[0] != '%' {
				t.Errorf("paddedPDF(%d) line does not start with comment marker: %q", size, line)
				break
			}
		}
	}

	for _, size := range []int{22, 23, 24, 25, 26, 27, 30, 1000, 95000, 180000, 70000} {
		body := paddedJPEG(size)
		if len(body) != size {
			t.Errorf("paddedJPEG(%d) len = %d", size, len(body))
		}
		if len(body) < 22 || body[0] != 0xff || body[1] != 0xd8 || body[len(body)-2] != 0xff || body[len(body)-1] != 0xd9 {
			t.Errorf("paddedJPEG(%d) missing SOI/EOI", size)
		}
		if !bytes.Contains(body, []byte("JFIF")) {
			t.Errorf("paddedJPEG(%d) missing JFIF marker", size)
		}
	}
}
