package expenses

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

type createGuaranteeRequest struct {
	Direction        string         `json:"direction"`
	PartyID          string         `json:"party_id"`
	Reason           string         `json:"reason"`
	ExpectedReturnOn string         `json:"expected_return_on"`
	SayadID          *string        `json:"sayad_id"`
	Serial           string         `json:"serial"`
	BankCode         string         `json:"bank_code"`
	Branch           *string        `json:"branch"`
	ChequeBookID     *string        `json:"cheque_book_id"`
	MoneyAccountID   *string        `json:"money_account_id"`
	SiteID           *string        `json:"site_id"`
	AmountMinorUnits int64          `json:"amount_minor_units"`
	Currency         *string        `json:"currency"`
	IssueDate        *string        `json:"issue_date"`
	DueDate          *string        `json:"due_date"`
	OccurredAt       *string        `json:"occurred_at"`
	Note             *string        `json:"note"`
	Extras           map[string]any `json:"extras"`
}

type transitionGuaranteeRequest struct {
	Kind            string  `json:"kind"`
	OccurredAt      *string `json:"occurred_at"`
	Reason          *string `json:"reason"`
	MoneyAccountID  *string `json:"money_account_id"`
	CategoryID      *string `json:"category_id"`
	ExpectedVersion *int    `json:"expected_version"`
}

