package migrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

// orgIDTenantTables is the classification recorded in docs/migrations.md under
// "Tenancy". Every row in these tables belongs to one organization.
var orgIDTenantTables = []struct{ schema, table string }{
	{"receipts", "receipt_categories"},
	{"receipts", "exchange_rates"},
	{"receipts", "receipts"},
	{"receipts", "receipt_payments"},
	{"inventory", "categories"},
	{"inventory", "locations"},
	{"inventory", "items"},
	{"inventory", "item_location_settings"},
	{"inventory", "inventory_movement_batches"},
	{"inventory", "stock_movements"},
	{"inventory", "reasons"},
	{"identity", "fryto_access_subjects"},
	{"identity", "fryto_user_roles"},
}

// orgIDGlobalTables is the reference data that is identical for every customer
// and is not edited by one, so it keeps no org_id.
var orgIDGlobalTables = []struct{ schema, table string }{
	{"receipts", "currencies"},
	{"receipts", "currency_denominations"},
}

func TestOrgIDExpandBackfillsTenantTables(t *testing.T) {
	orgID := uuid.NewString()
	db := testutil.OpenPostgresWithRuntimeParams(t, map[string]string{DefaultOrgIDSetting: orgID})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 18); err != nil {
		t.Fatalf("apply previous schema revision: %v", err)
	}
	seedOrgIDFixtures(t, ctx, db)

	if err := goose.UpTo(db, ".", 20); err != nil {
		t.Fatalf("apply org_id expand migrations: %v", err)
	}

	for _, table := range orgIDTenantTables {
		assertOrgIDColumn(t, db, table.schema, table.table, true)
		assertOrgIDBackfill(t, db, table.schema, table.table, orgID)
	}
	for _, table := range orgIDGlobalTables {
		assertOrgIDColumn(t, db, table.schema, table.table, false)
	}

	// 00020 adds the concurrent org_id indexes on the large ledgers.
	assertIndexSchema(t, db, "stock_movements_org_id_idx", "inventory")
	assertIndexSchema(t, db, "receipts_org_id_idx", "receipts")
	assertIndexSchema(t, db, "receipt_payments_org_id_idx", "receipts")
}

func TestOrgIDExpandRequiresDefaultOrgID(t *testing.T) {
	db := testutil.OpenPostgresWithoutDefaultOrgID(t)

	configureGoose(t)
	if err := goose.UpTo(db, ".", 18); err != nil {
		t.Fatalf("apply previous schema revision: %v", err)
	}

	required, err := DefaultOrgIDRequired(db)
	if err != nil {
		t.Fatal(err)
	}
	if !required {
		t.Fatal("DefaultOrgIDRequired() = false at revision 18, want true")
	}

	err = PrepareDefaultOrgID(db, "")
	if !errors.Is(err, ErrDefaultOrgIDRequired) {
		t.Fatalf("PrepareDefaultOrgID() error = %v, want ErrDefaultOrgIDRequired", err)
	}
	if !strings.Contains(err.Error(), "DEFAULT_ORG_ID") {
		t.Fatalf("clear error does not name DEFAULT_ORG_ID: %v", err)
	}

	// The migration itself refuses to run without the setting, so an operator
	// who bypasses cmd/migrate still gets a clear failure.
	err = goose.UpTo(db, ".", 19)
	if err == nil {
		t.Fatal("migration 00019 ran without fryto.default_org_id")
	}
	if !strings.Contains(err.Error(), DefaultOrgIDSetting) {
		t.Fatalf("migration error does not name %s: %v", DefaultOrgIDSetting, err)
	}

	// A valid value clears the requirement and the migration applies.
	orgID := uuid.NewString()
	if err := PrepareDefaultOrgID(db, orgID); err != nil {
		t.Fatalf("PrepareDefaultOrgID() with a value: %v", err)
	}
	if err := goose.UpTo(db, ".", 19); err != nil {
		t.Fatalf("apply migration 00019: %v", err)
	}
	required, err = DefaultOrgIDRequired(db)
	if err != nil {
		t.Fatal(err)
	}
	if required {
		t.Fatal("DefaultOrgIDRequired() = true at revision 19, want false")
	}
}

