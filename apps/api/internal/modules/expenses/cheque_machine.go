package expenses

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// ChequeDirection identifies whether the organization issued or received the cheque.
type ChequeDirection string

const (
	ChequeDirectionIssued   ChequeDirection = "issued"
	ChequeDirectionReceived ChequeDirection = "received"
)

// ChequePurpose distinguishes payment cheques from guarantee cheques (Money §18.1–18.2).
// Slice 1 creates only payment cheques.
type ChequePurpose string

const (
	ChequePurposePayment   ChequePurpose = "payment"
	ChequePurposeGuarantee ChequePurpose = "guarantee"
)

// ChequeStatus is the lifecycle status of a cheque (Money §18.4).
type ChequeStatus string

const (
	ChequeStatusDrafted     ChequeStatus = "drafted"
	ChequeStatusRegistered  ChequeStatus = "registered"
	ChequeStatusDelivered   ChequeStatus = "delivered"
	ChequeStatusReceived    ChequeStatus = "received"
	ChequeStatusConfirmed   ChequeStatus = "confirmed"
	ChequeStatusDeposited   ChequeStatus = "deposited"
	ChequeStatusCleared     ChequeStatus = "cleared"
	ChequeStatusBounced     ChequeStatus = "bounced"
	ChequeStatusTransferred ChequeStatus = "transferred"
	ChequeStatusCancelled   ChequeStatus = "cancelled"
	ChequeStatusReturned    ChequeStatus = "returned"
	ChequeStatusHeld        ChequeStatus = "held"
	ChequeStatusEnforced    ChequeStatus = "enforced"
)

// ChequeEventKind is one append-only lifecycle event on a cheque (Money §18.2, §18.4, §18.7).
type ChequeEventKind string

const (
	ChequeEventCreated       ChequeEventKind = "created"
	ChequeEventRegister      ChequeEventKind = "register"
	ChequeEventDeliver       ChequeEventKind = "deliver"
	ChequeEventConfirm       ChequeEventKind = "confirm"
	ChequeEventDeposit       ChequeEventKind = "deposit"
	ChequeEventClear         ChequeEventKind = "clear"
	ChequeEventBounce        ChequeEventKind = "bounce"
	ChequeEventTransfer      ChequeEventKind = "transfer"
	ChequeEventCancel        ChequeEventKind = "cancel"
	ChequeEventReturn        ChequeEventKind = "return"
	ChequeEventReverseBounce ChequeEventKind = "reverse_bounce"
	ChequeEventFollowUp      ChequeEventKind = "follow_up"
	ChequeEventEnforce       ChequeEventKind = "enforce"
)

const (
	maxChequeReasonRunes = 1000
	maxChequeNoteRunes   = 2000
	maxChequeSerialRunes = 64
	maxChequeBankRunes   = 32
	maxChequeBranchRunes = 120
)

var (
	ErrChequeNotFound                     = errors.New("cheque not found")
	ErrChequeDuplicateSayadID             = errors.New("sayad_id already exists in this organization")
	ErrChequeInvalidSayadID               = errors.New("sayad_id must be exactly 16 digits")
	ErrChequeSayadIDRequired              = errors.New("sayad_id is required to register a cheque in Sayad")
	ErrChequeInvalidDirection             = errors.New("direction must be issued or received")
	ErrChequeInvalidPurpose               = errors.New("purpose must be payment")
	ErrChequeInvalidStatus                = errors.New("invalid cheque status")
	ErrChequeInvalidTransition            = errors.New("cheque transition is not allowed from the current status")
	ErrChequeInvalidTransitionKind        = errors.New("invalid cheque transition kind")
	ErrChequeInvalidDates                 = errors.New("due_date cannot be before issue_date")
	ErrChequeReasonRequired               = errors.New("reason is required for this cheque transition")
	ErrChequeReasonTooLong                = errors.New("reason must be at most 1000 characters")
	ErrChequeOwnerRequired                = errors.New("owner permission is required to reverse a cleared cheque")
	ErrChequeVersionConflict              = errors.New("cheque was modified since it was loaded")
	ErrChequeBankFeeCategoryNotFound      = errors.New("no active operating bank-fee category («کارمزد بانک») exists; create one or pass bank_fee_category_id")
	ErrChequeCertificateAttachmentInvalid = errors.New("non-payment certificate attachment must belong to this cheque")
	ErrChequeTransferPartyMismatch        = errors.New("supplier_payment.counterparty_party_id must match party_id")
)

