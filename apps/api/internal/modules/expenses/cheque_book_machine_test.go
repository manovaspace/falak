package expenses

import (
	"errors"
	"math"
	"testing"
)

func TestChequeBookSerials(t *testing.T) {
	cases := []struct {
		name        string
		firstSerial int64
		leafCount   int
		wantFirst   string
		wantLast    string
		wantLastNum int64
		wantErr     error
	}{
		{
			name:        "single leaf book",
			firstSerial: 500,
			leafCount:   1,
			wantFirst:   "500",
			wantLast:    "500",
			wantLastNum: 500,
		},
		{
			name:        "twenty leaf book produces first_serial to first_serial+19",
			firstSerial: 1001,
			leafCount:   20,
			wantFirst:   "1001",
			wantLast:    "1020",
			wantLastNum: 1020,
		},
		{
			name:        "max leaf count boundary",
			firstSerial: 1,
			leafCount:   maxChequeBookLeaves,
			wantFirst:   "1",
			wantLast:    "1000",
			wantLastNum: 1000,
		},
		{
			name:        "zero first_serial rejected",
			firstSerial: 0,
			leafCount:   20,
			wantErr:     ErrChequeBookInvalidFirstSerial,
		},
		{
			name:        "negative first_serial rejected",
			firstSerial: -5,
			leafCount:   10,
			wantErr:     ErrChequeBookInvalidFirstSerial,
		},
		{
			name:        "zero leaf_count rejected",
			firstSerial: 100,
			leafCount:   0,
			wantErr:     ErrChequeBookInvalidLeafCount,
		},
		{
			name:        "over-max leaf_count rejected",
			firstSerial: 100,
			leafCount:   maxChequeBookLeaves + 1,
			wantErr:     ErrChequeBookInvalidLeafCount,
		},
		{
			name:        "int64 overflow rejected",
			firstSerial: math.MaxInt64 - 5,
			leafCount:   10,
			wantErr:     ErrChequeBookSerialOverflow,
		},
		{
			name:        "exact int64 upper bound allowed",
			firstSerial: math.MaxInt64 - 4,
			leafCount:   5,
			wantFirst:   "9223372036854775803",
			wantLast:    "9223372036854775807",
			wantLastNum: math.MaxInt64,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			serials, lastNum, err := ChequeBookSerials(tc.firstSerial, tc.leafCount)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ChequeBookSerials(%d, %d) err = %v, want %v", tc.firstSerial, tc.leafCount, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if len(serials) != tc.leafCount {
				t.Fatalf("len(serials) = %d, want %d", len(serials), tc.leafCount)
			}
			if serials[0] != tc.wantFirst || serials[len(serials)-1] != tc.wantLast || lastNum != tc.wantLastNum {
				t.Fatalf("got first=%q last=%q (%d), want first=%q last=%q (%d)",
					serials[0], serials[len(serials)-1], lastNum, tc.wantFirst, tc.wantLast, tc.wantLastNum)
			}
		})
	}
}

func TestChequeBookRangesOverlap(t *testing.T) {
	cases := []struct {
		name    string
		aFirst  int64
		aCount  int
		bFirst  int64
		bCount  int
		overlap bool
	}{
		{name: "adjacent after", aFirst: 1001, aCount: 20, bFirst: 1021, bCount: 20, overlap: false},
		{name: "adjacent before", aFirst: 1021, aCount: 20, bFirst: 1001, bCount: 20, overlap: false},
		{name: "disjoint gap", aFirst: 1, aCount: 10, bFirst: 50, bCount: 10, overlap: false},
		{name: "touching last leaf", aFirst: 1001, aCount: 20, bFirst: 1020, bCount: 10, overlap: true},
		{name: "touching first leaf", aFirst: 1001, aCount: 20, bFirst: 992, bCount: 10, overlap: true},
		{name: "strictly contained", aFirst: 1001, aCount: 20, bFirst: 1005, bCount: 5, overlap: true},
		{name: "strictly containing", aFirst: 1005, aCount: 5, bFirst: 1001, bCount: 20, overlap: true},
		{name: "identical range", aFirst: 1001, aCount: 20, bFirst: 1001, bCount: 20, overlap: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ChequeBookRangesOverlap(tc.aFirst, tc.aCount, tc.bFirst, tc.bCount)
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.overlap {
				t.Fatalf("overlap = %t, want %t", got, tc.overlap)
			}
		})
	}
}

func TestChequeBookStatusRules(t *testing.T) {
	transitionCases := []struct {
		name    string
		from    ChequeBookStatus
		to      ChequeBookStatus
		wantErr error
	}{
		{name: "active to finished allowed", from: ChequeBookStatusActive, to: ChequeBookStatusFinished},
		{name: "active to cancelled allowed", from: ChequeBookStatusActive, to: ChequeBookStatusCancelled},
		{name: "active to active refused", from: ChequeBookStatusActive, to: ChequeBookStatusActive, wantErr: ErrChequeBookInvalidTransition},
		{name: "finished to finished refused", from: ChequeBookStatusFinished, to: ChequeBookStatusFinished, wantErr: ErrChequeBookInvalidTransition},
		{name: "finished to cancelled refused", from: ChequeBookStatusFinished, to: ChequeBookStatusCancelled, wantErr: ErrChequeBookInvalidTransition},
		{name: "finished to active refused", from: ChequeBookStatusFinished, to: ChequeBookStatusActive, wantErr: ErrChequeBookInvalidTransition},
		{name: "cancelled to finished refused", from: ChequeBookStatusCancelled, to: ChequeBookStatusFinished, wantErr: ErrChequeBookInvalidTransition},
		{name: "cancelled to cancelled refused", from: ChequeBookStatusCancelled, to: ChequeBookStatusCancelled, wantErr: ErrChequeBookInvalidTransition},
		{name: "cancelled to active refused", from: ChequeBookStatusCancelled, to: ChequeBookStatusActive, wantErr: ErrChequeBookInvalidTransition},
		{name: "unknown status refused", from: ChequeBookStatus("unknown"), to: ChequeBookStatusFinished, wantErr: ErrChequeBookInvalidStatus},
	}

	for _, tc := range transitionCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ApplyChequeBookTransition(tc.from, tc.to)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ApplyChequeBookTransition(%q, %q) err = %v, want %v", tc.from, tc.to, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.to {
				t.Fatalf("got status %q, want %q", got, tc.to)
			}
		})
	}

	leafCases := []struct {
		status  ChequeBookStatus
		wantErr error
	}{
		{status: ChequeBookStatusActive},
		{status: ChequeBookStatusFinished, wantErr: ErrChequeBookClosed},
		{status: ChequeBookStatusCancelled, wantErr: ErrChequeBookClosed},
		{status: ChequeBookStatus("invalid"), wantErr: ErrChequeBookInvalidStatus},
	}
	for _, tc := range leafCases {
		t.Run("accept_leaf_"+string(tc.status), func(t *testing.T) {
			err := ValidateChequeBookAcceptsLeaf(tc.status)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateChequeBookAcceptsLeaf(%q) = %v, want %v", tc.status, err, tc.wantErr)
			}
		})
	}
}
