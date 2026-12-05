package reports_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestLedgerReportParityOnFrytoFixture runs every report on the entry-based path
// and on the ledger path for the same Fryto fixture and compares the whole JSON
// body of each response, so every total, count and row is covered (ADR-088 slice 4).
// The ledger path is switched on by the flag reports.source in ledger.report_settings.
func TestLedgerReportParityOnFrytoFixture(t *testing.T) {
	h := newReportsHarness(t, true)
	ctx := tenancy.WithOrg(context.Background(), h.orgID)

	// The journal is double entry: every balance of every account sums to zero.
	reader := store.NewReportReader(h.db)
	accountBalances, err := reports.AccountBalances(ctx, reader, nil)
	if err != nil {
		t.Fatalf("AccountBalances() error = %v", err)
	}
	var netAll int64
	for _, b := range accountBalances {
		netAll += b.NetMinor()
	}
	if netAll != 0 {
		t.Fatalf("journal is not balanced: net over all accounts = %d", netAll)
	}

	paths := []string{
		"/api/v1/reports/profit-and-loss?unit=TOMAN",
		"/api/v1/reports/profit-and-loss?unit=IRR",
		"/api/v1/reports/profit-and-loss?unit=TOMAN&site=" + h.qarenID.String(),
		"/api/v1/reports/profit-and-loss?unit=TOMAN&site=" + h.salmanID.String(),
		"/api/v1/reports/totals?group_by=site&unit=TOMAN",
		"/api/v1/reports/totals?group_by=category&unit=TOMAN",
		"/api/v1/reports/totals?group_by=recorder&unit=TOMAN",
		"/api/v1/reports/totals?group_by=nature&unit=TOMAN",
		"/api/v1/reports/cash",
		"/api/v1/reports/cash?site=" + h.qarenID.String(),
	}

	setReportSource(t, h, reports.ReportSourceEntries)
	entryBodies := make(map[string]any, len(paths))
	for _, path := range paths {
		entryBodies[path] = getReportJSON(t, h, path)
	}

	setReportSource(t, h, reports.ReportSourceLedger)
	t.Cleanup(func() { setReportSource(t, h, reports.ReportSourceEntries) })
	for _, path := range paths {
		ledgerBody := getReportJSON(t, h, path)
		if !reflect.DeepEqual(entryBodies[path], ledgerBody) {
			t.Errorf("%s: ledger report differs from the entry report\nentries: %s\nledger:  %s",
				path, compactJSON(entryBodies[path]), compactJSON(ledgerBody))
		}
	}
}

// setReportSource writes the report source flag of the harness organization.
func setReportSource(t *testing.T, h reportsTestHarness, source string) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), h.orgID)
	tx, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
INSERT INTO ledger.report_settings (org_id, report_source)
VALUES ($1, $2)
ON CONFLICT (org_id) DO UPDATE SET report_source = EXCLUDED.report_source, updated_at = now()`,
		h.orgID, source); err != nil {
		t.Fatalf("set report source %q: %v", source, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit report source: %v", err)
	}
}

// getReportJSON returns the decoded body of a report, failing on any non-200 status.
func getReportJSON(t *testing.T, h reportsTestHarness, path string) any {
	t.Helper()
	resp := h.req(t, http.MethodGet, path, "admin-1", nil)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, resp.StatusCode)
	}
	var body any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("GET %s: decode: %v", path, err)
	}
	return body
}

func compactJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return strings.TrimSpace(string(b))
}
