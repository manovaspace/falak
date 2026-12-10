package expenses

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type journalLineRow struct {
	Side           string
	AccountCode    string
	AmountMinor    int64
	PartyID        uuid.NullUUID
	MoneyAccountID uuid.NullUUID
}

func TestLedgerAdvanceSettlementPostsPayableAndFinancing(t *testing.T) {
	h := setupReconciliationHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	if _, err := h.db.ExecContext(orgCtx, `INSERT INTO expenses.expense_categories
		(id, org_id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order)
		SELECT gen_random_uuid(), $1, NULL, 1, 'staff', 'salary', 'حقوق', 'Salary', 'salary', '{}'::jsonb, 30
		WHERE NOT EXISTS (SELECT 1 FROM expenses.expense_categories WHERE org_id = $1 AND slug = 'salary')`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.ExecContext(orgCtx, `INSERT INTO expenses.expense_categories
		(id, org_id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order)
		SELECT gen_random_uuid(), $1, NULL, 1, 'financing', 'staff_advance', 'مساعده', 'Staff advance', 'staff_advance', '{}'::jsonb, 31
		WHERE NOT EXISTS (SELECT 1 FROM expenses.expense_categories WHERE org_id = $1 AND slug = 'staff_advance')`, testutil.OrgID); err != nil {
		t.Fatal(err)
	}

	cashAcc := h.createMoneyAccount(t, "cash_box", "صندوق", &h.siteA)
	cashID := uuid.MustParse(cashAcc.ID)
	pl := NewPayslipLedger(h.store)
	now := time.Now().UTC().Add(-time.Hour)

	tx, err := database.BeginTx(orgCtx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	salaryEntryID, err := pl.PostEntryTx(orgCtx, tx, PayslipEntry{
		PayslipID:     uuid.New(),
		PartyID:       h.supplierID,
		Period:        "2026-12",
		OccurredAt:    now,
		EarningsMinor: 500_000,
		Version:       1,
		Actor:         "payroll-test",
	})
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("PostEntryTx: %v", err)
	}
	if _, err := pl.PostAdvanceTx(orgCtx, tx, AdvancePayment{
		PartyID:        h.supplierID,
		AmountMinor:    200_000,
		MoneyAccountID: cashID,
		Method:         PaymentMethodCash,
		PaidAt:         now,
		Actor:          "payroll-test",
	}); err != nil {
		_ = tx.Rollback()
		t.Fatalf("PostAdvanceTx: %v", err)
	}
	settlement, err := pl.SettleAdvanceTx(orgCtx, tx, AdvanceSettlement{
		PartyID:       h.supplierID,
		SalaryEntryID: salaryEntryID,
		Period:        "2026-12",
		AmountMinor:   200_000,
		PaidAt:        now,
		Actor:         "payroll-test",
	})
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("SettleAdvanceTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourceEntry, settlement.RepaymentEntryID); n != 1 {
		t.Fatalf("repayment entry journal count = %d, want 1", n)
	}
	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, settlement.RepaymentPaymentID); n != 0 {
		t.Fatalf("repayment payment journal count = %d, want 0", n)
	}
	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, settlement.OffsetPaymentID); n != 0 {
		t.Fatalf("offset payment journal count = %d, want 0", n)
	}

	rows, err := h.db.QueryContext(orgCtx, `
		SELECT jl.side, jl.account_code, jl.amount_minor::bigint, jl.party_id, jl.money_account_id
		FROM ledger.journal_entries je
		JOIN ledger.journal_lines jl ON jl.org_id = je.org_id AND jl.entry_id = je.id
		WHERE je.org_id = $1 AND je.source_type = $2 AND je.source_id = $3
		ORDER BY jl.side, jl.account_code`, testutil.OrgID, ledgerSourceEntry, settlement.RepaymentEntryID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	var lines []journalLineRow
	for rows.Next() {
		var l journalLineRow
		if err := rows.Scan(&l.Side, &l.AccountCode, &l.AmountMinor, &l.PartyID, &l.MoneyAccountID); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, l)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("settlement journal line count = %d, want 2: %+v", len(lines), lines)
	}
	// Ordered by side ('credit' < 'debit'): credit 1210, debit 2101.
	if lines[0].Side != string(ledger.SideCredit) || lines[0].AccountCode != ledger.AccountFinancing ||
		lines[0].AmountMinor != 200_000 || !lines[0].PartyID.Valid || lines[0].PartyID.UUID != h.supplierID || lines[0].MoneyAccountID.Valid {
		t.Fatalf("unexpected credit line: %+v", lines[0])
	}
	if lines[1].Side != string(ledger.SideDebit) || lines[1].AccountCode != ledger.AccountPayable ||
		lines[1].AmountMinor != 200_000 || !lines[1].PartyID.Valid || lines[1].PartyID.UUID != h.supplierID || lines[1].MoneyAccountID.Valid {
		t.Fatalf("unexpected debit line: %+v", lines[1])
	}

	// Voiding the settlement must reverse the journal entry.
	txVoid, err := database.BeginTx(orgCtx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := pl.VoidAdvanceSettlementTx(orgCtx, txVoid, settlement, "payroll-test", "undo"); err != nil {
		_ = txVoid.Rollback()
		t.Fatalf("VoidAdvanceSettlementTx: %v", err)
	}
	if err := txVoid.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourceEntryReversal, settlement.RepaymentEntryID); n != 1 {
		t.Fatalf("repayment reversal journal count = %d, want 1", n)
	}
}