func TestOrgIDExpandDownThenUpIsClean(t *testing.T) {
	orgID := uuid.NewString()
	db := testutil.OpenPostgresWithRuntimeParams(t, map[string]string{DefaultOrgIDSetting: orgID})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	configureGoose(t)
	if err := goose.UpTo(db, ".", 18); err != nil {
		t.Fatalf("apply previous schema revision: %v", err)
	}
	seedOrgIDFixtures(t, ctx, db)

	if err := goose.UpTo(db, ".", 20); err != nil {
		t.Fatalf("apply org_id expand migrations: %v", err)
	}

	if err := goose.DownTo(db, ".", 18); err != nil {
		t.Fatalf("roll back org_id expand migrations: %v", err)
	}
	for _, table := range orgIDTenantTables {
		assertOrgIDColumn(t, db, table.schema, table.table, false)
	}
	for _, index := range []string{"stock_movements_org_id_idx", "receipts_org_id_idx", "receipt_payments_org_id_idx"} {
		assertIndexAbsent(t, db, index)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM inventory.stock_movements`).Scan(&count); err != nil {
		t.Fatalf("read movements after Down: %v", err)
	}
	if count != 1 {
		t.Fatalf("movements after Down = %d, want 1", count)
	}

	if err := goose.UpTo(db, ".", 20); err != nil {
		t.Fatalf("re-apply org_id expand migrations: %v", err)
	}
	for _, table := range orgIDTenantTables {
		assertOrgIDColumn(t, db, table.schema, table.table, true)
		assertOrgIDBackfill(t, db, table.schema, table.table, orgID)
	}
	assertIndexSchema(t, db, "stock_movements_org_id_idx", "inventory")
	assertIndexSchema(t, db, "receipts_org_id_idx", "receipts")
	assertIndexSchema(t, db, "receipt_payments_org_id_idx", "receipts")
}

func configureGoose(t *testing.T) {
	t.Helper()
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
}

// seedOrgIDFixtures writes one row into every tenant-owned table at revision
// 18 so the backfill assertion covers every table, including the seeded
// catalog rows that already exist.
func seedOrgIDFixtures(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()

	categoryID := uuid.New()
	locationID := uuid.New()
	itemID := uuid.New()
	batchID := uuid.New()
	receiptCategoryID := uuid.New()
	receiptID := uuid.New()

	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.categories(id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active)
		VALUES($1,'org-id-schema-category','دسته','Org ID Schema Category','package',0,'c_org_id_schema_category',0,TRUE)`, categoryID); err != nil {
		t.Fatalf("insert inventory.categories: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.locations(id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability)
		VALUES($1,'ORG-ID-SCHEMA-LOC','مکان','Org ID Schema Location','STORAGE',text2ltree('org_id_schema_loc'),TRUE,FALSE,'inventory_storage','perishable','ambient')`, locationID); err != nil {
		t.Fatalf("insert inventory.locations: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.items(id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,is_active)
		VALUES($1,$2,'ORG-ID-SCHEMA-SKU','کالا','Org ID Schema Item','kg',1,2,10,'ambient',TRUE)`, itemID, categoryID); err != nil {
		t.Fatalf("insert inventory.items: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.item_location_settings(id,item_id,location_id,min_threshold,warn_threshold,target_stock)
		VALUES($1,$2,$3,1,2,10)`, uuid.New(), itemID, locationID); err != nil {
		t.Fatalf("insert inventory.item_location_settings: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.reasons(id,slug,name_fa,name_en,type,is_other,is_active)
		VALUES($1,'org-id-schema-reason','دلیل','Org ID Schema Reason','waste',FALSE,TRUE)`, uuid.New()); err != nil {
		t.Fatalf("insert inventory.reasons: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.inventory_movement_batches(id,request_id,request_hash,action,operator_id)
		VALUES($1,$2,repeat('c',64),'receive','org-id-schema-operator')`, batchID, uuid.New()); err != nil {
		t.Fatalf("insert inventory.inventory_movement_batches: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory.stock_movements(id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,created_at)
		VALUES($1,$2,$3,'INBOUND',10,$4,$5,'org-id-schema-operator','Org ID Schema Operator',now())`, uuid.New(), itemID, locationID, batchID.String(), batchID); err != nil {
		t.Fatalf("insert inventory.stock_movements: %v", err)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO identity.fryto_access_subjects(subject_id,display_name)
		VALUES('org-id-schema-user','Org ID Schema User')`); err != nil {
		t.Fatalf("insert identity.fryto_access_subjects: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by)
		VALUES('org-id-schema-user','admin','org-id-schema-bootstrap')`); err != nil {
		t.Fatalf("insert identity.fryto_user_roles: %v", err)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipt_categories(id,slug,name_fa,name_en,sort_order,is_active)
		VALUES($1,'org-id-schema-receipt-category','دسته','Org ID Schema Receipt Category',0,TRUE)`, receiptCategoryID); err != nil {
		t.Fatalf("insert receipts.receipt_categories: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.exchange_rates(id,base_currency,quote_currency,rate,effective_at,source)
		VALUES($1,'IRR','IRR',1,now(),'org-id-schema')`, uuid.New()); err != nil {
		t.Fatalf("insert receipts.exchange_rates: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipts(id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject)
		VALUES($1,'org id schema receipt',$2,'IRR','toman','10','100',now(),'org-id-schema-user')`, receiptID, receiptCategoryID); err != nil {
		t.Fatalf("insert receipts.receipts: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipt_payments(id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject)
		VALUES($1,$2,'5','50',now(),'cash','org-id-schema-user')`, uuid.New(), receiptID); err != nil {
		t.Fatalf("insert receipts.receipt_payments: %v", err)
	}
}

func assertOrgIDColumn(t *testing.T, db *sql.DB, schema, table string, want bool) {
	t.Helper()
	var count int
	if err := db.QueryRow(`
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema=$1 AND table_name=$2 AND column_name='org_id'`, schema, table).Scan(&count); err != nil {
		t.Fatalf("read org_id column for %s.%s: %v", schema, table, err)
	}
	if got := count == 1; got != want {
		t.Fatalf("%s.%s has org_id = %t, want %t", schema, table, got, want)
	}
}

func assertOrgIDBackfill(t *testing.T, db *sql.DB, schema, table, orgID string) {
	t.Helper()
	var total, missing, wrong int
	query := fmt.Sprintf(`SELECT count(*), count(*) FILTER (WHERE org_id IS NULL), count(*) FILTER (WHERE org_id IS DISTINCT FROM $1::uuid) FROM %s.%s`, schema, table)
	if err := db.QueryRow(query, orgID).Scan(&total, &missing, &wrong); err != nil {
		t.Fatalf("check backfill for %s.%s: %v", schema, table, err)
	}
	if total == 0 {
		t.Fatalf("%s.%s has no rows to check", schema, table)
	}
	if missing != 0 || wrong != 0 {
		t.Fatalf("%s.%s backfill: %d/%d rows NULL, %d rows with another org", schema, table, missing, total, wrong)
	}
}

func assertIndexAbsent(t *testing.T, db *sql.DB, index string) {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM pg_indexes WHERE indexname=$1`, index).Scan(&count); err != nil {
		t.Fatalf("check index %s: %v", index, err)
	}
	if count != 0 {
		t.Fatalf("index %s still exists after Down", index)
	}
}
