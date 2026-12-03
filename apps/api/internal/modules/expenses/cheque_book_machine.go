package expenses

import (
	"errors"
	"math"
	"strconv"
)

// ChequeBookStatus is the lifecycle status of a cheque book (Money §18.2, §18.7).
type ChequeBookStatus string

const (
	ChequeBookStatusActive    ChequeBookStatus = "active"
	ChequeBookStatusFinished  ChequeBookStatus = "finished"
	ChequeBookStatusCancelled ChequeBookStatus = "cancelled"
)

const (
	maxChequeBookLeaves  = 1000
	maxChequeSeriesRunes = 64
)

var (
	ErrChequeBookNotFound              = errors.New("cheque book not found")
	ErrChequeBookSerialOverlap         = errors.New("cheque book serial range overlaps an existing book for this bank and series")
	ErrChequeBookClosed                = errors.New("cheque book is finished or cancelled and cannot accept new leaves")
	ErrChequeBookInvalidStatus         = errors.New("invalid cheque book status")
	ErrChequeBookInvalidTransition     = errors.New("cheque book transition is only allowed from active to finished or cancelled")
	ErrChequeBookInvalidFirstSerial    = errors.New("first_serial must be at least 1")
	ErrChequeBookInvalidLeafCount      = errors.New("leaf_count must be between 1 and 1000")
	ErrChequeBookSerialOverflow        = errors.New("first_serial + leaf_count - 1 exceeds int64 range")
	ErrChequeBookVersionConflict       = errors.New("cheque book was modified since it was loaded")
	ErrChequeBookBankCodeRequired      = errors.New("bank_code is required when the money account has no bank_code")
	ErrChequeBookDirectionMustBeIssued = errors.New("cheque book leaves must have direction issued")
	ErrChequeBookAccountMismatch       = errors.New("money_account_id does not match cheque_book_id")
)

// ValidChequeBookStatus reports whether s is one of active, finished, or cancelled.
func ValidChequeBookStatus(s ChequeBookStatus) bool {
	switch s {
	case ChequeBookStatusActive, ChequeBookStatusFinished, ChequeBookStatusCancelled:
		return true
	default:
		return false
	}
}

// ChequeBookLastSerial computes firstSerial + leafCount - 1 with bounds and overflow checks.
func ChequeBookLastSerial(firstSerial int64, leafCount int) (int64, error) {
	if firstSerial < 1 {
		return 0, ErrChequeBookInvalidFirstSerial
	}
	if leafCount < 1 || leafCount > maxChequeBookLeaves {
		return 0, ErrChequeBookInvalidLeafCount
	}
	offset := int64(leafCount) - 1
	if firstSerial > math.MaxInt64-offset {
		return 0, ErrChequeBookSerialOverflow
	}
	return firstSerial + offset, nil
}

// ChequeBookSerials generates the consecutive serial strings from firstSerial to
// firstSerial + leafCount - 1 along with the inclusive last serial.
func ChequeBookSerials(firstSerial int64, leafCount int) ([]string, int64, error) {
	lastSerial, err := ChequeBookLastSerial(firstSerial, leafCount)
	if err != nil {
		return nil, 0, err
	}
	serials := make([]string, leafCount)
	for i := 0; i < leafCount; i++ {
		serials[i] = strconv.FormatInt(firstSerial+int64(i), 10)
	}
	return serials, lastSerial, nil
}

// ChequeBookRangesOverlap reports whether two inclusive serial ranges
// [aFirst, aFirst+aCount-1] and [bFirst, bFirst+bCount-1] intersect.
func ChequeBookRangesOverlap(aFirst int64, aCount int, bFirst int64, bCount int) (bool, error) {
	aLast, err := ChequeBookLastSerial(aFirst, aCount)
	if err != nil {
		return false, err
	}
	bLast, err := ChequeBookLastSerial(bFirst, bCount)
	if err != nil {
		return false, err
	}
	return aFirst <= bLast && bFirst <= aLast, nil
}

// ApplyChequeBookTransition validates a book status change (active -> finished|cancelled).
func ApplyChequeBookTransition(fromStatus, toStatus ChequeBookStatus) (ChequeBookStatus, error) {
	if !ValidChequeBookStatus(fromStatus) || !ValidChequeBookStatus(toStatus) {
		return "", ErrChequeBookInvalidStatus
	}
	if fromStatus != ChequeBookStatusActive {
		return "", ErrChequeBookInvalidTransition
	}
	if toStatus != ChequeBookStatusFinished && toStatus != ChequeBookStatusCancelled {
		return "", ErrChequeBookInvalidTransition
	}
	return toStatus, nil
}

// ValidateChequeBookAcceptsLeaf ensures a cheque book is active before attaching a new leaf.
func ValidateChequeBookAcceptsLeaf(status ChequeBookStatus) error {
	if !ValidChequeBookStatus(status) {
		return ErrChequeBookInvalidStatus
	}
	if status != ChequeBookStatusActive {
		return ErrChequeBookClosed
	}
	return nil
}
