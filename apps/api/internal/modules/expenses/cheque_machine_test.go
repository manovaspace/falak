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

func TestChequeTransitionMoneyEffect(t *testing.T) {
	statusPtr := func(s ChequeStatus) *ChequeStatus { return &s }

	cases := []struct {
		name  string
		input ChequeMoneyEffectInput
		want  ChequeMoneyEffect
	}{
		// Issued cheques (Money §18.4 table — all 7 statuses / transitions)
		{
			name:  "issued created -> drafted: none",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: nil, ToStatus: ChequeStatusDrafted},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "issued drafted -> registered: none",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDrafted), ToStatus: ChequeStatusRegistered},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "issued registered -> delivered: obligation settled, cheques payable up",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusRegistered), ToStatus: ChequeStatusDelivered},
			want:  ChequeMoneyEffect{ChequesPayableDeltaSign: 1, ObligationEffect: ChequeObligationSettled},
		},
		{
			name:  "issued delivered -> cleared: bank account down, cheques payable down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDelivered), ToStatus: ChequeStatusCleared},
			want:  ChequeMoneyEffect{AccountDeltaSign: -1, ChequesPayableDeltaSign: -1, ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "issued delivered -> bounced: obligation reopens, cheques payable down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDelivered), ToStatus: ChequeStatusBounced},
			want:  ChequeMoneyEffect{ChequesPayableDeltaSign: -1, ObligationEffect: ChequeObligationReopens},
		},
		{
			name:  "issued cleared -> bounced (reverse_bounce): bank account up, obligation reopens",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusCleared), ToStatus: ChequeStatusBounced},
			want:  ChequeMoneyEffect{AccountDeltaSign: 1, ObligationEffect: ChequeObligationReopens},
		},
		{
			name:  "issued drafted -> cancelled: none",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDrafted), ToStatus: ChequeStatusCancelled},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "issued registered -> cancelled: none",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusRegistered), ToStatus: ChequeStatusCancelled},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "issued delivered -> returned (not replaced): payment voided, obligation reopens, cheques payable down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDelivered), ToStatus: ChequeStatusReturned},
			want:  ChequeMoneyEffect{ChequesPayableDeltaSign: -1, ObligationEffect: ChequeObligationReopens, VoidLinkedPayment: true},
		},
		{
			name:  "issued delivered -> returned (replaced): payment voided, obligation unchanged, cheques payable down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDelivered), ToStatus: ChequeStatusReturned, HasReplacement: true},
			want:  ChequeMoneyEffect{ChequesPayableDeltaSign: -1, ObligationEffect: ChequeObligationNone, VoidLinkedPayment: true},
		},
		{
			name:  "issued bounced -> returned (not replaced): payment voided, obligation reopens",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusBounced), ToStatus: ChequeStatusReturned},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationReopens, VoidLinkedPayment: true},
		},
		{
			name:  "issued bounced -> returned (replaced): payment voided, obligation unchanged",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusBounced), ToStatus: ChequeStatusReturned, HasReplacement: true},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone, VoidLinkedPayment: true},
		},

		// Received cheques (Money §18.4 table — all 7 statuses / transitions)
		{
			name:  "received created -> received: receivable settled, cheques in hand up",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: nil, ToStatus: ChequeStatusReceived},
			want:  ChequeMoneyEffect{ChequesInHandDeltaSign: 1, ObligationEffect: ChequeObligationSettled},
		},
		{
			name:  "received received -> confirmed: none",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusReceived), ToStatus: ChequeStatusConfirmed},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "received confirmed -> deposited: none",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusConfirmed), ToStatus: ChequeStatusDeposited},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "received deposited -> cleared: deposit account up, cheques in hand down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusDeposited), ToStatus: ChequeStatusCleared},
			want:  ChequeMoneyEffect{AccountDeltaSign: 1, ChequesInHandDeltaSign: -1, ObligationEffect: ChequeObligationNone},
		},
		{
			name:  "received deposited -> bounced: receivable reopens, cheques in hand down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusDeposited), ToStatus: ChequeStatusBounced},
			want:  ChequeMoneyEffect{ChequesInHandDeltaSign: -1, ObligationEffect: ChequeObligationReopens},
		},
		{
			name:  "received confirmed -> transferred: supplier obligation settled, cheques in hand down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusConfirmed), ToStatus: ChequeStatusTransferred},
			want:  ChequeMoneyEffect{ChequesInHandDeltaSign: -1, ObligationEffect: ChequeObligationNone, SupplierTransferSettled: true},
		},
		{
			name:  "received received -> returned (not replaced): payment voided, receivable reopens, cheques in hand down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusReceived), ToStatus: ChequeStatusReturned},
			want:  ChequeMoneyEffect{ChequesInHandDeltaSign: -1, ObligationEffect: ChequeObligationReopens, VoidLinkedPayment: true},
		},
		{
			name:  "received confirmed -> returned (not replaced): payment voided, receivable reopens, cheques in hand down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusConfirmed), ToStatus: ChequeStatusReturned},
			want:  ChequeMoneyEffect{ChequesInHandDeltaSign: -1, ObligationEffect: ChequeObligationReopens, VoidLinkedPayment: true},
		},
		{
			name:  "received confirmed -> returned (replaced): payment voided, receivable unchanged, cheques in hand down",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusConfirmed), ToStatus: ChequeStatusReturned, HasReplacement: true},
			want:  ChequeMoneyEffect{ChequesInHandDeltaSign: -1, ObligationEffect: ChequeObligationNone, VoidLinkedPayment: true},
		},
		{
			name:  "received bounced -> returned (not replaced): payment voided, receivable reopens",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusBounced), ToStatus: ChequeStatusReturned},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationReopens, VoidLinkedPayment: true},
		},
		{
			name:  "received bounced -> returned (replaced): payment voided, receivable unchanged",
			input: ChequeMoneyEffectInput{Direction: ChequeDirectionReceived, FromStatus: statusPtr(ChequeStatusBounced), ToStatus: ChequeStatusReturned, HasReplacement: true},
			want:  ChequeMoneyEffect{ObligationEffect: ChequeObligationNone, VoidLinkedPayment: true},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ChequeTransitionMoneyEffect(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("rejects invalid direction, status, and transition", func(t *testing.T) {
		if _, err := ChequeTransitionMoneyEffect(ChequeMoneyEffectInput{
			Direction: "other", ToStatus: ChequeStatusDrafted,
		}); !errors.Is(err, ErrChequeInvalidDirection) {
			t.Fatalf("err = %v, want ErrChequeInvalidDirection", err)
		}
		if _, err := ChequeTransitionMoneyEffect(ChequeMoneyEffectInput{
			Direction: ChequeDirectionIssued, ToStatus: "unknown",
		}); !errors.Is(err, ErrChequeInvalidStatus) {
			t.Fatalf("err = %v, want ErrChequeInvalidStatus", err)
		}
		if _, err := ChequeTransitionMoneyEffect(ChequeMoneyEffectInput{
			Direction: ChequeDirectionIssued, FromStatus: statusPtr(ChequeStatusDrafted), ToStatus: ChequeStatusCleared,
		}); !errors.Is(err, ErrChequeInvalidTransition) {
			t.Fatalf("err = %v, want ErrChequeInvalidTransition", err)
		}
	})
}

// TestChequeTransitionKindsFromMatchesFlowSpec pins the transitions open from every
// status, per direction, to the table in docs/flows/finance/cheque-payments-and-transitions.md.
func TestChequeTransitionKindsFromMatchesFlowSpec(t *testing.T) {
	issued := map[ChequeStatus][]ChequeEventKind{
		ChequeStatusDrafted:     {ChequeEventRegister, ChequeEventCancel},
		ChequeStatusRegistered:  {ChequeEventDeliver, ChequeEventCancel},
		ChequeStatusDelivered:   {ChequeEventClear, ChequeEventBounce, ChequeEventReturn},
		ChequeStatusBounced:     {ChequeEventReturn},
		ChequeStatusCleared:     nil,
		ChequeStatusCancelled:   nil,
		ChequeStatusReturned:    nil,
		ChequeStatusTransferred: nil,
	}
	received := map[ChequeStatus][]ChequeEventKind{
		ChequeStatusReceived:    {ChequeEventConfirm, ChequeEventReturn},
		ChequeStatusConfirmed:   {ChequeEventDeposit, ChequeEventTransfer, ChequeEventReturn},
		ChequeStatusDeposited:   {ChequeEventClear, ChequeEventBounce},
		ChequeStatusBounced:     {ChequeEventReturn},
		ChequeStatusTransferred: nil,
		ChequeStatusCancelled:   nil,
		ChequeStatusReturned:    nil,
	}
	check := func(direction ChequeDirection, table map[ChequeStatus][]ChequeEventKind) {
		for _, status := range []ChequeStatus{
			ChequeStatusDrafted, ChequeStatusRegistered, ChequeStatusDelivered, ChequeStatusReceived,
			ChequeStatusConfirmed, ChequeStatusDeposited, ChequeStatusCleared, ChequeStatusBounced,
			ChequeStatusTransferred, ChequeStatusCancelled, ChequeStatusReturned,
		} {
			got := chequeTransitionKindsFrom(direction, status)
			if len(got) != len(table[status]) {
				t.Fatalf("%s/%s kinds = %v, want %v", direction, status, got, table[status])
			}
			for i := range got {
				if got[i] != table[status][i] {
					t.Fatalf("%s/%s kinds = %v, want %v", direction, status, got, table[status])
				}
			}
		}
	}
	check(ChequeDirectionIssued, issued)
	check(ChequeDirectionReceived, received)
}

// TestChequeReverseBounceAllowedOnlyForClearedIssued: the owner-only reverse event
// applies to an issued cleared cheque and to nothing else.
func TestChequeReverseBounceAllowedOnlyForClearedIssued(t *testing.T) {
	for _, direction := range []ChequeDirection{ChequeDirectionIssued, ChequeDirectionReceived} {
		for _, status := range []ChequeStatus{ChequeStatusDrafted, ChequeStatusDelivered, ChequeStatusCleared, ChequeStatusDeposited, ChequeStatusBounced} {
			want := direction == ChequeDirectionIssued && status == ChequeStatusCleared
			if got := ChequeReverseBounceAllowed(direction, status); got != want {
				t.Fatalf("ChequeReverseBounceAllowed(%s, %s) = %v, want %v", direction, status, got, want)
			}
		}
	}
}

func TestValidateChequeTransferSupplierPayment(t *testing.T) {
	supA := "aaaaaaaa-1111-4111-8111-111111111111"
	supAUpper := "AAAAAAAA-1111-4111-8111-111111111111"
	supB := "22222222-2222-4222-8222-222222222222"
	amtMatch := int64(12_000_000)
	amtMismatch := int64(10_000_000)

	cases := []struct {
		name      string
		input     ChequeTransferSupplierPaymentSpec
		wantParty *string
		wantErr   error
	}{
		{
			name: "valid with transfer party only",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:         ChequeDirectionReceived,
				FromStatus:        ChequeStatusConfirmed,
				Kind:              ChequeEventTransfer,
				ChequeAmountMinor: 12_000_000,
				TransferPartyID:   &supA,
			},
			wantParty: &supA,
		},
		{
			name: "valid with payment party only",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:          ChequeDirectionReceived,
				FromStatus:         ChequeStatusConfirmed,
				Kind:               ChequeEventTransfer,
				ChequeAmountMinor:  12_000_000,
				PaymentAmountMinor: &amtMatch,
				PaymentPartyID:     &supA,
			},
			wantParty: &supA,
		},
		{
			name: "valid with matching parties and amount",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:          ChequeDirectionReceived,
				FromStatus:         ChequeStatusConfirmed,
				Kind:               ChequeEventTransfer,
				ChequeAmountMinor:  12_000_000,
				PaymentAmountMinor: &amtMatch,
				TransferPartyID:    &supA,
				PaymentPartyID:     &supAUpper,
			},
			wantParty: &supAUpper,
		},
		{
			name: "rejects non-transfer kind",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:         ChequeDirectionReceived,
				FromStatus:        ChequeStatusConfirmed,
				Kind:              ChequeEventDeposit,
				ChequeAmountMinor: 12_000_000,
			},
			wantErr: ErrChequeInvalidTransitionKind,
		},
		{
			name: "rejects issued cheque",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:         ChequeDirectionIssued,
				FromStatus:        ChequeStatusConfirmed,
				Kind:              ChequeEventTransfer,
				ChequeAmountMinor: 12_000_000,
			},
			wantErr: ErrChequeInvalidTransition,
		},
		{
			name: "rejects unconfirmed received cheque",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:         ChequeDirectionReceived,
				FromStatus:        ChequeStatusReceived,
				Kind:              ChequeEventTransfer,
				ChequeAmountMinor: 12_000_000,
			},
			wantErr: ErrChequeInvalidTransition,
		},
		{
			name: "rejects already transferred cheque",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:         ChequeDirectionReceived,
				FromStatus:        ChequeStatusTransferred,
				Kind:              ChequeEventTransfer,
				ChequeAmountMinor: 12_000_000,
			},
			wantErr: ErrChequeInvalidTransition,
		},
		{
			name: "rejects payment amount mismatch",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:          ChequeDirectionReceived,
				FromStatus:         ChequeStatusConfirmed,
				Kind:               ChequeEventTransfer,
				ChequeAmountMinor:  12_000_000,
				PaymentAmountMinor: &amtMismatch,
				TransferPartyID:    &supA,
			},
			wantErr: ErrChequePaymentAmountMismatch,
		},
		{
			name: "rejects mismatched transfer and payment parties",
			input: ChequeTransferSupplierPaymentSpec{
				Direction:         ChequeDirectionReceived,
				FromStatus:        ChequeStatusConfirmed,
				Kind:              ChequeEventTransfer,
				ChequeAmountMinor: 12_000_000,
				TransferPartyID:   &supA,
				PaymentPartyID:    &supB,
			},
			wantErr: ErrChequeTransferPartyMismatch,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotParty, err := ValidateChequeTransferSupplierPayment(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if (gotParty == nil) != (tc.wantParty == nil) || (gotParty != nil && *gotParty != *tc.wantParty) {
				t.Fatalf("party = %v, want %v", gotParty, tc.wantParty)
			}
		})
	}
}
