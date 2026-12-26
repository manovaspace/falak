package expenses

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

type createChequeRequest struct {
	Direction        string         `json:"direction"`
	Purpose          *string        `json:"purpose"`
	SayadID          *string        `json:"sayad_id"`
	Serial           string         `json:"serial"`
	BankCode         string         `json:"bank_code"`
	Branch           *string        `json:"branch"`
	ChequeBookID     *string        `json:"cheque_book_id"`
	MoneyAccountID   *string        `json:"money_account_id"`
	DrawerPartyID    *string        `json:"drawer_party_id"`
	PayeePartyID     *string        `json:"payee_party_id"`
	AmountMinorUnits int64          `json:"amount_minor_units"`
	Currency         *string        `json:"currency"`
	IssueDate        string         `json:"issue_date"`
	DueDate          string         `json:"due_date"`
	OccurredAt       *string        `json:"occurred_at"`
	ReplacesChequeID *string        `json:"replaces_cheque_id"`
	ReplaceReason    *string        `json:"replace_reason"`
	Note             *string        `json:"note"`
	Extras           map[string]any `json:"extras"`
}

type chequeTransferSupplierPaymentRequest struct {
	CounterpartyPartyID *string                        `json:"counterparty_party_id"`
	PaymentDetailID     *string                        `json:"payment_detail_id"`
	Amount              *string                        `json:"amount"`
	PaidAt              *string                        `json:"paid_at"`
	Reference           *string                        `json:"reference"`
	Note                *string                        `json:"note"`
	IdempotencyKey      *string                        `json:"idempotency_key"`
	Allocations         []paymentAllocationRequestItem `json:"allocations"`
}

type transitionChequeRequest struct {
	Kind                              string                                `json:"kind"`
	OccurredAt                        *string                               `json:"occurred_at"`
	BounceDate                        *string                               `json:"bounce_date"`
	Reason                            *string                               `json:"reason"`
	SayadID                           *string                               `json:"sayad_id"`
	MoneyAccountID                    *string                               `json:"money_account_id"`
	PartyID                           *string                               `json:"party_id"`
	NonPaymentCertificateAttachmentID *string                               `json:"non_payment_certificate_attachment_id"`
	FollowUpNote                      *string                               `json:"follow_up_note"`
	FollowUpOn                        *string                               `json:"follow_up_on"`
	BankFeeMinorUnits                 *int64                                `json:"bank_fee_minor_units"`
	BankFeeCategoryID                 *string                               `json:"bank_fee_category_id"`
	BankFeeMoneyAccountID             *string                               `json:"bank_fee_money_account_id"`
	SupplierPayment                   *chequeTransferSupplierPaymentRequest `json:"supplier_payment"`
	ExpectedVersion                   *int                                  `json:"expected_version"`
}

type reverseBounceChequeRequest struct {
	OccurredAt                        *string `json:"occurred_at"`
	BounceDate                        *string `json:"bounce_date"`
	Reason                            *string `json:"reason"`
	NonPaymentCertificateAttachmentID *string `json:"non_payment_certificate_attachment_id"`
	FollowUpNote                      *string `json:"follow_up_note"`
	FollowUpOn                        *string `json:"follow_up_on"`
	BankFeeMinorUnits                 *int64  `json:"bank_fee_minor_units"`
	BankFeeCategoryID                 *string `json:"bank_fee_category_id"`
	BankFeeMoneyAccountID             *string `json:"bank_fee_money_account_id"`
	ExpectedVersion                   *int    `json:"expected_version"`
}

type updateChequeFollowUpRequest struct {
	FollowUpNote                      json.RawMessage `json:"follow_up_note"`
	FollowUpOn                        json.RawMessage `json:"follow_up_on"`
	NonPaymentCertificateAttachmentID json.RawMessage `json:"non_payment_certificate_attachment_id"`
	ExpectedVersion                   *int            `json:"expected_version"`
}

type updateChequeDraftRequest struct {
	AmountMinorUnits *int64          `json:"amount_minor_units"`
	IssueDate        *string         `json:"issue_date"`
	DueDate          *string         `json:"due_date"`
	PayeePartyID     json.RawMessage `json:"payee_party_id"`
	SayadID          json.RawMessage `json:"sayad_id"`
	Branch           json.RawMessage `json:"branch"`
	Note             json.RawMessage `json:"note"`
	ExpectedVersion  *int            `json:"expected_version"`
}

func parseChequeCalendarDate(raw, field string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, field+" is required (YYYY-MM-DD)")
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, field+" must be YYYY-MM-DD")
	}
	return parsed.UTC(), nil
}

func parseChequeOccurredAt(raw *string) (time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return time.Now().UTC(), nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(*raw))
	if err != nil {
		return time.Time{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "occurred_at must be an RFC 3339 instant with offset")
	}
	return parsed.UTC(), nil
}

func parseOptionalBodyUUID(raw *string, field string) (*uuid.UUID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil || parsed == uuid.Nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid "+field)
	}
	return &parsed, nil
}

