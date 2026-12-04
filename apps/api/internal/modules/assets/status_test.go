package assets

import (
	"errors"
	"testing"
)

// TestStatusTransitionsTable checks every ordered pair of the five statuses
// against the lifecycle in design section 4.
func TestStatusTransitionsTable(t *testing.T) {
	allowed := map[[2]Status]bool{
		{StatusInService, StatusInRepair}: true,
		{StatusInService, StatusIdle}:     true,
		{StatusInService, StatusDisposed}: true,
		{StatusInService, StatusLost}:     true,
		{StatusInRepair, StatusInService}: true,
		{StatusInRepair, StatusDisposed}:  true,
		{StatusIdle, StatusInService}:     true,
		{StatusIdle, StatusDisposed}:      true,
		{StatusLost, StatusInService}:     true,
		{StatusLost, StatusDisposed}:      true,
	}
	all := []Status{StatusInService, StatusInRepair, StatusIdle, StatusDisposed, StatusLost}
	for _, from := range all {
		for _, to := range all {
			want := allowed[[2]Status{from, to}]
			if got := CanTransition(from, to); got != want {
				t.Errorf("CanTransition(%s, %s) = %t, want %t", from, to, got, want)
			}
			err := CheckTransition(from, to)
			if want && err != nil {
				t.Errorf("CheckTransition(%s, %s) = %v, want nil", from, to, err)
			}
			if !want && !errors.Is(err, ErrInvalidTransition) {
				t.Errorf("CheckTransition(%s, %s) = %v, want ErrInvalidTransition", from, to, err)
			}
		}
	}
}

func TestStatusUnknownValuesAreRefused(t *testing.T) {
	if CheckTransition("gone", StatusInService) == nil || CheckTransition(StatusInService, "gone") == nil {
		t.Fatal("unknown status must be refused")
	}
	if ValidStatus("") {
		t.Fatal("empty status must not be valid")
	}
}

func TestDisposalKindIsClosed(t *testing.T) {
	for _, k := range []DisposalKind{DisposalSale, DisposalScrap, DisposalDonation, DisposalReturnToSupplier, DisposalWriteOff} {
		if !ValidDisposalKind(k) {
			t.Fatalf("%s should be valid", k)
		}
	}
	if ValidDisposalKind("theft") {
		t.Fatal("unknown disposal kind accepted")
	}
}
