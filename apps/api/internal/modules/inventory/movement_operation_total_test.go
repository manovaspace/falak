package inventory

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
)

// TestMovementOperationTotalCountsBatchesOnce pins the list contract: total
// counts ledger rows (paging depends on it) while op_total counts whole
// operations, so a multi-line batch reports once and a legacy row without a
// batch counts as its own operation.
func TestMovementOperationTotalCountsBatchesOnce(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx := testContext()
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := newTestStore(db)

	const (
		itemAID = "f1000000-0000-0000-0000-000000000001"
		itemBID = "f1000000-0000-0000-0000-000000000002"
		locID   = "a1111111-1111-1111-1111-111111111111"
		batchID = "f2000000-0000-0000-0000-000000000001"
	)

	if _, err := db.ExecContext(ctx, `
		INSERT INTO items (id,category_id,sku,name_fa,name_en,unit,is_active,org_id)
		VALUES
			($1,'11111111-1111-1111-1111-111111111111','TEST-OP-A','کالای الف','Operation Item A','kg',TRUE,$3),
			($2,'11111111-1111-1111-1111-111111111111','TEST-OP-B','کالای ب','Operation Item B','kg',TRUE,$3)`, itemAID, itemBID, testOrg); err != nil {
		t.Fatalf("insert item fixtures: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO inventory_movement_batches (id,request_id,request_hash,action,operator_id,org_id) VALUES ($1,$2,repeat('a',64),'receive','fixture',$3)`, batchID, "f2000000-0000-0000-0000-000000000002", testOrg); err != nil {
		t.Fatalf("insert movement batch fixture: %v", err)
	}
	base := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	insertMovement := func(id, itemID, kind string, quantity float64, at time.Time, batch string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, `
			INSERT INTO stock_movements (id,item_id,location_id,movement_type,quantity,batch_id,operator_id,operator_name,created_at,org_id)
			VALUES ($1,$2,$3,$4,$5,$6,'staff-1','Fixture Operator',$7,$8)`, id, itemID, locID, kind, quantity, nullableUUID(batch), at, testOrg); err != nil {
			t.Fatalf("insert %s movement: %v", kind, err)
		}
	}
	// One batch, three ledger lines, one operation.
	insertMovement("f3000000-0000-0000-0000-000000000001", itemAID, "INBOUND", 3, base, batchID)
	insertMovement("f3000000-0000-0000-0000-000000000002", itemBID, "INBOUND", 2, base, batchID)
	insertMovement("f3000000-0000-0000-0000-000000000003", itemAID, "CONSUME", -1, base, batchID)
	// Legacy row without a batch: its own operation.
	insertMovement("f3000000-0000-0000-0000-000000000004", itemBID, "INBOUND", 5, base.Add(time.Hour), "")

	itemA, itemB := uuid.MustParse(itemAID), uuid.MustParse(itemBID)
	batch := uuid.MustParse(batchID)
	cases := []struct {
		name     string
		filter   MovementFilters
		page     pagination.Params
		wantRows int
		wantOps  int
	}{
		{"all rows", MovementFilters{}, pagination.Params{Page: 1, PageSize: 100}, 4, 2},
		{"first page", MovementFilters{}, pagination.Params{Page: 1, PageSize: 2}, 4, 2},
		{"second page", MovementFilters{}, pagination.Params{Page: 2, PageSize: 2}, 4, 2},
		{"one batch", MovementFilters{TransactionID: &batch}, pagination.Params{Page: 1, PageSize: 100}, 3, 1},
		{"one item inside the batch", MovementFilters{ItemIDs: []uuid.UUID{itemA}}, pagination.Params{Page: 1, PageSize: 100}, 2, 1},
		{"batched and legacy rows", MovementFilters{ItemIDs: []uuid.UUID{itemB}}, pagination.Params{Page: 1, PageSize: 100}, 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, err := store.GetMovements(ctx, tc.page, tc.filter)
			if err != nil {
				t.Fatalf("get movements: %v", err)
			}
			if page.Total != tc.wantRows {
				t.Errorf("total = %d, want %d rows", page.Total, tc.wantRows)
			}
			if page.OperationTotal != tc.wantOps {
				t.Errorf("op_total = %d, want %d operations", page.OperationTotal, tc.wantOps)
			}
		})
	}
}
