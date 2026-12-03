package expenses

import (
	"errors"
	"testing"
	"time"
)

func TestChequeTransitionMatrix(t *testing.T) {
	sayad := "1234567890123456"
	reason := "برگشت به دلیل کسری موجودی"
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

	issuedStatuses := []ChequeStatus{
		ChequeStatusDrafted,
		ChequeStatusRegistered,
		ChequeStatusDelivered,
		ChequeStatusCleared,
		ChequeStatusBounced,
		ChequeStatusCancelled,
		ChequeStatusReturned,
	}
	receivedStatuses := []ChequeStatus{
		ChequeStatusReceived,
		ChequeStatusConfirmed,
		ChequeStatusDeposited,
		ChequeStatusCleared,
		ChequeStatusBounced,
		ChequeStatusTransferred,
		ChequeStatusReturned,
	}
	endpointKinds := []ChequeEventKind{
		ChequeEventRegister,
		ChequeEventDeliver,
		ChequeEventConfirm,
		ChequeEventDeposit,
		ChequeEventClear,
		ChequeEventBounce,
		ChequeEventTransfer,
		ChequeEventCancel,
		ChequeEventReturn,
	}

	type pair struct {
		from ChequeStatus
		kind ChequeEventKind
	}

	wantIssued := map[pair]ChequeStatus{
		{ChequeStatusDrafted, ChequeEventRegister}:   ChequeStatusRegistered,
		{ChequeStatusRegistered, ChequeEventDeliver}: ChequeStatusDelivered,
		{ChequeStatusDelivered, ChequeEventClear}:    ChequeStatusCleared,
		{ChequeStatusDelivered, ChequeEventBounce}:   ChequeStatusBounced,
		{ChequeStatusDrafted, ChequeEventCancel}:     ChequeStatusCancelled,
		{ChequeStatusRegistered, ChequeEventCancel}:  ChequeStatusCancelled,
		{ChequeStatusDelivered, ChequeEventReturn}:   ChequeStatusReturned,
		{ChequeStatusBounced, ChequeEventReturn}:     ChequeStatusReturned,
	}

	wantReceived := map[pair]ChequeStatus{
		{ChequeStatusReceived, ChequeEventConfirm}:   ChequeStatusConfirmed,
		{ChequeStatusConfirmed, ChequeEventDeposit}:  ChequeStatusDeposited,
		{ChequeStatusDeposited, ChequeEventClear}:    ChequeStatusCleared,
		{ChequeStatusDeposited, ChequeEventBounce}:   ChequeStatusBounced,
		{ChequeStatusConfirmed, ChequeEventTransfer}: ChequeStatusTransferred,
		{ChequeStatusReceived, ChequeEventReturn}:    ChequeStatusReturned,
		{ChequeStatusConfirmed, ChequeEventReturn}:   ChequeStatusReturned,
		{ChequeStatusBounced, ChequeEventReturn}:     ChequeStatusReturned,
	}

	t.Run("issued exhaustive matrix", func(t *testing.T) {
		for _, from := range issuedStatuses {
			for _, kind := range endpointKinds {
				var r *string
				if TransitionRequiresReason(kind) {
					r = &reason
				}
				var s *string
				if kind == ChequeEventRegister {
					s = &sayad
				}
				res, err := ApplyChequeTransition(ChequeTransitionSpecInput{
					Direction:      ChequeDirectionIssued,
					FromStatus:     from,
					Kind:           kind,
					CurrentSayadID: s,
					Reason:         r,
					OccurredAt:     now,
				})
				wantTo, allowed := wantIssued[pair{from, kind}]
				if allowed {
					if err != nil {
						t.Fatalf("issued (%s, %s) unexpected err: %v", from, kind, err)
					}
					if res.ToStatus != wantTo {
						t.Fatalf("issued (%s, %s) -> %s, want %s", from, kind, res.ToStatus, wantTo)
					}
					if kind == ChequeEventRegister && (res.SayadRegisteredAt == nil || !res.SayadRegisteredAt.Equal(now)) {
						t.Fatalf("issued register did not set sayad_registered_at")
					}
				} else if !errors.Is(err, ErrChequeInvalidTransition) {
					t.Fatalf("issued (%s, %s) err = %v, want ErrChequeInvalidTransition", from, kind, err)
				}
			}
		}
	})

	t.Run("received exhaustive matrix", func(t *testing.T) {
		for _, from := range receivedStatuses {
			for _, kind := range endpointKinds {
				var r *string
				if TransitionRequiresReason(kind) {
					r = &reason
				}
				res, err := ApplyChequeTransition(ChequeTransitionSpecInput{
					Direction:      ChequeDirectionReceived,
					FromStatus:     from,
					Kind:           kind,
					CurrentSayadID: &sayad,
					Reason:         r,
					OccurredAt:     now,
				})
				wantTo, allowed := wantReceived[pair{from, kind}]
				if allowed {
					if err != nil {
						t.Fatalf("received (%s, %s) unexpected err: %v", from, kind, err)
					}
					if res.ToStatus != wantTo {
						t.Fatalf("received (%s, %s) -> %s, want %s", from, kind, res.ToStatus, wantTo)
					}
					if kind == ChequeEventConfirm && (res.SayadConfirmedAt == nil || !res.SayadConfirmedAt.Equal(now)) {
						t.Fatalf("received confirm did not set sayad_confirmed_at")
					}
				} else if !errors.Is(err, ErrChequeInvalidTransition) {
					t.Fatalf("received (%s, %s) err = %v, want ErrChequeInvalidTransition", from, kind, err)
				}
			}
		}
	})

	t.Run("endpoint rejects reverse_bounce", func(t *testing.T) {
		_, err := ApplyChequeTransition(ChequeTransitionSpecInput{
			Direction:  ChequeDirectionIssued,
			FromStatus: ChequeStatusCleared,
			Kind:       ChequeEventReverseBounce,
			Reason:     &reason,
			OccurredAt: now,
		})
		if !errors.Is(err, ErrChequeInvalidTransition) {
			t.Fatalf("ApplyChequeTransition(reverse_bounce) err = %v, want ErrChequeInvalidTransition", err)
		}
	})

	t.Run("register requires 16-digit sayad_id", func(t *testing.T) {
		_, err := ApplyChequeTransition(ChequeTransitionSpecInput{
			Direction:  ChequeDirectionIssued,
			FromStatus: ChequeStatusDrafted,
			Kind:       ChequeEventRegister,
			OccurredAt: now,
		})
		if !errors.Is(err, ErrChequeSayadIDRequired) {
			t.Fatalf("register without sayad_id err = %v, want ErrChequeSayadIDRequired", err)
		}

		res, err := ApplyChequeTransition(ChequeTransitionSpecInput{
			Direction:  ChequeDirectionIssued,
			FromStatus: ChequeStatusDrafted,
			Kind:       ChequeEventRegister,
			NewSayadID: &sayad,
			OccurredAt: now,
		})
		if err != nil {
			t.Fatalf("register with NewSayadID err = %v", err)
		}
		if res.SayadID == nil || *res.SayadID != sayad {
			t.Fatalf("register SayadID = %v, want %s", res.SayadID, sayad)
		}
	})

	t.Run("reason required for bounce cancel return", func(t *testing.T) {
		cases := []struct {
			dir  ChequeDirection
			from ChequeStatus
			kind ChequeEventKind
		}{
			{ChequeDirectionIssued, ChequeStatusDelivered, ChequeEventBounce},
			{ChequeDirectionIssued, ChequeStatusDrafted, ChequeEventCancel},
			{ChequeDirectionIssued, ChequeStatusDelivered, ChequeEventReturn},
			{ChequeDirectionReceived, ChequeStatusDeposited, ChequeEventBounce},
			{ChequeDirectionReceived, ChequeStatusReceived, ChequeEventReturn},
		}
		blank := "   "
		for _, tc := range cases {
			_, err := ApplyChequeTransition(ChequeTransitionSpecInput{
				Direction:  tc.dir,
				FromStatus: tc.from,
				Kind:       tc.kind,
				Reason:     &blank,
				OccurredAt: now,
			})
			if !errors.Is(err, ErrChequeReasonRequired) {
				t.Fatalf("%s (%s, %s) without reason err = %v, want ErrChequeReasonRequired", tc.dir, tc.from, tc.kind, err)
			}
		}
	})
}

