package inventory

import (
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Bill-first purchase subjects (ADR-082). Finance publishes the first two and
// inventory publishes the last two.
const (
	SubjectPurchasePosted  = "finance.purchase.posted"
	SubjectPurchaseVoided  = "finance.purchase.voided"
	SubjectReceiveRecorded = "inventory.receive.recorded"
	SubjectReceiveRefused  = "inventory.receive.refused"
)

// ErrMalformedEvent is returned for an event whose payload cannot be used. The
// bus subscriber acknowledges such an event: no retry can make it valid.
var ErrMalformedEvent = errors.New("inventory: malformed purchase event")

// ReceiveCheck is one receive allocation that finance asks inventory to validate.
type ReceiveCheck struct {
	ItemID     uuid.UUID
	LocationID uuid.UUID
}

// ReceiveVerdict is inventory's answer for one check. Refusal is empty when the
// receive can be recorded. SiteID is the location's site, so the caller can apply
// its site-scope rule before it accepts the allocation.
type ReceiveVerdict struct {
	Refusal apierr.Code
	SiteID  *uuid.UUID
}

// PurchasePostedPayload is the finance.purchase.posted body this module reads.
// A posting carries every line with receive allocations; a correction carries
// only the corrected line, under a new envelope id.
type PurchasePostedPayload struct {
	ExpenseID      string         `json:"expense_id"`
	ExpenseVersion int            `json:"expense_version"`
	Lines          []PurchaseLine `json:"lines"`
}

// PurchaseLine is one bill line with its receive allocations.
type PurchaseLine struct {
	LineID      string               `json:"line_id"`
	Allocations []PurchaseAllocation `json:"allocations"`
}

// PurchaseAllocation is one receive allocation of a bill line.
type PurchaseAllocation struct {
	Index      int    `json:"index"`
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Quantity   string `json:"quantity"`
}

// PurchaseVoidedPayload is the finance.purchase.voided body: the bill's lines whose
// links are released. Stock is never reversed.
type PurchaseVoidedPayload struct {
	ExpenseID string   `json:"expense_id"`
	LineIDs   []string `json:"line_ids"`
}

// ReceiveOutcomePayload is the body of inventory.receive.recorded and
// inventory.receive.refused. Finance matches it to its allocation by request_id.
type ReceiveOutcomePayload struct {
	ExpenseID       string  `json:"expense_id"`
	LineID          string  `json:"line_id"`
	AllocationIndex int     `json:"allocation_index"`
	RequestID       string  `json:"request_id"`
	BatchID         *string `json:"batch_id,omitempty"`
	ErrorCode       string  `json:"error_code,omitempty"`
}

// LogMalformed records a malformed purchase event before it is acknowledged.
func LogMalformed(logger *slog.Logger, env messagebus.Envelope, err error) {
	if logger == nil {
		logger = slog.Default()
	}
	logger.Warn("dropping malformed purchase event", "subject", env.Type, "envelope_id", env.ID, "error", err.Error())
}

// purchaseLockKey names the advisory lock that serializes the posted and the void
// consumer of one bill (finding 1). Both take it before they read the tombstones
// or the links of the bill.
func purchaseLockKey(org, expenseID uuid.UUID) string {
	return "inventory.purchase:" + org.String() + ":" + expenseID.String()
}