func chequeStoreError(err error, fallback string) error {
	switch {
	case errors.Is(err, ErrChequeNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ChequeNotFound, err.Error())
	case errors.Is(err, ErrChequeDuplicateSayadID):
		return apierr.New(fiber.StatusConflict, apierr.ChequeDuplicateSayadID, err.Error())
	case errors.Is(err, ErrChequeInvalidTransition):
		return apierr.New(fiber.StatusConflict, apierr.ChequeInvalidTransition, err.Error())
	case errors.Is(err, ErrChequeVersionConflict):
		return apierr.New(fiber.StatusConflict, apierr.VersionConflict, err.Error())
	case errors.Is(err, ErrChequeInvalidSayadID):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidSayadID, err.Error())
	case errors.Is(err, ErrChequeSayadIDRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeSayadIDRequired, err.Error())
	case errors.Is(err, ErrChequeInvalidDirection):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDirection, err.Error())
	case errors.Is(err, ErrChequeInvalidPurpose):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidPurpose, err.Error())
	case errors.Is(err, ErrChequeInvalidStatus):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidStatus, err.Error())
	case errors.Is(err, ErrChequeInvalidTransitionKind):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidTransitionKind, err.Error())
	case errors.Is(err, ErrChequeInvalidDates):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDates, err.Error())
	case errors.Is(err, ErrChequeReasonRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, err.Error())
	case errors.Is(err, ErrChequeReasonTooLong):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, err.Error())
	case errors.Is(err, ErrChequeOwnerRequired):
		return apierr.New(fiber.StatusForbidden, apierr.ChequeOwnerRequired, err.Error())
	case errors.Is(err, ErrChequeBankFeeCategoryNotFound):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeBankFeeCategoryNotFound, err.Error())
	case errors.Is(err, ErrChequeCertificateAttachmentInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeCertificateAttachmentInvalid, err.Error())
	case errors.Is(err, ErrChequeTransferPartyMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	case errors.Is(err, ErrExpenseCategoryNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseCategoryNotFound, err.Error())
	case errors.Is(err, ErrExpenseCategoryUnavailable):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseCategoryUnavailable, err.Error())
	case errors.Is(err, ErrExpenseCategoryInvalidNature):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidNature, err.Error())
	case errors.Is(err, ErrChequeBookNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ChequeBookNotFound, err.Error())
	case errors.Is(err, ErrChequeBookClosed):
		return apierr.New(fiber.StatusConflict, apierr.ChequeBookClosed, err.Error())
	case errors.Is(err, ErrChequeBookDirectionMustBeIssued),
		errors.Is(err, ErrChequeBookAccountMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	case errors.Is(err, ErrMoneyAccountInvalidCurrency):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidCurrency, err.Error())
	default:
		return paymentError(err, fallback)
	}
}

func (h Handler) createCheque(c fiber.Ctx) error {
	var req createChequeRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque body")
	}

	direction := ChequeDirection(strings.ToLower(strings.TrimSpace(req.Direction)))
	if !ValidChequeDirection(direction) {
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDirection, ErrChequeInvalidDirection.Error())
	}
	purpose := ChequePurposePayment
	if req.Purpose != nil && strings.TrimSpace(*req.Purpose) != "" {
		purpose = ChequePurpose(strings.ToLower(strings.TrimSpace(*req.Purpose)))
	}
	if purpose != ChequePurposePayment {
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidPurpose, ErrChequeInvalidPurpose.Error())
	}

	sayadID, err := ValidateSayadID(req.SayadID)
	if err != nil {
		return chequeStoreError(err, "invalid sayad_id")
	}
	serial := strings.TrimSpace(req.Serial)
	if serial == "" || utf8.RuneCountInString(serial) > maxChequeSerialRunes {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "serial must be between 1 and 64 characters")
	}
	bankCode := strings.TrimSpace(req.BankCode)
	if bankCode == "" || utf8.RuneCountInString(bankCode) > maxChequeBankRunes {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "bank_code must be between 1 and 32 characters")
	}
	branch, err := optionalText(req.Branch, "branch", maxChequeBranchRunes, apierr.InvalidBody)
	if err != nil {
		return err
	}
	note, err := optionalText(req.Note, "note", maxChequeNoteRunes, apierr.InvalidBody)
	if err != nil {
		return err
	}

	if req.AmountMinorUnits <= 0 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount_minor_units must be positive")
	}
	currency := "IRR"
	if req.Currency != nil && strings.TrimSpace(*req.Currency) != "" {
		currency = strings.ToUpper(strings.TrimSpace(*req.Currency))
	}
	if !ValidCurrency(currency) {
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidCurrency, "currency must be a 3-letter uppercase code")
	}

	issueDate, err := parseChequeCalendarDate(req.IssueDate, "issue_date")
	if err != nil {
		return err
	}
	dueDate, err := parseChequeCalendarDate(req.DueDate, "due_date")
	if err != nil {
		return err
	}
	if err := ValidateChequeDates(issueDate, dueDate); err != nil {
		return chequeStoreError(err, "invalid cheque dates")
	}
	occurredAt, err := parseChequeOccurredAt(req.OccurredAt)
	if err != nil {
		return err
	}

	chequeBookID, err := parseOptionalBodyUUID(req.ChequeBookID, "cheque_book_id")
	if err != nil {
		return err
	}
	moneyAccountID, err := parseOptionalBodyUUID(req.MoneyAccountID, "money_account_id")
	if err != nil {
		return err
	}
	drawerPartyID, err := parseOptionalBodyUUID(req.DrawerPartyID, "drawer_party_id")
	if err != nil {
		return err
	}
	payeePartyID, err := parseOptionalBodyUUID(req.PayeePartyID, "payee_party_id")
	if err != nil {
		return err
	}
	replacesChequeID, err := parseOptionalBodyUUID(req.ReplacesChequeID, "replaces_cheque_id")
	if err != nil {
		return err
	}
	replaceReason, err := optionalText(req.ReplaceReason, "replace_reason", maxChequeReasonRunes, apierr.InvalidReason)
	if err != nil {
		return err
	}

	var accountSiteID *string
	if chequeBookID != nil {
		if direction != ChequeDirectionIssued {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrChequeBookDirectionMustBeIssued.Error())
		}
		book, bookErr := h.Store.GetChequeBook(c.Context(), *chequeBookID)
		if bookErr != nil {
			return chequeStoreError(bookErr, "unable to verify cheque book")
		}
		bookAccID, parseErr := uuid.Parse(book.MoneyAccountID)
		if parseErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "invalid cheque book money account")
		}
		if moneyAccountID != nil && *moneyAccountID != bookAccID {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrChequeBookAccountMismatch.Error())
		}
		if moneyAccountID == nil {
			moneyAccountID = &bookAccID
		}
		accountSiteID = book.SiteID
	}
	if moneyAccountID != nil {
		acc, accErr := h.Store.MoneyAccount(c.Context(), *moneyAccountID)
		if accErr != nil {
			return chequeStoreError(accErr, "unable to verify money account")
		}
		if !acc.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
		}
		accountSiteID = acc.SiteID
	}
	if err := requireSitePermission(c.Context(), accountSiteID, identity.PermFinanceChequesWrite); err != nil {
		return err
	}
	if replacesChequeID != nil {
		oldCh, oldErr := h.Store.GetCheque(c.Context(), *replacesChequeID)
		if oldErr != nil {
			return chequeStoreError(oldErr, "unable to verify replaced cheque")
		}
		if oldCh.Purpose != ChequePurposePayment {
			return chequeStoreError(ErrChequeNotFound, "cheque not found")
		}
		if err := requireSitePermission(c.Context(), oldCh.SiteID, identity.PermFinanceChequesSettle); err != nil {
			return err
		}
	}

	if err := h.validatePartyExists(c.Context(), drawerPartyID); err != nil {
		return err
	}
	if err := h.validatePartyExists(c.Context(), payeePartyID); err != nil {
		return err
	}

	created, err := h.Store.CreateCheque(c.Context(), ChequeCreateInput{
		ID:               uuid.New(),
		Direction:        direction,
		Purpose:          purpose,
		SayadID:          sayadID,
		Serial:           serial,
		BankCode:         bankCode,
		Branch:           branch,
		ChequeBookID:     chequeBookID,
		MoneyAccountID:   moneyAccountID,
		DrawerPartyID:    drawerPartyID,
		PayeePartyID:     payeePartyID,
		AmountMinorUnits: req.AmountMinorUnits,
		Currency:         currency,
		IssueDate:        issueDate,
		DueDate:          dueDate,
		OccurredAt:       occurredAt,
		ReplacesChequeID: replacesChequeID,
		ReplaceReason:    replaceReason,
		Note:             note,
		Extras:           req.Extras,
		ActorSubject:     identity.Subject(c),
	})
	if err != nil {
		return chequeStoreError(err, "unable to create cheque")
	}
	return c.Status(fiber.StatusCreated).JSON(h.populateChequeAllowedActions(c.Context(), created))
}

