package expenses

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type wizardRequest struct {
	DraftID          string          `json:"draft_id"`
	WizardState      json.RawMessage `json:"wizard_state"`
	ExpectedRevision *int64          `json:"expected_revision"`
	OperationID      string          `json:"operation_id"`
	PostingKey       string          `json:"posting_key"`
	AttachmentIDs    []string        `json:"attachment_ids"`
}

func wizardError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows), errors.Is(err, ErrExpenseNotFound):
		return apierr.New(404, apierr.ExpenseNotFound, "draft not found")
	case errors.Is(err, ErrWizardConflict), errors.Is(err, ErrWizardReplayConflict), errors.Is(err, ErrWizardManifest):
		return apierr.New(409, apierr.ExpenseVersionConflict, err.Error())
	default:
		return paymentError(err, "unable to save wizard draft")
	}
}
func wizardBody(c fiber.Ctx) (wizardRequest, error) {
	var req wizardRequest
	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return req, apierr.New(400, apierr.InvalidBody, "invalid wizard body")
	}
	return req, nil
}
func wizardOperation(expected *int64, raw string) (int64, uuid.UUID, error) {
	op, err := uuid.Parse(raw)
	if expected == nil || *expected < 1 || err != nil || op == uuid.Nil {
		return 0, uuid.Nil, apierr.New(400, apierr.InvalidBody, "expected_revision and operation UUID are required")
	}
	return *expected, op, nil
}
func (h Handler) wizardStore() (wizardPersistence, error) {
	store, ok := h.Store.(wizardPersistence)
	if !ok {
		return nil, apierr.New(503, apierr.ServiceUnavailable, "wizard storage unavailable")
	}
	return store, nil
}
func (h Handler) authorizeWizard(c fiber.Ctx, state *WizardState) error {
	if state.EntryType == EntryTypeTransfer {
		if !identity.HasAuthorization(c.Context()) {
			return apierr.New(403, apierr.Forbidden, "transfer permission required")
		}
		for _, raw := range []string{state.Form.AccountID, state.Form.ToMoneyAccountID} {
			if raw == "" {
				continue
			}
			id, err := uuid.Parse(raw)
			if err != nil {
				return apierr.New(400, apierr.InvalidID, "invalid transfer account")
			}
			account, err := h.requireTransferAccount(c, id)
			if err != nil {
				return err
			}
			if err = requireSitePermission(c.Context(), account.SiteID, identity.PermFinanceTransfersRecord); err != nil {
				return err
			}
		}
		// Empty transfers still require permission in at least one admitted site.
		if allowed, err := identity.ContextHasPermission(c.Context(), identity.PermFinanceTransfersRecord); (err != nil || !allowed) && !wizardHasTransferPermission(c.Context()) {
			return apierr.New(403, apierr.Forbidden, "transfer permission required")
		}
		return nil
	}
	if err := requireSiteAnyPermission(c.Context(), optionalTrim(state.Form.SiteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	for _, raw := range []string{state.Form.AccountID} {
		if raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				return apierr.New(400, apierr.InvalidID, "invalid account")
			}
			if err = h.requireAccountIDSiteAccess(c.Context(), &id, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
				return err
			}
		}
	}
	return nil
}
func (h Handler) respondWizard(c fiber.Ctx, record wizardRecord) error {
	if record.Discarded {
		return wizardError(ErrExpenseNotFound)
	}
	draft, _, err := h.Store.Draft(c.Context(), record.ID.String())
	if err != nil {
		if record.Status != "draft" {
			return c.JSON(fiber.Map{"id": record.ID.String(), "record_status": record.Status, "wizard_state": record.State, "draft_revision": record.Revision})
		}
		return wizardError(err)
	}
	draft.WizardState = record.State
	draft.DraftRevision = record.Revision
	draft.Type = record.State.EntryType
	draft.Step = record.State.Step
	draft.Title = optionalTrim(record.State.Form.Title)
	return c.JSON(draft)
}
func (h Handler) createWizardDraft(c fiber.Ctx) error {
	req, err := wizardBody(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(req.DraftID)
	if err != nil || id == uuid.Nil {
		return apierr.New(400, apierr.InvalidID, "draft_id UUID is required")
	}
	state, err := decodeWizardState(req.WizardState)
	if err != nil {
		return apierr.New(400, apierr.InvalidBody, err.Error())
	}
	if err = h.authorizeWizard(c, state); err != nil {
		return err
	}
	store, err := h.wizardStore()
	if err != nil {
		return err
	}
	if err = store.createWizard(c.Context(), id, identity.Subject(c), state); err != nil {
		return wizardError(err)
	}
	record, err := store.loadWizard(c.Context(), id)
	if err != nil {
		return wizardError(err)
	}
	c.Status(fiber.StatusCreated)
	return h.respondWizard(c, record)
}
func (h Handler) updateWizardDraft(c fiber.Ctx, record wizardRecord) error {
	req, err := wizardBody(c)
	if err != nil {
		return err
	}
	expected, op, err := wizardOperation(req.ExpectedRevision, req.OperationID)
	if err != nil {
		return err
	}
	state, err := decodeWizardState(req.WizardState)
	if err != nil {
		return apierr.New(400, apierr.InvalidBody, err.Error())
	}
	if err = h.authorizeWizard(c, state); err != nil {
		return err
	}
	store, _ := h.wizardStore()
	saveHash := wizardFingerprint(struct {
		Expected int64        `json:"expected"`
		Op       string       `json:"op"`
		State    *WizardState `json:"state"`
	}{Expected: expected, Op: op.String(), State: state})
	_, err = store.mutateWizard(c.Context(), record.ID, identity.Subject(c), expected, op, "save", saveHash, func(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries, locked wizardRecord) error {
		if wizardFingerprint(record.State) != wizardFingerprint(locked.State) {
			return ErrWizardConflict
		}
		raw, _ := json.Marshal(state)
		// The coordinator increments the revision exactly once.
		return q.SetWizardState(ctx, sqlcgen.SetWizardStateParams{OrgID: tenancy.MustOrg(ctx), ID: record.ID, WizardState: raw})
	})
	if err != nil {
		return wizardError(err)
	}
	saved, err := store.loadWizard(c.Context(), record.ID)
	if err != nil {
		return wizardError(err)
	}
	return h.respondWizard(c, saved)
}
func (h Handler) listWizardDrafts(c fiber.Ctx) error {
	store, ok := h.Store.(*PostgresStore)
	if !ok {
		return apierr.New(503, apierr.ServiceUnavailable, "wizard storage unavailable")
	}
	typ := strings.TrimSpace(c.Query("entry_type"))
	if typ != "" && typ != EntryTypeTransfer && typ != EntryTypeIn && typ != EntryTypeOut {
		return apierr.New(400, apierr.InvalidBody, "invalid entry_type")
	}
	ids, err := store.queries.ListWizardDraftIDs(c.Context(), sqlcgen.ListWizardDraftIDsParams{OrgID: tenancy.MustOrg(c.Context()), Actor: identity.Subject(c), EntryType: typ})
	if err != nil {
		return wizardError(err)
	}
	items := []ExpenseDraft{}
	for _, id := range ids {
		record, err := store.loadWizard(c.Context(), id)
		if err != nil {
			return wizardError(err)
		}
		if err = h.authorizeWizard(c, record.State); err != nil {
			continue
		}
		draft, _, err := h.Store.Draft(c.Context(), id.String())
		if err != nil {
			return wizardError(err)
		}
		draft.WizardState = record.State
		draft.DraftRevision = record.Revision
		draft.Type = record.State.EntryType
		draft.Step = record.State.Step
		draft.Title = optionalTrim(record.State.Form.Title)
		items = append(items, draft)
	}
	return c.JSON(fiber.Map{"items": items, "page": 1, "page_size": 100, "total": len(items)})
}
func wizardHasTransferPermission(ctx context.Context) bool {
	if !identity.HasAuthorization(ctx) {
		return false
	}
	all, sites, err := identity.AllowedSites(ctx, identity.PermFinanceTransfersRecord)
	return err == nil && (all || len(sites) > 0)
}

func (h Handler) maybeWizard(c fiber.Ctx) (wizardRecord, bool, error) {
	store, ok := h.Store.(wizardPersistence)
	if !ok {
		return wizardRecord{}, false, nil
	}
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return wizardRecord{}, false, nil
	}
	record, err := store.loadWizard(c.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return wizardRecord{}, false, nil
	}
	if err != nil {
		return record, false, wizardError(err)
	}
	if record.Actor != identity.Subject(c) {
		return record, true, wizardError(ErrExpenseNotFound)
	}
	if err = h.authorizeWizard(c, record.State); err != nil {
		return record, true, err
	}
	return record, true, nil
}

func expectedRevisionQuery(c fiber.Ctx) *int64 {
	value, err := strconv.ParseInt(c.Query("expected_revision"), 10, 64)
	if err != nil {
		return nil
	}
	return &value
}