type chequeTransitionRule struct {
	from []ChequeStatus
	to   ChequeStatus
}

var issuedChequeTransitionRules = map[ChequeEventKind]chequeTransitionRule{
	ChequeEventRegister: {from: []ChequeStatus{ChequeStatusDrafted}, to: ChequeStatusRegistered},
	ChequeEventDeliver:  {from: []ChequeStatus{ChequeStatusRegistered}, to: ChequeStatusDelivered},
	ChequeEventClear:    {from: []ChequeStatus{ChequeStatusDelivered}, to: ChequeStatusCleared},
	ChequeEventBounce:   {from: []ChequeStatus{ChequeStatusDelivered}, to: ChequeStatusBounced},
	ChequeEventCancel:   {from: []ChequeStatus{ChequeStatusDrafted, ChequeStatusRegistered}, to: ChequeStatusCancelled},
	ChequeEventReturn:   {from: []ChequeStatus{ChequeStatusDelivered, ChequeStatusBounced}, to: ChequeStatusReturned},
}

var receivedChequeTransitionRules = map[ChequeEventKind]chequeTransitionRule{
	ChequeEventConfirm:  {from: []ChequeStatus{ChequeStatusReceived}, to: ChequeStatusConfirmed},
	ChequeEventDeposit:  {from: []ChequeStatus{ChequeStatusConfirmed}, to: ChequeStatusDeposited},
	ChequeEventClear:    {from: []ChequeStatus{ChequeStatusDeposited}, to: ChequeStatusCleared},
	ChequeEventBounce:   {from: []ChequeStatus{ChequeStatusDeposited}, to: ChequeStatusBounced},
	ChequeEventTransfer: {from: []ChequeStatus{ChequeStatusConfirmed}, to: ChequeStatusTransferred},
	ChequeEventReturn:   {from: []ChequeStatus{ChequeStatusReceived, ChequeStatusConfirmed, ChequeStatusBounced}, to: ChequeStatusReturned},
}

// ValidChequeDirection reports whether d is issued or received.
func ValidChequeDirection(d ChequeDirection) bool {
	return d == ChequeDirectionIssued || d == ChequeDirectionReceived
}

// ValidChequeStatus reports whether s is a defined cheque status.
func ValidChequeStatus(s ChequeStatus) bool {
	switch s {
	case ChequeStatusDrafted, ChequeStatusRegistered, ChequeStatusDelivered,
		ChequeStatusReceived, ChequeStatusConfirmed, ChequeStatusDeposited,
		ChequeStatusCleared, ChequeStatusBounced, ChequeStatusTransferred,
		ChequeStatusCancelled, ChequeStatusReturned:
		return true
	default:
		return false
	}
}

// ValidEndpointChequeTransitionKind reports whether kind is one of the forward
// lifecycle transitions in Money §18.4 exposed on POST /cheques/:id/transitions.
func ValidEndpointChequeTransitionKind(kind ChequeEventKind) bool {
	switch kind {
	case ChequeEventRegister, ChequeEventDeliver, ChequeEventConfirm,
		ChequeEventDeposit, ChequeEventClear, ChequeEventBounce,
		ChequeEventTransfer, ChequeEventCancel, ChequeEventReturn:
		return true
	default:
		return false
	}
}

// InitialChequeStatus returns the starting status for a new payment cheque.
func InitialChequeStatus(direction ChequeDirection) (ChequeStatus, error) {
	switch direction {
	case ChequeDirectionIssued:
		return ChequeStatusDrafted, nil
	case ChequeDirectionReceived:
		return ChequeStatusReceived, nil
	default:
		return "", ErrChequeInvalidDirection
	}
}

