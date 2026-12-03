package expenses

import (
	"time"

	"github.com/google/uuid"
)

// ChequeBook represents an organization's cheque book («دسته چک») on a money account.
type ChequeBook struct {
	ID                string           `json:"id"`
	MoneyAccountID    string           `json:"money_account_id"`
	MoneyAccountLabel *string          `json:"money_account_label,omitempty"`
	SiteID            *string          `json:"site_id"`
	BankCode          string           `json:"bank_code"`
	Series            string           `json:"series"`
	FirstSerial       int64            `json:"first_serial"`
	LastSerial        int64            `json:"last_serial"`
	LeafCount         int              `json:"leaf_count"`
	ReceivedOn        string           `json:"received_on"`
	Status            ChequeBookStatus `json:"status"`
	StatusAt          time.Time        `json:"status_at"`
	Note              *string          `json:"note"`
	Version           int              `json:"version"`
	CreatedBySubject  string           `json:"created_by_subject"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
	Leaves            []Cheque         `json:"leaves,omitempty"`
}

// ChequeBookCreateInput holds validated parameters for creating a cheque book and its drafted leaves.
type ChequeBookCreateInput struct {
	ID             uuid.UUID
	MoneyAccountID uuid.UUID
	BankCode       string
	Series         string
	FirstSerial    int64
	LeafCount      int
	ReceivedOn     time.Time
	Branch         *string
	Note           *string
	ActorSubject   string
}

// ChequeBookTransitionInput holds validated parameters for finishing or cancelling a cheque book.
type ChequeBookTransitionInput struct {
	BookID          uuid.UUID
	ToStatus        ChequeBookStatus
	Note            *string
	ExpectedVersion *int
}

// ChequeBookListFilter narrows GET /api/v1/cheque-books by account, status, and site scope.
type ChequeBookListFilter struct {
	MoneyAccountID *uuid.UUID
	Status         *ChequeBookStatus
	SiteScope      SiteScopeFilter
	PageSize       int
	Offset         int
}
