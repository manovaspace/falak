package expenses

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

type immediatePaymentRequest struct {
	MoneyAccountID string  `json:"money_account_id"`
	ChequeID       *string `json:"cheque_id"`
	Method         string  `json:"method"`
	PaidAt         *string `json:"paid_at"`
	Amount         *string `json:"amount"`
	Reference      *string `json:"reference"`
	Note           *string `json:"note"`
	IdempotencyKey *string `json:"idempotency_key"`
}

type paymentAllocationRequestItem struct {
	EntryID string `json:"entry_id"`
	Amount  string `json:"amount"`
}

type spreadProposalItem struct {
	EntryID             string  `json:"entry_id"`
	EntryTitle          *string `json:"entry_title,omitempty"`
	CategoryNameFA      *string `json:"category_name_fa,omitempty"`
	CategoryNameEN      *string `json:"category_name_en,omitempty"`
	DueOn               *string `json:"due_on"`
	OccurredAt          string  `json:"occurred_at"`
	TotalMinorUnits     string  `json:"total_minor_units"`
	RemainingMinorUnits string  `json:"remaining_minor_units"`
	AmountMinorUnits    string  `json:"amount_minor_units"`
}

func parsePaymentInstantStrict(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := time.Parse(time.RFC3339Nano, trimmed)
	if err != nil {
		return time.Time{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "paid_at must be an RFC 3339 instant with offset")
	}
	return parsed.UTC(), nil
}

// parsePaymentChequeID reads the optional cheque_id of a payment body. A cheque
// can settle only a payment whose method is cheque, and a cheque payment must
// reference a cheque record.
func parsePaymentChequeID(raw *string, method, field string) (*uuid.UUID, error) {
	chequeID, err := parseOptionalBodyUUID(raw, field)
	if err != nil {
		return nil, err
	}
	if chequeID != nil && method != PaymentMethodCheque {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, ErrChequePaymentRequiresChequeMethod.Error())
	}
	if chequeID == nil && method == PaymentMethodCheque {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, ErrChequeMethodRequiresChequeID.Error())
	}
	return chequeID, nil
}

// lookupActiveMoneyAccount loads an active money account without a site check.
func (h Handler) lookupActiveMoneyAccount(c fiber.Ctx, rawID string) (MoneyAccount, error) {
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return MoneyAccount{}, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "invalid money_account_id")
	}
	acc, err := h.Store.MoneyAccount(c.Context(), id)
	if err != nil {
		return MoneyAccount{}, paymentError(err, "unable to verify money account")
	}
	if !acc.IsActive {
		return MoneyAccount{}, apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
	}
	return acc, nil
}

// requireActiveMoneyAccountForEntry loads an active money account and applies
// the site rule with the permissions the calling path requires for it.
func (h Handler) requireActiveMoneyAccountForEntry(c fiber.Ctx, rawID string, perms ...authorization.Permission) (MoneyAccount, error) {
	acc, err := h.lookupActiveMoneyAccount(c, rawID)
	if err != nil {
		return MoneyAccount{}, err
	}
	if err := requireAccountSiteAccess(c.Context(), acc.SiteID, perms...); err != nil {
		return MoneyAccount{}, err
	}
	return acc, nil
}