// TransitionRequiredPermission returns the permission required to trigger kind.
func TransitionRequiredPermission(kind ChequeEventKind) (authorization.Permission, bool) {
	switch kind {
	case ChequeEventRegister, ChequeEventDeliver, ChequeEventConfirm, ChequeEventDeposit:
		return identity.PermFinanceChequesWrite, true
	case ChequeEventClear, ChequeEventBounce, ChequeEventTransfer, ChequeEventReturn:
		return identity.PermFinanceChequesSettle, true
	case ChequeEventCancel:
		return identity.PermFinanceChequesCancel, true
	default:
		return "", false
	}
}

// TransitionRequiresReason reports whether kind requires a non-empty reason.
func TransitionRequiresReason(kind ChequeEventKind) bool {
	switch kind {
	case ChequeEventBounce, ChequeEventCancel, ChequeEventReturn, ChequeEventReverseBounce:
		return true
	default:
		return false
	}
}

// ValidateSayadID validates an optional 16-digit Sayad ID. Empty returns nil.
func ValidateSayadID(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) != 16 {
		return nil, ErrChequeInvalidSayadID
	}
	for i := 0; i < 16; i++ {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return nil, ErrChequeInvalidSayadID
		}
	}
	return &trimmed, nil
}

// ValidateChequeDates refuses a due date before the issue date.
func ValidateChequeDates(issueDate, dueDate time.Time) error {
	issueDay := time.Date(issueDate.Year(), issueDate.Month(), issueDate.Day(), 0, 0, 0, 0, time.UTC)
	dueDay := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 0, 0, 0, 0, time.UTC)
	if dueDay.Before(issueDay) {
		return ErrChequeInvalidDates
	}
	return nil
}

func validateTransitionReason(kind ChequeEventKind, raw *string) (*string, error) {
	var trimmed *string
	if raw != nil {
		s := strings.TrimSpace(*raw)
		if s != "" {
			if utf8.RuneCountInString(s) > maxChequeReasonRunes {
				return nil, ErrChequeReasonTooLong
			}
			trimmed = &s
		}
	}
	if TransitionRequiresReason(kind) && trimmed == nil {
		return nil, ErrChequeReasonRequired
	}
	return trimmed, nil
}

func trimNonEmptyPtr(raw *string) *string {
	if raw == nil {
		return nil
	}
	return optionalTrim(*raw)
}

// ChequeTransferSupplierPaymentSpec holds the pure domain attributes of a
// supplier payment created together with a received cheque transfer transition.
type ChequeTransferSupplierPaymentSpec struct {
	Direction          ChequeDirection
	FromStatus         ChequeStatus
	Kind               ChequeEventKind
	ChequeAmountMinor  int64
	PaymentAmountMinor *int64
	TransferPartyID    *string
	PaymentPartyID     *string
}

// ValidateChequeTransferSupplierPayment validates the pure domain invariants for
// recording a supplier out payment during a cheque transfer, returning the
// reconciled supplier party ID when provided.
func ValidateChequeTransferSupplierPayment(in ChequeTransferSupplierPaymentSpec) (*string, error) {
	if in.Kind != ChequeEventTransfer {
		return nil, ErrChequeInvalidTransitionKind
	}
	if _, err := ApplyChequeTransition(ChequeTransitionSpecInput{
		Direction:  in.Direction,
		FromStatus: in.FromStatus,
		Kind:       in.Kind,
	}); err != nil {
		return nil, err
	}
	if in.PaymentAmountMinor != nil && *in.PaymentAmountMinor != in.ChequeAmountMinor {
		return nil, ErrChequePaymentAmountMismatch
	}
	tParty := trimNonEmptyPtr(in.TransferPartyID)
	pParty := trimNonEmptyPtr(in.PaymentPartyID)
	if tParty != nil && pParty != nil && !strings.EqualFold(*tParty, *pParty) {
		return nil, ErrChequeTransferPartyMismatch
	}
	if pParty != nil {
		return pParty, nil
	}
	return tParty, nil
}

// ChequeTransitionSpecInput holds the inputs to the pure cheque state machine.
type ChequeTransitionSpecInput struct {
	Direction         ChequeDirection
	FromStatus        ChequeStatus
	Kind              ChequeEventKind
	CurrentSayadID    *string
	NewSayadID        *string
	Reason            *string
	OccurredAt        time.Time
	ExistingSayadReg  *time.Time
	ExistingSayadConf *time.Time
}

