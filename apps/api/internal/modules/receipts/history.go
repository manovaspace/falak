package receipts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Revision is one entry of a receipt's version history. Snapshot is set only on
// the single-revision read; the list omits it.
type Revision struct {
	Revision       int                `json:"revision"`
	ParentRevision *int               `json:"parent_revision"`
	RestoredFrom   *int               `json:"restored_from"`
	Action         string             `json:"action"`
	Actor          RevisionActor      `json:"actor"`
	CreatedAt      time.Time          `json:"created_at"`
	Changes        []revisions.Change `json:"changes"`
	Details        map[string]any     `json:"details,omitempty"`
	Snapshot       map[string]any     `json:"snapshot,omitempty"`
}

// RevisionActor names the subject that made a change. Name is resolved through
// the identity port when the revision is read and is empty when it is unknown.
type RevisionActor struct {
	Subject string `json:"subject"`
	Name    string `json:"name"`
}

// receiptSnapshot is the editable state of a receipt that a revision stores.
// Every key is always present, so a stored snapshot has the same shape as a
// fresh one and a diff never reports a missing key as a change.
type receiptSnapshot struct {
	Title          *string        `json:"title"`
	CategoryID     string         `json:"category_id"`
	Amount         string         `json:"amount"`
	Quantity       *string        `json:"quantity"`
	QuantityUnit   *string        `json:"quantity_unit"`
	Notes          *string        `json:"notes"`
	PurchaseAt     string         `json:"purchase_at"`
	DueOn          *string        `json:"due_on"`
	PayerAccountID *string        `json:"payer_account_id"`
	ReceiverID     *string        `json:"receiver_id"`
	Extras         map[string]any `json:"extras"`
	Lines          []snapshotLine `json:"lines"`
}

// snapshotLine is one receipt line without its row identifiers, which differ
// between the stored line and the edit that writes it. The total is derived the
// way replaceReceiptLines derives it, so an edit and the stored line compare equal.
type snapshotLine struct {
	ItemID      *string        `json:"item_id"`
	Description string         `json:"description"`
	Quantity    float64        `json:"quantity"`
	UnitPrice   float64        `json:"unit_price"`
	TotalPrice  float64        `json:"total_price"`
	Extras      map[string]any `json:"extras"`
}

// snapshotOf builds the editable state of a receipt. Amount and quantity are
// trimmed of trailing zeros and identifiers are canonical, so the same value
// written two ways (125.5 and 125.50000000) is one value in a diff.
func snapshotOf(r Receipt) receiptSnapshot {
	extras := r.Extras
	if extras == nil {
		extras = map[string]any{}
	}
	lines := make([]snapshotLine, 0, len(r.Lines))
	for _, line := range r.Lines {
		lines = append(lines, snapshotLineOf(line))
	}
	var quantity *string
	if r.Quantity != nil {
		trimmed := trimToman(*r.Quantity)
		quantity = &trimmed
	}
	return receiptSnapshot{
		Title:          r.Title,
		CategoryID:     canonicalUUID(r.CategoryID),
		Amount:         trimToman(r.EnteredAmount),
		Quantity:       quantity,
		QuantityUnit:   r.QuantityUnit,
		Notes:          r.Notes,
		PurchaseAt:     r.PurchaseAt.UTC().Format(time.RFC3339Nano),
		DueOn:          r.DueOn,
		PayerAccountID: canonicalOptionalUUID(r.PayerAccountID),
		ReceiverID:     canonicalOptionalUUID(r.ReceiverID),
		Extras:         extras,
		Lines:          lines,
	}
}

func snapshotLineOf(line ReceiptLine) snapshotLine {
	total := line.TotalPrice
	if total == 0 && line.Quantity != 0 && line.UnitPrice != 0 {
		total = line.Quantity * line.UnitPrice
	}
	extras := line.Extras
	if extras == nil {
		extras = map[string]any{}
	}
	return snapshotLine{
		ItemID:      canonicalOptionalUUID(line.ItemID),
		Description: line.Description,
		Quantity:    line.Quantity,
		UnitPrice:   line.UnitPrice,
		TotalPrice:  total,
		Extras:      extras,
	}
}