func (h Handler) parseImmediateEntryPayment(
	c fiber.Ctx,
	req *immediatePaymentRequest,
	defaultPaidAt time.Time,
	entryEnteredAmount string,
	entryMinorUnits string,
) (*ImmediateEntryPaymentInput, error) {
	if req == nil {
		return nil, nil
	}
	rawAcc := strings.TrimSpace(req.MoneyAccountID)
	if rawAcc == "" {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, "payment.money_account_id is required")
	}
	maID, err := uuid.Parse(rawAcc)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "invalid payment.money_account_id")
	}
	acc, err := h.Store.MoneyAccount(c.Context(), maID)
	if err != nil {
		return nil, paymentError(err, "unable to verify money account")
	}
	if !acc.IsActive {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
	}
	if err := requireAccountSiteAccess(c.Context(), acc.SiteID, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return nil, err
	}

	method := strings.TrimSpace(req.Method)
	if !ValidClosedPaymentMethod(method) {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, "invalid payment.method")
	}
	chequeID, err := parsePaymentChequeID(req.ChequeID, method, "payment.cheque_id")
	if err != nil {
		return nil, err
	}

	paidAt := defaultPaidAt.UTC()
	if req.PaidAt != nil && strings.TrimSpace(*req.PaidAt) != "" {
		paidAt, err = parsePaymentInstantStrict(*req.PaidAt)
		if err != nil {
			return nil, err
		}
	}

	entered := entryEnteredAmount
	minorStr := entryMinorUnits
	if req.Amount != nil && strings.TrimSpace(*req.Amount) != "" {
		entered = strings.TrimSpace(*req.Amount)
		minorStr, err = toMinorUnits(entered)
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "payment.amount must be a positive whole Toman value")
		}
		payMinor, _ := new(big.Int).SetString(minorStr, 10)
		entryMinor, _ := new(big.Int).SetString(entryMinorUnits, 10)
		if payMinor.Cmp(entryMinor) > 0 {
			return nil, apierr.New(fiber.StatusConflict, apierr.PaymentExceedsRemaining, "payment amount exceeds entry total")
		}
	}

	var ref *string
	if req.Reference != nil {
		if t := optionalTrim(*req.Reference); t != nil {
			if utf8.RuneCountInString(*t) > 120 {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidReference, errPaymentReference.Error())
			}
			ref = t
		}
	}
	var note *string
	if req.Note != nil {
		if t := optionalTrim(*req.Note); t != nil {
			if utf8.RuneCountInString(*t) > 1000 {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidNote, errPaymentNote.Error())
			}
			note = t
		}
	}
	idemKey := strings.TrimSpace(derefString(req.IdempotencyKey))
	if utf8.RuneCountInString(idemKey) > 64 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidIdempotencyKey, errPaymentIdempotencyKey.Error())
	}

	var siteUUID *uuid.UUID
	if acc.SiteID != nil {
		if parsed, err := uuid.Parse(*acc.SiteID); err == nil {
			siteUUID = &parsed
		}
	}
	return &ImmediateEntryPaymentInput{
		ID:               uuid.New(),
		MoneyAccountID:   maID,
		ChequeID:         chequeID,
		SiteID:           siteUUID,
		EnteredAmount:    entered,
		AmountMinorUnits: minorStr,
		Method:           method,
		PaidAt:           paidAt,
		Reference:        ref,
		Note:             note,
		IdempotencyKey:   idemKey,
		ActorSubject:     identity.Subject(c),
	}, nil
}

