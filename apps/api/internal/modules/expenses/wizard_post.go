package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func wizardDigits(raw string) string {
	var out strings.Builder
	for _, r := range raw {
		switch {
		case r >= '۰' && r <= '۹':
			out.WriteRune('0' + r - '۰')
		case r >= '٠' && r <= '٩':
			out.WriteRune('0' + r - '٠')
		case r == '٫':
			out.WriteByte('.')
		case r == ',' || r == '٬' || unicode.IsSpace(r):
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}
func wizardLines(state *WizardState) (json.RawMessage, error) {
	rows := []map[string]any{}
	if state.EntryType != EntryTypeOut {
		return json.RawMessage("[]"), nil
	}
	for _, line := range state.ItemLines {
		qty, e1 := strconv.ParseFloat(wizardDigits(line.Quantity), 64)
		price, e2 := strconv.ParseFloat(wizardDigits(line.UnitPrice), 64)
		if strings.TrimSpace(line.UnitPrice) == "" {
			price = 0
			e2 = nil
		}
		if e1 != nil || e2 != nil || math.IsNaN(qty) || math.IsInf(qty, 0) || math.IsNaN(price) || math.IsInf(price, 0) || qty <= 0 || price < 0 {
			return nil, apierr.New(400, apierr.ExpenseLineInvalid, "invalid wizard line amount")
		}
		row := map[string]any{"description": strings.TrimSpace(line.Description), "quantity": qty, "unit_price": price, "total_price": math.Round(qty*price*100) / 100}
		if line.ItemID != "" {
			row["item_id"] = line.ItemID
			if line.SupplierUnit != "" {
				row["supplier_unit"] = line.SupplierUnit
			}
		}
		allocs := []map[string]any{}
		for _, a := range line.ReceiveAllocations {
			q, err := strconv.ParseFloat(wizardDigits(a.Quantity), 64)
			if err != nil || q <= 0 || a.LocationID == "" {
				return nil, apierr.New(400, apierr.ExpenseLineInvalid, "invalid receive allocation")
			}
			allocs = append(allocs, map[string]any{"location_id": a.LocationID, "quantity": q})
		}
		if len(allocs) > 0 {
			row["receive_allocations"] = allocs
		}
		rows = append(rows, row)
	}
	return json.Marshal(rows)
}
func (h Handler) prepareWizardEntry(c fiber.Ctx, state *WizardState, hasAttachments bool) (EntryInsert, error) {
	f := state.Form
	lines, err := wizardLines(state)
	if err != nil {
		return EntryInsert{}, err
	}
	req := createEntryRequest{Type: state.EntryType, Title: optionalTrim(f.Title), CategoryID: f.CategoryID, Amount: wizardDigits(f.Amount), Notes: optionalTrim(f.Notes), ReferenceNo: optionalTrim(f.ReferenceNo), OccurredAt: &f.PurchaseAt, PeriodFrom: optionalTrim(f.PeriodFrom), PeriodTo: optionalTrim(f.PeriodTo), MoneyAccountID: optionalTrim(f.AccountID), ProviderID: optionalTrim(f.ProviderID), PersonPartyID: optionalTrim(f.PersonPartyID), SiteID: optionalTrim(f.SiteID), Lines: lines}
	paid := wizardDigits(f.PaidAmount)
	if f.PaidAll {
		paid = req.Amount
	}
	if paid != "" && paid != "0" {
		req.Payment = &immediatePaymentRequest{MoneyAccountID: f.AccountID, Amount: &paid, Method: f.PaymentMethod, PaidAt: optionalTrim(f.PaidAt)}
	}
	unpaid := new(big.Int)
	total, ok := new(big.Int).SetString(req.Amount, 10)
	if ok {
		unpaid.Set(total)
		if p, valid := new(big.Int).SetString(paid, 10); valid {
			unpaid.Sub(unpaid, p)
		}
	}
	if unpaid.Sign() > 0 {
		req.DueOn = optionalTrim(f.DueOn)
		if state.InstallmentsEnabled {
			for i, row := range state.Installments {
				minor, err := toMinorUnits(wizardDigits(row.Amount))
				if err != nil {
					return EntryInsert{}, err
				}
				req.Installments = append(req.Installments, EntryInstallmentInput{InstallmentNo: i + 1, DueOn: row.DueOn, AmountMinorUnits: minor})
			}
		}
	}
	return h.prepareEntry(c, req, hasAttachments)
}
func (h Handler) prepareWizardTransfer(c fiber.Ctx, state *WizardState) (TransferInsert, error) {
	f := state.Form
	from, err := uuid.Parse(f.AccountID)
	if err != nil {
		return TransferInsert{}, apierr.New(400, apierr.EntryTransferInvalid, "source account required")
	}
	to, err := uuid.Parse(f.ToMoneyAccountID)
	if err != nil || from == to {
		return TransferInsert{}, apierr.New(400, apierr.EntryTransferInvalid, "distinct destination account required")
	}
	for _, id := range []uuid.UUID{from, to} {
		acc, err := h.requireTransferAccount(c, id)
		if err != nil {
			return TransferInsert{}, err
		}
		if err = requireSitePermission(c.Context(), acc.SiteID, identity.PermFinanceTransfersRecord); err != nil {
			return TransferInsert{}, err
		}
	}
	amount := wizardDigits(f.Amount)
	minor, err := toMinorUnits(amount)
	if err != nil {
		return TransferInsert{}, apierr.New(400, apierr.InvalidAmount, "positive Toman amount required")
	}
	occurred, err := parseEntryOccurredAtRequired(f.PurchaseAt)
	if err != nil {
		return TransferInsert{}, err
	}
	title, notes := optionalTrim(f.Title), optionalTrim(f.Notes)
	if title != nil && utf8.RuneCountInString(*title) > 200 || notes != nil && utf8.RuneCountInString(*notes) > 10000 {
		return TransferInsert{}, apierr.New(400, apierr.InvalidBody, "title or notes exceed limit")
	}
	return TransferInsert{MoneyAccountID: from, ToMoneyAccountID: to, Title: title, Notes: notes, EnteredAmount: amount, AmountMinorUnits: minor, OccurredAt: occurred, UploaderSubject: identity.Subject(c)}, nil
}

func (h Handler) postWizardDraft(c fiber.Ctx, record wizardRecord) error {
	req, err := wizardBody(c)
	if err != nil {
		return err
	}
	expected, key, err := wizardOperation(req.ExpectedRevision, req.PostingKey)
	if err != nil {
		return err
	}
	store, ok := h.Store.(*PostgresStore)
	if !ok {
		return apierr.New(503, apierr.ServiceUnavailable, "wizard storage unavailable")
	}
	var entry EntryInsert
	var transfer TransferInsert
	var counterparty any
	hash := wizardFingerprint(req)
	replay, replayErr := store.queries.GetWizardOperation(c.Context(), sqlcgen.GetWizardOperationParams{OrgID: tenancy.MustOrg(c.Context()), DraftID: record.ID, OperationID: key})
	if replayErr == nil {
		if replay.Actor != identity.Subject(c) || replay.RequestHash != hash || replay.OperationKind != "post" {
			return wizardError(ErrWizardReplayConflict)
		}
	} else {
		if !errors.Is(replayErr, sql.ErrNoRows) {
			return wizardError(replayErr)
		}
		if record.Status != "draft" || record.Discarded {
			return wizardError(ErrWizardConflict)
		}
		atts, loadErr := loadOwnerAttachments(c.Context(), store.db, tenancy.MustOrg(c.Context()), record.ID.String())
		if loadErr != nil {
			return wizardError(loadErr)
		}
		if record.State.EntryType == EntryTypeTransfer {
			transfer, err = h.prepareWizardTransfer(c, record.State)
			transfer.ID = record.ID
		} else {
			entry, err = h.prepareWizardEntry(c, record.State, len(atts) > 0)
			entry.ID = record.ID
			if entry.CounterpartyPartyID != nil {
				counterparty = *entry.CounterpartyPartyID
			} else if entry.ProviderID != nil {
				party, lookupErr := store.counterpartyForProvider(c.Context(), uuid.NullUUID{UUID: *entry.ProviderID, Valid: true})
				if lookupErr != nil {
					return wizardError(lookupErr)
				}
				if party.Valid {
					counterparty = party.UUID
				}
			}
		}
		if err != nil {
			return respondAmountLimit(c, wizardError(err))
		}
		occurred := entry.OccurredAt
		if record.State.EntryType == EntryTypeTransfer {
			occurred = transfer.OccurredAt
		}
		if err = store.isPeriodClosed(c.Context(), tenancy.MustOrg(c.Context()), occurred); err != nil {
			return wizardError(err)
		}
	}
	_, err = store.mutateWizard(c.Context(), record.ID, identity.Subject(c), expected, key, "post", hash, func(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, locked wizardRecord) error {
		if wizardFingerprint(record.State) != wizardFingerprint(locked.State) {
			return ErrWizardConflict
		}
		atts, err := loadOwnerAttachments(ctx, tx, tenancy.MustOrg(ctx), record.ID.String())
		if err != nil {
			return err
		}
		if len(atts) != len(req.AttachmentIDs) || len(atts) != len(locked.State.Attachments) {
			return ErrWizardManifest
		}
		for i, att := range atts {
			snap := locked.State.Attachments[i]
			kind, caption := locked.State.Defaults.Kind, locked.State.Defaults.Caption
			if snap.KindOverride != nil {
				kind = *snap.KindOverride
			}
			if snap.CaptionOverride != nil {
				caption = *snap.CaptionOverride
			}
			if req.AttachmentIDs[i] != att.ID || snap.ID != att.ID || att.Position != i || att.Kind != kind || strings.TrimSpace(caption) != derefString(att.Caption) {
				return ErrWizardManifest
			}
		}
		org := tenancy.MustOrg(ctx)
		p := sqlcgen.PromoteWizardEntryParams{OrgID: org, ID: record.ID, Type: locked.State.EntryType}
		if locked.State.EntryType == EntryTypeTransfer {
			p.Title = nullString(transfer.Title)
			p.Notes = nullString(transfer.Notes)
			p.EnteredAmount = sql.NullString{String: transfer.EnteredAmount, Valid: true}
			p.AmountMinorUnits = sql.NullString{String: transfer.AmountMinorUnits, Valid: true}
			p.PurchaseAt = sql.NullTime{Time: transfer.OccurredAt, Valid: true}
			p.AccountID = uuid.NullUUID{UUID: transfer.MoneyAccountID, Valid: true}
			p.ToMoneyAccountID = uuid.NullUUID{UUID: transfer.ToMoneyAccountID, Valid: true}
		} else {
			p.Title = nullString(entry.Title)
			p.Notes = nullString(entry.Notes)
			p.CategoryID = uuid.NullUUID{UUID: entry.CategoryID, Valid: true}
			p.EnteredAmount = sql.NullString{String: entry.EnteredAmount, Valid: true}
			p.AmountMinorUnits = sql.NullString{String: entry.AmountMinorUnits, Valid: true}
			p.PurchaseAt = sql.NullTime{Time: entry.OccurredAt, Valid: true}
			p.PeriodFrom = nullTime(entry.PeriodFrom)
			p.PeriodTo = nullTime(entry.PeriodTo)
			p.DueOn = nullTime(entry.DueOn)
			p.ReferenceNo = nullString(entry.ReferenceNo)
			p.AccountID = nullUUIDFromPtr(entry.AccountID)
			p.ProviderID = nullUUIDFromPtr(entry.ProviderID)
			p.CounterpartyPartyID = nullUUIDFromPtr(entry.CounterpartyPartyID)
			p.PersonPartyID = nullUUIDFromPtr(entry.PersonPartyID)
			p.SiteID = nullUUIDFromPtr(entry.SiteID)
		}
		if err = store.admitExpenseTx(ctx, tx, org, nil); err != nil {
			return err
		}
		if err = q.PromoteWizardEntry(ctx, p); err != nil {
			if isDuplicateReferenceNoError(err) {
				return ErrDuplicateReferenceNo
			}
			return err
		}
		if locked.State.EntryType == EntryTypeTransfer {
			return store.finalizeTransferTx(ctx, tx, org, transfer)
		}
		return store.finalizeEntryTx(ctx, tx, org, entry, counterparty)
	})
	if err != nil {
		return wizardError(err)
	}
	if record.State.EntryType == EntryTypeOut {
		store.ReconcileBillLinesAfterCommit(c.Context(), tenancy.MustOrg(c.Context()), record.ID, nil, nil, identity.Subject(c))
	}
	posted, err := h.Store.Entry(c.Context(), record.ID.String())
	if err != nil {
		return wizardError(err)
	}
	return c.JSON(maskEntryForCaller(c.Context(), h.populateEntryAllowedActions(c.Context(), posted)))
}

func (h Handler) deleteWizardDraft(c fiber.Ctx, record wizardRecord) error {
	// Deletion uses the owner lock. A concurrent post wins or prevents deletion.
	store, ok := h.Store.(*PostgresStore)
	if !ok {
		return apierr.New(503, apierr.ServiceUnavailable, "wizard storage unavailable")
	}
	expected, op, err := wizardOperation(expectedRevisionQuery(c), c.Query("operation_id"))
	if err != nil {
		return err
	}
	_, err = store.mutateWizard(c.Context(), record.ID, identity.Subject(c), expected, op, "discard", wizardFingerprint([]any{expected, op}), func(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, locked wizardRecord) error {
		return q.DiscardWizardDraft(ctx, sqlcgen.DiscardWizardDraftParams{OrgID: tenancy.MustOrg(ctx), ID: record.ID})
	})
	if err != nil {
		return wizardError(err)
	}
	return c.SendStatus(204)
}

var _ = time.Time{}
