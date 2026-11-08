package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	"github.com/pressly/goose/v3"
)

// TestOrgIDContractScopesKeysAndEnforcesRLS proves the two contract keys and
// the row-level policy together: two organizations may share a subject and an
// idempotency key, and a restricted role sees only the organization in
// app.org_id. It also proves the narrow SECURITY DEFINER reads still see every
// organization and that a missing app.org_id fails closed.
func TestOrgIDContractScopesKeysAndEnforcesRLS(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// The legacy identity.user_roles table is written at revision 37; 00038
	// drops it, so the rest of the schema is applied after that fixture.
	configureGoose(t)
	if err := goose.UpTo(db, ".", 37); err != nil {
		t.Fatalf("apply migrations up to 37: %v", err)
	}

	orgA := testutil.OrgID
	orgB := uuid.New()
	subject := "shared-contract-subject"
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.access_subjects(subject_id,org_id) VALUES($1,$2),($1,$3)`, subject, orgA, orgB); err != nil {
		t.Fatalf("insert same subject in two organizations: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.user_roles(subject_id,role,assigned_by,org_id) VALUES($1,'admin','test',$2),($1,'admin','test',$3)`, subject, orgA, orgB); err != nil {
		t.Fatalf("insert same role in two organizations: %v", err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	categoryB := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipt_categories(id,org_id,slug,name_fa,name_en,sort_order) VALUES($1,$2,'contract-b','دسته','Contract B',1)`, categoryB, orgB); err != nil {
		t.Fatalf("insert organization B category: %v", err)
	}
	receiptA, receiptB := uuid.New(), uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipts(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject)
		VALUES($1,$2,'A','c1111111-1111-1111-1111-111111111111','IRR','toman','10','100',now(),$3),($4,$5,'B',$6,'IRR','toman','10','100',now(),$3)`,
		receiptA, orgA, subject, receiptB, orgB, categoryB); err != nil {
		t.Fatalf("insert receipts in two organizations: %v", err)
	}
	const sharedKey = "shared-contract-key"
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipt_payments(id,org_id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
		VALUES($1,$2,$3,'1','10',now(),'cash',$4,$5)`,
		uuid.New(), orgA, receiptA, subject, sharedKey); err != nil {
		t.Fatalf("insert organization A payment: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipt_payments(id,org_id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
		VALUES($1,$2,$3,'1','10',now(),'cash',$4,$5)`,
		uuid.New(), orgB, receiptB, subject, sharedKey); err != nil {
		t.Fatalf("insert organization B payment with the same key: %v", err)
	}
	var paymentRows int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM receipts.receipt_payments WHERE idempotency_key=$1`, sharedKey).Scan(&paymentRows); err != nil {
		t.Fatal(err)
	}
	if paymentRows != 2 {
		t.Fatalf("payments with shared key = %d, want 2", paymentRows)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO entitlements.org_modules(org_id,module,enabled) VALUES($1,'inventory',TRUE)`, orgB); err != nil {
		t.Fatalf("insert organization B entitlement: %v", err)
	}

	role := "rls_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`CREATE ROLE %q NOLOGIN`, role)); err != nil {
		t.Fatalf("create restricted role: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DROP OWNED BY ` + role)
		_, _ = db.Exec(`DROP ROLE IF EXISTS ` + role)
	})
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`GRANT USAGE ON SCHEMA receipts, inventory, identity, entitlements, provisioning, branding TO %q`, role)); err != nil {
		t.Fatalf("grant schema usage: %v", err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA receipts, inventory, identity, entitlements, provisioning, branding TO %q`, role)); err != nil {
		t.Fatalf("grant table access: %v", err)
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, fmt.Sprintf(`SET ROLE %q`, role)); err != nil {
		t.Fatalf("set restricted role: %v", err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `RESET ROLE`) }()

	ctxA := tenancy.WithOrg(ctx, orgA)
	if _, err := conn.ExecContext(ctxA, `SELECT set_config('app.org_id', $1, false)`, orgA.String()); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := conn.QueryRowContext(ctxA, `SELECT COUNT(*) FROM identity.access_subjects`).Scan(&count); err != nil {
		t.Fatalf("read access subjects as restricted role: %v", err)
	}
	if count != 1 {
		t.Fatalf("organization A access subjects = %d, want 1", count)
	}
	if _, err := conn.ExecContext(ctxA, `INSERT INTO identity.access_subjects(subject_id,org_id) VALUES('rls-allowed',$1)`, orgA); err != nil {
		t.Fatalf("insert into own organization: %v", err)
	}
	if _, err := conn.ExecContext(ctxA, `INSERT INTO identity.access_subjects(subject_id,org_id) VALUES('rls-denied',$1)`, orgB); err == nil {
		t.Fatal("insert into another organization succeeded under RLS")
	} else if !strings.Contains(strings.ToLower(err.Error()), "row-level security") {
		t.Fatalf("cross-organization insert error = %v, want a row-level security error", err)
	}

	// The maintenance functions are the only cross-organization reads and are
	// executable by the restricted role.
	if err := conn.QueryRowContext(ctxA, `SELECT COUNT(*) FROM identity.list_authorization_orgs()`).Scan(&count); err != nil {
		t.Fatalf("list authorization orgs: %v", err)
	}
	if count < 2 {
		t.Fatalf("authorization organizations = %d, want at least 2", count)
	}
	if err := conn.QueryRowContext(ctxA, `SELECT COUNT(*) FROM entitlements.list_module_entitlements()`).Scan(&count); err != nil {
		t.Fatalf("list module entitlements: %v", err)
	}
	if count < 2 {
		t.Fatalf("module entitlement rows = %d, want at least 2", count)
	}

	// A statement without app.org_id fails instead of returning every row.
	if _, err := conn.ExecContext(context.Background(), `RESET app.org_id`); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM identity.access_subjects`).Scan(&count); err == nil {
		t.Fatal("query without app.org_id succeeded under RLS")
	} else if !strings.Contains(err.Error(), "app.org_id") && !strings.Contains(err.Error(), "invalid input syntax for type uuid") {
		t.Fatalf("missing-setting error = %v, want a missing-setting or policy cast failure", err)
	}
}

