package assets

import (
	"errors"
	"fmt"
)

// Status is the lifecycle state of one asset (design section 4).
type Status string

const (
	StatusInService Status = "in_service"
	StatusInRepair  Status = "in_repair"
	StatusIdle      Status = "idle"
	StatusDisposed  Status = "disposed"
	StatusLost      Status = "lost"
)

// DisposalKind says how a disposed asset left the organization.
type DisposalKind string

const (
	DisposalSale             DisposalKind = "sale"
	DisposalScrap            DisposalKind = "scrap"
	DisposalDonation         DisposalKind = "donation"
	DisposalReturnToSupplier DisposalKind = "return_to_supplier"
	DisposalWriteOff         DisposalKind = "write_off"
)

// ErrInvalidTransition reports a status change the lifecycle does not allow.
var ErrInvalidTransition = errors.New("invalid asset status transition")

// transitions lists, for each status, the statuses it may move to. A status
// never moves to itself, and disposed is terminal.
var transitions = map[Status][]Status{
	StatusInService: {StatusInRepair, StatusIdle, StatusDisposed, StatusLost},
	StatusInRepair:  {StatusInService, StatusDisposed},
	StatusIdle:      {StatusInService, StatusDisposed},
	StatusLost:      {StatusInService, StatusDisposed},
	StatusDisposed:  nil,
}

// ValidStatus reports whether s is one of the five lifecycle statuses.
func ValidStatus(s Status) bool {
	_, ok := transitions[s]
	return ok
}

// ValidDisposalKind reports whether k is one of the closed disposal kinds.
func ValidDisposalKind(k DisposalKind) bool {
	switch k {
	case DisposalSale, DisposalScrap, DisposalDonation, DisposalReturnToSupplier, DisposalWriteOff:
		return true
	default:
		return false
	}
}

// CanTransition reports whether an asset may move from one status to another.
func CanTransition(from, to Status) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// CheckTransition returns nil for an allowed transition and an error wrapping
// ErrInvalidTransition otherwise. It is the pure rule the store applies to the
// locked row.
func CheckTransition(from, to Status) error {
	if !ValidStatus(from) || !ValidStatus(to) {
		return fmt.Errorf("%w: unknown status %q -> %q", ErrInvalidTransition, from, to)
	}
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
	}
	return nil
}