const (
	maxChequeSearchRunes     = 200
	maxChequeStatusFilterLen = 50
)

func parseChequeStatusesFilter(c fiber.Ctx) ([]ChequeStatus, error) {
	rawValues := c.Request().URI().QueryArgs().PeekMulti("status")
	if len(rawValues) == 0 {
		return nil, nil
	}
	if len(rawValues) == 1 && strings.TrimSpace(string(rawValues[0])) == "" {
		return nil, nil
	}

	seen := make(map[ChequeStatus]struct{})
	statuses := make([]ChequeStatus, 0, len(rawValues))
	count := 0
	for _, rawVal := range rawValues {
		parts := strings.Split(string(rawVal), ",")
		count += len(parts)
		if count > maxChequeStatusFilterLen {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidStatus, ErrChequeInvalidStatus.Error())
		}
		for _, part := range parts {
			st := ChequeStatus(strings.ToLower(strings.TrimSpace(part)))
			if !ValidChequeStatus(st) {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidStatus, ErrChequeInvalidStatus.Error())
			}
			if _, ok := seen[st]; ok {
				continue
			}
			seen[st] = struct{}{}
			statuses = append(statuses, st)
		}
	}
	return statuses, nil
}

func parseChequeListFilter(c fiber.Ctx) (ChequeListFilter, pagination.Params, error) {
	filter := ChequeListFilter{}
	if rawDir := strings.TrimSpace(c.Query("direction")); rawDir != "" {
		dir := ChequeDirection(strings.ToLower(rawDir))
		if !ValidChequeDirection(dir) {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDirection, ErrChequeInvalidDirection.Error())
		}
		filter.Direction = &dir
	}
	statuses, err := parseChequeStatusesFilter(c)
	if err != nil {
		return ChequeListFilter{}, pagination.Params{}, err
	}
	filter.Statuses = statuses
	if len(statuses) == 1 {
		st := statuses[0]
		filter.Status = &st
	}
	if rawQ := strings.TrimSpace(c.Query("q")); rawQ != "" {
		if utf8.RuneCountInString(rawQ) > maxChequeSearchRunes {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, "q must be at most 200 characters")
		}
		filter.Search = &rawQ
	}
	rawSort := strings.TrimSpace(c.Query("sort"))
	sortKey, err := ParseChequeListSort(rawSort)
	if err != nil {
		return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, err.Error())
	}
	filter.Sort = sortKey
	filter.Ranked = filter.Search != nil && rawSort == ""

	if rawExcludeBlank := strings.TrimSpace(c.Query("exclude_blank")); rawExcludeBlank != "" {
		parsed, err := strconv.ParseBool(rawExcludeBlank)
		if err != nil {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "exclude_blank must be a boolean")
		}
		filter.ExcludeBlank = parsed
	}

	if rawBook := strings.TrimSpace(c.Query("cheque_book_id")); rawBook != "" {
		id, err := uuid.Parse(rawBook)
		if err != nil || id == uuid.Nil {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "cheque_book_id must be a UUID")
		}
		filter.ChequeBookID = &id
	}
	if rawAcc := strings.TrimSpace(c.Query("money_account_id")); rawAcc != "" {
		id, err := uuid.Parse(rawAcc)
		if err != nil || id == uuid.Nil {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "money_account_id must be a UUID")
		}
		filter.MoneyAccountID = &id
	}
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		id, err := uuid.Parse(rawSite)
		if err != nil || id == uuid.Nil {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id must be a UUID")
		}
		filter.SiteID = &id
	}
	if rawFrom := strings.TrimSpace(c.Query("due_from")); rawFrom != "" {
		from, err := time.Parse("2006-01-02", rawFrom)
		if err != nil {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_from must be YYYY-MM-DD")
		}
		u := from.UTC()
		filter.DueFrom = &u
	}
	if rawTo := strings.TrimSpace(c.Query("due_to")); rawTo != "" {
		to, err := time.Parse("2006-01-02", rawTo)
		if err != nil {
			return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_to must be YYYY-MM-DD")
		}
		u := to.UTC()
		filter.DueTo = &u
	}
	if filter.DueFrom != nil && filter.DueTo != nil && filter.DueTo.Before(*filter.DueFrom) {
		return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "due_to cannot be before due_from")
	}

	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return ChequeListFilter{}, pagination.Params{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter.PageSize = page.PageSize
	filter.Offset = page.Offset()
	return filter, page, nil
}

