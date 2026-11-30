package migrations

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

func TestLatestVersionIncludesCurrentModuleMigrations(t *testing.T) {
	version, err := latestVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != 66 {
		t.Fatalf("latestVersion() = %d, want 66", version)
	}
}

func TestMigrationsRunFreshAndUpgradePriorSchema(t *testing.T) {
	db := testutil.OpenPostgres(t)

	// Each query gets its own deadline. The migration runs between them (up to 3,
	// up, down to 0, up) take most of a minute under -race on a busy runner, so
	// one shared deadline expired before the last query.
	queryCtx := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), 30*time.Second)
	}
	currentVersion := func() int64 {
		t.Helper()
		ctx, cancel := queryCtx()
		defer cancel()
		var version int64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version_id), 0) FROM `+goose.TableName()+` WHERE is_applied = TRUE`).Scan(&version); err != nil {
			t.Fatal(err)
		}
		return version
	}

	latest, err := latestVersion()
	if err != nil {
		t.Fatal(err)
	}
	goose.SetBaseFS(files)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpTo(db, ".", 3); err != nil {
		t.Fatalf("apply prior schema revision: %v", err)
	}
	var ltreeSchema string
	ltreeCtx, cancelLtree := queryCtx()
	defer cancelLtree()
	if err := db.QueryRowContext(ltreeCtx, `
		SELECT n.nspname
		FROM pg_extension e
		JOIN pg_namespace n ON n.oid = e.extnamespace
		WHERE e.extname = 'ltree'
	`).Scan(&ltreeSchema); err != nil {
		t.Fatalf("read ltree extension schema: %v", err)
	}
	if ltreeSchema != "public" {
		t.Fatalf("ltree extension schema = %q, want public for shared test schemas", ltreeSchema)
	}
	if err := EnsureCurrent(db); err == nil {
		t.Fatal("readiness accepted a schema missing migrations after version 3")
	}
	if err := Up(db); err != nil {
		t.Fatalf("upgrade prior schema: %v", err)
	}
	if err := EnsureCurrent(db); err != nil {
		t.Fatalf("upgraded schema readiness: %v", err)
	}
	if got := currentVersion(); got != latest {
		t.Fatalf("upgraded schema version = %d, want %d", got, latest)
	}

	if err := goose.DownTo(db, ".", 0); err != nil {
		t.Fatalf("roll back schema for fresh migration check: %v", err)
	}
	if err := Up(db); err != nil {
		t.Fatalf("fresh migration: %v", err)
	}
	if err := EnsureCurrent(db); err != nil {
		t.Fatalf("fresh schema readiness: %v", err)
	}
	if got := currentVersion(); got != latest {
		t.Fatalf("fresh schema version = %d, want %d", got, latest)
	}
}

func TestMigration00064DownRejectsNonBankOrNullableAccountsWithClearMessage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
	}{
		{
			name:  "non-bank kind (marketplace)",
			query: `INSERT INTO expenses.accounts (id, org_id, kind, label, holder_name, bank_name, currency) VALUES ($1, $2, 'marketplace', 'SnappFood', 'Snapp', 'Bank', 'IRR')`,
		},
		{
			name:  "bank_account with null holder_name and bank_name",
			query: `INSERT INTO expenses.accounts (id, org_id, kind, label, currency) VALUES ($1, $2, 'bank_account', 'Main Bank', 'IRR')`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testutil.OpenPostgres(t)
			if err := Up(db); err != nil {
				t.Fatalf("apply migrations: %v", err)
			}
			configureGoose(t)
			if _, err := db.Exec(tc.query, uuid.New(), testutil.OrgID); err != nil {
				t.Fatalf("insert test account: %v", err)
			}
			err := goose.DownTo(db, ".", 63)
			if err == nil {
				t.Fatal("goose.DownTo(63) succeeded, want clear guard error")
			}
			const want = "cannot roll back money accounts: non-bank accounts exist"
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("goose.DownTo(63) error = %v, want substring %q", err, want)
			}
		})
	}
}

func TestMigration00065DownRejectsEntryFieldsInUseWithClearMessage(t *testing.T) {
	t.Run("rejects out row with person_party_id", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		if err := Up(db); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}
		configureGoose(t)

		var catID uuid.UUID
		if err := db.QueryRow(`SELECT id FROM expenses.expense_categories WHERE org_id = $1 LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
			t.Fatalf("lookup category: %v", err)
		}
		personID := uuid.New()
		if _, err := db.Exec(`INSERT INTO parties.parties (id, org_id, kind, display_name) VALUES ($1, $2, 'person', 'Test Person')`, personID, testutil.OrgID); err != nil {
			t.Fatalf("insert test party: %v", err)
		}
		if _, err := db.Exec(`
			INSERT INTO expenses.expenses (id, org_id, type, record_status, posted_at, category_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, person_party_id, uploader_subject)
			VALUES ($1, $2, 'out', 'posted', now(), $3, 'IRR', 'toman', '100', '1000', now(), $4, 'test-sub')`,
			uuid.New(), testutil.OrgID, catID, personID); err != nil {
			t.Fatalf("insert test entry: %v", err)
		}
		err := goose.DownTo(db, ".", 64)
		if err == nil {
			t.Fatal("goose.DownTo(64) succeeded, want clear guard error")
		}
		const want = "cannot roll back finance entries: entry fields in use"
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("goose.DownTo(64) error = %v, want substring %q", err, want)
		}
	})

	t.Run("allows rollback with only backfilled provider rows", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		configureGoose(t)
		if err := goose.UpTo(db, ".", 64); err != nil {
			t.Fatalf("migrate up to 64: %v", err)
		}

		var catID uuid.UUID
		if err := db.QueryRow(`SELECT id FROM expenses.expense_categories WHERE org_id = $1 LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
			t.Fatalf("lookup category: %v", err)
		}
		provID := uuid.New()
		if _, err := db.Exec(`INSERT INTO expenses.providers (id, org_id, name) VALUES ($1, $2, 'Backfill Prov')`, provID, testutil.OrgID); err != nil {
			t.Fatalf("insert provider: %v", err)
		}
		if _, err := db.Exec(`INSERT INTO parties.parties (id, org_id, kind, display_name) VALUES ($1, $2, 'organization', 'Backfill Prov')`, provID, testutil.OrgID); err != nil {
			t.Fatalf("insert matching party: %v", err)
		}
		if _, err := db.Exec(`
			INSERT INTO expenses.expenses (id, org_id, record_status, posted_at, category_id, provider_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject)
			VALUES ($1, $2, 'posted', now(), $3, $4, 'IRR', 'toman', '100', '1000', now(), 'test-sub')`,
			uuid.New(), testutil.OrgID, catID, provID); err != nil {
			t.Fatalf("insert expense: %v", err)
		}

		if err := Up(db); err != nil {
			t.Fatalf("upgrade to 65: %v", err)
		}
		if err := goose.DownTo(db, ".", 64); err != nil {
			t.Fatalf("goose.DownTo(64) with backfilled row failed: %v", fmt.Errorf("%w", err))
		}
	})
}

func TestMigration00066DownRejectsChangedPaymentsWithClearMessage(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	configureGoose(t)

	if _, err := db.Exec(`
		INSERT INTO expenses.payments (id, org_id, direction, entered_amount, amount_minor_units, paid_at, method, recorded_by_subject)
		VALUES ($1, $2, 'out', '100', '1000', now(), 'cash', 'test-sub')`,
		uuid.New(), testutil.OrgID); err != nil {
		t.Fatalf("insert test payment: %v", err)
	}
	err := goose.DownTo(db, ".", 65)
	if err == nil {
		t.Fatal("goose.DownTo(65) succeeded, want clear guard error")
	}
	const want = "cannot roll back payments: payments changed since migration"
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("goose.DownTo(65) error = %v, want substring %q", err, want)
	}
}
