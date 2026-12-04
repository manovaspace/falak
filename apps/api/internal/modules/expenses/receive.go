package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/inbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/quantity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Bill-first purchase subjects (ADR-082). Finance publishes the first two and
// consumes the last two.
const (
	SubjectPurchasePosted  = "finance.purchase.posted"
	SubjectPurchaseVoided  = "finance.purchase.voided"
	SubjectReceiveRecorded = "inventory.receive.recorded"
	SubjectReceiveRefused  = "inventory.receive.refused"
)

// ErrReceiveModuleNotEnabled answers a receive allocation when the organization
// does not have the inventory module. No allocation event is emitted then.
var ErrReceiveModuleNotEnabled = errors.New("expenses: inventory module is not enabled")

// ErrReceiveMalformedEvent is returned for an inventory outcome event that cannot be
// used. The subscriber acknowledges it; a retry cannot make it valid.
var ErrReceiveMalformedEvent = errors.New("expenses: malformed receive outcome event")

// ReceiveAllocation is one receive allocation of a bill line: quantity of the
// line's item put into a location when the goods arrive. Status fields are set
// only in responses: pending until inventory answers, then recorded (with the
// batch and the received quantity) or failed (with the inventory error code).
// Index is assigned by the server from the position in the request list; a
// client value is ignored (finding 3, ADR-082).
type ReceiveAllocation struct {
	Index            int      `json:"index"`
	LocationID       string   `json:"location_id"`
	Quantity         float64  `json:"quantity"`
	Status           string   `json:"status,omitempty"`
	ErrorCode        string   `json:"error_code,omitempty"`
	InventoryBatchID string   `json:"inventory_batch_id,omitempty"`
	ReceivedQuantity *float64 `json:"received_quantity,omitempty"`
}

// ReceiveCheck is one allocation that finance asks inventory to validate.
type ReceiveCheck struct {
	ItemID     uuid.UUID
	LocationID uuid.UUID
}

// ReceiveVerdict is inventory's read-only answer for one check. Refusal is the
// inventory error code, empty when the receive can be recorded. SiteID is the
// location's site for the site-scope rule.
type ReceiveVerdict struct {
	Refusal apierr.Code
	SiteID  *uuid.UUID
}

// ReceivePort is the read-only inventory port for receive allocations. It answers
// ErrReceiveModuleNotEnabled when inventory is not enabled for the organization
// (ADR-082).
type ReceivePort interface {
	ValidateReceive(ctx context.Context, checks []ReceiveCheck) ([]ReceiveVerdict, error)
}

// purchasePostedPayload is the finance.purchase.posted body. It is the producer
// side of the contract that inventory's PurchasePostedPayload reads.
type purchasePostedPayload struct {
	ExpenseID      string               `json:"expense_id"`
	ExpenseVersion int                  `json:"expense_version"`
	Lines          []purchasePostedLine `json:"lines"`
}

type purchasePostedLine struct {
	LineID      string                     `json:"line_id"`
	Allocations []purchasePostedAllocation `json:"allocations"`
}

type purchasePostedAllocation struct {
	Index      int    `json:"index"`
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Quantity   string `json:"quantity"`
}

type purchaseVoidedPayload struct {
	ExpenseID string   `json:"expense_id"`
	LineIDs   []string `json:"line_ids"`
}

// receiveOutcomePayload is the consumer side of inventory.receive.recorded and
// inventory.receive.refused.
type receiveOutcomePayload struct {
	ExpenseID       string  `json:"expense_id"`
	LineID          string  `json:"line_id"`
	AllocationIndex int     `json:"allocation_index"`
	RequestID       string  `json:"request_id"`
	BatchID         *string `json:"batch_id,omitempty"`
	ErrorCode       string  `json:"error_code,omitempty"`
}

