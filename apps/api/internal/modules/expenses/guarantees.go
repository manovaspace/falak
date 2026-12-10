package expenses

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// GuaranteeReason identifies why a guarantee cheque was issued or received (Money §18.3).
type GuaranteeReason string

const (
	GuaranteeReasonRentDeposit GuaranteeReason = "rent_deposit"
	GuaranteeReasonEmployment  GuaranteeReason = "employment"
	GuaranteeReasonContract    GuaranteeReason = "contract"
)

var (
	ErrGuaranteeNotFound        = errors.New("guarantee cheque not found")
	ErrGuaranteeInvalidReason   = errors.New("reason must be rent_deposit, employment, or contract")
	ErrGuaranteeInvalidStatus   = errors.New("invalid guarantee status")
	ErrGuaranteePartyRequired   = errors.New("party_id is required")
	ErrGuaranteeSiteMismatch    = errors.New("site_id must match the money account site")
	ErrGuaranteeAccountRequired = errors.New("money_account_id is required to enforce a guarantee cheque")
)

// Guarantee is a guarantee cheque in the security register (purpose = guarantee).
// It creates no payment, allocation, or balance change until enforced.
type Guarantee struct {
	ID                string          `json:"id"`
	Direction         ChequeDirection `json:"direction"`
	Purpose           ChequePurpose   `json:"purpose"`
	PartyID           string          `json:"party_id"`
	PartyName         *string         `json:"party_name,omitempty"`
	Reason            GuaranteeReason `json:"reason"`
	ExpectedReturnOn  string          `json:"expected_return_on"`
	IsOverdue         bool            `json:"is_overdue"`
	SayadID           *string         `json:"sayad_id"`
	Serial            string          `json:"serial"`
	BankCode          string          `json:"bank_code"`
	Branch            *string         `json:"branch"`
	ChequeBookID      *string         `json:"cheque_book_id"`
	MoneyAccountID    *string         `json:"money_account_id"`
	MoneyAccountLabel *string         `json:"money_account_label,omitempty"`
	SiteID            *string         `json:"site_id"`
	DrawerPartyID     *string         `json:"drawer_party_id"`
	DrawerPartyName   *string         `json:"drawer_party_name,omitempty"`
	PayeePartyID      *string         `json:"payee_party_id"`
	PayeePartyName    *string         `json:"payee_party_name,omitempty"`
	AmountMinorUnits  int64           `json:"amount_minor_units"`
	Currency          string          `json:"currency"`
	IssueDate         string          `json:"issue_date"`
	DueDate           string          `json:"due_date"`
	Status            ChequeStatus    `json:"status"`
	StatusAt          time.Time       `json:"status_at"`
	EnforcedEntryID   *string         `json:"enforced_entry_id,omitempty"`
	Note              *string         `json:"note"`
	Extras            map[string]any  `json:"extras"`
	Version           int             `json:"version"`
	CreatedBySubject  string          `json:"created_by_subject"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	Events            []ChequeEvent   `json:"events,omitempty"`
	AllowedActions    []string        `json:"allowed_actions"`
}

// GuaranteeCreateInput captures validated inputs for registering a guarantee cheque.
type GuaranteeCreateInput struct {
	ID               uuid.UUID
	Direction        ChequeDirection
	PartyID          uuid.UUID
	Reason           GuaranteeReason
	ExpectedReturnOn time.Time
	SayadID          *string
	Serial           string
	BankCode         string
	Branch           *string
	ChequeBookID     *uuid.UUID
	MoneyAccountID   *uuid.UUID
	SiteID           *uuid.UUID
	AmountMinorUnits int64
	Currency         string
	IssueDate        time.Time
	DueDate          time.Time
	OccurredAt       time.Time
	Note             *string
	Extras           map[string]any
	ActorSubject     string
}

// GuaranteeTransitionInput captures validated inputs for POST /api/v1/guarantees/:id/transitions.
type GuaranteeTransitionInput struct {
	GuaranteeID     uuid.UUID
	Kind            ChequeEventKind
	OccurredAt      time.Time
	Reason          *string
	MoneyAccountID  *uuid.UUID
	CategoryID      *uuid.UUID
	ExpectedVersion *int
	ActorSubject    string
}

// GuaranteeListFilter narrows GET /api/v1/guarantees by party, reason, overdue status, and site scope.
type GuaranteeListFilter struct {
	PartyID   *uuid.UUID
	Reason    *GuaranteeReason
	Overdue   *bool
	Status    *ChequeStatus
	Direction *ChequeDirection
	SiteID    *uuid.UUID
	SiteScope SiteScopeFilter
	PageSize  int
	Offset    int
}

// ValidGuaranteeReason reports whether r is one of rent_deposit, employment, or contract.
func ValidGuaranteeReason(r GuaranteeReason) bool {
	switch r {
	case GuaranteeReasonRentDeposit, GuaranteeReasonEmployment, GuaranteeReasonContract:
		return true
	default:
		return false
	}
}

// ValidGuaranteeStatus reports whether s is one of the three guarantee statuses:
// held, returned, or enforced.
func ValidGuaranteeStatus(s ChequeStatus) bool {
	switch s {
	case ChequeStatusHeld, ChequeStatusReturned, ChequeStatusEnforced:
		return true
	default:
		return false
	}
}

// ValidGuaranteeTransitionKind reports whether kind is a valid guarantee transition (return or enforce).
func ValidGuaranteeTransitionKind(kind ChequeEventKind) bool {
	return kind == ChequeEventReturn || kind == ChequeEventEnforce
}

// isKnownChequeEventKind reports whether kind is any defined ChequeEventKind across payment or guarantee cheques.
func isKnownChequeEventKind(kind ChequeEventKind) bool {
	switch kind {
	case ChequeEventCreated, ChequeEventRegister, ChequeEventDeliver,
		ChequeEventConfirm, ChequeEventDeposit, ChequeEventClear,
		ChequeEventBounce, ChequeEventTransfer, ChequeEventCancel,
		ChequeEventReturn, ChequeEventReverseBounce, ChequeEventEnforce:
		return true
	default:
		return false
	}
}

// GuaranteeTransitionSpecInput holds inputs for the pure guarantee state machine.
type GuaranteeTransitionSpecInput struct {
	FromStatus ChequeStatus
	Kind       ChequeEventKind
	Reason     *string
}

// GuaranteeTransitionSpecResult describes the validated guarantee transition.
type GuaranteeTransitionSpecResult struct {
	FromStatus ChequeStatus
	ToStatus   ChequeStatus
	Kind       ChequeEventKind
	Reason     *string
}

// ApplyGuaranteeTransition evaluates a guarantee cheque transition as a pure function.
// Only held -> returned (via return) and held -> enforced (via enforce) are allowed.
func ApplyGuaranteeTransition(in GuaranteeTransitionSpecInput) (GuaranteeTransitionSpecResult, error) {
	if !isKnownChequeEventKind(in.Kind) {
		return GuaranteeTransitionSpecResult{}, ErrChequeInvalidTransitionKind
	}
	if !ValidGuaranteeTransitionKind(in.Kind) || in.FromStatus != ChequeStatusHeld {
		return GuaranteeTransitionSpecResult{}, ErrChequeInvalidTransition
	}

	var trimmedReason *string
	if in.Reason != nil {
		s := strings.TrimSpace(*in.Reason)
		if s != "" {
			if utf8.RuneCountInString(s) > maxChequeReasonRunes {
				return GuaranteeTransitionSpecResult{}, ErrChequeReasonTooLong
			}
			trimmedReason = &s
		}
	}

	toStatus := ChequeStatusReturned
	if in.Kind == ChequeEventEnforce {
		toStatus = ChequeStatusEnforced
	}
	return GuaranteeTransitionSpecResult{
		FromStatus: in.FromStatus,
		ToStatus:   toStatus,
		Kind:       in.Kind,
		Reason:     trimmedReason,
	}, nil
}

// GuaranteeMoneyEffect describes the money movement posted by a guarantee transition.
type GuaranteeMoneyEffect struct {
	PostsMovement bool
	EntryType     string
}

// GuaranteeTransitionMoneyEffect computes the money effect of a guarantee cheque
// transition as a pure function:
//   - return (held -> returned): no money movement.
//   - enforce (held -> enforced): issued posts an out entry/payment; received posts an in entry/payment.
func GuaranteeTransitionMoneyEffect(direction ChequeDirection, from, to ChequeStatus) (GuaranteeMoneyEffect, error) {
	if !ValidChequeDirection(direction) {
		return GuaranteeMoneyEffect{}, ErrChequeInvalidDirection
	}
	if from != ChequeStatusHeld || (to != ChequeStatusReturned && to != ChequeStatusEnforced) {
		return GuaranteeMoneyEffect{}, ErrChequeInvalidTransition
	}
	if to == ChequeStatusReturned {
		return GuaranteeMoneyEffect{}, nil
	}
	entryType := EntryTypeIn
	if direction == ChequeDirectionIssued {
		entryType = EntryTypeOut
	}
	return GuaranteeMoneyEffect{
		PostsMovement: true,
		EntryType:     entryType,
	}, nil
}

// IsGuaranteeOverdue reports whether a guarantee is currently held and its
// expected_return_on (YYYY-MM-DD) is strictly before today's calendar date in Asia/Tehran.
func IsGuaranteeOverdue(status ChequeStatus, expectedReturnOn string, now time.Time) bool {
	if status != ChequeStatusHeld || strings.TrimSpace(expectedReturnOn) == "" {
		return false
	}
	return expectedReturnOn < todayTehran(now)
}
