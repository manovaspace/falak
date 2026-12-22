package expenses

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const (
	maxMoneyAccountLabel    = 200
	maxMoneyAccountNotes    = 1000
	maxMoneyAccountBankCode = 32
	maxMoneyAccountNumber   = 64
	maxMoneyAccountIBAN     = 64
	maxMoneyAccountCard     = 32
)

// AccountMovementDelta returns the signed minor-unit effect of kind on a
// money account's balance.
func AccountMovementDelta(kind AccountMovementKind, amountMinor int64) int64 {
	switch kind {
	case MovementOpening, MovementIn, MovementIncomingTransfer, MovementAdjustment:
		return amountMinor
	case MovementOut, MovementOutgoingTransfer, MovementActivePayment:
		return -amountMinor
	default:
		return 0
	}
}

// DeriveBalance computes a money account's balance in minor units from its
// opening balance and movements using:
//
//	opening + in + incoming_transfer + adjustment - out - outgoing_transfer - active_payments
//
// Drafts, voided movements, and uncleared cheques are strictly excluded.
func DeriveBalance(opening int64, movements []AccountMovement) int64 {
	balance := opening
	for _, m := range movements {
		if m.IsDraft || m.IsVoid || m.UnclearedCheque {
			continue
		}
		balance += AccountMovementDelta(m.Kind, m.AmountMinor)
	}
	return balance
}

// DeriveAccountBalance loads an account's movements through reader and applies
// DeriveBalance. A nil reader treats the account as having zero movements.
func DeriveAccountBalance(ctx context.Context, reader AccountMovementReader, accountID uuid.UUID) (int64, error) {
	if reader == nil {
		return 0, nil
	}
	opening, movements, err := reader.ListAccountMovements(ctx, accountID)
	if err != nil {
		return 0, err
	}
	return DeriveBalance(opening, movements), nil
}

// DueChequeExposure carries the cheque attributes needed to compute
// balance_after_due_cheques_minor_units for a money account.
type DueChequeExposure struct {
	Direction        ChequeDirection
	Purpose          ChequePurpose
	Status           ChequeStatus
	DueDate          string
	AmountMinorUnits int64
}

// DeriveBalanceAfterDueCheques subtracts issued payment cheques in status
// delivered whose due_date is on or before tehranToday (YYYY-MM-DD in Asia/Tehran)
// from balance (Money §7, §18.3).
func DeriveBalanceAfterDueCheques(balance int64, cheques []DueChequeExposure, tehranToday string) int64 {
	after := balance
	for _, ch := range cheques {
		if ch.Direction != ChequeDirectionIssued || ch.Purpose != ChequePurposePayment || ch.Status != ChequeStatusDelivered {
			continue
		}
		if ch.AmountMinorUnits <= 0 || ch.DueDate == "" || ch.DueDate > tehranToday {
			continue
		}
		after -= ch.AmountMinorUnits
	}
	return after
}

// ValidMoneyAccountKind reports whether kind is one of the 7 closed account kinds.
func ValidMoneyAccountKind(kind MoneyAccountKind) bool {
	switch kind {
	case KindCashBox, KindPettyCash, KindBankAccount, KindBankCard, KindPOSTerminal, KindMarketplace, KindPersonal:
		return true
	default:
		return false
	}
}

// ValidCurrency reports whether code is a 3-letter uppercase ASCII currency code.
func ValidCurrency(code string) bool {
	if len(code) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		if code[i] < 'A' || code[i] > 'Z' {
			return false
		}
	}
	return true
}

func validateMoneyAccountInvariants(kind MoneyAccountKind, isTipBox, isPettyCash bool, siteID, holderPartyID *uuid.UUID) error {
	if !ValidMoneyAccountKind(kind) {
		return ErrMoneyAccountInvalidKind
	}
	if isTipBox && kind != KindCashBox {
		return ErrMoneyAccountTipBoxInvalid
	}
	if (kind == KindCashBox || kind == KindPOSTerminal || isTipBox) && siteID == nil {
		return ErrMoneyAccountSiteRequired
	}
	if (isPettyCash || kind == KindPettyCash || kind == KindPersonal) && holderPartyID == nil {
		return ErrMoneyAccountHolderPartyRequired
	}
	return nil
}