// ValidateReceiveAllocations checks the receive allocations of the lines before a
// bill is saved. It requires an out entry, an item on every line with allocations,
// a positive quantity, and the inventory verdict for each allocation. Site scope is
// checked by the caller with the verdict's site.
func ValidateReceiveAllocations(ctx context.Context, port ReceivePort, entryType string, lines []ExpenseLine) ([]ReceiveVerdict, []ReceiveCheck, error) {
	var checks []ReceiveCheck
	for _, line := range lines {
		if len(line.ReceiveAllocations) == 0 {
			continue
		}
		if entryType != EntryTypeOut {
			return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "receive allocations need an out entry")
		}
		if line.ItemID == nil || strings.TrimSpace(*line.ItemID) == "" {
			return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a line with receive allocations needs an item_id")
		}
		itemID, err := uuid.Parse(strings.TrimSpace(*line.ItemID))
		if err != nil || itemID == uuid.Nil {
			return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid line item_id")
		}
		for _, alloc := range line.ReceiveAllocations {
			locationID, err := uuid.Parse(strings.TrimSpace(alloc.LocationID))
			if err != nil || locationID == uuid.Nil {
				return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid receive allocation location_id")
			}
			if _, err := quantity.FromFloat(alloc.Quantity); err != nil || alloc.Quantity <= 0 {
				return nil, nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "receive allocation quantity must be a positive amount")
			}
			checks = append(checks, ReceiveCheck{ItemID: itemID, LocationID: locationID})
		}
	}
	if len(checks) == 0 {
		return nil, nil, nil
	}
	if port == nil {
		return nil, nil, ErrReceiveModuleNotEnabled
	}
	verdicts, err := port.ValidateReceive(ctx, checks)
	if err != nil {
		return nil, nil, err
	}
	if len(verdicts) != len(checks) {
		return nil, nil, fmt.Errorf("expenses: receive port answered %d verdicts for %d checks", len(verdicts), len(checks))
	}
	return verdicts, checks, nil
}

// checkReceiveAllocations asks inventory for the verdict of every receive
// allocation of the bill and applies the request-time rules: a refused allocation
// answers 409 with the inventory code, and each allocation's location site must be
// within the writer's scope (the account use rule, applied to the new path). A
// missing inventory module answers 403 module_not_enabled and nothing is saved.
func (h Handler) checkReceiveAllocations(c fiber.Ctx, entryType string, lines []ExpenseLine) error {
	verdicts, _, err := ValidateReceiveAllocations(c.Context(), h.Receive, entryType, lines)
	if errors.Is(err, ErrReceiveModuleNotEnabled) {
		return apierr.New(fiber.StatusForbidden, apierr.ModuleNotEnabled, "inventory module is not enabled for this organization")
	}
	if err != nil {
		return err
	}
	i := 0
	for _, line := range lines {
		for range line.ReceiveAllocations {
			verdict := verdicts[i]
			i++
			if verdict.Refusal != "" {
				return apierr.New(fiber.StatusConflict, verdict.Refusal, "inventory refused the receive: "+string(verdict.Refusal))
			}
			if err := requireSiteAnyPermission(c, uuidText(verdict.SiteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
				return err
			}
		}
	}
	return nil
}

// insertReceiveAllocationsTx stores the receive allocations of the lines as pending
// rows and emits finance.purchase.posted in the same transaction as the bill. A
// bill without allocations writes nothing here.
func insertReceiveAllocationsTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID, actor string, lines []ExpenseLine) error {
	payload := purchasePostedPayload{ExpenseID: expenseID.String(), ExpenseVersion: 1}
	for _, line := range lines {
		if len(line.ReceiveAllocations) == 0 {
			continue
		}
		lineID, err := uuid.Parse(line.ID)
		if err != nil {
			return fmt.Errorf("expenses: receive line id: %w", err)
		}
		if line.ItemID == nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a line with receive allocations needs an item_id")
		}
		itemID, err := uuid.Parse(*line.ItemID)
		if err != nil {
			return fmt.Errorf("expenses: receive item id: %w", err)
		}
		out := purchasePostedLine{LineID: lineID.String()}
		for index, alloc := range line.ReceiveAllocations {
			locationID, err := uuid.Parse(strings.TrimSpace(alloc.LocationID))
			if err != nil {
				return fmt.Errorf("expenses: receive location id: %w", err)
			}
			qty, err := quantity.FromFloat(alloc.Quantity)
			if err != nil {
				return err
			}
			requestID := refs.ReceiveRequestID(orgID, expenseID, lineID, index)
			if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.receive_allocations
				(org_id, expense_id, line_id, allocation_index, item_id, location_id, quantity, request_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				orgID, expenseID, lineID, index, itemID, locationID, qty, requestID); err != nil {
				return fmt.Errorf("expenses: insert receive allocation: %w", err)
			}
			out.Allocations = append(out.Allocations, purchasePostedAllocation{
				Index: index, ItemID: itemID.String(), LocationID: locationID.String(), Quantity: qty.String(),
			})
		}
		payload.Lines = append(payload.Lines, out)
	}
	if len(payload.Lines) == 0 {
		return nil
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectPurchasePosted, expenseID, orgID, actor, payload)
	if err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, SubjectPurchasePosted, env)
}

