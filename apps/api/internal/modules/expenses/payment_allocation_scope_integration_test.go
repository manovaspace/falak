package expenses

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// paymentScopeJSON decodes a finance payment response with allocations kept as
// raw maps so tests can assert which keys are absent on a restricted row.
type paymentScopeJSON struct {
	ID                    string           `json:"id"`
	AmountMinorUnits      string           `json:"amount_minor_units"`
	AllocatedMinorUnits   string           `json:"allocated_minor_units"`
	UnallocatedMinorUnits string           `json:"unallocated_minor_units"`
	Allocations           []map[string]any `json:"allocations"`
}

var restrictedAllocationKeys = []string{
	"entry_type", "entry_title", "category_id", "category_name_fa", "category_name_en", "entry_total_minor_units",
}

func findScopeAlloc(t *testing.T, payment paymentScopeJSON, entryID string) map[string]any {
	t.Helper()
	for _, alloc := range payment.Allocations {
		if alloc["entry_id"] == entryID {
			return alloc
		}
	}
	t.Fatalf("payment %s has no allocation for entry %s; allocations = %+v", payment.ID, entryID, payment.Allocations)
	return nil
}

func assertRestrictedAllocation(t *testing.T, alloc map[string]any, wantAmount string) {
	t.Helper()
	if alloc["restricted"] != true {
		t.Fatalf("restricted = %v, want true; row = %+v", alloc["restricted"], alloc)
	}
	for _, key := range restrictedAllocationKeys {
		if _, ok := alloc[key]; ok {
			t.Fatalf("restricted row exposes %q = %v; row = %+v", key, alloc[key], alloc)
		}
	}
	if alloc["id"] == nil || alloc["id"] == "" {
		t.Fatalf("restricted row lost its id; row = %+v", alloc)
	}
	if alloc["amount_minor_units"] != wantAmount {
		t.Fatalf("restricted row amount = %v, want %s", alloc["amount_minor_units"], wantAmount)
	}
}

func assertVisibleAllocation(t *testing.T, alloc map[string]any, wantTitle, wantTotal, wantAmount string) {
	t.Helper()
	if alloc["restricted"] != false {
		t.Fatalf("restricted = %v, want false; row = %+v", alloc["restricted"], alloc)
	}
	if alloc["entry_title"] != wantTitle {
		t.Fatalf("entry_title = %v, want %q", alloc["entry_title"], wantTitle)
	}
	if alloc["entry_total_minor_units"] != wantTotal {
		t.Fatalf("entry_total_minor_units = %v, want %s", alloc["entry_total_minor_units"], wantTotal)
	}
	if alloc["amount_minor_units"] != wantAmount {
		t.Fatalf("amount_minor_units = %v, want %s", alloc["amount_minor_units"], wantAmount)
	}
}

// currentAccountScopeJSON decodes the party ledger rows that carry payment allocations.
type currentAccountScopeJSON struct {
	Movements []map[string]any `json:"movements"`
}

func findLedgerRow(t *testing.T, ledger currentAccountScopeJSON, paymentID, entryID string) map[string]any {
	t.Helper()
	for _, row := range ledger.Movements {
		if row["payment_id"] == paymentID && row["entry_id"] == entryID {
			return row
		}
	}
	t.Fatalf("ledger has no row for payment %s entry %s; rows = %+v", paymentID, entryID, ledger.Movements)
	return nil
}