func TestLedgerChequeLinkedPaymentPostsWhenCleared(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	admin := h.tokens["cp-admin"]

	// Seed opening balance on siteABank so issued cheque clear has funds.
	_ = decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"10000000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-01T08:00:00Z"}`,
		h.siteABankID, h.customerID,
	)), http.StatusCreated)

	// 1. Issued cheque: drafted -> payment linked -> register -> deliver -> still 0 journal entries -> clear -> 1 journal entry.
	bill := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"100000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"خرید"}`,
		h.outCatID, h.supplierID, h.siteA,
	)), http.StatusCreated)

	issued := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"LEDGER-ISS-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":1000000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID, h.supplierID,
	)), http.StatusCreated)

	issuedPayment := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":null,"cheque_id":%q,"amount":"100000","method":"cheque","counterparty_party_id":%q,"paid_at":"2026-12-01T10:00:00Z","allocations":[{"entry_id":%q,"amount":"100000"}]}`,
		issued.ID, h.supplierID, bill.ID,
	)), http.StatusCreated)
	issuedPaymentID := uuid.MustParse(issuedPayment.ID)

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, issuedPaymentID); n != 0 {
		t.Fatalf("issued cheque payment journal count while drafted = %d, want 0", n)
	}

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"register","sayad_id":"1111000011119001","occurred_at":"2026-12-01T11:00:00Z"}`), http.StatusOK)
	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"deliver","occurred_at":"2026-12-01T12:00:00Z"}`), http.StatusOK)

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, issuedPaymentID); n != 0 {
		t.Fatalf("issued cheque payment journal count while delivered = %d, want 0", n)
	}

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+issued.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-10T10:00:00Z"}`), http.StatusOK)

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, issuedPaymentID); n != 1 {
		t.Fatalf("issued cheque payment journal count after clear = %d, want 1", n)
	}

	// 2. Received cheque: received -> payment linked (no money account yet) -> deposit -> still 0 -> clear -> 1 journal entry.
	sale := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"80000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"فروش"}`,
		h.inCatID, h.customerID, h.siteA,
	)), http.StatusCreated)

	received := decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"received","serial":"LEDGER-RCV-1","bank_code":"SAMAN","sayad_id":"2222000022229001","payer_party_id":%q,"site_id":%q,"amount_minor_units":800000,"issue_date":"2026-12-01","due_date":"2026-12-12"}`,
		h.customerID, h.siteA,
	)), http.StatusCreated)

	recvPayment := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":null,"cheque_id":%q,"amount":"80000","method":"cheque","counterparty_party_id":%q,"paid_at":"2026-12-02T10:00:00Z","allocations":[{"entry_id":%q,"amount":"80000"}]}`,
		received.ID, h.customerID, sale.ID,
	)), http.StatusCreated)
	recvPaymentID := uuid.MustParse(recvPayment.ID)

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, recvPaymentID); n != 0 {
		t.Fatalf("received cheque payment journal count before deposit = %d, want 0", n)
	}

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions",
		`{"kind":"confirm","occurred_at":"2026-12-03T10:00:00Z"}`), http.StatusOK)

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions", fmt.Sprintf(
		`{"kind":"deposit","money_account_id":%q,"occurred_at":"2026-12-05T10:00:00Z"}`, h.siteABankID,
	)), http.StatusOK)

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, recvPaymentID); n != 0 {
		t.Fatalf("received cheque payment journal count after deposit = %d, want 0", n)
	}

	_ = decodeChequeJSON[Cheque](t, h.req(t, admin, http.MethodPost, "/api/v1/cheques/"+received.ID+"/transitions",
		`{"kind":"clear","occurred_at":"2026-12-12T10:00:00Z"}`), http.StatusOK)

	if n := countJournalEntries(orgCtx, t, h.db, ledgerSourcePayment, recvPaymentID); n != 1 {
		t.Fatalf("received cheque payment journal count after clear = %d, want 1", n)
	}
}