func (h Handler) listCheques(c fiber.Ctx) error {
	filter, page, err := parseChequeListFilter(c)
	if err != nil {
		return err
	}

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceChequesRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	if filter.Search != nil && h.Parties != nil {
		partyIDs, searchErr := h.Parties.SearchPartyIDs(c.Context(), *filter.Search)
		if searchErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to search cheque parties")
		}
		filter.MatchingPartyIDs = partyIDs
		filter.PartySearchResolved = true
	}

	total, err := h.Store.CountCheques(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count cheques")
	}
	items, err := h.Store.ListCheques(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list cheques")
	}
	return c.JSON(pagination.Result[Cheque]{
		Items:    h.populateChequesAllowedActions(c.Context(), items),
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    total,
	})
}

type chequeSummaryBucket struct {
	Key              string `json:"key"`
	Count            int    `json:"count"`
	AmountMinorUnits int64  `json:"amount_minor_units"`
}

func (h Handler) getChequeSummary(c fiber.Ctx) error {
	filter, _, err := parseChequeListFilter(c)
	if err != nil {
		return err
	}
	scope, err := siteScopeFor(c.Context(), identity.PermFinanceChequesRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope
	filter.PageSize = 5000
	filter.Offset = 0

	if filter.Search != nil && h.Parties != nil {
		partyIDs, searchErr := h.Parties.SearchPartyIDs(c.Context(), *filter.Search)
		if searchErr != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to search cheque parties")
		}
		filter.MatchingPartyIDs = partyIDs
		filter.PartySearchResolved = true
	}

	items, err := h.Store.ListCheques(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to summarize cheques")
	}

	var totalAmount int64
	byDir := make(map[string]*chequeSummaryBucket)
	byStatus := make(map[string]*chequeSummaryBucket)
	for _, ch := range items {
		totalAmount += ch.AmountMinorUnits
		dirKey := string(ch.Direction)
		if b, ok := byDir[dirKey]; ok {
			b.Count++
			b.AmountMinorUnits += ch.AmountMinorUnits
		} else {
			byDir[dirKey] = &chequeSummaryBucket{Key: dirKey, Count: 1, AmountMinorUnits: ch.AmountMinorUnits}
		}
		stKey := string(ch.Status)
		if b, ok := byStatus[stKey]; ok {
			b.Count++
			b.AmountMinorUnits += ch.AmountMinorUnits
		} else {
			byStatus[stKey] = &chequeSummaryBucket{Key: stKey, Count: 1, AmountMinorUnits: ch.AmountMinorUnits}
		}
	}

	dirRows := make([]chequeSummaryBucket, 0, len(byDir))
	for _, b := range byDir {
		dirRows = append(dirRows, *b)
	}
	statusRows := make([]chequeSummaryBucket, 0, len(byStatus))
	for _, b := range byStatus {
		statusRows = append(statusRows, *b)
	}

	return c.JSON(fiber.Map{
		"total_count":        len(items),
		"amount_minor_units": totalAmount,
		"by_direction":       dirRows,
		"by_status":          statusRows,
	})
}

func (h Handler) getCheque(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if err := requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesRead); err != nil {
		return err
	}
	return c.JSON(h.populateChequeAllowedActions(c.Context(), ch))
}

type parsedBounceOptions struct {
	bounceDate              *time.Time
	certificateAttachmentID *uuid.UUID
	followUpNote            *string
	followUpOn              *time.Time
	bankFeeMinorUnits       *int64
	bankFeeCategoryID       *uuid.UUID
	bankFeeMoneyAccountID   *uuid.UUID
}

func hasAnyBounceOption(
	bounceDate *string,
	certID *string,
	followUpNote *string,
	followUpOn *string,
	bankFeeMinor *int64,
	bankFeeCatID *string,
	bankFeeAccID *string,
) bool {
	return bounceDate != nil || certID != nil || followUpNote != nil || followUpOn != nil ||
		bankFeeMinor != nil || bankFeeCatID != nil || bankFeeAccID != nil
}