func guaranteeStoreError(err error, fallback string) error {
	switch {
	case errors.Is(err, ErrGuaranteeNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.GuaranteeNotFound, err.Error())
	case errors.Is(err, ErrGuaranteeInvalidReason):
		return apierr.New(fiber.StatusBadRequest, apierr.GuaranteeInvalidReason, err.Error())
	case errors.Is(err, ErrGuaranteeInvalidStatus):
		return apierr.New(fiber.StatusBadRequest, apierr.GuaranteeInvalidStatus, err.Error())
	case errors.Is(err, ErrGuaranteePartyRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, err.Error())
	case errors.Is(err, ErrGuaranteeSiteMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	case errors.Is(err, ErrGuaranteeAccountRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentAccountRequired, err.Error())
	default:
		return chequeStoreError(err, fallback)
	}
}

func (h Handler) createGuarantee(c fiber.Ctx) error {
	var req createGuaranteeRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid guarantee body")
	}

	direction := ChequeDirection(strings.ToLower(strings.TrimSpace(req.Direction)))
	if !ValidChequeDirection(direction) {
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDirection, ErrChequeInvalidDirection.Error())
	}

	partyID, err := uuid.Parse(strings.TrimSpace(req.PartyID))
	if err != nil || partyID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "party_id must be a valid UUID")
	}

	reason := GuaranteeReason(strings.ToLower(strings.TrimSpace(req.Reason)))
	if !ValidGuaranteeReason(reason) {
		return apierr.New(fiber.StatusBadRequest, apierr.GuaranteeInvalidReason, ErrGuaranteeInvalidReason.Error())
	}

	expectedReturnOn, err := parseChequeCalendarDate(req.ExpectedReturnOn, "expected_return_on")
	if err != nil {
		return err
	}

	sayadID, err := ValidateSayadID(req.SayadID)
	if err != nil {
		return guaranteeStoreError(err, "invalid sayad_id")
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

	occurredAt, err := parseChequeOccurredAt(req.OccurredAt)
	if err != nil {
		return err
	}

	issueDate, err := parseChequeCalendarDate(todayTehran(occurredAt), "issue_date")
	if err != nil {
		return err
	}
	if req.IssueDate != nil && strings.TrimSpace(*req.IssueDate) != "" {
		issueDate, err = parseChequeCalendarDate(*req.IssueDate, "issue_date")
		if err != nil {
			return err
		}
	}

	dueDate := expectedReturnOn
	if dueDate.Before(issueDate) {
		dueDate = issueDate
	}
	if req.DueDate != nil && strings.TrimSpace(*req.DueDate) != "" {
		dueDate, err = parseChequeCalendarDate(*req.DueDate, "due_date")
		if err != nil {
			return err
		}
	}
	if err := ValidateChequeDates(issueDate, dueDate); err != nil {
		return guaranteeStoreError(err, "invalid guarantee dates")
	}

	chequeBookID, err := parseOptionalBodyUUID(req.ChequeBookID, "cheque_book_id")
	if err != nil {
		return err
	}
	moneyAccountID, err := parseOptionalBodyUUID(req.MoneyAccountID, "money_account_id")
	if err != nil {
		return err
	}
	siteID, err := parseOptionalBodyUUID(req.SiteID, "site_id")
	if err != nil {
		return err
	}

	var effectiveSiteID *string
	if siteID != nil {
		s := siteID.String()
		effectiveSiteID = &s
	}

	if chequeBookID != nil {
		if direction != ChequeDirectionIssued {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrChequeBookDirectionMustBeIssued.Error())
		}
		book, bookErr := h.Store.GetChequeBook(c.Context(), *chequeBookID)
		if bookErr != nil {
			return guaranteeStoreError(bookErr, "unable to verify cheque book")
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
		if book.SiteID != nil {
			if effectiveSiteID != nil && *effectiveSiteID != *book.SiteID {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrGuaranteeSiteMismatch.Error())
			}
			if effectiveSiteID == nil {
				effectiveSiteID = book.SiteID
			}
		}
	}
	if moneyAccountID != nil {
		acc, accErr := h.Store.MoneyAccount(c.Context(), *moneyAccountID)
		if accErr != nil {
			return guaranteeStoreError(accErr, "unable to verify money account")
		}
		if !acc.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
		}
		if acc.SiteID != nil {
			if effectiveSiteID != nil && *effectiveSiteID != *acc.SiteID {
				return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrGuaranteeSiteMismatch.Error())
			}
			if effectiveSiteID == nil {
				effectiveSiteID = acc.SiteID
			}
		}
	}

	if err := requireSitePermission(c.Context(), effectiveSiteID, identity.PermFinanceGuaranteesManage); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}
	if err := h.validatePartyExists(c.Context(), &partyID); err != nil {
		return err
	}

	created, err := h.Store.CreateGuarantee(c.Context(), GuaranteeCreateInput{
		ID:               uuid.New(),
		Direction:        direction,
		PartyID:          partyID,
		Reason:           reason,
		ExpectedReturnOn: expectedReturnOn,
		SayadID:          sayadID,
		Serial:           serial,
		BankCode:         bankCode,
		Branch:           branch,
		ChequeBookID:     chequeBookID,
		MoneyAccountID:   moneyAccountID,
		SiteID:           siteID,
		AmountMinorUnits: req.AmountMinorUnits,
		Currency:         currency,
		IssueDate:        issueDate,
		DueDate:          dueDate,
		OccurredAt:       occurredAt,
		Note:             note,
		Extras:           req.Extras,
		ActorSubject:     identity.Subject(c),
	})
	if err != nil {
		return guaranteeStoreError(err, "unable to create guarantee")
	}
	return c.Status(fiber.StatusCreated).JSON(h.populateGuaranteeAllowedActions(c.Context(), created))
}

