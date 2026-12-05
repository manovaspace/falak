package inventory

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/authorization"
)

// TestReceiveBatchDescriberSummaryForDiscrepancyAndFinanceReaders covers #679: a caller who
// reads discrepancies or finance, but not inventory, sees a receive batch's label, status and
// path for the sites its grant covers. Inventory readers keep the full label with the line count.
func TestReceiveBatchDescriberSummaryForDiscrepancyAndFinanceReaders(t *testing.T) {
	f := newReceiveFirstFixture(t)
	if err := identity.SyncSystemRoles(f.ctx, f.db, testOrg); err != nil {
		t.Fatalf("sync system roles: %v", err)
	}
	siteOne := f.site
	var siteTwo uuid.UUID
	if err := f.db.QueryRowContext(f.ctx, `SELECT site_id FROM inventory.locations WHERE org_id=$1 AND id=$2`, testOrg, f.site2Loc).Scan(&siteTwo); err != nil {
		t.Fatalf("second site: %v", err)
	}

	siteOnly := f.recordReceive(t, receiveEntry(f.item, f.shelf, 2))
	siteTwoOnly := f.recordReceive(t, receiveEntry(f.item, f.site2Loc, 3))
	acrossSites := f.recordReceive(t, receiveEntry(f.item, f.shelf, 1), receiveEntry(f.item, f.site2Loc, 1))

	assign := func(subject, role string, site *uuid.UUID) {
		t.Helper()
		if _, err := f.db.ExecContext(f.ctx, `INSERT INTO access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, subject, testOrg); err != nil {
			t.Fatal(err)
		}
		scopeType, scopeID := "", ""
		if site != nil {
			scopeType, scopeID = string(identity.ScopeSite), site.String()
		}
		if _, err := f.db.ExecContext(f.ctx, `INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, testOrg, subject, role, scopeType, scopeID); err != nil {
			t.Fatal(err)
		}
	}
	assign("describer-staff", "staff", nil)
	assign("describer-accountant", "accountant", nil)
	assign("describer-accountant-site-one", "accountant", &siteOne)
	assign("describer-cashier", "cashier", nil)

	authorizer, err := identity.NewAuthorizer(identity.NewPostgresAuthorizationStore(f.db))
	if err != nil {
		t.Fatal(err)
	}
	callerCtx := func(subject string) context.Context {
		return identity.WithAuthorization(f.ctx, authorizer, authorization.Principal{Subject: subject, OrgID: testOrg.String()})
	}
	describe := func(subject string, batches ...uuid.UUID) []refs.Summary {
		t.Helper()
		targets := make([]refs.Ref, len(batches))
		for i, batch := range batches {
			targets[i] = refs.Ref{Module: "inventory", Type: receiveBatchType, ID: batch}
		}
		out, err := f.store.DescribeMany(callerCtx(subject), targets)
		if err != nil {
			t.Fatalf("describe as %s: %v", subject, err)
		}
		return out
	}
	requireSummary := func(subject string, got refs.Summary, wantAccessible bool) {
		t.Helper()
		if got.Accessible != wantAccessible {
			t.Fatalf("%s accessible = %v for %s, want %v", subject, got.Accessible, got.Ref.ID, wantAccessible)
		}
	}

	// Inventory reader: full label with the line count, for every batch.
	for i, got := range describe("describer-staff", siteOnly, siteTwoOnly, acrossSites) {
		requireSummary("staff", got, true)
		if !strings.Contains(got.Label, "lines") {
			t.Fatalf("staff label %d = %q, want the full label with the line count", i, got.Label)
		}
	}

	// Organization-wide accountant: summary for every batch, with no line count.
	for i, got := range describe("describer-accountant", siteOnly, siteTwoOnly, acrossSites) {
		requireSummary("accountant", got, true)
		if strings.Contains(got.Label, "lines") || !strings.HasPrefix(got.Label, "Receive · ") {
			t.Fatalf("accountant label %d = %q, want the date-only summary label", i, got.Label)
		}
		if got.Status == "" || got.Path != "/inventory/movements" || got.Amount != nil {
			t.Fatalf("accountant summary %d = %+v, want status and path only", i, got)
		}
	}

	// Site-one accountant: only the batch that stays on site one is visible. A batch that
	// also touches site two is restricted, because one grant does not cover every site.
	siteOneView := describe("describer-accountant-site-one", siteOnly, siteTwoOnly, acrossSites)
	requireSummary("site-one accountant", siteOneView[0], true)
	requireSummary("site-one accountant", siteOneView[1], false)
	requireSummary("site-one accountant", siteOneView[2], false)

	// Cashier reads only its own finance entries: every batch is restricted.
	for _, got := range describe("describer-cashier", siteOnly, siteTwoOnly, acrossSites) {
		requireSummary("cashier", got, false)
	}

	// An unknown batch is restricted for every caller, not an error.
	missing := uuid.New()
	for _, got := range describe("describer-accountant", missing) {
		requireSummary("accountant missing batch", got, false)
	}

	// Without an attached authorizer the describer fails closed.
	targets := []refs.Ref{{Module: "inventory", Type: receiveBatchType, ID: siteOnly}}
	out, err := f.store.DescribeMany(f.ctx, targets)
	if err != nil {
		t.Fatalf("describe without authorization: %v", err)
	}
	requireSummary("unauthenticated", out[0], false)
}

// recordReceive records one receive batch through the application service and returns its ID.
func (f receiveFirstFixture) recordReceive(t *testing.T, entries ...models.MovementBatchEntry) uuid.UUID {
	t.Helper()
	batch, err := f.app.Create(f.ctx, f.receiveRequest(false, nil, entries...), "u-staff", false)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	return batch.ID
}
