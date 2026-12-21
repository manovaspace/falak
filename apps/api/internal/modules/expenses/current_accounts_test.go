package expenses

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCurrentAccountNature(t *testing.T) {
	cases := []struct {
		name  string
		roles []PartyRole
		want  CategoryNature
	}{
		{name: "no roles", roles: nil, want: NatureFinancing},
		{name: "staff", roles: []PartyRole{PartyRoleStaff}, want: NatureFinancing},
		{name: "owner", roles: []PartyRole{PartyRoleOwner}, want: NatureOwner},
		{name: "owner+staff", roles: []PartyRole{PartyRoleOwner, PartyRoleStaff}, want: NatureOwner},
		{name: "supplier", roles: []PartyRole{PartyRoleSupplier}, want: NatureFinancing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CurrentAccountNature(tc.roles); got != tc.want {
				t.Fatalf("CurrentAccountNature(%v) = %q, want %q", tc.roles, got, tc.want)
			}
		})
	}
}

func TestCurrentAccountSignedAmount(t *testing.T) {
	cases := []struct {
		kind   CurrentAccountMovementKind
		amount int64
		want   int64
		wantOK bool
	}{
		{MovementPaidFromPersonalAccount, 500000, 500000, true},
		{MovementReceivedIntoPersonalAccount, 500000, -500000, true},
		{MovementTransferFromPersonalAccount, 500000, 500000, true},
		{MovementTransferToPersonalAccount, 500000, -500000, true},
		{MovementPersonalAccountOpening, 500000, -500000, true},
		{MovementPersonalAccountAdjustment, 500000, -500000, true},
		{MovementOwnerOrFinancingOut, 500000, -500000, true},
		{MovementOwnerOrFinancingIn, 500000, 500000, true},
		{CurrentAccountMovementKind("unknown"), 500000, 0, false},
	}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			got, ok := CurrentAccountSignedAmount(tc.kind, tc.amount)
			if ok != tc.wantOK || got != tc.want {
				t.Fatalf("CurrentAccountSignedAmount(%q, %d) = (%d, %v), want (%d, %v)", tc.kind, tc.amount, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestBuildCurrentAccountStatementWithFrom(t *testing.T) {
	partyID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	id1 := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id2 := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	id3 := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	id4 := uuid.MustParse("00000000-0000-0000-0000-000000000004")

	t0 := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC) // same instant as t1, breaks by SortID
	t3 := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)

	movements := []CurrentAccountRawMovement{
		{SortID: id3, OccurredAt: t2, Kind: MovementOwnerOrFinancingOut, AmountMinor: 4000000},
		{SortID: id1, OccurredAt: t0, Kind: MovementPaidFromPersonalAccount, AmountMinor: 5000000},
		{SortID: id4, OccurredAt: t3, Kind: MovementOwnerOrFinancingIn, AmountMinor: 1500000},
		{SortID: id2, OccurredAt: t1, Kind: MovementTransferToPersonalAccount, AmountMinor: 2000000},
	}

	from := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)

	res := BuildCurrentAccountStatement(partyID, NatureFinancing, "org", movements, &from, &to, 50, 0)
	if res.BalanceMinorUnits != "500000" {
		t.Fatalf("balance_minor_units = %q, want 500000 (whole history)", res.BalanceMinorUnits)
	}
	if res.Direction != CurrentAccountDirectionBusinessOwes {
		t.Fatalf("direction = %q, want business_owes", res.Direction)
	}
	if res.OpeningBalanceMinorUnits != "5000000" {
		t.Fatalf("opening_balance_minor_units = %q, want 5000000", res.OpeningBalanceMinorUnits)
	}
	if res.Total != 2 || len(res.Movements) != 2 {
		t.Fatalf("total/len = %d/%d, want 2/2", res.Total, len(res.Movements))
	}
	if res.Movements[0].Kind != MovementTransferToPersonalAccount || res.Movements[0].AmountMinorUnits != "-2000000" || res.Movements[0].RunningBalanceMinorUnits != "3000000" {
		t.Fatalf("movement[0] = %+v, want transfer_to_personal_account -2000000 running 3000000", res.Movements[0])
	}
	if res.Movements[1].Kind != MovementOwnerOrFinancingOut || res.Movements[1].AmountMinorUnits != "-4000000" || res.Movements[1].RunningBalanceMinorUnits != "-1000000" {
		t.Fatalf("movement[1] = %+v, want owner_or_financing_out -4000000 running -1000000", res.Movements[1])
	}

	// Verify pagination preserves running balances from opening balance.
	paged := BuildCurrentAccountStatement(partyID, NatureFinancing, "org", movements, &from, &to, 1, 1)
	if paged.Total != 2 || len(paged.Movements) != 1 || paged.Movements[0].RunningBalanceMinorUnits != "-1000000" {
		t.Fatalf("paged statement = %+v, want total 2 len 1 running -1000000", paged)
	}
}