func (h Handler) listGuarantees(c fiber.Ctx) error {
	filter := GuaranteeListFilter{}
	if rawParty := strings.TrimSpace(c.Query("party_id")); rawParty != "" {
		id, err := uuid.Parse(rawParty)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "party_id must be a UUID")
		}
		filter.PartyID = &id
	}
	if rawReason := strings.TrimSpace(c.Query("reason")); rawReason != "" {
		reason := GuaranteeReason(strings.ToLower(rawReason))
		if !ValidGuaranteeReason(reason) {
			return apierr.New(fiber.StatusBadRequest, apierr.GuaranteeInvalidReason, ErrGuaranteeInvalidReason.Error())
		}
		filter.Reason = &reason
	}
	if rawOverdue := strings.TrimSpace(c.Query("overdue")); rawOverdue != "" {
		switch strings.ToLower(rawOverdue) {
		case "true":
			v := true
			filter.Overdue = &v
		case "false":
			v := false
			filter.Overdue = &v
		default:
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "overdue must be true or false")
		}
	}
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		st := ChequeStatus(strings.ToLower(rawStatus))
		if !ValidGuaranteeStatus(st) {
			return apierr.New(fiber.StatusBadRequest, apierr.GuaranteeInvalidStatus, ErrGuaranteeInvalidStatus.Error())
		}
		filter.Status = &st
	}
	if rawDir := strings.TrimSpace(c.Query("direction")); rawDir != "" {
		dir := ChequeDirection(strings.ToLower(rawDir))
		if !ValidChequeDirection(dir) {
			return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidDirection, ErrChequeInvalidDirection.Error())
		}
		filter.Direction = &dir
	}

	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter.PageSize = page.PageSize
	filter.Offset = page.Offset()

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceGuaranteesManage)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	total, err := h.Store.CountGuarantees(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count guarantees")
	}
	items, err := h.Store.ListGuarantees(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list guarantees")
	}
	return c.JSON(pagination.Result[Guarantee]{
		Items:    h.populateGuaranteesAllowedActions(c.Context(), items),
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    total,
	})
}

func (h Handler) getGuarantee(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid guarantee ID")
	}
	g, err := h.Store.GetGuarantee(c.Context(), id)
	if err != nil {
		return guaranteeStoreError(err, "unable to load guarantee")
	}
	if err := requireSitePermission(c.Context(), g.SiteID, identity.PermFinanceGuaranteesManage); err != nil {
		return err
	}
	return c.JSON(h.populateGuaranteeAllowedActions(c.Context(), g))
}

func (h Handler) transitionGuarantee(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid guarantee ID")
	}
	var req transitionGuaranteeRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid guarantee transition body")
	}
	if err := checkExpectedVersion(req.ExpectedVersion); err != nil {
		return err
	}

	kind := ChequeEventKind(strings.ToLower(strings.TrimSpace(req.Kind)))
	if !isKnownChequeEventKind(kind) {
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeInvalidTransitionKind, ErrChequeInvalidTransitionKind.Error())
	}

	occurredAt, err := parseChequeOccurredAt(req.OccurredAt)
	if err != nil {
		return err
	}
	moneyAccountID, err := parseOptionalBodyUUID(req.MoneyAccountID, "money_account_id")
	if err != nil {
		return err
	}
	categoryID, err := parseOptionalBodyUUID(req.CategoryID, "category_id")
	if err != nil {
		return err
	}
	if kind != ChequeEventEnforce && (moneyAccountID != nil || categoryID != nil) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "money_account_id and category_id are only allowed on enforce transitions")
	}

	g, err := h.Store.GetGuarantee(c.Context(), id)
	if err != nil {
		return guaranteeStoreError(err, "unable to load guarantee")
	}
	if err := requireSitePermission(c.Context(), g.SiteID, identity.PermFinanceGuaranteesManage); err != nil {
		return err
	}
	if moneyAccountID != nil {
		acc, accErr := h.Store.MoneyAccount(c.Context(), *moneyAccountID)
		if accErr != nil {
			return guaranteeStoreError(accErr, "unable to verify money account")
		}
		if !acc.IsActive {
			return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
		}
		if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceGuaranteesManage); err != nil {
			return err
		}
		if g.SiteID != nil && acc.SiteID != nil && *g.SiteID != *acc.SiteID {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrGuaranteeSiteMismatch.Error())
		}
	}

	updated, err := h.Store.TransitionGuarantee(c.Context(), GuaranteeTransitionInput{
		GuaranteeID:     id,
		Kind:            kind,
		OccurredAt:      occurredAt,
		Reason:          req.Reason,
		MoneyAccountID:  moneyAccountID,
		CategoryID:      categoryID,
		ExpectedVersion: req.ExpectedVersion,
		ActorSubject:    identity.Subject(c),
	})
	if err != nil {
		return guaranteeStoreError(err, "unable to transition guarantee")
	}
	return c.JSON(h.populateGuaranteeAllowedActions(c.Context(), updated))
}