func moneyAccountQuerySiteScopes(c fiber.Ctx) []authorization.Scope {
	return expenseQuerySiteScopes(c)
}

func canUnmaskMoneyAccountIdentifiers(ctx context.Context) bool {
	allowed, err := identity.ContextHasPermission(ctx, identity.PermPartiesSensitiveRead)
	return err == nil && allowed
}

func maskMoneyAccount(acc MoneyAccount, unmasked bool) MoneyAccount {
	if unmasked {
		return acc
	}
	acc.AccountNumber = revisions.MaskLast4Optional(acc.AccountNumber)
	acc.CardNumber = revisions.MaskLast4Optional(acc.CardNumber)
	acc.IBAN = revisions.MaskLast4Optional(acc.IBAN)
	return acc
}

func maskMoneyAccounts(items []MoneyAccount, unmasked bool) []MoneyAccount {
	if unmasked || len(items) == 0 {
		return items
	}
	out := make([]MoneyAccount, len(items))
	for i, item := range items {
		out[i] = maskMoneyAccount(item, false)
	}
	return out
}

func (h Handler) validatePartyExists(ctx context.Context, partyID *uuid.UUID) error {
	if partyID == nil || h.Parties == nil {
		return nil
	}
	exists, err := h.Parties.PartyExists(ctx, *partyID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify party")
	}
	if !exists {
		return apierr.New(fiber.StatusNotFound, apierr.PartyNotFound, "holder party not found")
	}
	return nil
}

type moneyAccountCreateRequest struct {
	Kind          string  `json:"kind"`
	Label         string  `json:"label"`
	Notes         *string `json:"notes"`
	SiteID        *string `json:"site_id"`
	HolderPartyID *string `json:"holder_party_id"`
	Currency      *string `json:"currency"`
	BankCode      *string `json:"bank_code"`
	BankName      *string `json:"bank_name"`
	AccountNumber *string `json:"account_number"`
	IBAN          *string `json:"iban"`
	CardNumber    *string `json:"card_number"`
	IsTipBox      *bool   `json:"is_tip_box"`
	IsPettyCash   *bool   `json:"is_petty_cash"`
}

type moneyAccountPatchRequest struct {
	Kind          *string         `json:"kind"`
	Label         *string         `json:"label"`
	Notes         *string         `json:"notes"`
	SiteID        json.RawMessage `json:"site_id"`
	HolderPartyID json.RawMessage `json:"holder_party_id"`
	Currency      *string         `json:"currency"`
	BankCode      *string         `json:"bank_code"`
	BankName      *string         `json:"bank_name"`
	AccountNumber *string         `json:"account_number"`
	IBAN          *string         `json:"iban"`
	CardNumber    *string         `json:"card_number"`
	IsTipBox      *bool           `json:"is_tip_box"`
	IsPettyCash   *bool           `json:"is_petty_cash"`
	IsActive      *bool           `json:"is_active"`
}

