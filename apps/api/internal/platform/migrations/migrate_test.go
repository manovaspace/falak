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
	"github.com/pressly/goose/v3"
)

func TestLatestVersionIncludesCurrentModuleMigrations(t *testing.T) {
	version, err := latestVersion()
	if err != nil {
		t.Fatal(err)
	}
	// 00089 is assets, 00090 is the People employee parties backfill, 00091 is
	// the bill-first receive inboxes and allocations, 00092 is asset counts,
	// 00093 is People payslips, 00094 is receive first (unbilled receipts and
	// links), 00095 was renumbered to 00097 (draft assets from bill lines,
	// manovaspace/falak#624) so it sorts after 00096, which is payslip finance
	// payments, 00098 is the payable reduction on bill lines received short (#674),
	// 00099 is imports (#832), 00100 is people work logs and engagement rates (#545),
	// 00101 is sales tip payouts (#547), 00102 is people advances (#546), 00103 is the ledger journal (#834), 00104 is ledger fiscal periods and late corrections (#835), 00105 is the ledger report source flag (#836), 00106 is the bill payable generation of the ledger (#693), 00107 is the day close tip-box discrepancy id (#1101), 00108 is role amount limits (#1102), 00109 is work log voids (#1176), 00110 is supplier unit conversions (#675), 00111 is cheque attachment kinds (#1231); the latest version must be the latest migration file.
	// 00114 adds object lifecycle accounting. 00115 adds item logo references.
	// 00116 hides unused core fields in restaurant-template expense categories (#1343).
	// 00117 adds identity.mcp_audit for delegated MCP tool call auditing (#1357).
	// 00118 adds identity.mcp_settings and write audit columns on identity.mcp_audit (#1371).
	// 00119 adds public.reset_org_rows for tenant factory reset over guarded tables.
	// 00120 redesigns seeded restaurant-template expense categories.
	// 00121 renames sales_correction default label to "Correction" / "اصلاح".
	// 00122 backfills deprecated expenses.provider_id from counterparty_party_id (#1442).
	// 00123 extends expenses.attachments to allow owner_type = 'payment' (#1440).
	// 00124 backfills the restaurant inventory.categories template for orgs with 0 rows (#1487).
	// 00125 adds is_petty_cash flag and holder check constraint on expenses.accounts.
	if version != 125 {
		t.Fatalf("latestVersion() = %d, want 125", version)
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

func TestMigration00067BackfillAndDownGuard(t *testing.T) {
	t.Run("backfills legacy file columns and rolls back cleanly when unchanged", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		configureGoose(t)
		if err := goose.UpTo(db, ".", 66); err != nil {
			t.Fatalf("migrate up to 66: %v", err)
		}

		var catID uuid.UUID
		if err := db.QueryRow(`SELECT id FROM expenses.expense_categories WHERE org_id = $1 LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
			t.Fatalf("lookup category: %v", err)
		}
		fileExpID := uuid.New()
		noFileExpID := uuid.New()
		objKey := "receipts/" + fileExpID.String()
		if _, err := db.Exec(`
			INSERT INTO expenses.expenses (id, org_id, type, record_status, posted_at, category_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject, original_filename, media_type, file_size, object_key)
			VALUES
				($1, $2, 'out', 'posted', now(), $3, 'IRR', 'toman', '100', '1000', now(), 'sub-file', 'bill.pdf', 'application/pdf', 1234, $4),
				($5, $2, 'out', 'posted', now(), $3, 'IRR', 'toman', '200', '2000', now(), 'sub-nofile', NULL, NULL, NULL, NULL)`,
			fileExpID, testutil.OrgID, catID, objKey, noFileExpID); err != nil {
			t.Fatalf("seed expenses at 66: %v", err)
		}

		if err := Up(db); err != nil {
			t.Fatalf("migrate up to 67: %v", err)
		}

		var attCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM expenses.attachments WHERE org_id = $1`, testutil.OrgID).Scan(&attCount); err != nil {
			t.Fatalf("count backfilled attachments: %v", err)
		}
		if attCount != 1 {
			t.Fatalf("backfilled attachment count = %d, want 1", attCount)
		}

		var ownerType, kind, gotKey, origName, mediaType, subject string
		var ownerID, entryID uuid.UUID
		var sizeBytes int64
		var position int
		var caption, sha256 sql.NullString
		var removedAt sql.NullTime
		if err := db.QueryRow(`
			SELECT owner_type, owner_id, entry_id, kind, caption, object_key, original_filename, media_type, size_bytes, sha256, position, created_by_subject, removed_at
			FROM expenses.attachments
			WHERE org_id = $1`, testutil.OrgID).Scan(
			&ownerType, &ownerID, &entryID, &kind, &caption, &gotKey, &origName, &mediaType, &sizeBytes, &sha256, &position, &subject, &removedAt,
		); err != nil {
			t.Fatalf("read backfilled attachment: %v", err)
		}
		if ownerType != "entry" || ownerID != fileExpID || entryID != fileExpID || kind != "receipt" ||
			caption.Valid || gotKey != objKey || origName != "bill.pdf" || mediaType != "application/pdf" ||
			sizeBytes != 1234 || sha256.Valid || position != 0 || subject != "sub-file" || removedAt.Valid {
			t.Fatalf("unexpected backfilled row: owner=(%s,%s,%s) kind=%s key=%s name=%s media=%s size=%d pos=%d sub=%s",
				ownerType, ownerID, entryID, kind, gotKey, origName, mediaType, sizeBytes, position, subject)
		}

		var legacyKey, legacyName, legacyMedia sql.NullString
		var legacySize sql.NullInt64
		if err := db.QueryRow(`
			SELECT object_key, original_filename, media_type, file_size
			FROM expenses.expenses
			WHERE org_id = $1 AND id = $2`, testutil.OrgID, fileExpID).Scan(&legacyKey, &legacyName, &legacyMedia, &legacySize); err != nil {
			t.Fatalf("read legacy columns after backfill: %v", err)
		}
		if legacyKey.Valid || legacyName.Valid || legacyMedia.Valid || legacySize.Valid {
			t.Fatalf("legacy file columns not cleared after backfill: key=%v name=%v media=%v size=%v",
				legacyKey, legacyName, legacyMedia, legacySize)
		}

		if err := goose.DownTo(db, ".", 66); err != nil {
			t.Fatalf("goose.DownTo(66) with migrated row failed: %v", err)
		}
		if err := db.QueryRow(`
			SELECT object_key, original_filename, media_type, file_size
			FROM expenses.expenses
			WHERE org_id = $1 AND id = $2`, testutil.OrgID, fileExpID).Scan(&legacyKey, &legacyName, &legacyMedia, &legacySize); err != nil {
			t.Fatalf("read restored legacy columns after Down: %v", err)
		}
		if !legacyKey.Valid || legacyKey.String != objKey || !legacyName.Valid || legacyName.String != "bill.pdf" ||
			!legacyMedia.Valid || legacyMedia.String != "application/pdf" || !legacySize.Valid || legacySize.Int64 != 1234 {
			t.Fatalf("restored legacy columns = (%v, %v, %v, %v), want (%s, bill.pdf, application/pdf, 1234)",
				legacyKey, legacyName, legacyMedia, legacySize, objKey)
		}
	})

	t.Run("down refuses when a second attachment or metadata exists", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		configureGoose(t)
		if err := goose.UpTo(db, ".", 66); err != nil {
			t.Fatalf("migrate up to 66: %v", err)
		}
		var catID uuid.UUID
		if err := db.QueryRow(`SELECT id FROM expenses.expense_categories WHERE org_id = $1 LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
			t.Fatalf("lookup category: %v", err)
		}
		expID := uuid.New()
		if _, err := db.Exec(`
			INSERT INTO expenses.expenses (id, org_id, type, record_status, posted_at, category_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject, original_filename, media_type, file_size, object_key)
			VALUES ($1, $2, 'out', 'posted', now(), $3, 'IRR', 'toman', '100', '1000', now(), 'sub-1', 'first.pdf', 'application/pdf', 100, $4)`,
			expID, testutil.OrgID, catID, "receipts/"+expID.String()); err != nil {
			t.Fatalf("seed expense: %v", err)
		}
		if err := Up(db); err != nil {
			t.Fatalf("migrate up to 67: %v", err)
		}
		if _, err := db.Exec(`
			INSERT INTO expenses.attachments (id, org_id, owner_type, owner_id, kind, object_key, original_filename, media_type, size_bytes, created_by_subject)
			VALUES ($1, $2, 'entry', $3, 'receipt', $4, 'second.pdf', 'application/pdf', 200, 'sub-1')`,
			uuid.New(), testutil.OrgID, expID, "receipts/"+uuid.NewString()); err != nil {
			t.Fatalf("insert second attachment: %v", err)
		}
		err := goose.DownTo(db, ".", 66)
		if err == nil {
			t.Fatal("goose.DownTo(66) succeeded with two attachments, want clear guard error")
		}
		const want = "cannot roll back attachments: attachments changed since migration"
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("goose.DownTo(66) error = %v, want substring %q", err, want)
		}
	})
}

func TestMigration00068ValuationsAndExchangeRates(t *testing.T) {
	t.Run("seeds reference units, drops empty exchange_rates, and rolls back cleanly when empty", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		if err := Up(db); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}
		configureGoose(t)

		var usdDecimals, goldDecimals int
		if err := db.QueryRow(`SELECT decimals FROM rates.reference_units WHERE code = 'USD'`).Scan(&usdDecimals); err != nil {
			t.Fatalf("read USD reference unit: %v", err)
		}
		if err := db.QueryRow(`SELECT decimals FROM rates.reference_units WHERE code = 'GOLD_18K_GRAM'`).Scan(&goldDecimals); err != nil {
			t.Fatalf("read GOLD_18K_GRAM reference unit: %v", err)
		}
		if usdDecimals != 2 || goldDecimals != 3 {
			t.Fatalf("decimals = (USD:%d, GOLD_18K_GRAM:%d), want (2, 3)", usdDecimals, goldDecimals)
		}

		var reg sql.NullString
		if err := db.QueryRow(`SELECT to_regclass('expenses.exchange_rates')::text`).Scan(&reg); err != nil {
			t.Fatal(err)
		}
		if reg.Valid {
			t.Fatalf("expenses.exchange_rates still exists after 00068")
		}

		if err := goose.DownTo(db, ".", 67); err != nil {
			t.Fatalf("goose.DownTo(67) failed: %v", err)
		}
		if err := db.QueryRow(`SELECT to_regclass('expenses.exchange_rates')::text`).Scan(&reg); err != nil {
			t.Fatal(err)
		}
		if !reg.Valid {
			t.Fatalf("expenses.exchange_rates was not recreated on Down")
		}
	})

	t.Run("up refuses if expenses.exchange_rates has rows", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		configureGoose(t)
		if err := goose.UpTo(db, ".", 67); err != nil {
			t.Fatalf("migrate up to 67: %v", err)
		}
		if _, err := db.Exec(`
			INSERT INTO expenses.exchange_rates (id, org_id, base_currency, quote_currency, rate, effective_at, source)
			VALUES ($1, $2, 'IRR', 'IRR', 1, now(), 'manual')`,
			uuid.New(), testutil.OrgID); err != nil {
			t.Fatalf("seed exchange_rates: %v", err)
		}
		err := Up(db)
		if err == nil {
			t.Fatal("Up() succeeded with non-empty expenses.exchange_rates, want refusal")
		}
		if !strings.Contains(err.Error(), "exchange_rates") {
			t.Fatalf("Up() error = %v, want mention of exchange_rates", err)
		}
	})

	t.Run("down refuses when valuations exist", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		if err := Up(db); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}
		configureGoose(t)

		var catID uuid.UUID
		if err := db.QueryRow(`SELECT id FROM expenses.expense_categories WHERE org_id = $1 LIMIT 1`, testutil.OrgID).Scan(&catID); err != nil {
			t.Fatalf("lookup category: %v", err)
		}
		expID := uuid.New()
		if _, err := db.Exec(`
			INSERT INTO expenses.expenses (id, org_id, type, record_status, posted_at, category_id, currency_code, denomination_code, entered_amount, amount_minor_units, purchase_at, uploader_subject)
			VALUES ($1, $2, 'out', 'posted', now(), $3, 'IRR', 'toman', '100', '1000', now(), 'sub-1')`,
			expID, testutil.OrgID, catID); err != nil {
			t.Fatalf("seed expense: %v", err)
		}
		if _, err := db.Exec(`
			INSERT INTO expenses.valuations (id, org_id, record_type, record_id, unit_code, rate_quote_id, rate_in_irr, quoted_at, equivalent_amount, is_stale, is_manual_override)
			VALUES ($1, $2, 'entry', $3, 'USD', NULL, NULL, NULL, NULL, false, false)`,
			uuid.New(), testutil.OrgID, expID); err != nil {
			t.Fatalf("insert test valuation: %v", err)
		}

		err := goose.DownTo(db, ".", 67)
		if err == nil {
			t.Fatal("goose.DownTo(67) succeeded with valuation rows, want clear guard error")
		}
		const want = "cannot roll back valuations: valuations recorded since migration"
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("goose.DownTo(67) error = %v, want substring %q", err, want)
		}
	})
}

func TestMigration00075DownRejectsExistingReconciliationsWithClearMessage(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	configureGoose(t)

	accID := uuid.New()
	if _, err := db.Exec(`
		INSERT INTO expenses.accounts (id, org_id, kind, label, currency)
		VALUES ($1, $2, 'bank_account', 'Test Bank', 'IRR')`,
		accID, testutil.OrgID); err != nil {
		t.Fatalf("seed money account: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO expenses.reconciliations (id, org_id, money_account_id, counted_balance_minor, system_balance_minor, difference_minor, reconciled_by_subject)
		VALUES ($1, $2, $3, 0, 0, 0, 'test-sub')`,
		uuid.New(), testutil.OrgID, accID); err != nil {
		t.Fatalf("seed reconciliation: %v", err)
	}

	err := goose.DownTo(db, ".", 72)
	if err == nil {
		t.Fatal("goose.DownTo(72) succeeded with reconciliation row, want clear guard error")
	}
	const want = "cannot roll back reconciliations: reconciliation rows exist"
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("goose.DownTo(72) error = %v, want substring %q", err, want)
	}
}

func TestMigration00086ChequeBounceFollowUp(t *testing.T) {
	t.Run("rolls back cleanly when empty and refuses when bounce metadata or cheque attachment exists", func(t *testing.T) {
		db := testutil.OpenPostgres(t)
		if err := Up(db); err != nil {
			t.Fatalf("apply migrations: %v", err)
		}
		configureGoose(t)

		if err := goose.DownTo(db, ".", 85); err != nil {
			t.Fatalf("goose.DownTo(85) failed when empty: %v", err)
		}
		if err := Up(db); err != nil {
			t.Fatalf("re-apply 00086 failed: %v", err)
		}

		chequeID := uuid.New()
		if _, err := db.Exec(`
			INSERT INTO expenses.cheques (id, org_id, direction, purpose, serial, bank_code, amount_minor_units, currency, issue_date, due_date, status, status_at, created_by_subject)
			VALUES ($1, $2, 'issued', 'payment', 'MIG-86', 'SAMAN', 100000, 'IRR', '2026-12-01', '2026-12-10', 'bounced', now(), 'test-sub')`,
			chequeID, testutil.OrgID); err != nil {
			t.Fatalf("seed cheque: %v", err)
		}
		attID := uuid.New()
		if _, err := db.Exec(`
			INSERT INTO expenses.attachments (id, org_id, owner_type, owner_id, kind, object_key, original_filename, media_type, size_bytes, created_by_subject)
			VALUES ($1, $2, 'cheque', $3, 'non_payment_certificate', $4, 'cert.pdf', 'application/pdf', 123, 'test-sub')`,
			attID, testutil.OrgID, chequeID, "receipts/"+attID.String()); err != nil {
			t.Fatalf("insert cheque attachment: %v", err)
		}
		var storedChequeID uuid.UUID
		if err := db.QueryRow(`SELECT cheque_id FROM expenses.attachments WHERE id = $1`, attID).Scan(&storedChequeID); err != nil {
			t.Fatalf("read generated cheque_id: %v", err)
		}
		if storedChequeID != chequeID {
			t.Fatalf("generated cheque_id = %s, want %s", storedChequeID, chequeID)
		}

		err := goose.DownTo(db, ".", 85)
		if err == nil {
			t.Fatal("goose.DownTo(85) succeeded with cheque attachment, want guard error")
		}
		const want = "cannot roll back cheque_bounce_follow_up"
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("goose.DownTo(85) error = %v, want substring %q", err, want)
		}
	})
}

