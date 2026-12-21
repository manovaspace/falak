package expenses

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Payment workflow errors. The HTTP handler maps them to the status codes:
// missing rows are 404, a stale ledger is 409, and caller input is 400.
var (
	ErrExpenseNotFound        = errors.New("expense not found")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPaymentAlreadyVoided   = errors.New("payment is already voided")
	ErrIdempotencyKeyConflict = errors.New("idempotency_key is already used by another expense")

	errInvalidPaymentID      = errors.New("invalid payment ID")
	errPaymentAmount         = errors.New("amount must be a positive whole Toman value")
	errPaymentMethod         = errors.New("method must be cash, card, transfer, cheque, or other")
	errPaymentReference      = errors.New("reference must be at most 120 characters")
	errPaymentNote           = errors.New("note must be at most 1000 characters")
	errPaymentIdempotencyKey = errors.New("idempotency_key must be at most 64 characters")
	errPaymentActor          = errors.New("payment actor is required")
	errVoidReason            = errors.New("void_reason must be between 3 and 200 characters")

	// Typed allocation rule errors (Money §6, manovaspace/falak#494).
	ErrAllocationAmountInvalid         = errors.New("allocation amount must be positive")
	ErrAllocationDuplicateEntry        = errors.New("entry cannot appear more than once in allocations")
	ErrAllocationEntryNotFound         = errors.New("allocated entry not found")
	ErrAllocationEntryNotPosted        = errors.New("allocations require posted entries")
	ErrAllocationDirectionMismatch     = errors.New("payment direction must match entry type")
	ErrAllocationCounterpartyMismatch  = errors.New("allocated entry counterparty must match payment counterparty")
	ErrAllocationExceedsEntryRemaining = errors.New("allocation exceeds entry remaining amount")
	ErrAllocationExceedsPaymentAmount  = errors.New("allocations exceed payment unallocated amount")
	ErrPrepaymentRequiresCounterparty  = errors.New("payment without a counterparty must be fully allocated")
	ErrPaymentHasOtherAllocations      = errors.New("payment is allocated to other entries")
	ErrPaymentDetailInvalid            = errors.New("payment_detail_id does not belong to counterparty")
	ErrPaymentDirectionInvalid         = errors.New("direction must be in or out")
	ErrPaymentClosedMethodInvalid      = errors.New("method must be a valid closed payment method")
	ErrMoneyAccountInactive            = errors.New("money account is inactive")

	// Cheque payment linkage errors (Money §18.3–18.4, manovaspace/falak#604).
	ErrChequePaymentRequiresChequeMethod = errors.New("cheque_id requires payment method cheque")
	ErrChequeMethodRequiresChequeID      = errors.New("payment method cheque requires cheque_id")
	ErrChequePaymentDirectionMismatch    = errors.New("payment direction does not match cheque direction")
	ErrChequePaymentAmountMismatch       = errors.New("payment amount must match cheque amount_minor_units")
	ErrChequePaymentAccountMismatch      = errors.New("payment money_account_id must match cheque money_account_id")
	ErrChequePaymentNotAllowed           = errors.New("cheque status does not allow payment linkage")
	ErrChequeAlreadyLinkedToPayment      = errors.New("cheque is already linked to an active payment")
)

// OverpaymentError reports a payment that would take the expense past its
// total. RemainingMinorUnits is Rial, matching amount_minor_units.
type OverpaymentError struct {
	RemainingMinorUnits string
}

func (e *OverpaymentError) Error() string {
	remaining := e.RemainingMinorUnits
	if toman, err := fromMinorUnits(remaining); err == nil {
		remaining = toman
	}
	return fmt.Sprintf("payment exceeds remaining %s Toman", remaining)
}

// RecordPaymentInput is one movement of money against an expense. AmountMinorUnits
// is the Rial derivation of EnteredAmount; when set it must agree with it.
type RecordPaymentInput struct {
	ExpenseID        string
	SiteID           *string
	EnteredAmount    string
	AmountMinorUnits string
	Method           string
	PaidAt           time.Time
	Reference        string
	Note             string
	ActorSubject     string
	IdempotencyKey   string
	// ChequeID links the payment to a cheque of the same amount; the cheque
	// status does not change. Nil for a payment without a cheque.
	ChequeID *string
}