func (h Handler) recordFinancePayment(c fiber.Ctx) error {
	var request struct {
		Direction           string                         `json:"direction"`
		MoneyAccountID      *string                        `json:"money_account_id"`
		ChequeID            *string                        `json:"cheque_id"`
		Amount              string                         `json:"amount"`
		PaidAt              *string                        `json:"paid_at"`
		Method              string                         `json:"method"`
		CounterpartyPartyID *string                        `json:"counterparty_party_id"`
		PaymentDetailID     *string                        `json:"payment_detail_id"`
		Reference           string                         `json:"reference"`
		Note                string                         `json:"note"`
		IdempotencyKey      string                         `json:"idempotency_key"`
		Allocations         []paymentAllocationRequestItem `json:"allocations"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid payment body")
	}

	direction := strings.TrimSpace(request.Direction)
	if direction != EntryTypeIn && direction != EntryTypeOut {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDirection, ErrPaymentDirectionInvalid.Error())
	}

	method := strings.TrimSpace(request.Method)
	if !ValidClosedPaymentMethod(method) {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, ErrPaymentClosedMethodInvalid.Error())
	}

	chequeID, err := parsePaymentChequeID(request.ChequeID, method, "cheque_id")
	if err != nil {
		return err
	}

	entered := strings.TrimSpace(request.Amount)
	minorStr, err := toMinorUnits(entered)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, errPaymentAmount.Error())
	}

	rawAcc := ""
	if request.MoneyAccountID != nil {
		rawAcc = strings.TrimSpace(*request.MoneyAccountID)
	}
	var (
		maID     *uuid.UUID
		siteUUID *uuid.UUID
		siteStr  *string
	)
	if rawAcc != "" {
		parsedAcc, parseErr := uuid.Parse(rawAcc)
		if parseErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseInvalidAccountID, "invalid money_account_id")
		}
		acc, accErr := h.Store.MoneyAccount(c.Context(), parsedAcc)
		if accErr != nil {
			return paymentError(accErr, "unable to verify money account")
		}
		if !acc.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
		}
		maID = &parsedAcc
		siteStr = acc.SiteID
	} else if chequeID != nil {
		ch, chErr := h.Store.GetCheque(c.Context(), *chequeID)
		if chErr != nil {
			return chequeStoreError(chErr, "unable to verify cheque")
		}
		if ch.MoneyAccountID != nil && (ch.Direction != ChequeDirectionReceived || ch.Status != ChequeStatusTransferred) {
			parsedAcc, parseErr := uuid.Parse(*ch.MoneyAccountID)
			if parseErr == nil {
				acc, accErr := h.Store.MoneyAccount(c.Context(), parsedAcc)
				if accErr != nil {
					return paymentError(accErr, "unable to verify money account")
				}
				if !acc.IsActive {
					return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
				}
				maID = &parsedAcc
				siteStr = acc.SiteID
			}
		} else if ch.SiteID != nil {
			siteStr = ch.SiteID
		}
	} else {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, "money_account_id is required")
	}

	if err := requireSitePermission(c.Context(), siteStr, identity.PermFinancePaymentsRecord); err != nil {
		return err
	}
	if err := requireAmountLimit(c.Context(), siteStr, identity.PermFinancePaymentsRecord, minorStr); err != nil {
		return respondAmountLimit(c, err)
	}
	if siteStr != nil {
		if parsed, parseErr := uuid.Parse(*siteStr); parseErr == nil {
			siteUUID = &parsed
		}
	}

	paidAt := time.Now().UTC()
	if request.PaidAt != nil && strings.TrimSpace(*request.PaidAt) != "" {
		paidAt, err = parsePaymentInstantStrict(*request.PaidAt)
		if err != nil {
			return err
		}
	}

	cpID, err := h.parseAndValidateParty(c.Context(), request.CounterpartyPartyID, "invalid counterparty_party_id")
	if err != nil {
		return err
	}
	var detailID *uuid.UUID
	if request.PaymentDetailID != nil && strings.TrimSpace(*request.PaymentDetailID) != "" {
		parsedDetail, parseErr := uuid.Parse(strings.TrimSpace(*request.PaymentDetailID))
		if parseErr != nil || parsedDetail == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid payment_detail_id")
		}
		if cpID == nil {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDetail, ErrPaymentDetailInvalid.Error())
		}
		if h.Parties != nil {
			belongs, checkErr := h.Parties.PartyPaymentDetailBelongsToParty(c.Context(), *cpID, parsedDetail)
			if checkErr != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify payment_detail_id")
			}
			if !belongs {
				return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDetail, ErrPaymentDetailInvalid.Error())
			}
		}
		detailID = &parsedDetail
	}

	ref := optionalTrim(request.Reference)
	if ref != nil && utf8.RuneCountInString(*ref) > 120 {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidReference, errPaymentReference.Error())
	}
	note := optionalTrim(request.Note)
	if note != nil && utf8.RuneCountInString(*note) > 1000 {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidNote, errPaymentNote.Error())
	}
	idemKey := strings.TrimSpace(request.IdempotencyKey)
	if idemKey == "" {
		idemKey = strings.TrimSpace(c.Get("Idempotency-Key"))
	}
	if utf8.RuneCountInString(idemKey) > 64 {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidIdempotencyKey, errPaymentIdempotencyKey.Error())
	}

	allocs, err := parseAllocationItems(request.Allocations)
	if err != nil {
		return err
	}
	if err := h.requireAllocationEntryRecordPermissions(c, allocs); err != nil {
		return err
	}

	allocJSON, err := canonicalJSON(allocs)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to encode allocations")
	}
	reqHash := financePaymentRequestHashWithCheque(
		direction, derefUUIDString(maID), minorStr, method,
		derefUUIDString(cpID), derefUUIDString(detailID), allocJSON, derefUUIDString(chequeID),
	)

	created, err := h.Store.CreateFinancePayment(c.Context(), FinancePaymentCreateInput{
		ID:                  uuid.New(),
		Direction:           direction,
		MoneyAccountID:      maID,
		ChequeID:            chequeID,
		SiteID:              siteUUID,
		CounterpartyPartyID: cpID,
		PaymentDetailID:     detailID,
		EnteredAmount:       entered,
		AmountMinorUnits:    minorStr,
		PaidAt:              paidAt,
		Method:              method,
		Reference:           ref,
		Note:                note,
		IdempotencyKey:      idemKey,
		RequestHash:         reqHash,
		ActorSubject:        identity.Subject(c),
		Allocations:         allocs,
	})
	if err != nil {
		return paymentError(err, "unable to save payment")
	}
	return c.Status(fiber.StatusCreated).JSON(h.populateFinancePaymentAllowedActions(c.Context(), created))
}

func (h Handler) spreadFinancePayment(c fiber.Ctx) error {
	var request struct {
		Direction           string `json:"direction"`
		CounterpartyPartyID string `json:"counterparty_party_id"`
		Amount              string `json:"amount"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid spread body")
	}
	direction := strings.TrimSpace(request.Direction)
	if direction != EntryTypeIn && direction != EntryTypeOut {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDirection, ErrPaymentDirectionInvalid.Error())
	}
	rawCP := strings.TrimSpace(request.CounterpartyPartyID)
	if rawCP == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "counterparty_party_id is required")
	}
	cpID, err := uuid.Parse(rawCP)
	if err != nil || cpID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid counterparty_party_id")
	}
	if err := h.validatePartyExists(c.Context(), &cpID); err != nil {
		return err
	}

	minorStr, err := toMinorUnits(strings.TrimSpace(request.Amount))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, errPaymentAmount.Error())
	}
	amountMinor, err := strconv.ParseInt(minorStr, 10, 64)
	if err != nil || amountMinor <= 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, errPaymentAmount.Error())
	}

	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	open, err := h.Store.ListOpenEntriesForCounterparty(c.Context(), direction, cpID, scope)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load open entries")
	}
	openByID := make(map[uuid.UUID]OpenEntry, len(open))
	for _, entry := range open {
		openByID[entry.ID] = entry
	}
	allocs, unallocated := SpreadPayment(amountMinor, open)
	proposals := make([]spreadProposalItem, 0, len(allocs))
	var allocatedTotal int64
	for _, alloc := range allocs {
		entry := openByID[alloc.EntryID]
		var dueOnStr *string
		if entry.DueOn != nil {
			s := entry.DueOn.Format("2006-01-02")
			dueOnStr = &s
		}
		proposals = append(proposals, spreadProposalItem{
			EntryID:             alloc.EntryID.String(),
			EntryTitle:          entry.Title,
			CategoryNameFA:      entry.CategoryNameFA,
			CategoryNameEN:      entry.CategoryNameEN,
			DueOn:               dueOnStr,
			OccurredAt:          entry.OccurredAt.UTC().Format(time.RFC3339),
			TotalMinorUnits:     strconv.FormatInt(entry.TotalMinor, 10),
			RemainingMinorUnits: strconv.FormatInt(entry.RemainingMinor, 10),
			AmountMinorUnits:    strconv.FormatInt(alloc.AmountMinor, 10),
		})
		allocatedTotal += alloc.AmountMinor
	}

	return c.JSON(fiber.Map{
		"allocations":             proposals,
		"allocated_minor_units":   strconv.FormatInt(allocatedTotal, 10),
		"unallocated_minor_units": strconv.FormatInt(unallocated, 10),
	})
}

