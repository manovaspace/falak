package expenses

import (
	"errors"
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
	Note             *string        `json:"note"`
	Extras           map[string]any `json:"extras"`
}

type transitionChequeRequest struct {
	Kind            string  `json:"kind"`
	OccurredAt      *string `json:"occurred_at"`
	Reason          *string `json:"reason"`
	SayadID         *string `json:"sayad_id"`
	MoneyAccountID  *string `json:"money_account_id"`
	PartyID         *string `json:"party_id"`
	ExpectedVersion *int    `json:"expected_version"`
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
	case errors.Is(err, ErrChequeBookNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ChequeBookNotFound, err.Error())
	case errors.Is(err, ErrChequeBookClosed):
		return apierr.New(fiber.StatusConflict, apierr.ChequeBookClosed, err.Error())
	case errors.Is(err, ErrChequeBookDirectionMustBeIssued),
		errors.Is(err, ErrChequeBookAccountMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	case errors.Is(err, ErrMoneyAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.MoneyAccountNotFound, err.Error())
	case errors.Is(err, ErrMoneyAccountInactive):
		return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, err.Error())
	case errors.Is(err, ErrMoneyAccountInvalidCurrency):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidCurrency, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, fallback)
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
	if err := requireSitePermission(c, accountSiteID, identity.PermFinanceChequesWrite); err != nil {
		return err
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
		Note:             note,
		Extras:           req.Extras,
		ActorSubject:     identity.Subject(c),
	})
	if err != nil {
		return chequeStoreError(err, "unable to create cheque")
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) listCheques(c fiber.Ctx) error {
	filter := ChequeListFilter{}
	if rawDir := strings.TrimSpace(c.Query("direction")); rawDir != "" {
		dir := ChequeDirection(strings.ToLower(rawDir))
		if !ValidChequeDirection(dir) {
			return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDirection, ErrChequeInvalidDirection.Error())
		}
		filter.Direction = &dir
	}
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		st := ChequeStatus(strings.ToLower(rawStatus))
		if !ValidChequeStatus(st) {
			return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidStatus, ErrChequeInvalidStatus.Error())
		}
		filter.Status = &st
	}
	if rawBook := strings.TrimSpace(c.Query("cheque_book_id")); rawBook != "" {
		id, err := uuid.Parse(rawBook)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "cheque_book_id must be a UUID")
		}
		filter.ChequeBookID = &id
	}
	if rawAcc := strings.TrimSpace(c.Query("money_account_id")); rawAcc != "" {
		id, err := uuid.Parse(rawAcc)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "money_account_id must be a UUID")
		}
		filter.MoneyAccountID = &id
	}
	if rawFrom := strings.TrimSpace(c.Query("due_from")); rawFrom != "" {
		from, err := time.Parse("2006-01-02", rawFrom)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_from must be YYYY-MM-DD")
		}
		u := from.UTC()
		filter.DueFrom = &u
	}
	if rawTo := strings.TrimSpace(c.Query("due_to")); rawTo != "" {
		to, err := time.Parse("2006-01-02", rawTo)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "due_to must be YYYY-MM-DD")
		}
		u := to.UTC()
		filter.DueTo = &u
	}
	if filter.DueFrom != nil && filter.DueTo != nil && filter.DueTo.Before(*filter.DueFrom) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidDateRange, "due_to cannot be before due_from")
	}

	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter.PageSize = page.PageSize
	filter.Offset = page.Offset()

	scope, err := siteScopeFor(c, identity.PermFinanceChequesRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	total, err := h.Store.CountCheques(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count cheques")
	}
	items, err := h.Store.ListCheques(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list cheques")
	}
	return c.JSON(pagination.Result[Cheque]{
		Items:    items,
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    total,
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
	if err := requireSitePermission(c, ch.SiteID, identity.PermFinanceChequesRead); err != nil {
		return err
	}
	return c.JSON(ch)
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
	if err := requireSitePermission(c, ch.SiteID, perm); err != nil {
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
		if err := requireSitePermission(c, acc.SiteID, perm); err != nil {
			return err
		}
	}
	if err := h.validatePartyExists(c.Context(), partyID); err != nil {
		return err
	}

	updated, err := h.Store.TransitionCheque(c.Context(), ChequeTransitionInput{
		ChequeID:        id,
		Kind:            kind,
		OccurredAt:      occurredAt,
		Reason:          req.Reason,
		SayadID:         sayadID,
		MoneyAccountID:  moneyAccountID,
		PartyID:         partyID,
		ExpectedVersion: req.ExpectedVersion,
		ActorSubject:    identity.Subject(c),
	})
	if err != nil {
		return chequeStoreError(err, "unable to transition cheque")
	}
	return c.JSON(updated)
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
	if err := requireSitePermission(c, ch.SiteID, identity.PermFinanceChequesRead); err != nil {
		return err
	}
	items, err := h.Store.ListChequeEvents(c.Context(), id)
	if err != nil {
		return chequeStoreError(err, "unable to load cheque events")
	}
	return c.JSON(fiber.Map{"items": items})
}
