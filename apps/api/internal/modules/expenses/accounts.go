package expenses

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// Field limits for accounts. They match the varchar lengths in 00043.
const (
	maxBankHolderName    = 120
	maxBankName          = 80
	maxBankHolderSubject = 128
	maxAccountRef        = 64
	maxReferenceSearch   = 200
)

// accountCreate is the POST body. Missing required fields arrive as "".
type accountCreate struct {
	HolderName    string  `json:"holder_name"`
	HolderSubject *string `json:"holder_subject"`
	BankName      string  `json:"bank_name"`
	AccountRef    *string `json:"account_ref"`
}

// accountPatchRequest is the PATCH body. A nil field is left unchanged; an
// empty optional string clears the stored value.
type accountPatchRequest struct {
	HolderName    *string `json:"holder_name"`
	HolderSubject *string `json:"holder_subject"`
	BankName      *string `json:"bank_name"`
	AccountRef    *string `json:"account_ref"`
	IsActive      *bool   `json:"is_active"`
}

func (h Handler) listAccounts(c fiber.Ctx) error {
	filter, err := referenceListFilter(c)
	if err != nil {
		return err
	}
	list, err := h.Store.Accounts(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list accounts")
	}
	return c.JSON(list)
}

// getAccount returns one account with its expense summary. Inactive accounts
// are returned too.
func (h Handler) getAccount(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid account ID")
	}
	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	account, err := h.Store.AccountSummary(c.Context(), id, scope)
	switch {
	case err == nil:
		return c.JSON(account)
	case errors.Is(err, ErrAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AccountNotFound, "account not found")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load account")
	}
}

func (h Handler) createAccount(c fiber.Ctx) error {
	var request accountCreate
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid account body")
	}
	holderName, err := requiredText(request.HolderName, "holder_name", maxBankHolderName, apierr.NameRequired, apierr.InvalidName)
	if err != nil {
		return err
	}
	bankName, err := requiredText(request.BankName, "bank_name", maxBankName, apierr.NameRequired, apierr.InvalidName)
	if err != nil {
		return err
	}
	holderSubject, err := optionalText(request.HolderSubject, "holder_subject", maxBankHolderSubject, apierr.AccountInvalidHolderSubject)
	if err != nil {
		return err
	}
	accountRef, err := optionalText(request.AccountRef, "account_ref", maxAccountRef, apierr.AccountInvalidAccountRef)
	if err != nil {
		return err
	}
	account, err := h.Store.InsertAccount(c.Context(), AccountInput{
		HolderName: holderName, HolderSubject: holderSubject, BankName: bankName, AccountRef: accountRef, ActorSubject: identity.Subject(c),
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to create account")
	}
	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h Handler) updateAccount(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid account ID")
	}
	var request accountPatchRequest
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid account body")
	}
	patch, err := accountPatch(request)
	if err != nil {
		return err
	}
	patch.ActorSubject = identity.Subject(c)
	account, err := h.Store.UpdateAccount(c.Context(), id, patch)
	switch {
	case err == nil:
		return c.JSON(account)
	case errors.Is(err, ErrAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.AccountNotFound, "account not found")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to update account")
	}
}

func accountPatch(request accountPatchRequest) (AccountPatch, error) {
	var patch AccountPatch
	var err error
	if request.HolderName != nil {
		if patch.HolderName, err = requiredPointer(request.HolderName, "holder_name", maxBankHolderName, apierr.NameRequired, apierr.InvalidName); err != nil {
			return AccountPatch{}, err
		}
	}
	if request.BankName != nil {
		if patch.BankName, err = requiredPointer(request.BankName, "bank_name", maxBankName, apierr.NameRequired, apierr.InvalidName); err != nil {
			return AccountPatch{}, err
		}
	}
	if request.HolderSubject != nil {
		if patch.HolderSubject, err = optionalText(request.HolderSubject, "holder_subject", maxBankHolderSubject, apierr.AccountInvalidHolderSubject); err != nil {
			return AccountPatch{}, err
		}
	}
	if request.AccountRef != nil {
		if patch.AccountRef, err = optionalText(request.AccountRef, "account_ref", maxAccountRef, apierr.AccountInvalidAccountRef); err != nil {
			return AccountPatch{}, err
		}
	}
	patch.IsActive = request.IsActive
	if patch.HolderName == nil && patch.BankName == nil && patch.HolderSubject == nil && patch.AccountRef == nil && patch.IsActive == nil {
		return AccountPatch{}, apierr.New(fiber.StatusBadRequest, apierr.AccountFieldsRequired, "no account fields to update")
	}
	return patch, nil
}

// referenceListFilter reads q and include_inactive for the reference lists.
func referenceListFilter(c fiber.Ctx) (ReferenceListFilter, error) {
	search := strings.TrimSpace(c.Query("q"))
	if utf8.RuneCountInString(search) > maxReferenceSearch {
		return ReferenceListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidQuery, fmt.Sprintf("q must be at most %d characters", maxReferenceSearch))
	}
	includeInactive := false
	if raw := strings.TrimSpace(c.Query("include_inactive")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return ReferenceListFilter{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "include_inactive must be true or false")
		}
		includeInactive = parsed
	}
	return ReferenceListFilter{IncludeInactive: includeInactive, Search: search}, nil
}

// requiredText trims value and rejects a blank or over-long result. missing is
// the code for a blank value and tooLong the code for one past the limit.
func requiredText(value, field string, limit int, missing, tooLong apierr.Code) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", apierr.New(fiber.StatusBadRequest, missing, field+" is required")
	}
	if utf8.RuneCountInString(trimmed) > limit {
		return "", apierr.New(fiber.StatusBadRequest, tooLong, fmt.Sprintf("%s must be at most %d characters", field, limit))
	}
	return trimmed, nil
}

// requiredPointer is requiredText for a PATCH field that may be absent.
func requiredPointer(value *string, field string, limit int, missing, tooLong apierr.Code) (*string, error) {
	if value == nil {
		return nil, nil
	}
	trimmed, err := requiredText(*value, field, limit, missing, tooLong)
	if err != nil {
		return nil, err
	}
	return &trimmed, nil
}

// optionalText trims an optional field. nil stays nil; a blank value comes back
// as "", which the store writes as NULL.
func optionalText(value *string, field string, limit int, tooLong apierr.Code) (*string, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if utf8.RuneCountInString(trimmed) > limit {
		return nil, apierr.New(fiber.StatusBadRequest, tooLong, fmt.Sprintf("%s must be at most %d characters", field, limit))
	}
	return &trimmed, nil
}