// unlinkReceiveAllocationsTx releases the links of a voided bill: its allocations
// are marked unlinked and finance.purchase.voided tells inventory to release its
// side. No stock moves.
func unlinkReceiveAllocationsTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID, actor string) error {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT line_id FROM expenses.receive_allocations
		WHERE org_id=$1 AND expense_id=$2 AND unlinked_at IS NULL`, orgID, expenseID)
	if err != nil {
		return err
	}
	var lineIDs []string
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		lineIDs = append(lineIDs, id.String())
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	if len(lineIDs) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE expenses.receive_allocations SET unlinked_at=now(), updated_at=now()
		WHERE org_id=$1 AND expense_id=$2 AND unlinked_at IS NULL`, orgID, expenseID); err != nil {
		return err
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectPurchaseVoided, expenseID, orgID, actor,
		purchaseVoidedPayload{ExpenseID: expenseID.String(), LineIDs: lineIDs})
	if err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, SubjectPurchaseVoided, env)
}

// loadReceiveAllocations returns the receive allocations of one entry, grouped by
// line id, for the read model.
func loadReceiveAllocations(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, orgID, expenseID uuid.UUID) (map[string][]ReceiveAllocation, error) {
	rows, err := db.QueryContext(ctx, `SELECT line_id, allocation_index, location_id, quantity::text, status,
		COALESCE(error_code,''), COALESCE(inventory_batch_id::text,''), received_quantity::text
		FROM expenses.receive_allocations WHERE org_id=$1 AND expense_id=$2 AND unlinked_at IS NULL
		ORDER BY line_id, allocation_index`, orgID, expenseID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[string][]ReceiveAllocation)
	for rows.Next() {
		var (
			lineID, locationID, qtyText, status, errCode, batchID string
			receivedText                                          sql.NullString
			index                                                 int
		)
		if err := rows.Scan(&lineID, &index, &locationID, &qtyText, &status, &errCode, &batchID, &receivedText); err != nil {
			return nil, err
		}
		qty, err := quantity.Parse(qtyText)
		if err != nil {
			return nil, err
		}
		alloc := ReceiveAllocation{
			Index: index, LocationID: locationID, Quantity: qty.Float64(),
			Status: status, ErrorCode: errCode, InventoryBatchID: batchID,
		}
		if receivedText.Valid {
			received, err := quantity.Parse(receivedText.String)
			if err != nil {
				return nil, err
			}
			value := received.Float64()
			alloc.ReceivedQuantity = &value
		}
		out[lineID] = append(out[lineID], alloc)
	}
	return out, rows.Err()
}

// ApplyReceiveOutcome consumes inventory.receive.recorded and
// inventory.receive.refused. The inbox claim and the allocation update share one
// transaction. The allocation is matched by its deterministic request id, so an
// outcome for an allocation that is unlinked or already recorded changes nothing.
func (s *PostgresStore) ApplyReceiveOutcome(ctx context.Context, env messagebus.Envelope) error {
	org, _, err := inbox.Ownership(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrReceiveMalformedEvent, err)
	}
	if env.Type == SubjectReceiveRecorded && isReceiveFirstOutcome(env.Payload) {
		// Receive first (#621): the record has no bill and is projected as unbilled.
		return s.applyReceiveFirstRecorded(tenancy.WithOrg(ctx, org), env, org)
	}
	var payload receiveOutcomePayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrReceiveMalformedEvent, err)
	}
	requestID, err := uuid.Parse(payload.RequestID)
	if err != nil {
		return fmt.Errorf("%w: request_id", ErrReceiveMalformedEvent)
	}
	ctx = tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaExpenses, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	switch env.Type {
	case SubjectReceiveRecorded:
		if payload.BatchID == nil {
			return fmt.Errorf("%w: batch_id", ErrReceiveMalformedEvent)
		}
		batchID, err := uuid.Parse(*payload.BatchID)
		if err != nil {
			return fmt.Errorf("%w: batch_id", ErrReceiveMalformedEvent)
		}
		_, err = tx.ExecContext(ctx, `UPDATE expenses.receive_allocations
			SET status='recorded', inventory_batch_id=$3, received_quantity=quantity, error_code=NULL, updated_at=now()
			WHERE org_id=$1 AND request_id=$2 AND unlinked_at IS NULL AND status <> 'recorded'`,
			org, requestID, batchID)
		if err != nil {
			return fmt.Errorf("expenses: record receive outcome: %w", err)
		}
	case SubjectReceiveRefused:
		if payload.ErrorCode == "" {
			return fmt.Errorf("%w: error_code", ErrReceiveMalformedEvent)
		}
		_, err = tx.ExecContext(ctx, `UPDATE expenses.receive_allocations
			SET status='failed', error_code=$3, updated_at=now()
			WHERE org_id=$1 AND request_id=$2 AND unlinked_at IS NULL AND status <> 'recorded'`,
			org, requestID, payload.ErrorCode)
		if err != nil {
			return fmt.Errorf("expenses: refuse receive outcome: %w", err)
		}
	default:
		return fmt.Errorf("%w: unexpected subject %s", ErrReceiveMalformedEvent, env.Type)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.reconcileAllocationAfterOutcome(ctx, org, requestID, "system")
	return nil
}

