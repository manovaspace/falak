package expenses

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Cheque is a payment (or future guarantee) cheque in the organization's cheque register.
type Cheque struct {
	ID                                string          `json:"id"`
	Direction                         ChequeDirection `json:"direction"`
	Purpose                           ChequePurpose   `json:"purpose"`
	SayadID                           *string         `json:"sayad_id"`
	Serial                            string          `json:"serial"`
	BankCode                          string          `json:"bank_code"`
	Branch                            *string         `json:"branch"`
	ChequeBookID                      *string         `json:"cheque_book_id"`
	MoneyAccountID                    *string         `json:"money_account_id"`
	MoneyAccountLabel                 *string         `json:"money_account_label,omitempty"`
	SiteID                            *string         `json:"site_id"`
	DrawerPartyID                     *string         `json:"drawer_party_id"`
	DrawerPartyName                   *string         `json:"drawer_party_name,omitempty"`
	PayeePartyID                      *string         `json:"payee_party_id"`
	PayeePartyName                    *string         `json:"payee_party_name,omitempty"`
	AmountMinorUnits                  int64           `json:"amount_minor_units"`
	Currency                          string          `json:"currency"`
	IssueDate                         string          `json:"issue_date"`
	DueDate                           string          `json:"due_date"`
	SayadRegisteredAt                 *time.Time      `json:"sayad_registered_at"`
	SayadConfirmedAt                  *time.Time      `json:"sayad_confirmed_at"`
	Status                            ChequeStatus    `json:"status"`
	StatusAt                          time.Time       `json:"status_at"`
	ReplacesChequeID                  *string         `json:"replaces_cheque_id"`
	BounceReason                      *string         `json:"bounce_reason"`
	BouncedOn                         *string         `json:"bounced_on"`
	NonPaymentCertificateAttachmentID *string         `json:"non_payment_certificate_attachment_id"`
	FollowUpNote                      *string         `json:"follow_up_note"`
	FollowUpOn                        *string         `json:"follow_up_on"`
	BankFeeEntryID                    *string         `json:"bank_fee_entry_id"`
	DiscrepancyID                     *string         `json:"discrepancy_id"`
	Attachments                       []Attachment    `json:"attachments,omitzero"`
	AllowedActions                    []string        `json:"allowed_actions"`
	SupplierPayment                   *FinancePayment `json:"supplier_payment,omitempty"`
	Note                              *string         `json:"note"`
	Extras                            map[string]any  `json:"extras"`
	Version                           int             `json:"version"`
	CreatedBySubject                  string          `json:"created_by_subject"`
	CreatedAt                         time.Time       `json:"created_at"`
	UpdatedAt                         time.Time       `json:"updated_at"`
}

// ChequeEvent is one immutable append-only lifecycle event on a cheque.
type ChequeEvent struct {
	ID               string          `json:"id"`
	ChequeID         string          `json:"cheque_id"`
	Kind             ChequeEventKind `json:"kind"`
	OccurredAt       time.Time       `json:"occurred_at"`
	ActorSubject     string          `json:"actor_subject"`
	ActorName        string          `json:"actor_name"`
	FromStatus       *ChequeStatus   `json:"from_status"`
	ToStatus         ChequeStatus    `json:"to_status"`
	PartyID          *string         `json:"party_id"`
	PartyName        *string         `json:"party_name,omitempty"`
	MoneyAccountID   *string         `json:"money_account_id"`
	AmountMinorUnits *int64          `json:"amount_minor_units"`
	Note             *string         `json:"note"`
	CreatedAt        time.Time       `json:"created_at"`
}

// ChequeCreateInput captures validated fields for creating a payment cheque.
type ChequeCreateInput struct {
	ID               uuid.UUID
	Direction        ChequeDirection
	Purpose          ChequePurpose
	SayadID          *string
	Serial           string
	BankCode         string
	Branch           *string
	ChequeBookID     *uuid.UUID
	MoneyAccountID   *uuid.UUID
	DrawerPartyID    *uuid.UUID
	PayeePartyID     *uuid.UUID
	AmountMinorUnits int64
	Currency         string
	IssueDate        time.Time
	DueDate          time.Time
	OccurredAt       time.Time
	ReplacesChequeID *uuid.UUID
	ReplaceReason    *string
	Note             *string
	Extras           map[string]any
	ActorSubject     string
}

// ChequeTransferSupplierPaymentInput captures validated fields for recording a
// supplier out payment atomically during a received cheque transfer transition.
type ChequeTransferSupplierPaymentInput struct {
	CounterpartyPartyID *uuid.UUID
	PaymentDetailID     *uuid.UUID
	EnteredAmount       string
	AmountMinorUnits    string
	PaidAt              time.Time
	Reference           *string
	Note                *string
	IdempotencyKey      string
	RequestHash         string
	Allocations         []Allocation
}

