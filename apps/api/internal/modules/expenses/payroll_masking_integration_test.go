package expenses

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestPayrollAndSensitiveFieldsMaskedAcrossReadsAndCSV(t *testing.T) {
	db, _, reqAs, _, _ := newScopedHistoryTestEnv(t, &stubPeriodChecker{}, &recordingLedgerReposter{})

	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	catID := uuid.MustParse("c1111111-1111-1111-1111-111111111111")
	personPartyID := uuid.NewString()
	payrollExpenseID := uuid.New()
	regularExpenseID := uuid.New()
	payrollEntryID := uuid.New()
	payrollDraftID := uuid.New()

	// Seed a payroll-sourced expense.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			notes, purchase_at, extras, source_module, source_type, source_id, source_version,
			uploader_subject, version, record_status, posted_at
		) VALUES (
			$1, $2, 'out', 'July Payroll - Ali Rezaei', $3, 'IRR', 'toman', 35000000, 35000000,
			'Base salary for Ali', NOW(), $5::jsonb, 'people', 'payroll_run', $4, '1',
			'payroll-bot', 1, 'posted', NOW()
		)`, payrollExpenseID, testutil.OrgID, catID, uuid.NewString(),
		`{"source_module":"people","salary":"35000000","person_party_id":"`+personPartyID+`","person_name":"Ali Rezaei","iban":"IR820540102680020817909876","national_code":"0012345678","card_number":"6037991122334321"}`,
	); err != nil {
		t.Fatal(err)
	}

	// Seed a regular expense containing sensitive party identifiers in extras.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			notes, purchase_at, extras, uploader_subject, version, record_status, posted_at
		) VALUES (
			$1, $2, 'out', 'Supplier Wire', $3, 'IRR', 'toman', 1200000, 1200000,
			'Vendor transfer', NOW(), $4::jsonb, 'history-admin', 1, 'posted', NOW()
		)`, regularExpenseID, testutil.OrgID, catID,
		`{"iban":"IR820540102680020817909876","national_code":"0012345678","card_number":"6037991122334321"}`,
	); err != nil {
		t.Fatal(err)
	}

	// Seed a payroll-sourced entry with extras.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			notes, purchase_at, extras, source_module, source_type, source_id, source_version,
			uploader_subject, version, record_status, posted_at
		) VALUES (
			$1, $2, 'out', 'August Payroll - Sara', $3, 'IRR', 'toman', 42000000, 42000000,
			'Payroll note', NOW(), $5::jsonb, 'people', 'payroll_run', $4, '1',
			'payroll-bot', 1, 'posted', NOW()
		)`, payrollEntryID, testutil.OrgID, catID, uuid.NewString(),
		`{"source_module":"people","salary":"42000000","person_party_id":"`+personPartyID+`","person_name":"Sara Karimi","iban":"IR820540102680020817909876"}`,
	); err != nil {
		t.Fatal(err)
	}

	// Seed a payroll-sourced draft.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			notes, purchase_at, extras, source_module, source_type, source_id, source_version, uploader_subject, version, record_status, draft_step
		) VALUES (
			$1, $2, 'out', 'Draft Payroll', $3, 'IRR', 'toman', 28000000, 28000000,
			'Draft salary', NOW(), $5::jsonb, 'people', 'payroll_run', $4, '1', 'payroll-bot', 1, 'draft', 1
		)`, payrollDraftID, testutil.OrgID, catID, uuid.NewString(),
		`{"source_module":"people","salary":"28000000","person_name":"Reza"}`,
	); err != nil {
		t.Fatal(err)
	}

	// Accountant has finance.entries.read + finance.history.read, WITHOUT people.payroll.read or parties.sensitive.read.
	// 1. Detail & list for expenses mask payroll amounts, titles, notes, and extras, and mask party sensitive identifiers on regular expenses.
	expRes := reqAs("history-accountant", http.MethodGet, "/api/v1/expenses/"+payrollExpenseID.String(), "", "")
	if expRes.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET payroll expense = %d", expRes.StatusCode)
	}
	payrollExp := decodeExpense(t, expRes)
	if payrollExp.EnteredAmount == "35000000.00000000" || payrollExp.AmountMinorUnits == "35000000" {
		t.Fatalf("accountant saw unmasked payroll expense amount: %+v", payrollExp)
	}
	if payrollExp.Title != nil && strings.Contains(*payrollExp.Title, "Ali Rezaei") {
		t.Fatalf("accountant saw unmasked payroll title: %q", *payrollExp.Title)
	}
	if payrollExp.Extras["salary"] != revisions.RedactedPlaceholder || payrollExp.Extras["person_name"] != revisions.RedactedPlaceholder || payrollExp.Extras["iban"] != "****9876" {
		t.Fatalf("accountant saw unmasked payroll extras: %+v", payrollExp.Extras)
	}

	regRes := reqAs("history-accountant", http.MethodGet, "/api/v1/expenses/"+regularExpenseID.String(), "", "")
	if regRes.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET regular expense = %d", regRes.StatusCode)
	}
	regExp := decodeExpense(t, regRes)
	if regExp.EnteredAmount != "1200000.00000000" {
		t.Fatalf("regular expense amount = %q, want unmasked 1200000.00000000", regExp.EnteredAmount)
	}
	if regExp.Extras["iban"] != "****9876" || regExp.Extras["national_code"] != "****5678" || regExp.Extras["card_number"] != "****4321" {
		t.Fatalf("regular expense extras not masked to last4: %+v", regExp.Extras)
	}

	listRes := reqAs("history-accountant", http.MethodGet, "/api/v1/expenses", "", "")
	if listRes.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET /expenses = %d", listRes.StatusCode)
	}
	var listPage pagination.Result[Expense]
	if err := json.NewDecoder(listRes.Body).Decode(&listPage); err != nil {
		t.Fatal(err)
	}
	_ = listRes.Body.Close()
	for _, row := range listPage.Items {
		if row.ID == payrollExpenseID.String() && row.AmountMinorUnits == "35000000" {
			t.Fatalf("list leaked payroll amount: %+v", row)
		}
	}

	// 2. Entry detail & list mask payroll fields.
	entryRes := reqAs("history-accountant", http.MethodGet, "/api/v1/entries/"+payrollEntryID.String(), "", "")
	if entryRes.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET payroll entry = %d", entryRes.StatusCode)
	}
	var maskedEntry Entry
	if err := json.NewDecoder(entryRes.Body).Decode(&maskedEntry); err != nil {
		t.Fatal(err)
	}
	_ = entryRes.Body.Close()
	if maskedEntry.AmountMinorUnits == "42000000" || maskedEntry.EnteredAmount == "42000000.00000000" {
		t.Fatalf("accountant saw unmasked payroll entry amount: %+v", maskedEntry)
	}
	if maskedEntry.Title != nil && strings.Contains(*maskedEntry.Title, "Sara") {
		t.Fatalf("accountant saw unmasked payroll entry title: %q", *maskedEntry.Title)
	}
	if maskedEntry.Extras["person_name"] != revisions.RedactedPlaceholder || maskedEntry.Extras["salary"] != revisions.RedactedPlaceholder {
		t.Fatalf("accountant saw unmasked payroll entry extras: %+v", maskedEntry.Extras)
	}

	// 3. Draft detail masks payroll fields.
	draftRes := reqAs("history-accountant", http.MethodGet, "/api/v1/expenses/drafts/"+payrollDraftID.String(), "", "")
	if draftRes.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET payroll draft = %d", draftRes.StatusCode)
	}
	var maskedDraft ExpenseDraft
	if err := json.NewDecoder(draftRes.Body).Decode(&maskedDraft); err != nil {
		t.Fatal(err)
	}
	_ = draftRes.Body.Close()
	if maskedDraft.AmountMinorUnits != nil && *maskedDraft.AmountMinorUnits == "28000000" {
		t.Fatalf("accountant saw unmasked payroll draft amount: %+v", maskedDraft)
	}
	if maskedDraft.Extras["person_name"] != revisions.RedactedPlaceholder {
		t.Fatalf("accountant saw unmasked payroll draft extras: %+v", maskedDraft.Extras)
	}

	// 4. CSV export masks payroll expense amounts, titles, notes, and uploaders.
	csvRes := reqAs("history-accountant", http.MethodGet, "/api/v1/expenses/export.csv", "", "")
	if csvRes.StatusCode != http.StatusOK {
		t.Fatalf("accountant GET /expenses/export.csv = %d", csvRes.StatusCode)
	}
	records, err := csv.NewReader(csvRes.Body).ReadAll()
	_ = csvRes.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var foundPayrollCSV bool
	for _, rec := range records {
		if len(rec) > 0 && rec[0] == payrollExpenseID.String() {
			foundPayrollCSV = true
			joined := strings.Join(rec, "|")
			if strings.Contains(joined, "35000000") || strings.Contains(joined, "Ali Rezaei") {
				t.Fatalf("CSV export leaked payroll row to accountant: %v", rec)
			}
		}
	}
	if !foundPayrollCSV {
		t.Fatal("payroll expense row missing from CSV export")
	}

	// 5. Admin (has people.payroll.read + parties.sensitive.read) sees unmasked values everywhere.
	adminExpRes := reqAs("history-admin", http.MethodGet, "/api/v1/expenses/"+payrollExpenseID.String(), "", "")
	if adminExpRes.StatusCode != http.StatusOK {
		t.Fatalf("admin GET payroll expense = %d", adminExpRes.StatusCode)
	}
	adminExp := decodeExpense(t, adminExpRes)
	if adminExp.AmountMinorUnits != "35000000" || adminExp.Extras["iban"] != "IR820540102680020817909876" {
		t.Fatalf("admin did not see unmasked payroll expense: %+v", adminExp)
	}
	_ = time.Now()
}