// ChequeTransitionSpecResult describes the validated state transition and event fields.
type ChequeTransitionSpecResult struct {
	FromStatus        ChequeStatus
	ToStatus          ChequeStatus
	Kind              ChequeEventKind
	SayadID           *string
	SayadRegisteredAt *time.Time
	SayadConfirmedAt  *time.Time
	Reason            *string
}

// ApplyChequeTransition evaluates a Money §18.4 transition as a pure function.
// Reverse transitions (reverse_bounce) are rejected here; callers use ReverseClearedCheque.
func ApplyChequeTransition(in ChequeTransitionSpecInput) (ChequeTransitionSpecResult, error) {
	if !ValidChequeDirection(in.Direction) {
		return ChequeTransitionSpecResult{}, ErrChequeInvalidDirection
	}
	if in.Kind == ChequeEventReverseBounce {
		return ChequeTransitionSpecResult{}, ErrChequeInvalidTransition
	}
	if !ValidEndpointChequeTransitionKind(in.Kind) {
		return ChequeTransitionSpecResult{}, ErrChequeInvalidTransitionKind
	}

	rules := issuedChequeTransitionRules
	if in.Direction == ChequeDirectionReceived {
		rules = receivedChequeTransitionRules
	}
	rule, ok := rules[in.Kind]
	if !ok || !slices.Contains(rule.from, in.FromStatus) {
		return ChequeTransitionSpecResult{}, ErrChequeInvalidTransition
	}

	reason, err := validateTransitionReason(in.Kind, in.Reason)
	if err != nil {
		return ChequeTransitionSpecResult{}, err
	}

	validatedNewSayad, err := ValidateSayadID(in.NewSayadID)
	if err != nil {
		return ChequeTransitionSpecResult{}, err
	}
	effectiveSayad := in.CurrentSayadID
	if validatedNewSayad != nil {
		effectiveSayad = validatedNewSayad
	}

	if in.Kind == ChequeEventRegister && effectiveSayad == nil {
		return ChequeTransitionSpecResult{}, ErrChequeSayadIDRequired
	}

	occurred := in.OccurredAt.UTC()
	if occurred.IsZero() {
		occurred = time.Now().UTC()
	}

	sayadReg := in.ExistingSayadReg
	if in.Kind == ChequeEventRegister {
		t := occurred
		sayadReg = &t
	}
	sayadConf := in.ExistingSayadConf
	if in.Kind == ChequeEventConfirm {
		t := occurred
		sayadConf = &t
	}

	return ChequeTransitionSpecResult{
		FromStatus:        in.FromStatus,
		ToStatus:          rule.to,
		Kind:              in.Kind,
		SayadID:           effectiveSayad,
		SayadRegisteredAt: sayadReg,
		SayadConfirmedAt:  sayadConf,
		Reason:            reason,
	}, nil
}

// ReverseChequeInput holds the inputs for the Money §18.7 cleared -> bounced reverse event.
type ReverseChequeInput struct {
	Direction  ChequeDirection
	FromStatus ChequeStatus
	Reason     *string
	IsOwner    bool
}

// endpointChequeTransitionKinds lists the forward transitions in a fixed order, so
// the allowed_actions list keeps the same order on every response.
var endpointChequeTransitionKinds = []ChequeEventKind{
	ChequeEventRegister, ChequeEventDeliver, ChequeEventConfirm,
	ChequeEventDeposit, ChequeEventClear, ChequeEventBounce,
	ChequeEventTransfer, ChequeEventCancel, ChequeEventReturn,
}