// PaymentApplication records and voids expense payments. Balances are always
// derived from the ledger under the expense lock; no cached paid column exists
// to drift.
type PaymentApplication struct {
	store Store
}

func NewPaymentApplication(store Store) *PaymentApplication {
	return &PaymentApplication{store: store}
}

// Record validates one payment and hands it to the store, which resolves the
// idempotency key and records the ledger row under the expense lock.
func (a *PaymentApplication) Record(ctx context.Context, in RecordPaymentInput) (Payment, error) {
	parsedExpenseID, err := uuid.Parse(strings.TrimSpace(in.ExpenseID))
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	// PostgreSQL compares uuid values case-insensitively while Go compares
	// strings bytewise, so every idempotency comparison uses the canonical form.
	expenseID := parsedExpenseID.String()
	entered := strings.TrimSpace(in.EnteredAmount)
	minor, err := toMinorUnits(entered)
	if err != nil {
		return Payment{}, errPaymentAmount
	}
	if derived := strings.TrimSpace(in.AmountMinorUnits); derived != "" && derived != minor {
		return Payment{}, errPaymentAmount
	}
	method := strings.ToLower(strings.TrimSpace(in.Method))
	if !validPaymentMethod(method) {
		return Payment{}, errPaymentMethod
	}
	reference := optionalTrim(in.Reference)
	if reference != nil && utf8.RuneCountInString(*reference) > 120 {
		return Payment{}, errPaymentReference
	}
	note := optionalTrim(in.Note)
	if note != nil && utf8.RuneCountInString(*note) > 1000 {
		return Payment{}, errPaymentNote
	}
	actor := strings.TrimSpace(in.ActorSubject)
	if actor == "" {
		return Payment{}, errPaymentActor
	}
	idempotencyKey := strings.TrimSpace(in.IdempotencyKey)
	if utf8.RuneCountInString(idempotencyKey) > 64 {
		return Payment{}, errPaymentIdempotencyKey
	}
	paidAt := in.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now().UTC()
	}
	paidAt = paidAt.UTC()

	return a.store.RecordPayment(ctx, PaymentRecord{
		ExpenseID:        expenseID,
		SiteID:           in.SiteID,
		EnteredAmount:    entered,
		AmountMinorUnits: minor,
		Method:           method,
		PaidAt:           paidAt,
		Reference:        reference,
		Note:             note,
		ActorSubject:     actor,
		IdempotencyKey:   idempotencyKey,
		ChequeID:         in.ChequeID,
	})
}

// Void validates the ids and reason, then marks one payment as voided. Voiding
// only lowers the paid total, so it needs no expense lock; the append-only
// trigger allows exactly one void per row.
func (a *PaymentApplication) Void(ctx context.Context, expenseID, paymentID, actor, reason string) (Payment, error) {
	parsedExpenseID, err := uuid.Parse(strings.TrimSpace(expenseID))
	if err != nil {
		return Payment{}, errInvalidExpenseID
	}
	parsedPaymentID, err := uuid.Parse(strings.TrimSpace(paymentID))
	if err != nil {
		return Payment{}, errInvalidPaymentID
	}
	expenseID, paymentID = parsedExpenseID.String(), parsedPaymentID.String()
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return Payment{}, errPaymentActor
	}
	reason = strings.TrimSpace(reason)
	if length := utf8.RuneCountInString(reason); length < 3 || length > 200 {
		return Payment{}, errVoidReason
	}
	return a.store.VoidPayment(ctx, expenseID, paymentID, actor, reason)
}

// checkPaymentFits compares the new payment against total minus paid. It returns
// *OverpaymentError, carrying the remaining amount before this payment.
func checkPaymentFits(totalMinor, paidMinor, newMinor string) error {
	total, totalOK := new(big.Int).SetString(strings.TrimSpace(totalMinor), 10)
	paid, paidOK := new(big.Int).SetString(strings.TrimSpace(paidMinor), 10)
	amount, amountOK := new(big.Int).SetString(strings.TrimSpace(newMinor), 10)
	if !totalOK || !paidOK || !amountOK {
		return errPaymentAmount
	}
	remaining := new(big.Int).Sub(total, paid)
	if remaining.Sign() < 0 {
		remaining.SetInt64(0)
	}
	if new(big.Int).Add(paid, amount).Cmp(total) > 0 {
		return &OverpaymentError{RemainingMinorUnits: remaining.String()}
	}
	return nil
}