// ChequeTransitionInput captures validated fields for transitioning a cheque via POST /cheques/:id/transitions.
type ChequeTransitionInput struct {
	ChequeID                          uuid.UUID
	Kind                              ChequeEventKind
	OccurredAt                        time.Time
	BounceDate                        *time.Time
	Reason                            *string
	SayadID                           *string
	MoneyAccountID                    *uuid.UUID
	PartyID                           *uuid.UUID
	NonPaymentCertificateAttachmentID *uuid.UUID
	FollowUpNote                      *string
	FollowUpOn                        *time.Time
	BankFeeMinorUnits                 *int64
	BankFeeCategoryID                 *uuid.UUID
	BankFeeMoneyAccountID             *uuid.UUID
	SupplierPayment                   *ChequeTransferSupplierPaymentInput
	ExpectedVersion                   *int
	ActorSubject                      string
}

// ChequeReverseBounceInput captures validated fields for the owner-only cleared -> bounced reverse event (Money §18.7).
type ChequeReverseBounceInput struct {
	ChequeID                          uuid.UUID
	IsOwner                           bool
	OccurredAt                        time.Time
	BounceDate                        *time.Time
	Reason                            *string
	NonPaymentCertificateAttachmentID *uuid.UUID
	FollowUpNote                      *string
	FollowUpOn                        *time.Time
	BankFeeMinorUnits                 *int64
	BankFeeCategoryID                 *uuid.UUID
	BankFeeMoneyAccountID             *uuid.UUID
	ExpectedVersion                   *int
	ActorSubject                      string
}

// ChequeFollowUpInput captures validated fields for updating bounce follow-up metadata via PATCH /cheques/:id/follow-up.
type ChequeFollowUpInput struct {
	ChequeID                   uuid.UUID
	SetFollowUpNote            bool
	FollowUpNote               *string
	SetFollowUpOn              bool
	FollowUpOn                 *time.Time
	SetCertificateAttachmentID bool
	CertificateAttachmentID    *uuid.UUID
	ExpectedVersion            *int
	ActorSubject               string
}

// ChequeDraftUpdateInput captures validated fields for editing a drafted or
// received cheque leaf via PATCH /cheques/:id (before registration/payment).
type ChequeDraftUpdateInput struct {
	ChequeID         uuid.UUID
	SetAmount        bool
	AmountMinorUnits int64
	SetIssueDate     bool
	IssueDate        time.Time
	SetDueDate       bool
	DueDate          time.Time
	SetPayeePartyID  bool
	PayeePartyID     *uuid.UUID
	SetSayadID       bool
	SayadID          *string
	SetBranch        bool
	Branch           *string
	SetNote          bool
	Note             *string
	ExpectedVersion  *int
	ActorSubject     string
}

// Cheque list sort keys accepted by GET /api/v1/cheques.
const (
	ChequeSortDueAsc     = "due_asc"
	ChequeSortDueDesc    = "due_desc"
	ChequeSortAmountDesc = "amount_desc"
	ChequeSortAmountAsc  = "amount_asc"
	ChequeSortNewest     = "newest"
	ChequeSortOldest     = "oldest"
)

// ErrChequeInvalidSort reports an unsupported GET /api/v1/cheques sort key.
var ErrChequeInvalidSort = errors.New("sort must be due_asc, due_desc, amount_desc, amount_asc, newest, or oldest")

// ParseChequeListSort validates and normalizes a GET /api/v1/cheques sort key.
// An empty string selects the default order (due_asc).
func ParseChequeListSort(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ChequeSortDueAsc, nil
	}
	switch trimmed {
	case ChequeSortDueAsc, ChequeSortDueDesc, ChequeSortAmountDesc, ChequeSortAmountAsc, ChequeSortNewest, ChequeSortOldest:
		return trimmed, nil
	default:
		return "", ErrChequeInvalidSort
	}
}

// ChequeListFilter narrows GET /api/v1/cheques by direction, status(es), search,
// account, due dates, sort order, and site scope.
type ChequeListFilter struct {
	Direction           *ChequeDirection
	Status              *ChequeStatus
	Statuses            []ChequeStatus
	Search              *string
	MatchingPartyIDs    []uuid.UUID
	PartySearchResolved bool
	ChequeBookID        *uuid.UUID
	MoneyAccountID      *uuid.UUID
	SiteID              *uuid.UUID
	DueFrom             *time.Time
	DueTo               *time.Time
	Sort                string
	Ranked              bool
	ExcludeBlank        bool
	SiteScope           SiteScopeFilter
	PageSize            int
	Offset              int
}