// TestOrgIDContractRollback proves the named rollback returns the expand-step
// shape: org_id nullable, old keys, no policies and no maintenance functions.
func TestOrgIDContractRollback(t *testing.T) {
	db := testutil.OpenPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// The legacy identity.user_roles row is written at revision 37, before 00038
	// drops the table; the rest of the schema is applied after it.
	configureGoose(t)
	if err := goose.UpTo(db, ".", 37); err != nil {
		t.Fatalf("apply migrations up to 37: %v", err)
	}

	orgID := testutil.OrgID
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.access_subjects(subject_id,org_id) VALUES('rollback-subject',$1)`, orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO identity.user_roles(subject_id,role,assigned_by,org_id) VALUES('rollback-subject','admin','test',$1)`, orgID); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	receiptID := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipts(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject)
		VALUES($1,$2,'rollback','c1111111-1111-1111-1111-111111111111','IRR','toman','10','100',now(),'rollback-subject')`, receiptID, orgID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO receipts.receipt_payments(id,org_id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject,idempotency_key)
		VALUES($1,$2,$3,'1','10',now(),'cash','rollback-subject','rollback-key')`, uuid.New(), orgID, receiptID); err != nil {
		t.Fatalf("insert rollback payment: %v", err)
	}

	if err := goose.DownTo(db, ".", 27); err != nil {
		t.Fatalf("roll back contract migrations: %v", err)
	}
	for _, table := range []struct{ schema, table string }{
		{"identity", "fryto_access_subjects"},
		{"identity", "fryto_user_roles"},
		{"receipts", "receipts"},
		{"inventory", "items"},
	} {
		if nullable := orgIDNullable(t, db, table.schema, table.table); !nullable {
			t.Fatalf("%s.%s.org_id is NOT NULL after rollback", table.schema, table.table)
		}
	}
	if got := constraintDefinition(t, db, "identity.fryto_access_subjects", "fryto_access_subjects_pkey"); got != "PRIMARY KEY (subject_id)" {
		t.Fatalf("access subject primary key after rollback = %q", got)
	}
	if got := constraintDefinition(t, db, "identity.fryto_user_roles", "fryto_user_roles_pkey"); got != "PRIMARY KEY (subject_id, role)" {
		t.Fatalf("user role primary key after rollback = %q", got)
	}
	if got := constraintDefinition(t, db, "receipts.receipt_payments", "receipt_payments_idempotency_key_key"); got != "UNIQUE (idempotency_key)" {
		t.Fatalf("payment idempotency key after rollback = %q", got)
	}
	for _, schema := range []string{"receipts", "inventory", "identity", "entitlements", "provisioning", "branding"} {
		var policies int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_policies WHERE schemaname=$1 AND policyname='tenant_isolation'`, schema).Scan(&policies); err != nil {
			t.Fatal(err)
		}
		if policies != 0 {
			t.Fatalf("%s still has %d tenant_isolation policies after rollback", schema, policies)
		}
	}
	var function sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT to_regprocedure('identity.list_authorization_orgs()')::text`).Scan(&function); err != nil {
		t.Fatal(err)
	}
	if function.Valid {
		t.Fatalf("identity.list_authorization_orgs still exists after rollback: %s", function.String)
	}

	if err := goose.UpTo(db, ".", 29); err != nil {
		t.Fatalf("re-apply contract migrations: %v", err)
	}
	if nullable := orgIDNullable(t, db, "identity", "fryto_access_subjects"); nullable {
		t.Fatal("identity.fryto_access_subjects.org_id is nullable after re-applying the contract")
	}
	if got := constraintDefinition(t, db, "identity.fryto_access_subjects", "fryto_access_subjects_pkey"); got != "PRIMARY KEY (org_id, subject_id)" {
		t.Fatalf("access subject primary key after re-apply = %q", got)
	}
	if got := constraintDefinition(t, db, "receipts.receipt_payments", "receipt_payments_org_idempotency_key_key"); got != "UNIQUE (org_id, idempotency_key)" {
		t.Fatalf("payment idempotency key after re-apply = %q", got)
	}
	var policies int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_policies WHERE schemaname='identity' AND tablename='fryto_access_subjects' AND policyname='tenant_isolation'`).Scan(&policies); err != nil {
		t.Fatal(err)
	}
	if policies != 1 {
		t.Fatalf("access subject policies after re-apply = %d, want 1", policies)
	}
}

func orgIDNullable(t *testing.T, db *sql.DB, schema, table string) bool {
	t.Helper()
	var nullable string
	if err := db.QueryRow(`SELECT is_nullable FROM information_schema.columns WHERE table_schema=$1 AND table_name=$2 AND column_name='org_id'`, schema, table).Scan(&nullable); err != nil {
		t.Fatalf("read %s.%s.org_id nullability: %v", schema, table, err)
	}
	return nullable == "YES"
}

func constraintDefinition(t *testing.T, db *sql.DB, relation, name string) string {
	t.Helper()
	var definition string
	if err := db.QueryRow(`SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid=$1::regclass AND conname=$2`, relation, name).Scan(&definition); err != nil {
		t.Fatalf("read constraint %s on %s: %v", name, relation, err)
	}
	return definition
}

// TestOrgIDContractRejectsCrossTenantChildrenAndDuplicateNames pins the two
// keys a hidden cross-tenant write would otherwise pass: a child cannot point
// at another organization's parent, and a name is unique inside one tenant.
func TestOrgIDContractRejectsCrossTenantChildrenAndDuplicateNames(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := context.Background()
	orgA, orgB := uuid.New(), uuid.New()
	categoryA, categoryB := uuid.New(), uuid.New()
	for _, row := range []struct {
		id   uuid.UUID
		org  uuid.UUID
		slug string
	}{
		{categoryA, orgA, "contract-category-a"},
		{categoryB, orgB, "contract-category-b"},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO inventory.categories(id,org_id,slug,name_fa,name_en,path)
			VALUES($1,$2,$3,$3,$3,text2ltree($4))`, row.id, row.org, row.slug, strings.ReplaceAll(row.slug, "-", "_")); err != nil {
			t.Fatalf("insert category %s: %v", row.slug, err)
		}
	}
	insertItem := func(org, category uuid.UUID, sku, name string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO inventory.items(id,org_id,category_id,sku,name_fa,name_en,storage_requirement)
			VALUES($1,$2,$3,$4,$5,$5,'ambient')`, uuid.New(), org, category, sku, name)
		return err
	}
	if err := insertItem(orgA, categoryA, "CONTRACT-SKU-A", "Shared Contract Item"); err != nil {
		t.Fatalf("insert item in org A: %v", err)
	}
	if err := insertItem(orgB, categoryB, "CONTRACT-SKU-B", "Shared Contract Item"); err != nil {
		t.Fatalf("same item name in org B: %v", err)
	}
	if err := insertItem(orgA, categoryA, "CONTRACT-SKU-A2", "Shared Contract Item"); err == nil {
		t.Fatal("duplicate item name inside one organization was accepted")
	}
	if err := insertItem(orgB, categoryB, "CONTRACT-SKU-CROSS", "Cross Tenant Child"); err != nil {
		t.Fatalf("control insert in own org: %v", err)
	}
	if err := insertItem(orgB, categoryA, "CONTRACT-SKU-CROSS-2", "Cross Tenant Parent"); err == nil {
		t.Fatal("child pointing at another organization's parent was accepted")
	}
}