func TestLedgerAssetSaleOnCreditPostsReceivableAndSettlement(t *testing.T) {
	h := setupChequePaymentsHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	admin := h.tokens["cp-admin"]

	var assetCatID uuid.UUID
	if err := h.db.QueryRowContext(orgCtx, `INSERT INTO expenses.expense_categories
		(id, org_id, parent_id, depth, nature, slug, name_fa, name_en, standard_category_code, field_toggles, sort_order)
		VALUES (gen_random_uuid(), $1, NULL, 1, 'assets', 'equipment-q7', 'تجهیزات نسیه', 'Equipment Q7', 'equipment', '{}'::jsonb, 80)
		RETURNING id`, testutil.OrgID).Scan(&assetCatID); err != nil {
		t.Fatal(err)
	}

	// 1. Asset sale on credit (in entry, nature assets, counterparty party, no money account) -> Dr 1201 (party), Cr 1301.
	creditSale := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"150000","counterparty_party_id":%q,"site_id":%q,"occurred_at":"2026-12-01T09:00:00Z","title":"فروش یخچال نسیه"}`,
		assetCatID, h.customerID, h.siteA,
	)), http.StatusCreated)
	creditSaleID := uuid.MustParse(creditSale.ID)

	readLines := func(sourceType string, sourceID uuid.UUID) []journalLineRow {
		rows, err := h.db.QueryContext(orgCtx, `
			SELECT jl.side, jl.account_code, jl.amount_minor::bigint, jl.party_id, jl.money_account_id
			FROM ledger.journal_entries je
			JOIN ledger.journal_lines jl ON jl.org_id = je.org_id AND jl.entry_id = je.id
			WHERE je.org_id = $1 AND je.source_type = $2 AND je.source_id = $3
			ORDER BY jl.side, jl.account_code`, testutil.OrgID, sourceType, sourceID)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		var out []journalLineRow
		for rows.Next() {
			var l journalLineRow
			if err := rows.Scan(&l.Side, &l.AccountCode, &l.AmountMinor, &l.PartyID, &l.MoneyAccountID); err != nil {
				t.Fatal(err)
			}
			out = append(out, l)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}

	saleLines := readLines(ledgerSourceEntry, creditSaleID)
	if len(saleLines) != 2 {
		t.Fatalf("credit asset sale journal line count = %d, want 2 (%+v)", len(saleLines), saleLines)
	}
	if saleLines[0].Side != string(ledger.SideCredit) || saleLines[0].AccountCode != ledger.AccountFixedAssets ||
		saleLines[0].AmountMinor != 1_500_000 || saleLines[0].PartyID.Valid {
		t.Fatalf("unexpected credit line: %+v", saleLines[0])
	}
	if saleLines[1].Side != string(ledger.SideDebit) || saleLines[1].AccountCode != ledger.AccountReceivable ||
		saleLines[1].AmountMinor != 1_500_000 || !saleLines[1].PartyID.Valid || saleLines[1].PartyID.UUID != h.customerID {
		t.Fatalf("unexpected debit line: %+v", saleLines[1])
	}

	// 2. Receiving payment against the credit asset sale posts P2: Dr 1104 (bank), Cr 1201 (party).
	settlement := decodeChequeJSON[FinancePayment](t, h.req(t, admin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"in","money_account_id":%q,"amount":"150000","method":"bank_transfer","counterparty_party_id":%q,"paid_at":"2026-12-05T10:00:00Z","allocations":[{"entry_id":%q,"amount":"150000"}]}`,
		h.siteABankID, h.customerID, creditSale.ID,
	)), http.StatusCreated)
	settlementID := uuid.MustParse(settlement.ID)

	payLines := readLines(ledgerSourcePayment, settlementID)
	if len(payLines) != 2 {
		t.Fatalf("settlement payment journal line count = %d, want 2 (%+v)", len(payLines), payLines)
	}
	if payLines[0].Side != string(ledger.SideCredit) || payLines[0].AccountCode != ledger.AccountReceivable ||
		payLines[0].AmountMinor != 1_500_000 || !payLines[0].PartyID.Valid || payLines[0].PartyID.UUID != h.customerID {
		t.Fatalf("unexpected payment credit line: %+v", payLines[0])
	}
	if payLines[1].Side != string(ledger.SideDebit) || payLines[1].AccountCode != ledger.AccountBank ||
		payLines[1].AmountMinor != 1_500_000 || !payLines[1].MoneyAccountID.Valid || payLines[1].MoneyAccountID.UUID != h.siteABankID {
		t.Fatalf("unexpected payment debit line: %+v", payLines[1])
	}

	// 3. Cash asset sale without a party keeps E13: Dr 1104 (bank), Cr 1301 (no 1201 line).
	cashSale := decodeChequeJSON[Entry](t, h.req(t, admin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"in","category_id":%q,"amount":"50000","site_id":%q,"occurred_at":"2026-12-06T09:00:00Z","title":"فروش نقدی","payment":{"money_account_id":%q,"amount":"50000","method":"bank_transfer","paid_at":"2026-12-06T09:00:00Z"}}`,
		assetCatID, h.siteA, h.siteABankID,
	)), http.StatusCreated)
	cashLines := readLines(ledgerSourceEntry, uuid.MustParse(cashSale.ID))
	if len(cashLines) != 2 || cashLines[0].AccountCode != ledger.AccountFixedAssets || cashLines[1].AccountCode != ledger.AccountBank {
		t.Fatalf("unexpected cash asset sale lines: %+v", cashLines)
	}
}
