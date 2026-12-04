package people

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

// demoRawDocument returns the demo People document exactly as the shared vector
// file stores it, so the web shape (names, positions) is what gets saved.
func demoRawDocument(t *testing.T) []byte {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	path := filepath.Join(filepath.Dir(here), "../../../../../packages/people/test-vectors/payroll.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read shared payroll vectors: %v", err)
	}
	var file struct {
		Demo struct {
			Document json.RawMessage `json:"document"`
		} `json:"demo"`
	}
	if err := json.Unmarshal(raw, &file); err != nil || len(file.Demo.Document) == 0 {
		t.Fatalf("demo document missing from shared vectors: %v", err)
	}
	return file.Demo.Document
}

// editDocument returns the document with one employee's base wage changed.
func editDocument(t *testing.T, data []byte, employeeID string, base float64) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for _, item := range doc["employees"].([]any) {
		employee := item.(map[string]any)
		if employee["id"] == employeeID {
			employee["baseWageToman"] = base
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func payslipByEmployee(t *testing.T, payslips []Payslip, employeeID string) Payslip {
	t.Helper()
	for _, p := range payslips {
		if p.EmployeeID == employeeID {
			return p
		}
	}
	t.Fatalf("no payslip for %s", employeeID)
	return Payslip{}
}

// execInTx runs one statement as the organization in ctx and rolls back. It
// returns the statement's error, so a trigger or constraint refusal shows up.
func execInTx(t *testing.T, ctx context.Context, store *Store, query string, args ...any) error {
	t.Helper()
	tx, err := database.BeginTx(ctx, store.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, query, args...)
	return err
}

// execCommit runs one statement as the organization in ctx and commits it.
func execCommit(t *testing.T, ctx context.Context, store *Store, query string, args ...any) {
	t.Helper()
	tx, err := database.BeginTx(ctx, store.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func countRows(t *testing.T, store *Store, query string, args ...any) int {
	t.Helper()
	var n int
	if err := store.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestGenerateDemoPayslipsEqualCalculatePay(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	ctx := orgCtx(org)
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatalf("save demo document: %v", err)
	}

	result, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 3 || result.Refreshed != 0 || result.Unchanged != 0 || result.Inactive != 1 || result.Unlinked != 0 || result.Invalid != 0 {
		t.Fatalf("first generation = %+v", result)
	}
	payslips, err := store.ListPayslips(ctx, vectors.Demo.Period)
	if err != nil {
		t.Fatal(err)
	}
	if len(payslips) != 3 {
		t.Fatalf("payslips = %d, want 3 (the inactive employee is not paid)", len(payslips))
	}
	for _, p := range payslips {
		want := vectors.Demo.ExpectedByEmployee[p.EmployeeID]
		if p.Status != PayslipDraft || p.Version != 1 {
			t.Fatalf("%s: status %s version %d", p.EmployeeID, p.Status, p.Version)
		}
		if p.AllowanceMinor != int64(want.AllowanceTotal)*10 || p.GrossMinor != int64(want.GrossTotal)*10 ||
			p.KPIBonusMinor != int64(want.KpiBonusTotal)*10 || p.DeductionMinor != int64(want.DeductionTotal)*10 ||
			p.NetMinor != int64(want.NetPay)*10 {
			t.Fatalf("%s: totals %+v, want calculatePay %+v (Rial, ten per Toman)", p.EmployeeID, p, want)
		}
		full, err := store.GetPayslip(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		var lineSum int64
		for _, line := range full.Lines {
			switch line.Kind {
			case LineDeduction:
				lineSum -= line.AmountMinor
			default:
				lineSum += line.AmountMinor
			}
		}
		if lineSum != p.NetMinor {
			t.Fatalf("%s: lines sum to %d, net is %d", p.EmployeeID, lineSum, p.NetMinor)
		}
	}
}

func TestGenerateTwiceChangesNothing(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	before := countRows(t, store, `SELECT count(*) FROM people.payslip_revisions`)
	beforeLines := countRows(t, store, `SELECT count(*) FROM people.payslip_lines`)

	again, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if again.Created != 0 || again.Refreshed != 0 || again.Unchanged != 3 {
		t.Fatalf("second generation = %+v, want 3 unchanged", again)
	}
	if got := countRows(t, store, `SELECT count(*) FROM people.payslip_revisions`); got != before {
		t.Fatalf("revisions %d -> %d; an unchanged generation must write nothing", before, got)
	}
	if got := countRows(t, store, `SELECT count(*) FROM people.payslip_lines`); got != beforeLines {
		t.Fatalf("lines %d -> %d", beforeLines, got)
	}
}

func TestGenerateRefreshesDraftWhenDocumentChanges(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	vectors := loadPayrollVectors(t)
	doc := demoRawDocument(t)
	first, err := store.Put(ctx, 0, doc, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	edited := editDocument(t, doc, "emp-ali", 13000000)
	if _, err := store.Put(ctx, first.Version, edited, "manager-1"); err != nil {
		t.Fatal(err)
	}

	result, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Refreshed != 1 || result.Unchanged != 2 || result.Created != 0 {
		t.Fatalf("generation after an edit = %+v", result)
	}
	payslips, err := store.ListPayslips(ctx, vectors.Demo.Period)
	if err != nil {
		t.Fatal(err)
	}
	ali := payslipByEmployee(t, payslips, "emp-ali")
	if ali.Version != 2 {
		t.Fatalf("refreshed draft version = %d, want 2", ali.Version)
	}
	if ali.GrossMinor != 17000000*10 {
		t.Fatalf("refreshed gross = %d, want %d", ali.GrossMinor, 17000000*10)
	}
	if got := countRows(t, store, `SELECT count(*) FROM people.payslip_revisions WHERE payslip_id = $1 AND action = 'updated'`, ali.ID); got != 1 {
		t.Fatalf("updated revisions = %d, want 1", got)
	}
}

func TestApprovedPayslipIsNeverOverwrittenAndVoidIsRecorded(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	vectors := loadPayrollVectors(t)
	period := vectors.Demo.Period
	doc := demoRawDocument(t)
	saved, err := store.Put(ctx, 0, doc, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	payslips, _ := store.ListPayslips(ctx, period)
	ali := payslipByEmployee(t, payslips, "emp-ali")

	approved, err := store.ApprovePayslip(ctx, ali.ID, ali.Version, "manager-1")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if approved.Status != PayslipApproved || approved.Version != ali.Version+1 {
		t.Fatalf("approved = %+v", approved)
	}

	// The document changes, and generation must leave the approved payslip alone.
	edited := editDocument(t, doc, "emp-ali", 13000000)
	if _, err := store.Put(ctx, saved.Version, edited, "manager-1"); err != nil {
		t.Fatal(err)
	}
	result, err := store.GeneratePayslips(ctx, period, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Locked != 1 || result.Created != 0 || result.Refreshed != 0 {
		t.Fatalf("generation over an approved payslip = %+v", result)
	}
	still, _ := store.GetPayslip(ctx, ali.ID)
	if still.NetMinor != approved.NetMinor || still.Status != PayslipApproved {
		t.Fatalf("approved payslip changed: %+v", still)
	}

	if _, err := store.UpdatePayslipNote(ctx, ali.ID, approved.Version, nil, "manager-1"); !errors.Is(err, ErrPayslipNotDraft) {
		t.Fatalf("note on approved = %v, want ErrPayslipNotDraft", err)
	}
	if _, err := store.ApprovePayslip(ctx, ali.ID, approved.Version, "manager-1"); !errors.Is(err, ErrPayslipNotDraft) {
		t.Fatalf("second approve = %v, want ErrPayslipNotDraft", err)
	}

	voided, err := store.VoidPayslip(ctx, ali.ID, approved.Version, "entered twice", "manager-1")
	if err != nil {
		t.Fatalf("void approved: %v", err)
	}
	if voided.Status != PayslipVoid || voided.VoidReason == nil || *voided.VoidReason != "entered twice" {
		t.Fatalf("voided = %+v", voided)
	}
	if got := countRows(t, store, `SELECT count(*) FROM people.payslip_revisions WHERE payslip_id = $1 AND action = 'voided' AND details->>'reason' = 'entered twice'`, ali.ID); got != 1 {
		t.Fatalf("void revision without the reason in details: %d", got)
	}
	if got := countRows(t, store, `SELECT count(*) FROM people.payslip_revisions WHERE payslip_id = $1 AND action = 'voided'`, ali.ID); got != 1 {
		t.Fatalf("voided revisions = %d, want 1", got)
	}
	if _, err := store.VoidPayslip(ctx, ali.ID, voided.Version, "again", "manager-1"); !errors.Is(err, ErrPayslipNotVoidable) {
		t.Fatalf("void of void = %v, want ErrPayslipNotVoidable", err)
	}

	// A void payslip does not block a new draft for the period.
	again, err := store.GeneratePayslips(ctx, period, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	if again.Created != 1 {
		t.Fatalf("generation after void = %+v, want one new draft", again)
	}
	live, _ := store.ListPayslips(ctx, period)
	fresh := payslipByEmployee(t, live, "emp-ali")
	if fresh.ID == ali.ID || fresh.Status != PayslipDraft || fresh.NetMinor != (13000000+4000000+1208334-900000)*10 {
		t.Fatalf("new draft after void = %+v", fresh)
	}
}

func TestPaidPayslipRefusesVoidAndEdits(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	payslips, _ := store.ListPayslips(ctx, vectors.Demo.Period)
	sara := payslipByEmployee(t, payslips, "emp-sara")
	approved, err := store.ApprovePayslip(ctx, sara.ID, sara.Version, "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	// Paying is slice #544; here only the schema status is set, by SQL.
	execCommit(t, ctx, store, `UPDATE people.payslips SET status = 'paid' WHERE id = $1`, sara.ID)
	if _, err := store.VoidPayslip(ctx, sara.ID, approved.Version, "late", "manager-1"); !errors.Is(err, ErrPayslipNotVoidable) {
		t.Fatalf("void of paid = %v, want ErrPayslipNotVoidable", err)
	}
	if _, err := store.UpdatePayslipNote(ctx, sara.ID, approved.Version, nil, "manager-1"); !errors.Is(err, ErrPayslipNotDraft) {
		t.Fatalf("note on paid = %v, want ErrPayslipNotDraft", err)
	}
}

func TestDatabaseRefusesEditsOfApprovedPayslip(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	payslips, _ := store.ListPayslips(ctx, vectors.Demo.Period)
	reza := payslipByEmployee(t, payslips, "emp-reza")
	if _, err := store.ApprovePayslip(ctx, reza.ID, reza.Version, "manager-1"); err != nil {
		t.Fatal(err)
	}
	if err := execInTx(t, ctx, store, `UPDATE people.payslips SET net_minor_units = 0 WHERE id = $1`, reza.ID); err == nil {
		t.Fatal("an approved payslip accepted an amount change")
	}
	if err := execInTx(t, ctx, store, `DELETE FROM people.payslips WHERE id = $1`, reza.ID); err == nil {
		t.Fatal("an approved payslip was deleted")
	}
	if err := execInTx(t, ctx, store, `INSERT INTO people.payslip_lines (id, org_id, payslip_id, position, kind, code, amount_minor_units)
		SELECT gen_random_uuid(), org_id, id, 99, 'allowance', 'extra', 1 FROM people.payslips WHERE id = $1`, reza.ID); err == nil {
		t.Fatal("a line was added to an approved payslip")
	}
	if err := execInTx(t, ctx, store, `UPDATE people.payslip_revisions SET action = 'updated' WHERE payslip_id = $1`, reza.ID); err == nil {
		t.Fatal("a revision was rewritten")
	}
	if err := execInTx(t, ctx, store, `INSERT INTO people.payslips (id, org_id, period, employee_id, party_id, engagement_id, status,
		allowance_minor_units, gross_minor_units, kpi_bonus_minor_units, deduction_minor_units, net_minor_units)
		SELECT gen_random_uuid(), org_id, period, employee_id, party_id, engagement_id, 'draft',
		allowance_minor_units, gross_minor_units, kpi_bonus_minor_units, deduction_minor_units, net_minor_units
		FROM people.payslips WHERE id = $1`, reza.ID); err == nil || !strings.Contains(err.Error(), "payslips_org_employee_period_live_key") {
		t.Fatalf("second live payslip for one employee and period = %v, want the unique index", err)
	}
}

func TestPayslipApprovalChecksTheVersion(t *testing.T) {
	store := openStore(t)
	ctx := orgCtx(uuid.New())
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	payslips, _ := store.ListPayslips(ctx, vectors.Demo.Period)
	ali := payslipByEmployee(t, payslips, "emp-ali")
	_, err := store.ApprovePayslip(ctx, ali.ID, ali.Version+5, "manager-1")
	var conflict *revisions.VersionConflictError
	if !errors.As(err, &conflict) || conflict.Current != int(ali.Version) {
		t.Fatalf("stale approve = %v, want a version conflict at %d", err, ali.Version)
	}
	if _, err := store.ApprovePayslip(ctx, uuid.New(), 1, "manager-1"); !errors.Is(err, ErrPayslipNotFound) {
		t.Fatalf("approve of a missing payslip = %v", err)
	}
}

func TestPayslipsAreIsolatedByOrganization(t *testing.T) {
	store := openStore(t)
	orgA := uuid.New()
	orgB := uuid.New()
	ctxA := orgCtx(orgA)
	ctxB := orgCtx(orgB)
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctxA, 0, demoRawDocument(t), "manager-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctxA, vectors.Demo.Period, "manager-a"); err != nil {
		t.Fatal(err)
	}
	payslips, _ := store.ListPayslips(ctxA, vectors.Demo.Period)
	if len(payslips) != 3 {
		t.Fatalf("org A payslips = %d", len(payslips))
	}
	if _, err := store.GetPayslip(ctxB, payslips[0].ID); !errors.Is(err, ErrPayslipNotFound) {
		t.Fatalf("org B reads org A payslip: %v", err)
	}
	if other, _ := store.ListPayslips(ctxB, vectors.Demo.Period); len(other) != 0 {
		t.Fatalf("org B lists %d payslips", len(other))
	}
	empty, err := store.GeneratePayslips(ctxB, vectors.Demo.Period, "manager-b")
	if err != nil || empty.Created != 0 {
		t.Fatalf("org B generation without a document = %+v, %v", empty, err)
	}
}

func TestPayslipPartyAndEngagementComeFromTheLink(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	ctx := orgCtx(org)
	vectors := loadPayrollVectors(t)
	if _, err := store.Put(ctx, 0, demoRawDocument(t), "manager-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GeneratePayslips(ctx, vectors.Demo.Period, "manager-1"); err != nil {
		t.Fatal(err)
	}
	payslips, _ := store.ListPayslips(ctx, vectors.Demo.Period)
	for _, p := range payslips {
		var party, engagement uuid.UUID
		if err := store.db.QueryRow(`SELECT party_id, engagement_id FROM people.employee_parties WHERE org_id = $1 AND employee_id = $2`, org, p.EmployeeID).Scan(&party, &engagement); err != nil {
			t.Fatal(err)
		}
		if p.PartyID != party || p.EngagementID != engagement {
			t.Fatalf("%s: payslip party %s engagement %s, link %s %s", p.EmployeeID, p.PartyID, p.EngagementID, party, engagement)
		}
	}
}
