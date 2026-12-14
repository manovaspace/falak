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

type createChequeBookRequest struct {
	MoneyAccountID string  `json:"money_account_id"`
	BankCode       *string `json:"bank_code"`
	Series         string  `json:"series"`
	FirstSerial    int64   `json:"first_serial"`
	LeafCount      int     `json:"leaf_count"`
	ReceivedOn     *string `json:"received_on"`
	Branch         *string `json:"branch"`
	Note           *string `json:"note"`
}

type closeChequeBookRequest struct {
	ExpectedVersion *int    `json:"expected_version"`
	Reason          *string `json:"reason"`
	Note            *string `json:"note"`
}

func chequeBookStoreError(err error, fallback string) error {
	switch {
	case errors.Is(err, ErrChequeBookNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ChequeBookNotFound, err.Error())
	case errors.Is(err, ErrChequeBookSerialOverlap):
		return apierr.New(fiber.StatusConflict, apierr.ChequeBookSerialOverlap, err.Error())
	case errors.Is(err, ErrChequeBookClosed):
		return apierr.New(fiber.StatusConflict, apierr.ChequeBookClosed, err.Error())
	case errors.Is(err, ErrChequeBookInvalidTransition):
		return apierr.New(fiber.StatusConflict, apierr.ChequeBookInvalidTransition, err.Error())
	case errors.Is(err, ErrChequeBookVersionConflict):
		return apierr.New(fiber.StatusConflict, apierr.VersionConflict, err.Error())
	case errors.Is(err, ErrChequeBookInvalidStatus):
		return apierr.New(fiber.StatusBadRequest, apierr.ChequeBookInvalidStatus, err.Error())
	case errors.Is(err, ErrChequeBookInvalidFirstSerial),
		errors.Is(err, ErrChequeBookInvalidLeafCount),
		errors.Is(err, ErrChequeBookSerialOverflow),
		errors.Is(err, ErrChequeBookBankCodeRequired),
		errors.Is(err, ErrChequeBookDirectionMustBeIssued),
		errors.Is(err, ErrChequeBookAccountMismatch):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	case errors.Is(err, ErrMoneyAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.MoneyAccountNotFound, err.Error())
	case errors.Is(err, ErrMoneyAccountInactive):
		return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, fallback)
	}
}