// TotalBelowPaidError rejects an edit that would cut the expense total below
// the money already recorded against it.
type TotalBelowPaidError struct {
	PaidMinorUnits string
}

func (e *TotalBelowPaidError) Error() string {
	paid := e.PaidMinorUnits
	if toman, err := fromMinorUnits(paid); err == nil {
		paid = toman
	}
	return fmt.Sprintf("amount must not be less than the %s Toman already paid", paid)
}

// checkTotalCoversPaid reports whether a new expense total still covers the
// payments already recorded against it.
func checkTotalCoversPaid(newTotalMinor, paidMinor string) error {
	total, totalOK := new(big.Int).SetString(strings.TrimSpace(newTotalMinor), 10)
	paid, paidOK := new(big.Int).SetString(strings.TrimSpace(paidMinor), 10)
	if !totalOK || !paidOK {
		return errPaymentAmount
	}
	if total.Cmp(paid) < 0 {
		return &TotalBelowPaidError{PaidMinorUnits: paid.String()}
	}
	return nil
}

// Closed payment methods (Money doc §17.1, ADR-079).
const (
	PaymentMethodCash          = "cash"
	PaymentMethodCardOnPOS     = "card_on_pos"
	PaymentMethodCardToCard    = "card_to_card"
	PaymentMethodBankTransfer  = "bank_transfer"
	PaymentMethodCheque        = "cheque"
	PaymentMethodOnlineGateway = "online_gateway"
	PaymentMethodMarketplace   = "marketplace"
	PaymentMethodWallet        = "wallet"
	PaymentMethodOther         = "other"
)

// ClosedPaymentMethod describes one closed payment method (Money doc §17.1, ADR-079).
type ClosedPaymentMethod struct {
	Key    string
	NameFA string
	NameEN string
}

var closedPaymentMethods = []ClosedPaymentMethod{
	{Key: PaymentMethodCash, NameFA: "نقدی", NameEN: "Cash"},
	{Key: PaymentMethodCardOnPOS, NameFA: "کارتخوان", NameEN: "Card on POS"},
	{Key: PaymentMethodCardToCard, NameFA: "کارت به کارت", NameEN: "Card to card"},
	{Key: PaymentMethodBankTransfer, NameFA: "حواله بانکی", NameEN: "Bank transfer"},
	{Key: PaymentMethodCheque, NameFA: "چک", NameEN: "Cheque"},
	{Key: PaymentMethodOnlineGateway, NameFA: "درگاه آنلاین", NameEN: "Online gateway"},
	{Key: PaymentMethodMarketplace, NameFA: "پلتفرم فروش", NameEN: "Marketplace"},
	{Key: PaymentMethodWallet, NameFA: "کیف پول", NameEN: "Wallet"},
	{Key: PaymentMethodOther, NameFA: "سایر", NameEN: "Other"},
}

// ClosedPaymentMethods returns the 9 closed payment methods in canonical order.
func ClosedPaymentMethods() []ClosedPaymentMethod {
	out := make([]ClosedPaymentMethod, len(closedPaymentMethods))
	copy(out, closedPaymentMethods)
	return out
}

// ValidClosedPaymentMethod reports whether method is in the closed payment method enum.
func ValidClosedPaymentMethod(method string) bool {
	for _, m := range closedPaymentMethods {
		if m.Key == method {
			return true
		}
	}
	return false
}

// LegacyPaymentMethodIn maps legacy 5-method names to the closed enum.
func LegacyPaymentMethodIn(method string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "cash":
		return PaymentMethodCash, true
	case "card":
		return PaymentMethodCardToCard, true
	case "transfer":
		return PaymentMethodBankTransfer, true
	case "cheque":
		return PaymentMethodCheque, true
	case "other":
		return PaymentMethodOther, true
	default:
		return "", false
	}
}

// LegacyPaymentMethodOut maps the closed enum back to the legacy 5-method names.
func LegacyPaymentMethodOut(method string) string {
	switch method {
	case PaymentMethodCash:
		return "cash"
	case PaymentMethodCardOnPOS, PaymentMethodCardToCard:
		return "card"
	case PaymentMethodBankTransfer:
		return "transfer"
	case PaymentMethodCheque:
		return "cheque"
	default:
		return "other"
	}
}

