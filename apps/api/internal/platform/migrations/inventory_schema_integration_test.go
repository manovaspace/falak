package migrations

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	"github.com/pressly/goose/v3"
)

// TestInventorySchemaAdoptionAndRollback prepares a database at the previous
// migration revision with a catalog row and stock movements, applies the
// inventory schema move, proves the rows are intact and reachable through the
// store, proves a second Up is a no-op, and proves Down returns the tables to
// public with the rows unchanged.
func TestInventorySchemaAdoptionAndRollback(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 17); err != nil {
		t.Fatalf("apply previous schema revision: %v", err)
	}

	categoryID := uuid.New()
	locationID := uuid.New()
	itemID := uuid.New()
	batchID := uuid.New()
	requestID := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO public.categories(id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active)
		VALUES($1,'schema-category','دسته','Schema Category','package',0,'c_schema_category',0,TRUE)`, categoryID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.locations(id,code,name_fa,name_en,type,path,is_active,is_facility,zone_slug,class_slug,storage_capability)
		VALUES($1,'SCHEMA-LOC','مکان','Schema Location','STORAGE',text2ltree('schema_loc'),TRUE,FALSE,'inventory_storage','perishable','ambient')`, locationID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.items(id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,is_active)
		VALUES($1,$2,'SCHEMA-SKU','کالا','Schema Item','kg',1,2,10,'ambient',TRUE)`, itemID, categoryID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.item_location_settings(id,item_id,location_id,min_threshold,warn_threshold,target_stock)
		VALUES($1,$2,$3,1,2,10)`, uuid.New(), itemID, locationID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.reasons(id,slug,name_fa,name_en,type,is_other,is_active)
		VALUES($1,'schema-reason','دلیل','Schema Reason','waste',FALSE,TRUE)`, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.inventory_movement_batches(id,request_id,request_hash,action,operator_id)
		VALUES($1,$2,repeat('a',64),'receive','schema-operator')`, batchID, requestID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.stock_movements(id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,created_at)
		VALUES($1,$2,$3,'INBOUND',10,$4,$5,'schema-operator','Schema Operator',now())`, uuid.New(), itemID, locationID, batchID.String(), batchID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO public.stock_movements(id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,created_at)
		VALUES($1,$2,$3,'CONSUME',-3,$4,$5,'schema-operator','Schema Operator',now())`, uuid.New(), itemID, locationID, batchID.String(), batchID); err != nil {
		t.Fatal(err)
	}
	// A trigger and a sequence owned by a column must follow their table. The
	// inventory tables themselves define neither today, so the test adds one of
	// each before the move instead of only asserting the current absence.
	if _, err := db.ExecContext(ctx, `CREATE SEQUENCE public.items_schema_probe_seq OWNED BY public.items.id`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE FUNCTION public.items_schema_probe() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER items_schema_probe BEFORE UPDATE ON public.items FOR EACH ROW EXECUTE FUNCTION public.items_schema_probe()`); err != nil {
		t.Fatal(err)
	}

	if err := goose.UpTo(db, ".", 18); err != nil {
		t.Fatalf("apply inventory schema migration: %v", err)
	}
	for _, table := range []string{"categories", "locations", "items", "item_location_settings", "inventory_movement_batches", "stock_movements", "reasons"} {
		assertRelation(t, db, "public", table, false)
		assertRelation(t, db, "inventory", table, true)
	}

	// The store is organization-scoped, so apply through the org_id expand step
	// before reading. The rows inserted above are backfilled to the default
	// organization by 00019. Apply the current schema too: the store reads the
	// extras column introduced by 00033.
	if err := goose.UpTo(db, ".", 33); err != nil {
		t.Fatalf("apply organization columns: %v", err)
	}
	storeCtx := tenancy.WithOrg(ctx, config.DefaultOrganizationID)

	// The rows are intact and reachable through the store with qualified names.
	store := inventory.NewPostgresStore(db, schemaInventoryIdentity{})
	items, err := store.GetItems(storeCtx, pagination.Params{Page: 1, PageSize: 10}, inventory.ItemFilters{})
	if err != nil {
		t.Fatalf("store items after Up: %v", err)
	}
	if items.Total != 1 || items.Items[0].ID != itemID || items.Items[0].CategorySlug != "schema-category" {
		t.Fatalf("store items after Up = %+v", items)
	}
	balances, err := store.GetInventoryBalances(storeCtx, pagination.Params{Page: 1, PageSize: 10}, inventory.BalanceFilters{ItemID: &itemID, LocationID: &locationID})
	if err != nil {
		t.Fatalf("store balances after Up: %v", err)
	}
	if balances.Total != 1 || balances.Items[0].CurrentStock != 7 {
		t.Fatalf("store balances after Up = %+v", balances)
	}
	movements, err := store.GetMovements(storeCtx, pagination.Params{Page: 1, PageSize: 10}, inventory.MovementFilters{ItemID: &itemID})
	if err != nil {
		t.Fatalf("store movements after Up: %v", err)
	}
	if movements.Total != 2 {
		t.Fatalf("store movements after Up = %+v", movements)
	}
	settings, err := store.GetLocationSettings(storeCtx, pagination.Params{Page: 1, PageSize: 10}, inventory.LocationSettingsFilters{ItemID: &itemID})
	if err != nil {
		t.Fatalf("store location settings after Up: %v", err)
	}
	if settings.Total != 1 || settings.Items[0].TargetStock != 10 {
		t.Fatalf("store location settings after Up = %+v", settings)
	}

	// Indexes and constraints follow their table.
	assertIndexSchema(t, db, "categories_path_idx", "inventory")
	assertIndexSchema(t, db, "items_sku_key", "inventory")
	assertIndexSchema(t, db, "items_name_fa_trgm_idx", "inventory")
	assertIndexSchema(t, db, "stock_movements_batch_idx", "inventory")
	assertIndexSchema(t, db, "inventory_movement_batches_request_id_key", "inventory")
	assertConstraintSchema(t, db, "items_pkey", "inventory")
	assertConstraintSchema(t, db, "items_org_category_fkey", "inventory")
	assertConstraintSchema(t, db, "stock_movements_org_batch_fkey", "inventory")
	assertConstraintSchema(t, db, "reasons_type_check", "inventory")
	assertTriggerOnSchema(t, db, "inventory", "items", "items_schema_probe")
	assertSequenceSchema(t, db, "items_schema_probe_seq", "inventory")

	// Re-running the Up section is a no-op.
	up := migrationSection(t, "00018_inventory_schema.sql", "Up")
	for _, statement := range up {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("second Up failed on %q: %v", statement, err)
		}
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM inventory.stock_movements`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("second Up changed movements: count=%d err=%v", count, err)
	}

	// Down restores the previous shape and keeps every row.
	if err := goose.DownTo(db, ".", 17); err != nil {
		t.Fatalf("roll back inventory schema migration: %v", err)
	}
	for _, table := range []string{"categories", "locations", "items", "item_location_settings", "inventory_movement_batches", "stock_movements", "reasons"} {
		assertRelation(t, db, "public", table, true)
		assertRelation(t, db, "inventory", table, false)
	}
	assertIndexSchema(t, db, "categories_path_idx", "public")
	assertIndexSchema(t, db, "items_sku_key", "public")
	assertTriggerOnSchema(t, db, "public", "items", "items_schema_probe")
	assertSequenceSchema(t, db, "items_schema_probe_seq", "public")
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.stock_movements`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("movements after Down: count=%d err=%v", count, err)
	}
	var balance string
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(SUM(quantity),0)::text FROM public.stock_movements WHERE item_id=$1`, itemID).Scan(&balance); err != nil {
		t.Fatalf("read balance after Down: %v", err)
	}
	if balance != "7.000" {
		t.Fatalf("balance after Down = %q, want 7.000", balance)
	}
	var target string
	if err := db.QueryRowContext(ctx, `SELECT target_stock::text FROM public.item_location_settings WHERE item_id=$1`, itemID).Scan(&target); err != nil {
		t.Fatalf("read settings after Down: %v", err)
	}
	if target != "10.000" {
		t.Fatalf("settings after Down = %q, want 10.000", target)
	}
}