// canonicalUUID returns the lowercase canonical form of a UUID string, or the
// input unchanged when it is not a UUID (validation has already refused those).
func canonicalUUID(value string) string {
	if parsed, err := uuid.Parse(value); err == nil {
		return parsed.String()
	}
	return value
}

// canonicalOptionalUUID maps nil and a blank string to nil, and any other value
// to its canonical form.
func canonicalOptionalUUID(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	canonical := canonicalUUID(strings.TrimSpace(*value))
	return &canonical
}

// asMap converts the snapshot to the generic form the revisions package diffs
// and the API returns. Numbers keep their text through UseNumber, so the
// comparison and the stored JSON stay exact.
func (s receiptSnapshot) asMap() (map[string]any, error) {
	encoded, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return decodeSnapshotMap(encoded)
}

func decodeSnapshotMap(raw []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var values map[string]any
	if err := decoder.Decode(&values); err != nil {
		return nil, err
	}
	if values == nil {
		values = map[string]any{}
	}
	return values, nil
}

// snapshotFromMap reads a stored snapshot back into the typed form a restore is
// built from.
func snapshotFromMap(values map[string]any) (receiptSnapshot, error) {
	encoded, err := json.Marshal(values)
	if err != nil {
		return receiptSnapshot{}, err
	}
	var snapshot receiptSnapshot
	if err := json.Unmarshal(encoded, &snapshot); err != nil {
		return receiptSnapshot{}, err
	}
	return snapshot, nil
}

// updateFromSnapshot builds the full edit that makes a receipt match a snapshot.
// Every editable field is set, including the nullable ones, so applying it does
// not depend on the receipt's current state.
func updateFromSnapshot(snapshot receiptSnapshot) (ReceiptUpdate, error) {
	categoryID, err := uuid.Parse(snapshot.CategoryID)
	if err != nil {
		return ReceiptUpdate{}, err
	}
	minor, err := toMinorUnits(snapshot.Amount)
	if err != nil {
		return ReceiptUpdate{}, err
	}
	purchaseAt, err := time.Parse(time.RFC3339Nano, snapshot.PurchaseAt)
	if err != nil {
		return ReceiptUpdate{}, err
	}
	update := ReceiptUpdate{
		Title:            snapshot.Title,
		CategoryID:       categoryID.String(),
		EnteredAmount:    snapshot.Amount,
		AmountMinorUnits: minor,
		Quantity:         snapshot.Quantity,
		QuantityUnit:     snapshot.QuantityUnit,
		Notes:            snapshot.Notes,
		PurchaseAt:       purchaseAt.UTC(),
		SetDueOn:         true,
		SetPayerAccount:  true,
		SetReceiverID:    true,
		SetExtras:        true,
		Extras:           snapshot.Extras,
		SetLines:         true,
	}
	if snapshot.DueOn != nil {
		dueOn, err := time.Parse("2006-01-02", *snapshot.DueOn)
		if err != nil {
			return ReceiptUpdate{}, err
		}
		update.DueOn = &dueOn
	}
	if snapshot.PayerAccountID != nil {
		payer, err := uuid.Parse(*snapshot.PayerAccountID)
		if err != nil {
			return ReceiptUpdate{}, err
		}
		update.PayerAccountID = &payer
	}
	if snapshot.ReceiverID != nil {
		receiver, err := uuid.Parse(*snapshot.ReceiverID)
		if err != nil {
			return ReceiptUpdate{}, err
		}
		update.ReceiverID = &receiver
	}
	update.Lines = make([]ReceiptLine, 0, len(snapshot.Lines))
	for _, line := range snapshot.Lines {
		update.Lines = append(update.Lines, ReceiptLine{
			ItemID:      line.ItemID,
			Description: line.Description,
			Quantity:    line.Quantity,
			UnitPrice:   line.UnitPrice,
			TotalPrice:  line.TotalPrice,
			Extras:      line.Extras,
		})
	}
	return update, nil
}

// revisionRow is one revision as written to receipts.receipt_revisions.
type revisionRow struct {
	Revision     int
	Parent       *int
	RestoredFrom *int
	Action       string
	Actor        string
	CreatedAt    *time.Time
	Changes      []revisions.Change
	Details      map[string]any
	Snapshot     map[string]any
}