func (h Handler) allocateFinancePayment(c fiber.Ctx) error {
	paymentID, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || paymentID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, errInvalidPaymentID.Error())
	}
	existing, err := h.Store.GetFinancePayment(c.Context(), paymentID)
	if err != nil {
		return paymentError(err, "unable to load payment")
	}
	if err := requireSitePermission(c.Context(), existing.SiteID, identity.PermFinancePaymentsRecord); err != nil {
		return err
	}

	var request struct {
		Allocations []paymentAllocationRequestItem `json:"allocations"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid allocations body")
	}
	if len(request.Allocations) == 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentAllocationInvalid, "at least one allocation is required")
	}
	allocs, err := parseAllocationItems(request.Allocations)
	if err != nil {
		return err
	}
	if err := h.requireAllocationEntryRecordPermissions(c, allocs); err != nil {
		return err
	}
	updated, err := h.Store.AllocateFinancePayment(c.Context(), paymentID, identity.Subject(c), allocs)
	if err != nil {
		return paymentError(err, "unable to allocate payment")
	}
	return c.JSON(h.populateFinancePaymentAllowedActions(c.Context(), updated))
}

func (h Handler) voidFinancePayment(c fiber.Ctx) error {
	paymentID, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || paymentID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, errInvalidPaymentID.Error())
	}
	var request struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid void body")
	}
	reason := strings.TrimSpace(request.Reason)
	if n := utf8.RuneCountInString(reason); n < 3 || n > 200 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, errVoidReason.Error())
	}

	existing, err := h.Store.GetFinancePayment(c.Context(), paymentID)
	if err != nil {
		return paymentError(err, "unable to load payment")
	}
	if err := requireVoidFinancePaymentPermissions(c.Context(), h, existing); err != nil {
		return err
	}

	voided, err := h.Store.VoidFinancePayment(c.Context(), paymentID, identity.Subject(c), reason)
	if err != nil {
		return paymentError(err, "unable to void payment")
	}
	return c.JSON(h.populateFinancePaymentAllowedActions(c.Context(), voided))
}

func (h Handler) listFinancePayments(c fiber.Ctx) error {
	filter := FinancePaymentListFilter{}
	filter.ExcludePayroll = payrollRowsHidden(c.Context())
	if rawDir := strings.TrimSpace(c.Query("direction")); rawDir != "" {
		if rawDir != EntryTypeIn && rawDir != EntryTypeOut {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDirection, ErrPaymentDirectionInvalid.Error())
		}
		filter.Direction = &rawDir
	}
	if rawCP := strings.TrimSpace(c.Query("counterparty_party_id")); rawCP != "" {
		id, err := uuid.Parse(rawCP)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "counterparty_party_id must be a UUID")
		}
		filter.CounterpartyPartyID = &id
	}
	if rawAcc := strings.TrimSpace(c.Query("money_account_id")); rawAcc != "" {
		id, err := uuid.Parse(rawAcc)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "money_account_id must be a UUID")
		}
		filter.MoneyAccountID = &id
	}
	if rawEntry := strings.TrimSpace(c.Query("entry_id")); rawEntry != "" {
		id, err := uuid.Parse(rawEntry)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "entry_id must be a UUID")
		}
		filter.EntryID = &id
	}
	if rawMethod := strings.TrimSpace(c.Query("method")); rawMethod != "" {
		if !ValidClosedPaymentMethod(rawMethod) {
			return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, ErrPaymentClosedMethodInvalid.Error())
		}
		filter.Method = &rawMethod
	}
	if rawFrom := strings.TrimSpace(c.Query("from")); rawFrom != "" {
		from, err := parseFilterTime(rawFrom, false)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.From = &from
	}
	if rawTo := strings.TrimSpace(c.Query("to")); rawTo != "" {
		to, err := parseFilterTime(rawTo, true)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		filter.To = &to
	}
	if rawUnalloc := strings.TrimSpace(c.Query("unallocated")); rawUnalloc != "" {
		parsed, err := strconv.ParseBool(rawUnalloc)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "unallocated must be true or false")
		}
		filter.UnallocatedOnly = parsed
	}
	if rawVoided := strings.TrimSpace(c.Query("include_voided")); rawVoided != "" {
		parsed, err := strconv.ParseBool(rawVoided)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "include_voided must be true or false")
		}
		filter.IncludeVoided = parsed
	}

	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter.PageSize = page.PageSize
	filter.Offset = page.Offset()

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	total, err := h.Store.CountFinancePayments(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count payments")
	}
	items, err := h.Store.ListFinancePayments(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list payments")
	}
	items = h.populateFinancePaymentsAllowedActions(c.Context(), items)
	for i := range items {
		items[i] = maskFinancePaymentForCaller(c.Context(), items[i])
	}
	return c.JSON(pagination.Result[FinancePayment]{
		Items:    items,
		Total:    total,
		Page:     page.Page,
		PageSize: page.PageSize,
	})
}

func (h Handler) getFinancePayment(c fiber.Ctx) error {
	paymentID, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || paymentID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, errInvalidPaymentID.Error())
	}
	item, err := h.Store.GetFinancePayment(c.Context(), paymentID)
	if err != nil {
		return paymentError(err, "unable to load payment")
	}
	if err := requireSitePermission(c.Context(), item.SiteID, identity.PermFinanceEntriesRead); err != nil {
		return err
	}
	return c.JSON(h.populateFinancePaymentAllowedActions(c.Context(), maskFinancePaymentForCaller(c.Context(), item)))
}

func parseAllocationItems(raw []paymentAllocationRequestItem) ([]Allocation, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make([]Allocation, 0, len(raw))
	for _, item := range raw {
		entryID, err := uuid.Parse(strings.TrimSpace(item.EntryID))
		if err != nil || entryID == uuid.Nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "allocation entry_id must be a UUID")
		}
		minorStr, err := toMinorUnits(strings.TrimSpace(item.Amount))
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "allocation amount must be a positive whole Toman value")
		}
		minorVal, err := strconv.ParseInt(minorStr, 10, 64)
		if err != nil || minorVal <= 0 {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "allocation amount must be positive")
		}
		out = append(out, Allocation{
			EntryID:     entryID,
			AmountMinor: minorVal,
		})
	}
	return out, nil
}

func (h Handler) requireAllocationEntryRecordPermissions(c fiber.Ctx, allocs []Allocation) error {
	if len(allocs) == 0 {
		return nil
	}
	ids := allocationEntryIDs(allocs)
	return h.requireEntrySitesPermission(c.Context(), ids, identity.PermFinancePaymentsRecord)
}

func (h Handler) requireEntrySitesPermission(ctx context.Context, entryIDs []uuid.UUID, perm authorization.Permission) error {
	if len(entryIDs) == 0 {
		return nil
	}
	siteMap, err := h.Store.EntrySiteIDs(ctx, entryIDs)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify allocated entry permissions")
	}
	for _, entryID := range entryIDs {
		siteID, exists := siteMap[entryID]
		if !exists {
			continue
		}
		var siteStr *string
		if siteID != nil {
			s := siteID.String()
			siteStr = &s
		}
		if err := requireSitePermission(ctx, siteStr, perm); err != nil {
			return err
		}
	}
	return nil
}

func derefUUIDString(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}