// schemaInventoryIdentity is the inventory test's display-name port. It keeps
// the schema adoption test independent of the identity schema.
type schemaInventoryIdentity struct{}

func (schemaInventoryIdentity) DisplayName(context.Context, string) (string, error) {
	return "Schema Operator", nil
}

func (schemaInventoryIdentity) DisplayNames(_ context.Context, subjects []string) (map[string]string, error) {
	names := make(map[string]string, len(subjects))
	for _, subject := range subjects {
		names[subject] = "Schema Operator"
	}
	return names, nil
}

func (schemaInventoryIdentity) SubjectsMatching(context.Context, string) ([]string, error) {
	return nil, nil
}

// assertTriggerOnSchema checks that a trigger is attached to one table in one
// schema. The inventory adoption test adds its own trigger, so the assertion
// proves the move carries triggers with their table instead of relying on a
// trigger the product happens to define today.
func assertTriggerOnSchema(t *testing.T, db *sql.DB, schema, table, trigger string) {
	t.Helper()
	var got string
	if err := db.QueryRow(`
		SELECT t.tgname FROM pg_trigger t
		JOIN pg_class c ON c.oid=t.tgrelid
		JOIN pg_namespace n ON n.oid=c.relnamespace
		WHERE n.nspname=$1 AND c.relname=$2 AND t.tgname=$3 AND NOT t.tgisinternal`, schema, table, trigger).Scan(&got); err != nil {
		t.Fatalf("trigger %s on %s.%s: %v", trigger, schema, table, err)
	}
}

// assertSequenceSchema checks the schema of a named sequence. A sequence owned
// by a table column must move with that table.
func assertSequenceSchema(t *testing.T, db *sql.DB, sequence, want string) {
	t.Helper()
	var schema string
	if err := db.QueryRow(`
		SELECT n.nspname FROM pg_class c
		JOIN pg_namespace n ON n.oid=c.relnamespace
		WHERE c.relkind='S' AND c.relname=$1`, sequence).Scan(&schema); err != nil {
		t.Fatalf("sequence %s: %v", sequence, err)
	}
	if schema != want {
		t.Fatalf("sequence %s schema = %q, want %q", sequence, schema, want)
	}
}