func TestFinancePaymentAllocationsHideOutOfScopeEntryDetails(t *testing.T) {
	h := newPaymentsTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// An owner-nature category puts allocations on the party ledger.
	ownerCat, err := h.store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
		Slug: "owner-draw", NameFA: "برداشت مالک", NameEN: "Owner draw",
		Nature: ptrCategoryNature(NatureOwner), SortOrder: 3, Actor: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.partyStore.AddRole(ctx, h.partyA, parties.RoleInput{Role: parties.RoleOwner}, "setup"); err != nil {
		t.Fatal(err)
	}

	eSiteB := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500","title":"فاکتور شعبه دو","occurred_at":"2026-11-01T08:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		ownerCat.ID, h.partyA, h.siteB,
	)), http.StatusCreated)
	eSiteA := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"1000","title":"فاکتور شعبه اول","occurred_at":"2026-11-02T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		ownerCat.ID, h.partyA, h.siteA,
	)), http.StatusCreated)
	eSiteA2 := decodeJSONBody[Entry](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"500","title":"فاکتور سوم","occurred_at":"2026-11-03T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		ownerCat.ID, h.partyA, h.siteA,
	)), http.StatusCreated)
	// Uploaded by the mixed-role subject: full read on site A, read.own on site B.
	eOwnB := decodeJSONBody[Entry](t, h.doReq(t, h.tokenMixed, http.MethodPost, "/api/v1/entries", fmt.Sprintf(
		`{"type":"out","category_id":%q,"amount":"700","title":"فاکتور کاربر مختلط","occurred_at":"2026-11-04T10:00:00Z","counterparty_party_id":%q,"site_id":%q}`,
		ownerCat.ID, h.partyA, h.siteB,
	)), http.StatusCreated)

	// The organization-level admin records a site-A payment that allocates to
	// site-B entries. A site-A manager cannot create this, so the admin does it.
	created := decodeJSONBody[paymentScopeJSON](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments", fmt.Sprintf(
		`{"direction":"out","money_account_id":%q,"amount":"1200","paid_at":"2026-11-21T10:00:00+03:30","method":"bank_transfer","counterparty_party_id":%q,"payment_detail_id":%q,"allocations":[{"entry_id":%q,"amount":"500"},{"entry_id":%q,"amount":"300"},{"entry_id":%q,"amount":"200"}]}`,
		h.siteACashID, h.partyA, h.partyADetail, eSiteB.ID, eSiteA.ID, eOwnB.ID,
	)), http.StatusCreated)
	if created.AllocatedMinorUnits != "10000" || created.UnallocatedMinorUnits != "2000" {
		t.Fatalf("created totals alloc:%s unalloc:%s", created.AllocatedMinorUnits, created.UnallocatedMinorUnits)
	}
	// The organization-level create response carries full details.
	assertVisibleAllocation(t, findScopeAlloc(t, created, eSiteB.ID), "فاکتور شعبه دو", "5000", "5000")
	assertVisibleAllocation(t, findScopeAlloc(t, created, eSiteA.ID), "فاکتور شعبه اول", "10000", "3000")
	assertVisibleAllocation(t, findScopeAlloc(t, created, eOwnB.ID), "فاکتور کاربر مختلط", "7000", "2000")

	// Organization-level reader: full details on the get route.
	adminGet := decodeJSONBody[paymentScopeJSON](t, h.doReq(t, h.tokenAdmin, http.MethodGet, "/api/v1/payments/"+created.ID, ""), http.StatusOK)
	assertVisibleAllocation(t, findScopeAlloc(t, adminGet, eSiteB.ID), "فاکتور شعبه دو", "5000", "5000")

	// Site-A manager: site-A rows keep their details, site-B rows are restricted.
	// Totals still add up.
	mgrGet := decodeJSONBody[paymentScopeJSON](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/payments/"+created.ID, ""), http.StatusOK)
	assertRestrictedAllocation(t, findScopeAlloc(t, mgrGet, eSiteB.ID), "5000")
	assertVisibleAllocation(t, findScopeAlloc(t, mgrGet, eSiteA.ID), "فاکتور شعبه اول", "10000", "3000")
	assertRestrictedAllocation(t, findScopeAlloc(t, mgrGet, eOwnB.ID), "2000")
	if mgrGet.AllocatedMinorUnits != "10000" || mgrGet.UnallocatedMinorUnits != "2000" || len(mgrGet.Allocations) != 3 {
		t.Fatalf("manager totals alloc:%s unalloc:%s rows:%d", mgrGet.AllocatedMinorUnits, mgrGet.UnallocatedMinorUnits, len(mgrGet.Allocations))
	}

	// Mixed-role subject: the entry it uploaded on site B is readable through
	// read.own; the entry another subject uploaded on site B is restricted.
	mixedGet := decodeJSONBody[paymentScopeJSON](t, h.doReq(t, h.tokenMixed, http.MethodGet, "/api/v1/payments/"+created.ID, ""), http.StatusOK)
	assertRestrictedAllocation(t, findScopeAlloc(t, mixedGet, eSiteB.ID), "5000")
	assertVisibleAllocation(t, findScopeAlloc(t, mixedGet, eSiteA.ID), "فاکتور شعبه اول", "10000", "3000")
	assertVisibleAllocation(t, findScopeAlloc(t, mixedGet, eOwnB.ID), "فاکتور کاربر مختلط", "7000", "2000")

	// Site-A manager: the list route applies the same rule to each row.
	mgrList := decodeJSONBody[pagination.Result[paymentScopeJSON]](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/payments", ""), http.StatusOK)
	var listed *paymentScopeJSON
	for i := range mgrList.Items {
		if mgrList.Items[i].ID == created.ID {
			listed = &mgrList.Items[i]
		}
	}
	if listed == nil {
		t.Fatalf("payment %s missing from site-A list", created.ID)
	}
	assertRestrictedAllocation(t, findScopeAlloc(t, *listed, eSiteB.ID), "5000")
	assertVisibleAllocation(t, findScopeAlloc(t, *listed, eSiteA.ID), "فاکتور شعبه اول", "10000", "3000")

	// Site-A manager: the allocate route returns the existing restricted rows
	// next to the new site-A allocation.
	mgrAlloc := decodeJSONBody[paymentScopeJSON](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/"+created.ID+"/allocations", fmt.Sprintf(
		`{"allocations":[{"entry_id":%q,"amount":"200"}]}`, eSiteA2.ID,
	)), http.StatusOK)
	if mgrAlloc.AllocatedMinorUnits != "12000" || mgrAlloc.UnallocatedMinorUnits != "0" {
		t.Fatalf("allocate totals alloc:%s unalloc:%s", mgrAlloc.AllocatedMinorUnits, mgrAlloc.UnallocatedMinorUnits)
	}
	assertRestrictedAllocation(t, findScopeAlloc(t, mgrAlloc, eSiteB.ID), "5000")
	assertVisibleAllocation(t, findScopeAlloc(t, mgrAlloc, eSiteA2.ID), "فاکتور سوم", "5000", "2000")

	// Site-A manager: the spread preview lists only entries the caller can read.
	type spreadScopeJSON struct {
		Allocations []spreadProposalItem `json:"allocations"`
	}
	spread := decodeJSONBody[spreadScopeJSON](t, h.doReq(t, h.tokenSiteAMgr, http.MethodPost, "/api/v1/payments/spread", fmt.Sprintf(
		`{"direction":"out","counterparty_party_id":%q,"amount":"2000"}`, h.partyA,
	)), http.StatusOK)
	for _, proposal := range spread.Allocations {
		if proposal.EntryID == eSiteB.ID || proposal.EntryID == eOwnB.ID {
			t.Fatalf("spread preview exposes site-B entry %s to a site-A manager", proposal.EntryID)
		}
	}

	// Party ledger: the payment-allocation rows hide the title of unreadable entries.
	mgrLedger := decodeJSONBody[currentAccountScopeJSON](t, h.doReq(t, h.tokenSiteAMgr, http.MethodGet, "/api/v1/current-accounts/"+h.partyA.String(), ""), http.StatusOK)
	restrictedRow := findLedgerRow(t, mgrLedger, created.ID, eSiteB.ID)
	if restrictedRow["restricted"] != true || restrictedRow["title"] != nil || restrictedRow["amount_minor_units"] == nil {
		t.Fatalf("manager ledger row for site-B entry = %+v, want restricted with no title", restrictedRow)
	}
	visibleRow := findLedgerRow(t, mgrLedger, created.ID, eSiteA.ID)
	if visibleRow["restricted"] != false || visibleRow["title"] != "فاکتور شعبه اول" {
		t.Fatalf("manager ledger row for site-A entry = %+v, want visible title", visibleRow)
	}
	adminLedger := decodeJSONBody[currentAccountScopeJSON](t, h.doReq(t, h.tokenAdmin, http.MethodGet, "/api/v1/current-accounts/"+h.partyA.String(), ""), http.StatusOK)
	if row := findLedgerRow(t, adminLedger, created.ID, eSiteB.ID); row["restricted"] != false || row["title"] != "فاکتور شعبه دو" {
		t.Fatalf("admin ledger row for site-B entry = %+v, want full title", row)
	}

	// Organization-level void: the void response carries full details.
	voided := decodeJSONBody[paymentScopeJSON](t, h.doReq(t, h.tokenAdmin, http.MethodPost, "/api/v1/payments/"+created.ID+"/void", `{"reason":"scope test void"}`), http.StatusOK)
	assertVisibleAllocation(t, findScopeAlloc(t, voided, eSiteB.ID), "فاکتور شعبه دو", "5000", "5000")
}