func parseOptionalCalendarDate(raw *string, field string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	parsed, err := parseChequeCalendarDate(*raw, field)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (h Handler) parseAndValidateBounceOptions(
	c fiber.Ctx,
	bounceDateRaw, certIDRaw, followUpNoteRaw, followUpOnRaw *string,
	bankFeeMinor *int64,
	bankFeeCatIDRaw, bankFeeAccIDRaw *string,
) (parsedBounceOptions, error) {
	var out parsedBounceOptions
	var err error
	out.bounceDate, err = parseOptionalCalendarDate(bounceDateRaw, "bounce_date")
	if err != nil {
		return out, err
	}
	out.certificateAttachmentID, err = parseOptionalBodyUUID(certIDRaw, "non_payment_certificate_attachment_id")
	if err != nil {
		return out, err
	}
	out.followUpNote, err = optionalText(followUpNoteRaw, "follow_up_note", maxChequeNoteRunes, apierr.InvalidBody)
	if err != nil {
		return out, err
	}
	out.followUpOn, err = parseOptionalCalendarDate(followUpOnRaw, "follow_up_on")
	if err != nil {
		return out, err
	}
	if bankFeeMinor != nil {
		if *bankFeeMinor <= 0 {
			return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "bank_fee_minor_units must be positive")
		}
		v := *bankFeeMinor
		out.bankFeeMinorUnits = &v
	}
	out.bankFeeCategoryID, err = parseOptionalBodyUUID(bankFeeCatIDRaw, "bank_fee_category_id")
	if err != nil {
		return out, err
	}
	out.bankFeeMoneyAccountID, err = parseOptionalBodyUUID(bankFeeAccIDRaw, "bank_fee_money_account_id")
	if err != nil {
		return out, err
	}
	if (out.bankFeeCategoryID != nil || out.bankFeeMoneyAccountID != nil) && out.bankFeeMinorUnits == nil {
		return out, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "bank_fee_minor_units is required when bank_fee_category_id or bank_fee_money_account_id is provided")
	}
	if out.bankFeeMoneyAccountID != nil {
		acc, accErr := h.Store.MoneyAccount(c.Context(), *out.bankFeeMoneyAccountID)
		if accErr != nil {
			return out, chequeStoreError(accErr, "unable to verify bank fee money account")
		}
		if !acc.IsActive {
			return out, apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
		}
		if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceChequesSettle); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (h Handler) transitionCheque(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	var req transitionChequeRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque transition body")
	}
	if err := checkExpectedVersion(req.ExpectedVersion); err != nil {
		return err
	}

	kind := ChequeEventKind(strings.ToLower(strings.TrimSpace(req.Kind)))
	if kind == ChequeEventReverseBounce {
		return apierr.New(fiber.StatusConflict, apierr.ChequeInvalidTransition, ErrChequeInvalidTransition.Error())
	}
	perm, ok := TransitionRequiredPermission(kind)
	if !ok {
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidTransitionKind, ErrChequeInvalidTransitionKind.Error())
	}
	if kind != ChequeEventBounce && hasAnyBounceOption(
		req.BounceDate, req.NonPaymentCertificateAttachmentID, req.FollowUpNote, req.FollowUpOn,
		req.BankFeeMinorUnits, req.BankFeeCategoryID, req.BankFeeMoneyAccountID,
	) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "bounce fields are only allowed on bounce transitions")
	}
	if kind != ChequeEventTransfer && req.SupplierPayment != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "supplier_payment is only allowed on transfer transitions")
	}

	occurredAt, err := parseChequeOccurredAt(req.OccurredAt)
	if err != nil {
		return err
	}
	sayadID, err := ValidateSayadID(req.SayadID)
	if err != nil {
		return chequeStoreError(err, "invalid sayad_id")
	}
	moneyAccountID, err := parseOptionalBodyUUID(req.MoneyAccountID, "money_account_id")
	if err != nil {
		return err
	}
	if moneyAccountID != nil && kind != ChequeEventDeposit {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "money_account_id is only allowed on deposit transitions")
	}
	partyID, err := parseOptionalBodyUUID(req.PartyID, "party_id")
	if err != nil {
		return err
	}

	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if err := requireSitePermission(c.Context(), ch.SiteID, perm); err != nil {
		return err
	}

	if moneyAccountID != nil {
		acc, accErr := h.Store.MoneyAccount(c.Context(), *moneyAccountID)
		if accErr != nil {
			return chequeStoreError(accErr, "unable to verify money account")
		}
		if !acc.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
		}
		if err := requireSitePermission(c.Context(), acc.SiteID, perm); err != nil {
			return err
		}
	}
	if err := h.validatePartyExists(c.Context(), partyID); err != nil {
		return err
	}

	var bounceOpts parsedBounceOptions
	if kind == ChequeEventBounce {
		bounceOpts, err = h.parseAndValidateBounceOptions(
			c,
			req.BounceDate, req.NonPaymentCertificateAttachmentID, req.FollowUpNote, req.FollowUpOn,
			req.BankFeeMinorUnits, req.BankFeeCategoryID, req.BankFeeMoneyAccountID,
		)
		if err != nil {
			return err
		}
	}

	var supplierPayment *ChequeTransferSupplierPaymentInput
	if kind == ChequeEventTransfer && req.SupplierPayment != nil {
		supplierPayment, err = h.parseTransferSupplierPayment(c, ch, req.SupplierPayment, &partyID, occurredAt)
		if err != nil {
			return respondAmountLimit(c, err)
		}
	}

	updated, err := h.Store.TransitionCheque(c.Context(), ChequeTransitionInput{
		ChequeID:                          id,
		Kind:                              kind,
		OccurredAt:                        occurredAt,
		BounceDate:                        bounceOpts.bounceDate,
		Reason:                            req.Reason,
		SayadID:                           sayadID,
		MoneyAccountID:                    moneyAccountID,
		PartyID:                           partyID,
		NonPaymentCertificateAttachmentID: bounceOpts.certificateAttachmentID,
		FollowUpNote:                      bounceOpts.followUpNote,
		FollowUpOn:                        bounceOpts.followUpOn,
		BankFeeMinorUnits:                 bounceOpts.bankFeeMinorUnits,
		BankFeeCategoryID:                 bounceOpts.bankFeeCategoryID,
		BankFeeMoneyAccountID:             bounceOpts.bankFeeMoneyAccountID,
		SupplierPayment:                   supplierPayment,
		ExpectedVersion:                   req.ExpectedVersion,
		ActorSubject:                      identity.Subject(c),
	})
	if err != nil {
		return chequeStoreError(err, "unable to transition cheque")
	}
	if updated.SupplierPayment != nil {
		populated := h.populateFinancePaymentAllowedActions(c.Context(), maskFinancePaymentForCaller(c.Context(), *updated.SupplierPayment))
		updated.SupplierPayment = &populated
	}
	return c.JSON(h.populateChequeAllowedActions(c.Context(), updated))
}