// insertRevision writes one revision row inside tx. A nil CreatedAt takes the
// database clock; the baseline revision passes the receipt's creation time.
func insertRevision(ctx context.Context, tx *sql.Tx, orgID, receiptID uuid.UUID, row revisionRow) error {
	snapshot, err := json.Marshal(row.Snapshot)
	if err != nil {
		return err
	}
	changes := row.Changes
	if changes == nil {
		changes = []revisions.Change{}
	}
	changesJSON, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	var details sql.NullString
	if row.Details != nil {
		encoded, err := json.Marshal(row.Details)
		if err != nil {
			return err
		}
		details = sql.NullString{String: string(encoded), Valid: true}
	}
	var createdAt sql.NullTime
	if row.CreatedAt != nil {
		createdAt = sql.NullTime{Time: *row.CreatedAt, Valid: true}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO receipts.receipt_revisions(id,org_id,receipt_id,revision,parent_revision,restored_from,action,actor_subject,created_at,snapshot,changes,details) VALUES($1,$2,$3,$4,$5,$6,$7,$8,COALESCE($9,now()),$10,$11,$12)`,
		uuid.New(), orgID, receiptID, row.Revision, optionalInt(row.Parent), optionalInt(row.RestoredFrom),
		row.Action, row.Actor, createdAt, string(snapshot), string(changesJSON), details)
	return err
}

// optionalInt binds a nullable integer: nil is NULL.
func optionalInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

// revisionEntry is one revision appended to a receipt's history.
type revisionEntry struct {
	Action       string
	RestoredFrom *int
	Actor        string
	Changes      []revisions.Change
	Details      map[string]any
	// Snapshot is the receipt's state after the action.
	Snapshot map[string]any
}

// appendRevision appends the next revision of a receipt inside tx and sets the
// receipt's version to it. The caller holds the receipt's row lock. A receipt
// with no revision rows gets a baseline first (revision 1, created, the uploader,
// the receipt's creation time, and before, the state before this change), so
// every version the receipt has reached has a row. The new revision is the
// version plus one and its parent is the version it replaced.
func appendRevision(ctx context.Context, tx *sql.Tx, orgID, receiptID uuid.UUID, before map[string]any, entry revisionEntry) (int, error) {
	var version int
	var uploader string
	var createdAt time.Time
	err := tx.QueryRowContext(ctx, `SELECT version,uploader_subject,created_at FROM receipts.receipts WHERE org_id=$1 AND id=$2`, orgID, receiptID).Scan(&version, &uploader, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrReceiptNotFound
	}
	if err != nil {
		return 0, err
	}
	var rows int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM receipts.receipt_revisions WHERE org_id=$1 AND receipt_id=$2`, orgID, receiptID).Scan(&rows); err != nil {
		return 0, err
	}
	if rows == 0 {
		baselineTime := createdAt
		if err := insertRevision(ctx, tx, orgID, receiptID, revisionRow{
			Revision: 1, Action: revisions.ActionCreated, Actor: uploader, CreatedAt: &baselineTime,
			Snapshot: before,
		}); err != nil {
			return 0, err
		}
	}
	next := version + 1
	parent := version
	if err := insertRevision(ctx, tx, orgID, receiptID, revisionRow{
		Revision: next, Parent: &parent, RestoredFrom: entry.RestoredFrom, Action: entry.Action,
		Actor: entry.Actor, Changes: entry.Changes, Details: entry.Details, Snapshot: entry.Snapshot,
	}); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE receipts.receipts SET version=$3 WHERE org_id=$1 AND id=$2`, orgID, receiptID, next); err != nil {
		return 0, err
	}
	return next, nil
}

// loadReceiptStateTx reads a receipt's editable state inside tx, with its lines.
// It never uses the pool, so it is safe under a receipt lock on a one-connection pool.
func loadReceiptStateTx(ctx context.Context, tx *sql.Tx, orgID, receiptID uuid.UUID) (Receipt, error) {
	item, _, err := scanReceipt(tx.QueryRowContext(ctx, receiptSelect+` WHERE r.org_id=$1 AND r.id=$2`, orgID, receiptID))
	if errors.Is(err, sql.ErrNoRows) {
		return Receipt{}, ErrReceiptNotFound
	}
	if err != nil {
		return Receipt{}, err
	}
	lines, err := loadReceiptLines(ctx, tx, item.ID)
	if err != nil {
		return Receipt{}, err
	}
	item.Lines = lines
	return item, nil
}

// receiptSnapshotTx returns the generic snapshot of a receipt's current state,
// read inside tx.
func receiptSnapshotTx(ctx context.Context, tx *sql.Tx, orgID, receiptID uuid.UUID) (map[string]any, error) {
	state, err := loadReceiptStateTx(ctx, tx, orgID, receiptID)
	if err != nil {
		return nil, err
	}
	return snapshotOf(state).asMap()
}

// ListRevisions returns one page of the receipt's history, newest first. A
// receipt with no revision rows reads as one synthesized created revision from
// its current baseline.
func (s *PostgresStore) ListRevisions(ctx context.Context, receiptID string, limit, offset int) ([]Revision, int, error) {
	orgID := tenancy.MustOrg(ctx)
	id, err := uuid.Parse(receiptID)
	if err != nil {
		return nil, 0, errInvalidReceiptID
	}
	uploader, createdAt, err := s.receiptBaseline(ctx, orgID, id)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM receipts.receipt_revisions WHERE org_id=$1 AND receipt_id=$2`, orgID, id).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		items := []Revision{}
		if offset == 0 && limit >= 1 {
			items = append(items, synthesizedRevision(uploader, createdAt))
		}
		if err := s.applyRevisionNames(ctx, items); err != nil {
			return nil, 0, err
		}
		return items, 1, nil
	}
	rows, err := s.db.QueryContext(ctx, revisionSelect+` WHERE org_id=$1 AND receipt_id=$2 ORDER BY revision DESC LIMIT $3 OFFSET $4`, orgID, id, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	items := make([]Revision, 0)
	for rows.Next() {
		item, err := scanRevision(rows)
		if err != nil {
			_ = rows.Close()
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, 0, err
	}
	// Release the connection before resolving names through the identity port.
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	if err := s.applyRevisionNames(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// Revision returns one revision with its snapshot. When the receipt has no
// revision rows, revision 1 is the synthesized created revision and its snapshot
// is the receipt's current state.
func (s *PostgresStore) Revision(ctx context.Context, receiptID string, revision int) (Revision, error) {
	orgID := tenancy.MustOrg(ctx)
	id, err := uuid.Parse(receiptID)
	if err != nil {
		return Revision{}, errInvalidReceiptID
	}
	uploader, createdAt, err := s.receiptBaseline(ctx, orgID, id)
	if err != nil {
		return Revision{}, err
	}
	if revision < 1 {
		return Revision{}, ErrRevisionNotFound
	}
	item, err := scanRevisionDetail(s.db.QueryRowContext(ctx, `SELECT `+revisionColumns+`,snapshot FROM receipts.receipt_revisions WHERE org_id=$1 AND receipt_id=$2 AND revision=$3`, orgID, id, revision))
	if err == nil {
		return s.revisionWithName(ctx, item)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Revision{}, err
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM receipts.receipt_revisions WHERE org_id=$1 AND receipt_id=$2`, orgID, id).Scan(&total); err != nil {
		return Revision{}, err
	}
	if total != 0 || revision != 1 {
		return Revision{}, ErrRevisionNotFound
	}
	current, _, err := loadReceipt(ctx, s.db, id.String())
	if err != nil {
		return Revision{}, err
	}
	snapshot, err := snapshotOf(current).asMap()
	if err != nil {
		return Revision{}, err
	}
	item = synthesizedRevision(uploader, createdAt)
	item.Snapshot = snapshot
	return s.revisionWithName(ctx, item)
}

// RestoreRevision applies the edit built from an older revision. The edit runs
// through applyReceiptUpdate, so the version check, the paid-total rule and the
// no-change rule are the same as an ordinary edit. A changed receipt appends a
// "restored" revision that names the revision it copied.
func (s *PostgresStore) RestoreRevision(ctx context.Context, input RestoreInput) error {
	orgID := tenancy.MustOrg(ctx)
	edit := input.Edit
	edit.ID = input.ReceiptID
	edit.ExpectedVersion = input.ExpectedVersion
	edit.Actor = input.Actor
	restoredFrom := input.Revision
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := applyReceiptUpdate(ctx, tx, orgID, edit, revisionEntry{
		Action: revisions.ActionRestored, RestoredFrom: &restoredFrom, Actor: input.Actor,
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// receiptBaseline returns who created the receipt and when, the source of the
// synthesized revision. A receipt that does not exist in the organization is
// ErrReceiptNotFound.
func (s *PostgresStore) receiptBaseline(ctx context.Context, orgID, receiptID uuid.UUID) (string, time.Time, error) {
	var uploader string
	var createdAt time.Time
	err := s.db.QueryRowContext(ctx, `SELECT uploader_subject,created_at FROM receipts.receipts WHERE org_id=$1 AND id=$2`, orgID, receiptID).Scan(&uploader, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, ErrReceiptNotFound
	}
	if err != nil {
		return "", time.Time{}, err
	}
	return uploader, createdAt, nil
}

// synthesizedRevision is the created revision a receipt without history reads as.
func synthesizedRevision(uploader string, createdAt time.Time) Revision {
	return Revision{
		Revision:  1,
		Action:    revisions.ActionCreated,
		Actor:     RevisionActor{Subject: uploader},
		CreatedAt: createdAt,
		Changes:   []revisions.Change{},
	}
}

// revisionColumns are the summary columns of a revision, which the list and the
// single-revision read both return. The single read adds the snapshot.
const revisionColumns = `revision,parent_revision,restored_from,action,actor_subject,created_at,changes,details`

const revisionSelect = `SELECT ` + revisionColumns + ` FROM receipts.receipt_revisions`

// scanRevision reads one row selected by revisionSelect.
func scanRevision(scanner interface{ Scan(...any) error }) (Revision, error) {
	var item Revision
	var parent, restored sql.NullInt64
	var changes, details []byte
	if err := scanner.Scan(&item.Revision, &parent, &restored, &item.Action, &item.Actor.Subject, &item.CreatedAt, &changes, &details); err != nil {
		return Revision{}, err
	}
	return decodeRevisionColumns(item, parent, restored, changes, details)
}

// scanRevisionDetail reads a row selected by revisionSelect with the snapshot
// column appended.
func scanRevisionDetail(scanner interface{ Scan(...any) error }) (Revision, error) {
	var item Revision
	var parent, restored sql.NullInt64
	var changes, details, snapshotRaw []byte
	if err := scanner.Scan(&item.Revision, &parent, &restored, &item.Action, &item.Actor.Subject, &item.CreatedAt, &changes, &details, &snapshotRaw); err != nil {
		return Revision{}, err
	}
	item, err := decodeRevisionColumns(item, parent, restored, changes, details)
	if err != nil {
		return Revision{}, err
	}
	item.Snapshot, err = decodeSnapshotMap(snapshotRaw)
	if err != nil {
		return Revision{}, err
	}
	return item, nil
}

func decodeRevisionColumns(item Revision, parent, restored sql.NullInt64, changes, details []byte) (Revision, error) {
	if parent.Valid {
		value := int(parent.Int64)
		item.ParentRevision = &value
	}
	if restored.Valid {
		value := int(restored.Int64)
		item.RestoredFrom = &value
	}
	item.Changes = []revisions.Change{}
	if len(changes) > 0 {
		if err := json.Unmarshal(changes, &item.Changes); err != nil {
			return Revision{}, err
		}
	}
	if item.Changes == nil {
		item.Changes = []revisions.Change{}
	}
	if len(details) > 0 {
		values, err := decodeSnapshotMap(details)
		if err != nil {
			return Revision{}, err
		}
		item.Details = values
	}
	return item, nil
}

// applyRevisionNames resolves the actor name of each revision in one identity call.
func (s *PostgresStore) applyRevisionNames(ctx context.Context, items []Revision) error {
	if len(items) == 0 {
		return nil
	}
	subjects := make([]string, 0, len(items))
	for _, item := range items {
		subjects = append(subjects, item.Actor.Subject)
	}
	names, err := s.displayNames(ctx, subjects)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Actor.Name = names[items[i].Actor.Subject]
	}
	return nil
}

func (s *PostgresStore) revisionWithName(ctx context.Context, item Revision) (Revision, error) {
	items := []Revision{item}
	if err := s.applyRevisionNames(ctx, items); err != nil {
		return Revision{}, err
	}
	return items[0], nil
}