// chequeTransitionKindsFrom returns the forward transitions the state machine
// allows from status for direction, in endpointChequeTransitionKinds order.
func chequeTransitionKindsFrom(direction ChequeDirection, status ChequeStatus) []ChequeEventKind {
	rules := issuedChequeTransitionRules
	if direction == ChequeDirectionReceived {
		rules = receivedChequeTransitionRules
	}
	var kinds []ChequeEventKind
	for _, kind := range endpointChequeTransitionKinds {
		if rule, ok := rules[kind]; ok && slices.Contains(rule.from, status) {
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

// ChequeReverseBounceAllowed reports whether the Money §18.7 reverse event applies
// to a cheque in this direction and status: an issued cheque that is cleared.
func ChequeReverseBounceAllowed(direction ChequeDirection, status ChequeStatus) bool {
	return direction == ChequeDirectionIssued && status == ChequeStatusCleared
}

// ReverseClearedCheque validates the Money §18.7 reverse event (issued cleared -> bounced,
// owner-only, with reason). Slice 1 does not expose this on the HTTP transitions endpoint;
// slice 4 wires it with ledger reversal.
func ReverseClearedCheque(in ReverseChequeInput) (ChequeTransitionSpecResult, error) {
	if !ValidChequeDirection(in.Direction) {
		return ChequeTransitionSpecResult{}, ErrChequeInvalidDirection
	}
	if !ChequeReverseBounceAllowed(in.Direction, in.FromStatus) {
		return ChequeTransitionSpecResult{}, ErrChequeInvalidTransition
	}
	if !in.IsOwner {
		return ChequeTransitionSpecResult{}, ErrChequeOwnerRequired
	}
	reason, err := validateTransitionReason(ChequeEventReverseBounce, in.Reason)
	if err != nil {
		return ChequeTransitionSpecResult{}, err
	}
	return ChequeTransitionSpecResult{
		FromStatus: ChequeStatusCleared,
		ToStatus:   ChequeStatusBounced,
		Kind:       ChequeEventReverseBounce,
		Reason:     reason,
	}, nil
}

// ChequeObligationEffect describes how a cheque transition affects the linked
// bill or receivable obligation (Money §18.4).
type ChequeObligationEffect string

const (
	ChequeObligationNone    ChequeObligationEffect = "none"
	ChequeObligationSettled ChequeObligationEffect = "settled"
	ChequeObligationReopens ChequeObligationEffect = "reopens"
)

// ChequeMoneyEffectInput holds the inputs to ChequeTransitionMoneyEffect.
// FromStatus is nil for the initial creation transition (new -> drafted / new -> received).
type ChequeMoneyEffectInput struct {
	Direction      ChequeDirection
	FromStatus     *ChequeStatus
	ToStatus       ChequeStatus
	HasReplacement bool
}

// ChequeMoneyEffect captures the exact Money §18.4 accounting effect of a
// cheque creation or status transition.
type ChequeMoneyEffect struct {
	AccountDeltaSign        int
	ChequesPayableDeltaSign int
	ChequesInHandDeltaSign  int
	ObligationEffect        ChequeObligationEffect
	SupplierTransferSettled bool
	VoidLinkedPayment       bool
}

// ChequeTransitionMoneyEffect computes the Money §18.4 money effect of an issued
// or received payment cheque transition as a pure function.
func ChequeTransitionMoneyEffect(in ChequeMoneyEffectInput) (ChequeMoneyEffect, error) {
	if !ValidChequeDirection(in.Direction) {
		return ChequeMoneyEffect{}, ErrChequeInvalidDirection
	}
	if !ValidChequeStatus(in.ToStatus) {
		return ChequeMoneyEffect{}, ErrChequeInvalidStatus
	}

	if in.Direction == ChequeDirectionIssued {
		return issuedChequeMoneyEffect(in.FromStatus, in.ToStatus, in.HasReplacement)
	}
	return receivedChequeMoneyEffect(in.FromStatus, in.ToStatus, in.HasReplacement)
}

func issuedChequeMoneyEffect(from *ChequeStatus, to ChequeStatus, hasReplacement bool) (ChequeMoneyEffect, error) {
	if from == nil {
		if to != ChequeStatusDrafted {
			return ChequeMoneyEffect{}, ErrChequeInvalidTransition
		}
		return ChequeMoneyEffect{ObligationEffect: ChequeObligationNone}, nil
	}
	switch {
	case *from == ChequeStatusDrafted && to == ChequeStatusRegistered:
		return ChequeMoneyEffect{ObligationEffect: ChequeObligationNone}, nil
	case *from == ChequeStatusRegistered && to == ChequeStatusDelivered:
		return ChequeMoneyEffect{
			ChequesPayableDeltaSign: 1,
			ObligationEffect:        ChequeObligationSettled,
		}, nil
	case *from == ChequeStatusDelivered && to == ChequeStatusCleared:
		return ChequeMoneyEffect{
			AccountDeltaSign:        -1,
			ChequesPayableDeltaSign: -1,
			ObligationEffect:        ChequeObligationNone,
		}, nil
	case *from == ChequeStatusDelivered && to == ChequeStatusBounced:
		return ChequeMoneyEffect{
			ChequesPayableDeltaSign: -1,
			ObligationEffect:        ChequeObligationReopens,
		}, nil
	case *from == ChequeStatusCleared && to == ChequeStatusBounced:
		return ChequeMoneyEffect{
			AccountDeltaSign: 1,
			ObligationEffect: ChequeObligationReopens,
		}, nil
	case (*from == ChequeStatusDrafted || *from == ChequeStatusRegistered) && to == ChequeStatusCancelled:
		return ChequeMoneyEffect{ObligationEffect: ChequeObligationNone}, nil
	case (*from == ChequeStatusDelivered || *from == ChequeStatusBounced) && to == ChequeStatusReturned:
		obEffect := ChequeObligationReopens
		if hasReplacement {
			obEffect = ChequeObligationNone
		}
		payableDelta := 0
		if *from == ChequeStatusDelivered {
			payableDelta = -1
		}
		return ChequeMoneyEffect{
			ChequesPayableDeltaSign: payableDelta,
			ObligationEffect:        obEffect,
			VoidLinkedPayment:       true,
		}, nil
	default:
		return ChequeMoneyEffect{}, ErrChequeInvalidTransition
	}
}

func receivedChequeMoneyEffect(from *ChequeStatus, to ChequeStatus, hasReplacement bool) (ChequeMoneyEffect, error) {
	if from == nil {
		if to != ChequeStatusReceived {
			return ChequeMoneyEffect{}, ErrChequeInvalidTransition
		}
		return ChequeMoneyEffect{
			ChequesInHandDeltaSign: 1,
			ObligationEffect:       ChequeObligationSettled,
		}, nil
	}
	switch {
	case *from == ChequeStatusReceived && to == ChequeStatusConfirmed:
		return ChequeMoneyEffect{ObligationEffect: ChequeObligationNone}, nil
	case *from == ChequeStatusConfirmed && to == ChequeStatusDeposited:
		return ChequeMoneyEffect{ObligationEffect: ChequeObligationNone}, nil
	case *from == ChequeStatusDeposited && to == ChequeStatusCleared:
		return ChequeMoneyEffect{
			AccountDeltaSign:       1,
			ChequesInHandDeltaSign: -1,
			ObligationEffect:       ChequeObligationNone,
		}, nil
	case *from == ChequeStatusDeposited && to == ChequeStatusBounced:
		return ChequeMoneyEffect{
			ChequesInHandDeltaSign: -1,
			ObligationEffect:       ChequeObligationReopens,
		}, nil
	case *from == ChequeStatusConfirmed && to == ChequeStatusTransferred:
		return ChequeMoneyEffect{
			ChequesInHandDeltaSign:  -1,
			ObligationEffect:        ChequeObligationNone,
			SupplierTransferSettled: true,
		}, nil
	case (*from == ChequeStatusReceived || *from == ChequeStatusConfirmed || *from == ChequeStatusBounced) && to == ChequeStatusReturned:
		obEffect := ChequeObligationReopens
		if hasReplacement {
			obEffect = ChequeObligationNone
		}
		inHandDelta := 0
		if *from == ChequeStatusReceived || *from == ChequeStatusConfirmed {
			inHandDelta = -1
		}
		return ChequeMoneyEffect{
			ChequesInHandDeltaSign: inHandDelta,
			ObligationEffect:       obEffect,
			VoidLinkedPayment:      true,
		}, nil
	default:
		return ChequeMoneyEffect{}, ErrChequeInvalidTransition
	}
}