func (h Handler) createChequeBook(c fiber.Ctx) error {
	var req createChequeBookRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque book body")
	}

	moneyAccountID, err := uuid.Parse(strings.TrimSpace(req.MoneyAccountID))
	if err != nil || moneyAccountID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid money_account_id")
	}

	series := strings.TrimSpace(req.Series)
	if series == "" || utf8.RuneCountInString(series) > maxChequeSeriesRunes {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "series must be between 1 and 64 characters")
	}

	if _, _, err := ChequeBookSerials(req.FirstSerial, req.LeafCount); err != nil {
		return chequeBookStoreError(err, "invalid serial range")
	}

	receivedOn := time.Now().UTC()
	if req.ReceivedOn != nil && strings.TrimSpace(*req.ReceivedOn) != "" {
		parsed, err := parseChequeCalendarDate(*req.ReceivedOn, "received_on")
		if err != nil {
			return err
		}
		receivedOn = parsed
	}

	bankCode, err := optionalText(req.BankCode, "bank_code", maxChequeBankRunes, apierr.InvalidBody)
	if err != nil {
		return err
	}
	branch, err := optionalText(req.Branch, "branch", maxChequeBranchRunes, apierr.InvalidBody)
	if err != nil {
		return err
	}
	note, err := optionalText(req.Note, "note", maxChequeNoteRunes, apierr.InvalidBody)
	if err != nil {
		return err
	}

	acc, err := h.Store.MoneyAccount(c.Context(), moneyAccountID)
	if err != nil {
		return chequeBookStoreError(err, "unable to verify money account")
	}
	if !acc.IsActive {
		return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
	}
	if err := requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceChequeBooksManage); err != nil {
		return err
	}

	resolvedBankCode := ""
	if bankCode != nil {
		resolvedBankCode = *bankCode
	} else if acc.BankCode != nil && strings.TrimSpace(*acc.BankCode) != "" {
		resolvedBankCode = strings.TrimSpace(*acc.BankCode)
	}
	if resolvedBankCode == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, ErrChequeBookBankCodeRequired.Error())
	}

	created, err := h.Store.CreateChequeBook(c.Context(), ChequeBookCreateInput{
		ID:             uuid.New(),
		MoneyAccountID: moneyAccountID,
		BankCode:       resolvedBankCode,
		Series:         series,
		FirstSerial:    req.FirstSerial,
		LeafCount:      req.LeafCount,
		ReceivedOn:     receivedOn,
		Branch:         branch,
		Note:           note,
		ActorSubject:   identity.Subject(c),
	})
	if err != nil {
		return chequeBookStoreError(err, "unable to create cheque book")
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) listChequeBooks(c fiber.Ctx) error {
	filter := ChequeBookListFilter{}
	if rawAcc := strings.TrimSpace(c.Query("money_account_id")); rawAcc != "" {
		id, err := uuid.Parse(rawAcc)
		if err != nil || id == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "money_account_id must be a UUID")
		}
		filter.MoneyAccountID = &id
	}
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		st := ChequeBookStatus(strings.ToLower(rawStatus))
		if !ValidChequeBookStatus(st) {
			return apierr.New(fiber.StatusBadRequest, apierr.ChequeBookInvalidStatus, ErrChequeBookInvalidStatus.Error())
		}
		filter.Status = &st
	}

	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	filter.PageSize = page.PageSize
	filter.Offset = page.Offset()

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceChequesRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	total, err := h.Store.CountChequeBooks(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to count cheque books")
	}
	items, err := h.Store.ListChequeBooks(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list cheque books")
	}
	return c.JSON(pagination.Result[ChequeBook]{
		Items:    items,
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    total,
	})
}

func (h Handler) getChequeBook(c fiber.Ctx) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque book ID")
	}
	book, err := h.Store.GetChequeBook(c.Context(), id)
	if err != nil {
		return chequeBookStoreError(err, "unable to load cheque book")
	}
	if err := requireSitePermission(c.Context(), book.SiteID, identity.PermFinanceChequesRead); err != nil {
		return err
	}
	return c.JSON(book)
}

func (h Handler) finishChequeBook(c fiber.Ctx) error {
	return h.transitionChequeBook(c, ChequeBookStatusFinished)
}

func (h Handler) cancelChequeBook(c fiber.Ctx) error {
	return h.transitionChequeBook(c, ChequeBookStatusCancelled)
}

func (h Handler) transitionChequeBook(c fiber.Ctx, toStatus ChequeBookStatus) error {
	id, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil || id == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid cheque book ID")
	}

	var req closeChequeBookRequest
	if len(strings.TrimSpace(string(c.Body()))) > 0 {
		if err := c.Bind().Body(&req); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid cheque book body")
		}
	}
	if err := checkExpectedVersion(req.ExpectedVersion); err != nil {
		return err
	}
	rawNote := req.Note
	if rawNote == nil {
		rawNote = req.Reason
	}
	note, err := optionalText(rawNote, "note", maxChequeNoteRunes, apierr.InvalidBody)
	if err != nil {
		return err
	}

	book, err := h.Store.GetChequeBook(c.Context(), id)
	if err != nil {
		return chequeBookStoreError(err, "unable to load cheque book")
	}
	if err := requireSitePermission(c.Context(), book.SiteID, identity.PermFinanceChequeBooksManage); err != nil {
		return err
	}

	updated, err := h.Store.TransitionChequeBookStatus(c.Context(), ChequeBookTransitionInput{
		BookID:          id,
		ToStatus:        toStatus,
		Note:            note,
		ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		return chequeBookStoreError(err, "unable to update cheque book status")
	}
	return c.JSON(updated)
}