func (h Handler) listMoneyAccounts(c fiber.Ctx) error {
	base, err := referenceListFilter(c)
	if err != nil {
		return err
	}
	filter := MoneyAccountListFilter{
		IncludeInactive: base.IncludeInactive,
		Search:          base.Search,
	}
	if raw := strings.TrimSpace(c.Query("kind")); raw != "" {
		k := MoneyAccountKind(strings.ToLower(raw))
		if !ValidMoneyAccountKind(k) {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "invalid kind filter")
		}
		filter.Kind = &k
	}
	if raw := strings.TrimSpace(c.Query("site_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "site_id must be a valid UUID")
		}
		filter.SiteID = &parsed
	}
	if raw := strings.TrimSpace(c.Query("is_tip_box")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "is_tip_box must be true or false")
		}
		filter.IsTipBox = &parsed
	}
	if raw := strings.TrimSpace(c.Query("is_petty_cash")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "is_petty_cash must be true or false")
		}
		filter.IsPettyCash = &parsed
	}
	if raw := strings.TrimSpace(c.Query("not_reconciled_days")); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "not_reconciled_days must be a non-negative integer")
		}
		filter.NotReconciledDays = &days
	}
	if raw := strings.TrimSpace(c.Query("sort")); raw != "" {
		switch raw {
		case "oldest_reconciled", "last_reconciled_at":
			filter.Sort = raw
		default:
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidSort, "invalid sort value")
		}
	}
	scope, err := siteScopeFor(c.Context(), identity.PermFinanceAccountsRead)
	if err != nil {
		return err
	}
	filter.SiteScope = scope

	list, err := h.Store.MoneyAccounts(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list money accounts")
	}
	list, err = h.enrichMoneyAccounts(c.Context(), list)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve money account names")
	}
	return c.JSON(h.populateMoneyAccountsAllowedActions(c.Context(), maskMoneyAccounts(list, canUnmaskMoneyAccountIdentifiers(c.Context()))))
}

func (h Handler) getMoneyAccount(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid money account ID")
	}
	account, err := h.Store.MoneyAccount(c.Context(), id)
	if err != nil {
		return mapMoneyAccountStoreError(err, "unable to load money account")
	}
	if err := requireSitePermission(c.Context(), account.SiteID, identity.PermFinanceAccountsRead); err != nil {
		return err
	}
	bal, err := DeriveAccountBalance(c.Context(), h.Store, id)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to derive money account balance")
	}
	account.BalanceMinorUnits = bal
	dueChequesByAcc, err := h.Store.ListIssuedDeliveredChequesForAccounts(c.Context(), []uuid.UUID{id})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to derive money account balance after due cheques")
	}
	account.BalanceAfterDueChequesMinorUnits = DeriveBalanceAfterDueCheques(bal, dueChequesByAcc[id], todayTehran(time.Now()))
	scope, err := siteScopeFor(c.Context(), identity.PermFinanceAccountsRead)
	if err != nil {
		return err
	}
	summary, err := h.Store.MoneyAccountExpenseSummary(c.Context(), id, scope)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load money account expense summary")
	}
	account.ExpenseSummary = &summary
	account, err = h.enrichMoneyAccount(c.Context(), account)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve money account names")
	}
	return c.JSON(h.populateMoneyAccountAllowedActions(c.Context(), maskMoneyAccount(account, canUnmaskMoneyAccountIdentifiers(c.Context()))))
}