func TestMigration00111ChequeAttachmentKinds(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	configureGoose(t)

	// Clean rollback when no new attachment kinds exist, followed by re-apply.
	if err := goose.DownTo(db, ".", 110); err != nil {
		t.Fatalf("goose.DownTo(110) failed when empty: %v", err)
	}
	if err := Up(db); err != nil {
		t.Fatalf("re-apply 00111 failed: %v", err)
	}

	chequeID := uuid.New()
	if _, err := db.Exec(`
		INSERT INTO expenses.cheques (id, org_id, direction, purpose, serial, bank_code, amount_minor_units, currency, issue_date, due_date, status, status_at, created_by_subject)
		VALUES ($1, $2, 'issued', 'payment', 'MIG-111', 'SAMAN', 100000, 'IRR', '2026-12-01', '2026-12-10', 'delivered', now(), 'test-sub')`,
		chequeID, testutil.OrgID); err != nil {
		t.Fatalf("seed cheque: %v", err)
	}

	for _, kind := range []string{"front_photo", "back_photo", "sayad_screenshot"} {
		attID := uuid.New()
		if _, err := db.Exec(`
			INSERT INTO expenses.attachments (id, org_id, owner_type, owner_id, kind, object_key, original_filename, media_type, size_bytes, created_by_subject)
			VALUES ($1, $2, 'cheque', $3, $4, $5, 'photo.jpg', 'image/jpeg', 123, 'test-sub')`,
			attID, testutil.OrgID, chequeID, kind, "receipts/"+attID.String()); err != nil {
			t.Fatalf("insert cheque attachment kind=%s: %v", kind, err)
		}
	}

	badAttID := uuid.New()
	if _, err := db.Exec(`
		INSERT INTO expenses.attachments (id, org_id, owner_type, owner_id, kind, object_key, original_filename, media_type, size_bytes, created_by_subject)
		VALUES ($1, $2, 'cheque', $3, 'invalid_kind', $4, 'bad.jpg', 'image/jpeg', 123, 'test-sub')`,
		badAttID, testutil.OrgID, chequeID, "receipts/"+badAttID.String()); err == nil {
		t.Fatal("insert invalid attachment kind succeeded, want CHECK violation")
	}

	err := goose.DownTo(db, ".", 110)
	if err == nil {
		t.Fatal("goose.DownTo(110) succeeded with new attachment kinds, want guard error")
	}
	const want = "cannot roll back cheque_attachment_kinds"
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("goose.DownTo(110) error = %v, want substring %q", err, want)
	}
}