func (h Handler) parseTransferSupplierPayment(
	c fiber.Ctx,
	ch Cheque,
	req *chequeTransferSupplierPaymentRequest,
	partyIDPtr **uuid.UUID,
	occurredAt time.Time,
) (*ChequeTransferSupplierPaymentInput, error) {
	if err := requireSitePermission(c.Context(), ch.SiteID, identity.PermFinancePaymentsRecord); err != nil {
		return nil, err
	}

	spPartyID, err := h.parseAndValidateParty(c.Context(), req.CounterpartyPartyID, "invalid supplier_payment.counterparty_party_id")
	if err != nil {
		return nil, err
	}
	if *partyIDPtr != nil && spPartyID != nil && **partyIDPtr != *spPartyID {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrChequeTransferPartyMismatch.Error())
	}
	if spPartyID == nil {
		spPartyID = *partyIDPtr
	}
	if *partyIDPtr == nil {
		*partyIDPtr = spPartyID
	}

	detailID, err := parseOptionalBodyUUID(req.PaymentDetailID, "supplier_payment.payment_detail_id")
	if err != nil {
		return nil, err
	}
	if detailID != nil {
		if spPartyID == nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDetail, ErrPaymentDetailInvalid.Error())
		}
		if h.Parties != nil {
			belongs, checkErr := h.Parties.PartyPaymentDetailBelongsToParty(c.Context(), *spPartyID, *detailID)
			if checkErr != nil {
				return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify payment_detail_id")
			}
			if !belongs {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidDetail, ErrPaymentDetailInvalid.Error())
			}
		}
	}

	minorStr := strconv.FormatInt(ch.AmountMinorUnits, 10)
	enteredAmount, err := fromMinorUnits(minorStr)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "invalid cheque amount")
	}
	if req.Amount != nil && strings.TrimSpace(*req.Amount) != "" {
		entered := strings.TrimSpace(*req.Amount)
		parsedMinorStr, parseErr := toMinorUnits(entered)
		if parseErr != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, errPaymentAmount.Error())
		}
		parsedMinor, intErr := strconv.ParseInt(parsedMinorStr, 10, 64)
		if intErr != nil || parsedMinor != ch.AmountMinorUnits {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, ErrChequePaymentAmountMismatch.Error())
		}
		enteredAmount = entered
		minorStr = parsedMinorStr
	}

	if err := requireAmountLimit(c.Context(), ch.SiteID, identity.PermFinancePaymentsRecord, minorStr); err != nil {
		return nil, err
	}

	paidAt := occurredAt
	if req.PaidAt != nil && strings.TrimSpace(*req.PaidAt) != "" {
		paidAt, err = parsePaymentInstantStrict(*req.PaidAt)
		if err != nil {
			return nil, err
		}
	}

	ref := optionalTrim(derefString(req.Reference))
	if ref != nil && utf8.RuneCountInString(*ref) > 120 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidReference, errPaymentReference.Error())
	}
	note := optionalTrim(derefString(req.Note))
	if note != nil && utf8.RuneCountInString(*note) > 1000 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidNote, errPaymentNote.Error())
	}
	idemKey := strings.TrimSpace(derefString(req.IdempotencyKey))
	if idemKey == "" {
		idemKey = strings.TrimSpace(c.Get("Idempotency-Key"))
	}
	if utf8.RuneCountInString(idemKey) > 64 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidIdempotencyKey, errPaymentIdempotencyKey.Error())
	}

	allocs, err := parseAllocationItems(req.Allocations)
	if err != nil {
		return nil, err
	}
	if err := h.requireAllocationEntryRecordPermissions(c, allocs); err != nil {
		return nil, err
	}

	allocJSON, err := canonicalJSON(allocs)
	if err != nil {
		return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to encode allocations")
	}
	reqHash := financePaymentRequestHashWithCheque(
		EntryTypeOut, "", minorStr, PaymentMethodCheque,
		derefUUIDString(spPartyID), derefUUIDString(detailID), allocJSON, ch.ID,
	)

	return &ChequeTransferSupplierPaymentInput{
		CounterpartyPartyID: spPartyID,
		PaymentDetailID:     detailID,
		EnteredAmount:       enteredAmount,
		AmountMinorUnits:    minorStr,
		PaidAt:              paidAt,
		Reference:           ref,
		Note:                note,
		IdempotencyKey:      idemKey,
		RequestHash:         reqHash,
		Allocations:         allocs,
	}, nil
}

func (h Handler) reverseBounceCheque(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	var req reverseBounceChequeRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque reverse-bounce body")
	}
	if err := checkExpectedVersion(req.ExpectedVersion); err != nil {
		return err
	}
	occurredAt, err := parseChequeOccurredAt(req.OccurredAt)
	if err != nil {
		return err
	}

	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if err := requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesSettle); err != nil {
		return err
	}
	isOwner := identity.IsOrganizationOwner(c)
	if !isOwner {
		return chequeStoreError(ErrChequeOwnerRequired, "owner required")
	}

	bounceOpts, err := h.parseAndValidateBounceOptions(
		c,
		req.BounceDate, req.NonPaymentCertificateAttachmentID, req.FollowUpNote, req.FollowUpOn,
		req.BankFeeMinorUnits, req.BankFeeCategoryID, req.BankFeeMoneyAccountID,
	)
	if err != nil {
		return err
	}

	updated, err := h.Store.ReverseBounceCheque(c.Context(), ChequeReverseBounceInput{
		ChequeID:                          id,
		IsOwner:                           isOwner,
		OccurredAt:                        occurredAt,
		BounceDate:                        bounceOpts.bounceDate,
		Reason:                            req.Reason,
		NonPaymentCertificateAttachmentID: bounceOpts.certificateAttachmentID,
		FollowUpNote:                      bounceOpts.followUpNote,
		FollowUpOn:                        bounceOpts.followUpOn,
		BankFeeMinorUnits:                 bounceOpts.bankFeeMinorUnits,
		BankFeeCategoryID:                 bounceOpts.bankFeeCategoryID,
		BankFeeMoneyAccountID:             bounceOpts.bankFeeMoneyAccountID,
		ExpectedVersion:                   req.ExpectedVersion,
		ActorSubject:                      identity.Subject(c),
	})
	if err != nil {
		return chequeStoreError(err, "unable to reverse cleared cheque")
	}
	return c.JSON(h.populateChequeAllowedActions(c.Context(), updated))
}