func (h Handler) createMoneyAccount(c fiber.Ctx) error {
	var req moneyAccountCreateRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid money account body")
	}
	kind := MoneyAccountKind(strings.ToLower(strings.TrimSpace(req.Kind)))
	if !ValidMoneyAccountKind(kind) {
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidKind, "kind must be a valid money account kind")
	}
	label, err := requiredText(req.Label, "label", maxMoneyAccountLabel, apierr.NameRequired, apierr.InvalidName)
	if err != nil {
		return err
	}
	notes, err := optionalText(req.Notes, "notes", maxMoneyAccountNotes, apierr.MoneyAccountInvalidField)
	if err != nil {
		return err
	}
	var siteID *uuid.UUID
	if req.SiteID != nil {
		if siteID, err = parseOptionalSiteID(*req.SiteID); err != nil {
			return err
		}
	}
	var holderPartyID *uuid.UUID
	if req.HolderPartyID != nil {
		if holderPartyID, err = parseOptionalUUID(*req.HolderPartyID, "holder_party_id"); err != nil {
			return err
		}
	}
	currency := "IRR"
	if req.Currency != nil && strings.TrimSpace(*req.Currency) != "" {
		currency = strings.ToUpper(strings.TrimSpace(*req.Currency))
	}
	if !ValidCurrency(currency) {
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidCurrency, "currency must be a 3-letter uppercase code")
	}
	bankCode, err := optionalText(req.BankCode, "bank_code", maxMoneyAccountBankCode, apierr.MoneyAccountInvalidField)
	if err != nil {
		return err
	}
	bankName, err := optionalText(req.BankName, "bank_name", maxBankName, apierr.InvalidName)
	if err != nil {
		return err
	}
	accountNumber, err := optionalText(req.AccountNumber, "account_number", maxMoneyAccountNumber, apierr.MoneyAccountInvalidField)
	if err != nil {
		return err
	}
	iban, err := optionalText(req.IBAN, "iban", maxMoneyAccountIBAN, apierr.MoneyAccountInvalidField)
	if err != nil {
		return err
	}
	cardNumber, err := optionalText(req.CardNumber, "card_number", maxMoneyAccountCard, apierr.MoneyAccountInvalidField)
	if err != nil {
		return err
	}
	isTipBox := false
	if req.IsTipBox != nil {
		isTipBox = *req.IsTipBox
	}
	isPettyCash := kind == KindPettyCash
	if req.IsPettyCash != nil {
		isPettyCash = *req.IsPettyCash || kind == KindPettyCash
	}
	if err := validateMoneyAccountInvariants(kind, isTipBox, isPettyCash, siteID, holderPartyID); err != nil {
		return mapMoneyAccountStoreError(err, "invalid money account")
	}
	if err := requireSitePermission(c.Context(), uuidText(siteID), identity.PermFinanceAccountsManage); err != nil {
		return err
	}
	if err := h.validateSiteExists(c.Context(), siteID); err != nil {
		return err
	}
	if err := h.validatePartyExists(c.Context(), holderPartyID); err != nil {
		return err
	}
	created, err := h.Store.InsertMoneyAccount(c.Context(), MoneyAccountInput{
		Kind:          kind,
		Label:         label,
		Notes:         notes,
		SiteID:        siteID,
		HolderPartyID: holderPartyID,
		Currency:      currency,
		BankCode:      bankCode,
		BankName:      bankName,
		AccountNumber: accountNumber,
		IBAN:          iban,
		CardNumber:    cardNumber,
		IsTipBox:      isTipBox,
		IsPettyCash:   isPettyCash,
		ActorSubject:  identity.Subject(c),
	})
	if err != nil {
		return mapMoneyAccountStoreError(err, "unable to create money account")
	}
	created, err = h.enrichMoneyAccount(c.Context(), created)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve money account names")
	}
	return c.Status(fiber.StatusCreated).JSON(h.populateMoneyAccountAllowedActions(c.Context(), maskMoneyAccount(created, canUnmaskMoneyAccountIdentifiers(c.Context()))))
}

func (h Handler) updateMoneyAccount(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid money account ID")
	}
	current, err := h.Store.MoneyAccount(c.Context(), id)
	if err != nil {
		return mapMoneyAccountStoreError(err, "unable to load money account")
	}
	if err := requireSitePermission(c.Context(), current.SiteID, identity.PermFinanceAccountsManage); err != nil {
		return err
	}

	var req moneyAccountPatchRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid money account body")
	}
	patch, err := parseMoneyAccountPatch(req)
	if err != nil {
		return err
	}
	patch.ActorSubject = identity.Subject(c)

	if patch.SetSiteID {
		if !sameOptionalUUID(current.SiteID, uuidText(patch.SiteID)) {
			if err := requireSitePermission(c.Context(), uuidText(patch.SiteID), identity.PermFinanceAccountsManage); err != nil {
				return err
			}
		}
		if err := h.validateSiteExists(c.Context(), patch.SiteID); err != nil {
			return err
		}
	}
	if patch.SetHolderPartyID && patch.HolderPartyID != nil {
		if err := h.validatePartyExists(c.Context(), patch.HolderPartyID); err != nil {
			return err
		}
	}

	updated, err := h.Store.UpdateMoneyAccount(c.Context(), id, patch)
	if err != nil {
		return mapMoneyAccountStoreError(err, "unable to update money account")
	}
	updated, err = h.enrichMoneyAccount(c.Context(), updated)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve money account names")
	}
	return c.JSON(h.populateMoneyAccountAllowedActions(c.Context(), maskMoneyAccount(updated, canUnmaskMoneyAccountIdentifiers(c.Context()))))
}