// OpenEntry represents one open posted entry eligible for payment spreading.
type OpenEntry struct {
	ID             uuid.UUID
	Title          *string
	CategoryNameFA *string
	CategoryNameEN *string
	DueOn          *time.Time
	OccurredAt     time.Time
	TotalMinor     int64
	RemainingMinor int64
}

// Allocation represents one payment-to-entry allocation in minor units.
type Allocation struct {
	EntryID     uuid.UUID
	AmountMinor int64
}

// PaymentRuleTarget carries the payment attributes checked by ValidateAllocations.
type PaymentRuleTarget struct {
	Direction           string
	CounterpartyPartyID *uuid.UUID
	UnallocatedMinor    int64
	ExistingEntryIDs    map[uuid.UUID]struct{}
}

// AllocationEntryTarget carries the entry attributes checked by ValidateAllocations.
type AllocationEntryTarget struct {
	ID                  uuid.UUID
	Type                string
	RecordStatus        string
	CounterpartyPartyID *uuid.UUID
	RemainingMinor      int64
}

// SpreadPayment proposes allocations across open entries oldest due_on first.
// An entry with no due_on is due on its occurred_at Tehran calendar date. Ties
// break by occurred_at ascending, then entry id ascending. Excess remains
// unallocated.
func SpreadPayment(amount int64, open []OpenEntry) (allocations []Allocation, unallocated int64) {
	if amount <= 0 {
		return nil, 0
	}
	candidates := make([]OpenEntry, 0, len(open))
	for _, entry := range open {
		if entry.RemainingMinor > 0 {
			candidates = append(candidates, entry)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		di := effectiveDueDate(candidates[i])
		dj := effectiveDueDate(candidates[j])
		if di != dj {
			return di < dj
		}
		if !candidates[i].OccurredAt.Equal(candidates[j].OccurredAt) {
			return candidates[i].OccurredAt.Before(candidates[j].OccurredAt)
		}
		return candidates[i].ID.String() < candidates[j].ID.String()
	})
	left := amount
	for _, entry := range candidates {
		if left <= 0 {
			break
		}
		take := entry.RemainingMinor
		if left < take {
			take = left
		}
		allocations = append(allocations, Allocation{
			EntryID:     entry.ID,
			AmountMinor: take,
		})
		left -= take
	}
	return allocations, left
}

func effectiveDueDate(entry OpenEntry) string {
	if entry.DueOn != nil {
		return entry.DueOn.Format("2006-01-02")
	}
	return todayTehran(entry.OccurredAt)
}

// ValidateAllocations checks every domain invariant for a batch of allocations
// against a payment's unallocated remainder and target entries.
func ValidateAllocations(payment PaymentRuleTarget, allocations []Allocation, entries map[uuid.UUID]AllocationEntryTarget) error {
	seen := make(map[uuid.UUID]struct{}, len(allocations))
	var sum int64
	for _, alloc := range allocations {
		if alloc.AmountMinor <= 0 {
			return ErrAllocationAmountInvalid
		}
		if _, dup := seen[alloc.EntryID]; dup {
			return ErrAllocationDuplicateEntry
		}
		if _, existing := payment.ExistingEntryIDs[alloc.EntryID]; existing {
			return ErrAllocationDuplicateEntry
		}
		seen[alloc.EntryID] = struct{}{}

		entry, ok := entries[alloc.EntryID]
		if !ok {
			return ErrAllocationEntryNotFound
		}
		if entry.RecordStatus != "posted" {
			return ErrAllocationEntryNotPosted
		}
		if entry.Type != payment.Direction {
			return ErrAllocationDirectionMismatch
		}
		if !sameOptionalPartyUUID(payment.CounterpartyPartyID, entry.CounterpartyPartyID) {
			return ErrAllocationCounterpartyMismatch
		}
		if alloc.AmountMinor > entry.RemainingMinor {
			return ErrAllocationExceedsEntryRemaining
		}
		if sum > payment.UnallocatedMinor-alloc.AmountMinor {
			return ErrAllocationExceedsPaymentAmount
		}
		sum += alloc.AmountMinor
	}
	if payment.CounterpartyPartyID == nil && sum < payment.UnallocatedMinor {
		return ErrPrepaymentRequiresCounterparty
	}
	return nil
}

func sameOptionalPartyUUID(a, b *uuid.UUID) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