func (h Handler) updateChequeFollowUp(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	var req updateChequeFollowUpRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque follow-up body")
	}
	if err := checkExpectedVersion(req.ExpectedVersion); err != nil {
		return err
	}

	in := ChequeFollowUpInput{
		ChequeID:        id,
		ExpectedVersion: req.ExpectedVersion,
		ActorSubject:    identity.Subject(c),
	}
	if len(req.FollowUpNote) > 0 {
		in.SetFollowUpNote = true
		val, err := optionalJSONString(req.FollowUpNote)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "follow_up_note must be a string or null")
		}
		trimmed, err := optionalText(&val, "follow_up_note", maxChequeNoteRunes, apierr.InvalidBody)
		if err != nil {
			return err
		}
		in.FollowUpNote = trimmed
	}
	if len(req.FollowUpOn) > 0 {
		in.SetFollowUpOn = true
		val, err := optionalJSONString(req.FollowUpOn)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "follow_up_on must be YYYY-MM-DD or null")
		}
		parsed, err := parseOptionalCalendarDate(&val, "follow_up_on")
		if err != nil {
			return err
		}
		in.FollowUpOn = parsed
	}
	if len(req.NonPaymentCertificateAttachmentID) > 0 {
		in.SetCertificateAttachmentID = true
		val, err := optionalJSONString(req.NonPaymentCertificateAttachmentID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "non_payment_certificate_attachment_id must be a UUID or null")
		}
		parsed, err := parseOptionalBodyUUID(&val, "non_payment_certificate_attachment_id")
		if err != nil {
			return err
		}
		in.CertificateAttachmentID = parsed
	}

	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if !hasSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesSettle) &&
		!hasSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesWrite) {
		return requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesSettle)
	}

	updated, err := h.Store.UpdateChequeFollowUp(c.Context(), in)
	if err != nil {
		return chequeStoreError(err, "unable to update cheque follow-up")
	}
	return c.JSON(h.populateChequeAllowedActions(c.Context(), updated))
}

func (h Handler) updateChequeDraft(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	var req updateChequeDraftRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque update body")
	}
	if err := checkExpectedVersion(req.ExpectedVersion); err != nil {
		return err
	}

	in := ChequeDraftUpdateInput{
		ChequeID:        id,
		ExpectedVersion: req.ExpectedVersion,
		ActorSubject:    identity.Subject(c),
	}
	if req.AmountMinorUnits != nil {
		if *req.AmountMinorUnits < 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidAmount, "amount_minor_units must be >= 0")
		}
		in.SetAmount = true
		in.AmountMinorUnits = *req.AmountMinorUnits
	}
	if req.IssueDate != nil {
		parsed, err := parseChequeCalendarDate(*req.IssueDate, "issue_date")
		if err != nil {
			return err
		}
		in.SetIssueDate = true
		in.IssueDate = parsed
	}
	if req.DueDate != nil {
		parsed, err := parseChequeCalendarDate(*req.DueDate, "due_date")
		if err != nil {
			return err
		}
		in.SetDueDate = true
		in.DueDate = parsed
	}
	if len(req.PayeePartyID) > 0 {
		in.SetPayeePartyID = true
		val, err := optionalJSONString(req.PayeePartyID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "payee_party_id must be a UUID or null")
		}
		parsed, err := parseOptionalBodyUUID(&val, "payee_party_id")
		if err != nil {
			return err
		}
		if err := h.validatePartyExists(c.Context(), parsed); err != nil {
			return err
		}
		in.PayeePartyID = parsed
	}
	if len(req.SayadID) > 0 {
		in.SetSayadID = true
		val, err := optionalJSONString(req.SayadID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "sayad_id must be a 16-digit string or null")
		}
		if strings.TrimSpace(val) != "" {
			normalized, err := ValidateSayadID(&val)
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidSayadID, err.Error())
			}
			in.SayadID = normalized
		}
	}
	if len(req.Branch) > 0 {
		in.SetBranch = true
		val, err := optionalJSONString(req.Branch)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "branch must be a string or null")
		}
		trimmed, err := optionalText(&val, "branch", maxChequeBranchRunes, apierr.InvalidBody)
		if err != nil {
			return err
		}
		in.Branch = trimmed
	}
	if len(req.Note) > 0 {
		in.SetNote = true
		val, err := optionalJSONString(req.Note)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "note must be a string or null")
		}
		trimmed, err := optionalText(&val, "note", maxChequeNoteRunes, apierr.InvalidBody)
		if err != nil {
			return err
		}
		in.Note = trimmed
	}

	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if err := requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesWrite); err != nil {
		return err
	}

	updated, err := h.Store.UpdateChequeDraft(c.Context(), in)
	if err != nil {
		return chequeStoreError(err, "unable to update cheque")
	}
	return c.JSON(h.populateChequeAllowedActions(c.Context(), updated))
}

