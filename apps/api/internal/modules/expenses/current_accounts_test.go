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