func (h Handler) enrichMoneyAccount(ctx context.Context, item MoneyAccount) (MoneyAccount, error) {
	items, err := h.enrichMoneyAccounts(ctx, []MoneyAccount{item})
	if err != nil {
		return MoneyAccount{}, err
	}
	return items[0], nil
}

func (h Handler) enrichMoneyAccounts(ctx context.Context, items []MoneyAccount) ([]MoneyAccount, error) {
	if len(items) == 0 {
		return items, nil
	}
	siteIDs := make([]uuid.UUID, 0, len(items))
	siteSeen := make(map[uuid.UUID]struct{}, len(items))
	partyIDs := make([]uuid.UUID, 0, len(items))
	partySeen := make(map[uuid.UUID]struct{}, len(items))
	for _, item := range items {
		if item.SiteID != nil {
			if id, err := uuid.Parse(*item.SiteID); err == nil && id != uuid.Nil {
				if _, ok := siteSeen[id]; !ok {
					siteSeen[id] = struct{}{}
					siteIDs = append(siteIDs, id)
				}
			}
		}
		if item.HolderPartyID != nil {
			if id, err := uuid.Parse(*item.HolderPartyID); err == nil && id != uuid.Nil {
				if _, ok := partySeen[id]; !ok {
					partySeen[id] = struct{}{}
					partyIDs = append(partyIDs, id)
				}
			}
		}
	}
	var siteNames map[uuid.UUID]string
	if len(siteIDs) > 0 && h.Sites != nil {
		var err error
		siteNames, err = h.Sites.SiteNames(ctx, siteIDs)
		if err != nil {
			return nil, err
		}
	}
	var partyNames map[uuid.UUID]string
	if len(partyIDs) > 0 && h.Parties != nil {
		var err error
		partyNames, err = h.Parties.PartyNames(ctx, partyIDs)
		if err != nil {
			return nil, err
		}
	}
	for i := range items {
		if items[i].SiteID != nil {
			if id, err := uuid.Parse(*items[i].SiteID); err == nil {
				if name, ok := siteNames[id]; ok {
					items[i].SiteName = &name
				}
			}
		}
		if items[i].HolderPartyID != nil {
			if id, err := uuid.Parse(*items[i].HolderPartyID); err == nil {
				if name, ok := partyNames[id]; ok {
					items[i].HolderPartyName = &name
				}
			}
		}
	}
	return items, nil
}