// TestCurrentAccountTermARowsRestrictUnreadableEntryTitle covers personal-account
// rows (Term A) that name an entry. Their visibility follows the account site, so
// the title must follow the entry's own site and uploader.
func TestCurrentAccountTermARowsRestrictUnreadableEntryTitle(t *testing.T) {
	partyID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	accountID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	entryReadable := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	entryUnreadable := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	siteA := uuid.MustParse("55555555-5555-5555-5555-555555555555")
	siteB := uuid.MustParse("66666666-6666-6666-6666-666666666666")
	title := "فاکتور محرمانه"
	occurred := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	// The account site is siteA for both rows, so both pass the account-site scope.
	readableRow := AccountMovement{ID: uuid.New(), Kind: MovementIn, AmountMinor: 100, OccurredAt: occurred, EntryID: &entryReadable, SiteID: &siteA, Title: &title}
	unreadableRow := AccountMovement{ID: uuid.New(), Kind: MovementIn, AmountMinor: 200, OccurredAt: occurred, EntryID: &entryUnreadable, SiteID: &siteA, Title: &title}
	noEntryRow := AccountMovement{ID: uuid.New(), Kind: MovementOpening, AmountMinor: 300, OccurredAt: occurred, SiteID: &siteA, Title: &title}

	byParty := make(map[uuid.UUID][]CurrentAccountRawMovement)
	for _, m := range []AccountMovement{readableRow, unreadableRow, noEntryRow} {
		raw, ok := mapTermAAccountMovement(accountID, m)
		if !ok {
			t.Fatalf("mapTermAAccountMovement(%+v) rejected the row", m)
		}
		byParty[partyID] = append(byParty[partyID], raw)
	}

	attachEntryRefs(byParty, map[uuid.UUID]allocatedEntryRef{
		entryReadable:   {SiteID: &siteA, OwnerSubject: "other"},
		entryUnreadable: {SiteID: &siteB, OwnerSubject: "other"},
	})

	// The caller can read site A entries only.
	restrictCurrentAccountTitles(byParty[partyID], func(siteID *uuid.UUID, _ string) bool {
		return siteID != nil && *siteID == siteA
	})

	rows := byParty[partyID]
	if rows[0].Restricted || rows[0].Title == nil || *rows[0].Title != title {
		t.Fatalf("readable entry row = restricted:%v title:%v, want visible title", rows[0].Restricted, rows[0].Title)
	}
	if !rows[1].Restricted || rows[1].Title != nil {
		t.Fatalf("unreadable entry row = restricted:%v title:%v, want restricted with no title", rows[1].Restricted, rows[1].Title)
	}
	if rows[1].EntryID == nil || *rows[1].EntryID != entryUnreadable || rows[1].AmountMinor != 200 {
		t.Fatalf("restricted row lost entry_id or amount: %+v", rows[1])
	}
	if rows[2].Restricted || rows[2].Title == nil {
		t.Fatalf("row without entry = restricted:%v title:%v, want unchanged", rows[2].Restricted, rows[2].Title)
	}

	statement := BuildCurrentAccountStatement(partyID, NatureFinancing, "sites", rows, nil, nil, 50, 0)
	var restrictedOut *CurrentAccountMovement
	for i := range statement.Movements {
		if statement.Movements[i].EntryID != nil && *statement.Movements[i].EntryID == entryUnreadable.String() {
			restrictedOut = &statement.Movements[i]
		}
	}
	if restrictedOut == nil {
		t.Fatalf("statement has no row for the unreadable entry: %+v", statement.Movements)
	}
	if restrictedOut.Title != nil || !restrictedOut.Restricted || restrictedOut.AmountMinorUnits != "-200" {
		t.Fatalf("statement row = %+v, want restricted row with amount -200 and no title", restrictedOut)
	}
}

func TestMatchesCurrentAccountQuery(t *testing.T) {
	cases := []struct {
		name        string
		displayName string
		query       string
		want        bool
	}{
		{name: "empty query matches all", displayName: "سارا محمدی", query: "", want: true},
		{name: "persian substring", displayName: "سارا محمدی", query: "محمدی", want: true},
		{name: "persian mismatch", displayName: "سارا محمدی", query: "کریمی", want: false},
		{name: "case insensitive latin", displayName: "Ali Rezaei", query: "reza", want: true},
		{name: "empty name with query", displayName: "", query: "سارا", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchesCurrentAccountQuery(tc.displayName, tc.query); got != tc.want {
				t.Fatalf("matchesCurrentAccountQuery(%q, %q) = %v, want %v", tc.displayName, tc.query, got, tc.want)
			}
		})
	}
}