func TestReverseClearedCheque(t *testing.T) {
	reason := "اشتباه بانکی و برگشت چک"
	res, err := ReverseClearedCheque(ReverseChequeInput{
		Direction:  ChequeDirectionIssued,
		FromStatus: ChequeStatusCleared,
		Reason:     &reason,
		IsOwner:    true,
	})
	if err != nil {
		t.Fatalf("ReverseClearedCheque(owner) err = %v", err)
	}
	if res.FromStatus != ChequeStatusCleared || res.ToStatus != ChequeStatusBounced || res.Kind != ChequeEventReverseBounce {
		t.Fatalf("ReverseClearedCheque result = %+v", res)
	}

	_, err = ReverseClearedCheque(ReverseChequeInput{
		Direction:  ChequeDirectionIssued,
		FromStatus: ChequeStatusCleared,
		Reason:     &reason,
		IsOwner:    false,
	})
	if !errors.Is(err, ErrChequeOwnerRequired) {
		t.Fatalf("non-owner ReverseClearedCheque err = %v, want ErrChequeOwnerRequired", err)
	}

	_, err = ReverseClearedCheque(ReverseChequeInput{
		Direction:  ChequeDirectionIssued,
		FromStatus: ChequeStatusCleared,
		IsOwner:    true,
	})
	if !errors.Is(err, ErrChequeReasonRequired) {
		t.Fatalf("missing reason ReverseClearedCheque err = %v, want ErrChequeReasonRequired", err)
	}

	_, err = ReverseClearedCheque(ReverseChequeInput{
		Direction:  ChequeDirectionReceived,
		FromStatus: ChequeStatusCleared,
		Reason:     &reason,
		IsOwner:    true,
	})
	if !errors.Is(err, ErrChequeInvalidTransition) {
		t.Fatalf("received ReverseClearedCheque err = %v, want ErrChequeInvalidTransition", err)
	}

	_, err = ReverseClearedCheque(ReverseChequeInput{
		Direction:  ChequeDirectionIssued,
		FromStatus: ChequeStatusDelivered,
		Reason:     &reason,
		IsOwner:    true,
	})
	if !errors.Is(err, ErrChequeInvalidTransition) {
		t.Fatalf("delivered ReverseClearedCheque err = %v, want ErrChequeInvalidTransition", err)
	}
}