func parseMoneyAccountPatch(req moneyAccountPatchRequest) (MoneyAccountPatch, error) {
	var patch MoneyAccountPatch
	var err error
	hasField := false

	if req.Kind != nil {
		hasField = true
		k := MoneyAccountKind(strings.ToLower(strings.TrimSpace(*req.Kind)))
		if !ValidMoneyAccountKind(k) {
			return MoneyAccountPatch{}, apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidKind, "kind must be a valid money account kind")
		}
		patch.Kind = &k
	}
	if req.Label != nil {
		hasField = true
		if patch.Label, err = requiredPointer(req.Label, "label", maxMoneyAccountLabel, apierr.NameRequired, apierr.InvalidName); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.Notes != nil {
		hasField = true
		if patch.Notes, err = optionalText(req.Notes, "notes", maxMoneyAccountNotes, apierr.MoneyAccountInvalidField); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if len(req.SiteID) > 0 {
		hasField = true
		patch.SetSiteID = true
		raw, err := optionalJSONString(req.SiteID)
		if err != nil {
			return MoneyAccountPatch{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "site_id must be a UUID or null")
		}
		if patch.SiteID, err = parseOptionalSiteID(raw); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if len(req.HolderPartyID) > 0 {
		hasField = true
		patch.SetHolderPartyID = true
		raw, err := optionalJSONString(req.HolderPartyID)
		if err != nil {
			return MoneyAccountPatch{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "holder_party_id must be a UUID or null")
		}
		if patch.HolderPartyID, err = parseOptionalUUID(raw, "holder_party_id"); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.Currency != nil {
		hasField = true
		c := strings.ToUpper(strings.TrimSpace(*req.Currency))
		if !ValidCurrency(c) {
			return MoneyAccountPatch{}, apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidCurrency, "currency must be a 3-letter uppercase code")
		}
		patch.Currency = &c
	}
	if req.BankCode != nil {
		hasField = true
		if patch.BankCode, err = optionalText(req.BankCode, "bank_code", maxMoneyAccountBankCode, apierr.MoneyAccountInvalidField); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.BankName != nil {
		hasField = true
		if patch.BankName, err = optionalText(req.BankName, "bank_name", maxBankName, apierr.InvalidName); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.AccountNumber != nil {
		hasField = true
		if patch.AccountNumber, err = optionalText(req.AccountNumber, "account_number", maxMoneyAccountNumber, apierr.MoneyAccountInvalidField); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.IBAN != nil {
		hasField = true
		if patch.IBAN, err = optionalText(req.IBAN, "iban", maxMoneyAccountIBAN, apierr.MoneyAccountInvalidField); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.CardNumber != nil {
		hasField = true
		if patch.CardNumber, err = optionalText(req.CardNumber, "card_number", maxMoneyAccountCard, apierr.MoneyAccountInvalidField); err != nil {
			return MoneyAccountPatch{}, err
		}
	}
	if req.IsTipBox != nil {
		hasField = true
		patch.IsTipBox = req.IsTipBox
	}
	if req.IsPettyCash != nil {
		hasField = true
		patch.IsPettyCash = req.IsPettyCash
	}
	if req.IsActive != nil {
		hasField = true
		patch.IsActive = req.IsActive
	}
	if !hasField {
		return MoneyAccountPatch{}, apierr.New(fiber.StatusBadRequest, apierr.AccountFieldsRequired, "no money account fields to update")
	}
	return patch, nil
}

func parseOptionalUUID(raw, field string) (*uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, fmt.Sprintf("invalid %s", field))
	}
	if utf8.RuneCountInString(raw) > 64 {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, fmt.Sprintf("invalid %s", field))
	}
	return &id, nil
}

func mapMoneyAccountStoreError(err error, fallback string) error {
	switch {
	case errors.Is(err, ErrMoneyAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.MoneyAccountNotFound, err.Error())
	case errors.Is(err, ErrMoneyAccountKindLocked):
		return apierr.New(fiber.StatusConflict, apierr.MoneyAccountKindLocked, err.Error())
	case errors.Is(err, ErrMoneyAccountCurrencyLocked):
		return apierr.New(fiber.StatusConflict, apierr.MoneyAccountCurrencyLocked, err.Error())
	case errors.Is(err, ErrMoneyAccountTipBoxExists):
		return apierr.New(fiber.StatusConflict, apierr.MoneyAccountTipBoxExists, err.Error())
	case errors.Is(err, ErrMoneyAccountInvalidKind):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidKind, err.Error())
	case errors.Is(err, ErrMoneyAccountInvalidCurrency):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountInvalidCurrency, err.Error())
	case errors.Is(err, ErrMoneyAccountSiteRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountSiteRequired, err.Error())
	case errors.Is(err, ErrMoneyAccountHolderPartyRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountHolderPartyRequired, err.Error())
	case errors.Is(err, ErrMoneyAccountTipBoxInvalid):
		return apierr.New(fiber.StatusBadRequest, apierr.MoneyAccountTipBoxInvalid, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, fallback)
	}
}
