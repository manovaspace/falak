package expenses

import (
	"time"

	"github.com/google/uuid"
)

// Cheque is a payment (or future guarantee) cheque in the organization's cheque register.
type Cheque struct {
	ID                string          `json:"id"`
	Direction         ChequeDirection `json:"direction"`
	Purpose           ChequePurpose   `json:"purpose"`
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
	SayadRegisteredAt *time.Time      `json:"sayad_registered_at"`
	SayadConfirmedAt  *time.Time      `json:"sayad_confirmed_at"`
	Status            ChequeStatus    `json:"status"`
	StatusAt          time.Time       `json:"status_at"`
	ReplacesChequeID  *string         `json:"replaces_cheque_id"`
	Note              *string         `json:"note"`
	Extras            map[string]any  `json:"extras"`
	Version           int             `json:"version"`
	CreatedBySubject  string          `json:"created_by_subject"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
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
	Note             *string
	Extras           map[string]any
	ActorSubject     string
}

// ChequeTransitionInput captures validated fields for transitioning a cheque via POST /cheques/:id/transitions.
type ChequeTransitionInput struct {
	ChequeID        uuid.UUID
	Kind            ChequeEventKind
	OccurredAt      time.Time
	Reason          *string
	SayadID         *string
	MoneyAccountID  *uuid.UUID
	PartyID         *uuid.UUID
	ExpectedVersion *int
	ActorSubject    string
}

// ChequeListFilter narrows GET /api/v1/cheques by direction, status, account, due dates, and site scope.
type ChequeListFilter struct {
	Direction      *ChequeDirection
	Status         *ChequeStatus
	ChequeBookID   *uuid.UUID
	MoneyAccountID *uuid.UUID
	DueFrom        *time.Time
	DueTo          *time.Time
	SiteScope      SiteScopeFilter
	PageSize       int
	Offset         int
}