func TestValidateSayadIDAndDates(t *testing.T) {
	valid := " 0123456789012345 "
	got, err := ValidateSayadID(&valid)
	if err != nil || got == nil || *got != "0123456789012345" {
		t.Fatalf("ValidateSayadID(valid) = (%v, %v)", got, err)
	}

	empty := "   "
	got, err = ValidateSayadID(&empty)
	if err != nil || got != nil {
		t.Fatalf("ValidateSayadID(empty) = (%v, %v)", got, err)
	}

	for _, bad := range []string{"123", "12345678901234567", "123456789012345a", "۱۲۳۴۵۶۷۸۹۰۱۲۳۴۵۶"} {
		if _, err := ValidateSayadID(&bad); !errors.Is(err, ErrChequeInvalidSayadID) {
			t.Fatalf("ValidateSayadID(%q) err = %v, want ErrChequeInvalidSayadID", bad, err)
		}
	}

	issue := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	if err := ValidateChequeDates(issue, issue); err != nil {
		t.Fatalf("same-day due_date err = %v", err)
	}
	if err := ValidateChequeDates(issue, issue.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("later due_date err = %v", err)
	}
	if err := ValidateChequeDates(issue, issue.AddDate(0, 0, -1)); !errors.Is(err, ErrChequeInvalidDates) {
		t.Fatalf("earlier due_date err = %v, want ErrChequeInvalidDates", err)
	}
}