func (h Handler) listChequeEvents(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque ID")
	}
	ch, err := h.Store.GetCheque(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque")
	}
	if ch.Purpose != ChequePurposePayment {
		return chequeStoreError(ErrChequeNotFound, "cheque not found")
	}
	if err := requireSitePermission(c.Context(), ch.SiteID, identity.PermFinanceChequesRead); err != nil {
		return err
	}
	items, err := h.Store.ListChequeEvents(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque events")
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) getChequeCalendar(c fiber.Ctx) error {
	var (
		moneyAccountID    *uuid.UUID
		moneyAccountIDStr *string
	)
	if rawAcc := strings.TrimSpace(c.Query("money_account_id")); rawAcc != "" {
		parsed, err := uuid.Parse(rawAcc)
		if err != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "money_account_id must be a UUID")
		}
		s := parsed.String()
		moneyAccountID = &parsed
		moneyAccountIDStr = &s
	}

	var (
		siteID    *uuid.UUID
		siteIDStr *string
	)
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		parsed, err := uuid.Parse(rawSite)
		if err != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id must be a UUID")
		}
		s := parsed.String()
		siteID = &parsed
		siteIDStr = &s
	}

	todayStr := todayTehran(time.Now())
	fromDay, err := parseCalendarDateString(todayStr)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to compute Tehran calendar date")
	}
	if rawFrom := strings.TrimSpace(c.Query("from")); rawFrom != "" {
		parsed, err := parseChequeCalendarDate(rawFrom, "from")
		if err != nil {
			return err
		}
		fromDay = parsed
	}

	toDay := fromDay.AddDate(0, 0, defaultChequeCalendarDays)
	if rawTo := strings.TrimSpace(c.Query("to")); rawTo != "" {
		parsed, err := parseChequeCalendarDate(rawTo, "to")
		if err != nil {
			return err
		}
		toDay = parsed
	}
	if toDay.Before(fromDay) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "to cannot be before from")
	}
	if int(toDay.Sub(fromDay).Hours()/24)+1 > maxChequeCalendarDays {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "calendar range cannot exceed 366 days")
	}

	if moneyAccountID != nil {
		acc, accErr := h.Store.MoneyAccount(c.Context(), *moneyAccountID)
		if accErr != nil {
			return chequeStoreError(accErr, "unable to load money account")
		}
		if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceChequesRead); err != nil {
			return err
		}
		if siteIDStr != nil && (acc.SiteID == nil || *acc.SiteID != *siteIDStr) {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id does not match money_account_id")
		}
	} else if siteID != nil {
		if err := requireSitePermission(c.Context(), siteIDStr, identity.PermFinanceChequesRead); err != nil {
			return err
		}
		if err := h.validateSiteExists(c.Context(), siteID); err != nil {
			return err
		}
	}

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceChequesRead)
	if err != nil {
		return err
	}

	data, err := h.Store.ListChequesForCalendar(c.Context(), ChequeCalendarFilter{
		MoneyAccountID: moneyAccountID,
		SiteID:         siteID,
		From:           fromDay,
		To:             toDay,
		SiteScope:      scope,
	})
	if err != nil {
		return chequeStoreError(err, "unable to load cheque calendar")
	}

	return c.JSON(BuildChequeCalendar(ChequeCalendarBuildInput{
		From:                     fromDay,
		To:                       toDay,
		Currency:                 data.Currency,
		MoneyAccountID:           moneyAccountIDStr,
		SiteID:                   siteIDStr,
		CurrentBalanceMinorUnits: data.CurrentBalanceMinorUnits,
		PriorDeliveredIssued:     data.PriorDeliveredIssued,
		Cheques:                  data.Cheques,
	}))
}

func (h Handler) getChequeReminders(c fiber.Ctx) error {
	var (
		siteID    *uuid.UUID
		siteIDStr *string
	)
	if rawSite := strings.TrimSpace(c.Query("site_id")); rawSite != "" {
		parsed, err := uuid.Parse(rawSite)
		if err != nil || parsed == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id must be a UUID")
		}
		s := parsed.String()
		siteID = &parsed
		siteIDStr = &s
		if err := requireSitePermission(c.Context(), siteIDStr, identity.PermFinanceChequesRead); err != nil {
			return err
		}
		if err := h.validateSiteExists(c.Context(), siteID); err != nil {
			return err
		}
	}

	chequeScope, err := siteScopeFor(c.Context(), identity.PermFinanceChequesRead)
	if err != nil {
		return err
	}

	today := todayTehran(time.Now())
	windowEnd, err := addCalendarDaysString(today, chequeReminderWindowDays)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to compute Tehran reminder window")
	}

	data, err := h.Store.ListChequeReminderCandidates(c.Context(), ChequeRemindersFilter{
		SiteID:             siteID,
		SiteScope:          chequeScope,
		TodayTehran:        today,
		DueWindowEndTehran: windowEnd,
	})
	if err != nil {
		return chequeStoreError(err, "unable to load cheque reminders")
	}

	shortBalance := BuildShortBalanceReminders(data.ShortBalanceCandidates, data.AccountBalances, data.AccountCurrencies, windowEnd)
	receivedToday := data.ReceivedDueTodayUndeposited
	if receivedToday == nil {
		receivedToday = []Cheque{}
	}
	unregistered := data.DeliveredUnregisteredSayad
	if unregistered == nil {
		unregistered = []Cheque{}
	}

	guarIncluded := true
	var (
		guarOmittedReason *string
		overdueGuarantees *[]Guarantee
	)
	guarScope, err := siteScopeFor(c.Context(), identity.PermFinanceGuaranteesManage)
	if err != nil {
		return err
	}
	if guarScope.Restrict {
		if siteID != nil {
			guarIncluded = slices.Contains(guarScope.SiteIDs, *siteID)
		} else {
			guarIncluded = len(guarScope.SiteIDs) > 0
		}
	}
	if !guarIncluded {
		reason := guaranteesPermissionNotice
		guarOmittedReason = &reason
	} else {
		overdueTrue := true
		guarList, err := h.Store.ListGuarantees(c.Context(), GuaranteeListFilter{
			Overdue:   &overdueTrue,
			SiteID:    siteID,
			SiteScope: guarScope,
		})
		if err != nil {
			return guaranteeStoreError(err, "unable to load guarantee reminders")
		}
		if guarList == nil {
			guarList = []Guarantee{}
		}
		overdueGuarantees = &guarList
	}

	return c.JSON(ChequeReminders{
		AsOfTehran:                  today,
		DueWindowEndTehran:          windowEnd,
		IssuedDueShortBalance:       shortBalance,
		ReceivedDueTodayUndeposited: receivedToday,
		DeliveredUnregisteredSayad:  unregistered,
		GuaranteesIncluded:          guarIncluded,
		GuaranteesOmittedReason:     guarOmittedReason,
		OverdueGuarantees:           overdueGuarantees,
	})
}
