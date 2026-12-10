package expenses

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestGuaranteeTransitionMatrix(t *testing.T) {
	statuses := []ChequeStatus{
		ChequeStatusHeld,
		ChequeStatusReturned,
		ChequeStatusEnforced,
	}
	knownKinds := []ChequeEventKind{
		ChequeEventRegister,
		ChequeEventDeliver,
		ChequeEventConfirm,
		ChequeEventDeposit,
		ChequeEventClear,
		ChequeEventBounce,
		ChequeEventTransfer,
		ChequeEventCancel,
		ChequeEventReturn,
		ChequeEventReverseBounce,
		ChequeEventEnforce,
	}

	type pair struct {
		from ChequeStatus
		kind ChequeEventKind
	}
	allowed := map[pair]ChequeStatus{
		{ChequeStatusHeld, ChequeEventReturn}:  ChequeStatusReturned,
		{ChequeStatusHeld, ChequeEventEnforce}: ChequeStatusEnforced,
	}

	reason := "پایان قرارداد اجاره"
	for _, from := range statuses {
		for _, kind := range knownKinds {
			res, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{
				FromStatus: from,
				Kind:       kind,
				Reason:     &reason,
			})
			wantTo, ok := allowed[pair{from, kind}]
			if ok {
				if err != nil {
					t.Fatalf("(%s, %s) unexpected err: %v", from, kind, err)
				}
				if res.FromStatus != from || res.ToStatus != wantTo || res.Kind != kind {
					t.Fatalf("(%s, %s) got %+v, want to=%s", from, kind, res, wantTo)
				}
				if res.Reason == nil || *res.Reason != reason {
					t.Fatalf("(%s, %s) reason = %v, want %q", from, kind, res.Reason, reason)
				}
			} else if !errors.Is(err, ErrChequeInvalidTransition) {
				t.Fatalf("(%s, %s) err = %v, want ErrChequeInvalidTransition", from, kind, err)
			}
		}
	}

	t.Run("unknown transition kind returns ErrChequeInvalidTransitionKind", func(t *testing.T) {
		_, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{
			FromStatus: ChequeStatusHeld,
			Kind:       "bogus",
		})
		if !errors.Is(err, ErrChequeInvalidTransitionKind) {
			t.Fatalf("err = %v, want ErrChequeInvalidTransitionKind", err)
		}
	})

	t.Run("reason is optional and length-bounded", func(t *testing.T) {
		blank := "   "
		res, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{
			FromStatus: ChequeStatusHeld,
			Kind:       ChequeEventReturn,
			Reason:     &blank,
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if res.Reason != nil {
			t.Fatalf("blank reason = %v, want nil", res.Reason)
		}

		tooLong := strings.Repeat("آ", maxChequeReasonRunes+1)
		if _, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{
			FromStatus: ChequeStatusHeld,
			Kind:       ChequeEventEnforce,
			Reason:     &tooLong,
		}); !errors.Is(err, ErrChequeReasonTooLong) {
			t.Fatalf("too-long reason err = %v, want ErrChequeReasonTooLong", err)
		}
	})
}

func TestIsGuaranteeOverdueTehranBoundary(t *testing.T) {
	// 2026-12-03T20:00:00Z is 2026-12-03 23:30:00 +03:30 (Tehran date 2026-12-03).
	beforeTehranMidnight := time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)
	// 2026-12-03T20:31:00Z is 2026-12-04 00:01:00 +03:30 (Tehran date 2026-12-04).
	afterTehranMidnight := time.Date(2026, 12, 3, 20, 31, 0, 0, time.UTC)

	if IsGuaranteeOverdue(ChequeStatusHeld, "2026-12-03", beforeTehranMidnight) {
		t.Fatal("guarantee due today in Tehran must not be overdue")
	}
	if !IsGuaranteeOverdue(ChequeStatusHeld, "2026-12-03", afterTehranMidnight) {
		t.Fatal("guarantee expected on 2026-12-03 must be overdue once Tehran reaches 2026-12-04")
	}
	if IsGuaranteeOverdue(ChequeStatusReturned, "2026-12-03", afterTehranMidnight) {
		t.Fatal("returned guarantee must never be overdue")
	}
	if IsGuaranteeOverdue(ChequeStatusEnforced, "2026-12-03", afterTehranMidnight) {
		t.Fatal("enforced guarantee must never be overdue")
	}
}

func TestGuaranteeTransitionMoneyEffect(t *testing.T) {
	cases := []struct {
		name      string
		direction ChequeDirection
		from      ChequeStatus
		to        ChequeStatus
		want      GuaranteeMoneyEffect
		wantErr   error
	}{
		{
			name:      "issued return posts nothing",
			direction: ChequeDirectionIssued,
			from:      ChequeStatusHeld,
			to:        ChequeStatusReturned,
			want:      GuaranteeMoneyEffect{PostsMovement: false},
		},
		{
			name:      "received return posts nothing",
			direction: ChequeDirectionReceived,
			from:      ChequeStatusHeld,
			to:        ChequeStatusReturned,
			want:      GuaranteeMoneyEffect{PostsMovement: false},
		},
		{
			name:      "issued enforce posts out movement",
			direction: ChequeDirectionIssued,
			from:      ChequeStatusHeld,
			to:        ChequeStatusEnforced,
			want:      GuaranteeMoneyEffect{PostsMovement: true, EntryType: EntryTypeOut},
		},
		{
			name:      "received enforce posts in movement",
			direction: ChequeDirectionReceived,
			from:      ChequeStatusHeld,
			to:        ChequeStatusEnforced,
			want:      GuaranteeMoneyEffect{PostsMovement: true, EntryType: EntryTypeIn},
		},
		{
			name:      "invalid direction rejected",
			direction: ChequeDirection("bogus"),
			from:      ChequeStatusHeld,
			to:        ChequeStatusEnforced,
			wantErr:   ErrChequeInvalidDirection,
		},
		{
			name:      "non-held transition rejected",
			direction: ChequeDirectionIssued,
			from:      ChequeStatusReturned,
			to:        ChequeStatusEnforced,
			wantErr:   ErrChequeInvalidTransition,
		},
		{
			name:      "invalid target status rejected",
			direction: ChequeDirectionReceived,
			from:      ChequeStatusHeld,
			to:        ChequeStatusCleared,
			wantErr:   ErrChequeInvalidTransition,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GuaranteeTransitionMoneyEffect(tc.direction, tc.from, tc.to)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