// LogReceiveMalformed records a malformed outcome event before it is acknowledged.
func LogReceiveMalformed(logger *slog.Logger, env messagebus.Envelope, err error) {
	if logger == nil {
		logger = slog.Default()
	}
	logger.Warn("dropping malformed receive outcome event", "subject", env.Type, "envelope_id", env.ID, "error", err.Error())
}

// hasReceiveAllocationsTx reports whether the bill has any receive allocation row,
// linked or unlinked. The row keeps a foreign key to its expense line, so replacing
// the lines would fail on it even after a void (finding 4); the caller refuses.
func hasReceiveAllocationsTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID) (bool, error) {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM expenses.receive_allocations
		WHERE org_id=$1 AND expense_id=$2`, orgID, expenseID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// CorrectReceiveAllocations replaces the allocations of one bill line whose
// allocations were all refused. The allocation rows are updated in place, keeping
// their request ids, and finance.purchase.posted is emitted for that line only. A
// line with a pending or recorded allocation is refused: a pending one could race
// its earlier event, and a recorded one changes only by an inventory adjustment.
func (s *PostgresStore) CorrectReceiveAllocations(ctx context.Context, expenseID, lineID, itemID uuid.UUID, allocs []ReceiveAllocation, actor string) error {
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var recordStatus, entryType string
	if err := tx.QueryRowContext(ctx, `SELECT record_status, type FROM expenses.expenses WHERE org_id=$1 AND id=$2 FOR UPDATE`,
		orgID, expenseID).Scan(&recordStatus, &entryType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrExpenseNotFound
		}
		return err
	}
	if recordStatus != "posted" {
		return ErrExpenseVoided
	}
	rows, err := tx.QueryContext(ctx, `SELECT allocation_index, status FROM expenses.receive_allocations
		WHERE org_id=$1 AND expense_id=$2 AND line_id=$3 AND unlinked_at IS NULL ORDER BY allocation_index`, orgID, expenseID, lineID)
	if err != nil {
		return err
	}
	var existing []string
	for rows.Next() {
		var index int
		var status string
		if err := rows.Scan(&index, &status); err != nil {
			_ = rows.Close()
			return err
		}
		if status != "failed" {
			_ = rows.Close()
			return ErrReceiveNotCorrectable
		}
		existing = append(existing, status)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	if len(existing) == 0 {
		return ErrReceiveNotCorrectable
	}
	if len(existing) != len(allocs) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a correction keeps the number of allocations of the line")
	}
	payload := purchasePostedLine{LineID: lineID.String()}
	for i, alloc := range allocs {
		locationID, err := uuid.Parse(strings.TrimSpace(alloc.LocationID))
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid receive allocation location_id")
		}
		qty, err := quantity.FromFloat(alloc.Quantity)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "receive allocation quantity must be a positive amount")
		}
		res, err := tx.ExecContext(ctx, `UPDATE expenses.receive_allocations
			SET item_id=$5, location_id=$6, quantity=$7, status='pending', error_code=NULL, updated_at=now()
			WHERE org_id=$1 AND expense_id=$2 AND line_id=$3 AND allocation_index=$4 AND unlinked_at IS NULL AND status='failed'`,
			orgID, expenseID, lineID, i, itemID, locationID, qty)
		if err != nil {
			return fmt.Errorf("expenses: correct receive allocation: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrReceiveNotCorrectable
		}
		payload.Allocations = append(payload.Allocations, purchasePostedAllocation{
			Index: i, ItemID: itemID.String(), LocationID: locationID.String(), Quantity: qty.String(),
		})
	}
	// A correction is an edit of the bill: it appends an updated revision and bumps
	// the version like any other entry change (finance history pattern, finding 6).
	// The revision stores the expense as it now stands, so the history reads the
	// same snapshot it reads for any other revision. The edit itself is in details.
	state, err := expenseSnapshotTx(ctx, tx, orgID, expenseID)
	if err != nil {
		return err
	}
	result, err := expenseRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           orgID,
		EntityID:        expenseID,
		Action:          revisions.ActionUpdated,
		Actor:           actor,
		Before:          state,
		After:           state,
		RecordUnchanged: true,
		Details: map[string]any{"receive_correction": map[string]any{
			"line_id": lineID.String(), "allocations": payload.Allocations,
		}},
	})
	if err != nil {
		return mapRecorderError(err)
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectPurchasePosted, expenseID, orgID, actor, purchasePostedPayload{
		ExpenseID: expenseID.String(), ExpenseVersion: result.Version, Lines: []purchasePostedLine{payload},
	})
	if err != nil {
		return err
	}
	if err := outbox.Insert(ctx, tx, SubjectPurchasePosted, env); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.ReconcileBillLinesAfterCommit(ctx, orgID, expenseID, []uuid.UUID{lineID}, nil, actor)
	return nil
}

// correctReceiveAllocationsRequest is the body of PUT .../receive-allocations. The
// list replaces the refused allocations of the line, in order.
type correctReceiveAllocationsRequest struct {
	Allocations []ReceiveAllocation `json:"allocations"`
}

// correctReceiveAllocations is PUT /entries/:id/lines/:lineId/receive-allocations.
// It runs the same request-time checks as a new bill and then re-emits the posted
// event for that line only.
func (h Handler) correctReceiveAllocations(c fiber.Ctx) error {
	if err := h.refusePayrollEntry(c, c.Params("id")); err != nil {
		return err
	}
	entry, err := h.findEntry(c)
	if err != nil {
		return err
	}
	// The same entry-level write rule as the entry update route: a caller with
	// write on the entry's site, or write.own on an entry it uploaded. Anyone else
	// gets the masked not-found answer before the body is read (finding 2).
	if err := requireSiteEntryAccess(c, entry.SiteID, entry.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return err
	}
	if entry.RecordStatus == "void" {
		return apierr.New(fiber.StatusConflict, apierr.ExpenseVoided, ErrExpenseVoided.Error())
	}
	lineID, err := uuid.Parse(c.Params("lineId"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid line ID")
	}
	if entry.Type != EntryTypeOut {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "receive allocations need an out entry")
	}
	var line *ExpenseLine
	for i := range entry.Lines {
		if entry.Lines[i].ID == lineID.String() {
			line = &entry.Lines[i]
		}
	}
	if line == nil || line.ItemID == nil {
		return apierr.New(fiber.StatusNotFound, apierr.InvalidRequest, "expense line with an item not found")
	}
	var request correctReceiveAllocationsRequest
	if err := json.Unmarshal(c.Body(), &request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "allocations must be a JSON object")
	}
	candidate := ExpenseLine{ID: line.ID, ItemID: line.ItemID, ReceiveAllocations: request.Allocations}
	if err := h.checkReceiveAllocations(c, EntryTypeOut, []ExpenseLine{candidate}); err != nil {
		return err
	}
	itemID, err := uuid.Parse(*line.ItemID)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid line item_id")
	}
	entryID, err := uuid.Parse(entry.ID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "invalid stored entry id")
	}
	if err := h.Store.CorrectReceiveAllocations(c.Context(), entryID, lineID, itemID, request.Allocations, identity.Subject(c)); err != nil {
		return paymentError(err, "unable to correct receive allocations")
	}
	updated, err := h.Store.Entry(c.Context(), entry.ID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load entry")
	}
	return c.JSON(maskEntryForCaller(c, h.populateEntryAllowedActions(c, updated)))
}

// rejectReceiveAllocationsOutsideCreate refuses receive allocations on any write
// other than creating a posted bill. Drafts, line edits and the legacy expense
// routes do not record allocations, so accepting them would drop the quantities
// without a trace. Corrections go through the receive allocation route.
func rejectReceiveAllocationsOutsideCreate(lines []ExpenseLine) error {
	for _, line := range lines {
		if len(line.ReceiveAllocations) > 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest,
				"receive allocations are recorded when a bill is created; correct them through the receive allocation route")
		}
	}
	return nil
}
