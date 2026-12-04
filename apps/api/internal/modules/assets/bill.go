package assets

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/inbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Subjects of the bill-driven asset flow (manovaspace/falak#624). The assets module
// consumes the first two and publishes the third. Finance answers the third with
// a draft in entry only; the assets module never touches money.
const (
	SubjectAssetLinePosted = "finance.asset_line.posted"
	SubjectAssetLineVoided = "finance.asset_line.voided"
	SubjectAssetDisposed   = "assets.asset.disposed"
)

// Draft states (asset_drafts.status).
const (
	DraftOpen      = "open"
	DraftCompleted = "completed"
	DraftDismissed = "dismissed"
	DraftUnlinked  = "unlinked"
)

// Link relations (assets.links.relation).
const (
	RelationAcquiredFrom = "acquired_from"
	RelationRepairs      = "repairs"
	RelationImproves     = "improves"
)

// Bill line kinds as finance sends them.
const (
	lineKindRegister    = "register"
	lineKindRepair      = "repair"
	lineKindImprovement = "improvement"
)

// Event kinds added for bill-driven changes.
const (
	EventRepaired  = "repaired"
	EventImproved  = "improved"
	EventServiced  = "serviced"
	EventUnlinked  = "unlinked"
	EventCompleted = "completed"
)

// ErrDraftNotOpen reports an attempt to complete or dismiss a draft that was already
// decided, unlinked by a void, or never open.
var ErrDraftNotOpen = errors.New("assets: draft is not open")

// ErrMalformedEvent is returned for a finance event that cannot be used. The
// subscriber acknowledges it; a retry cannot make it valid.
var ErrMalformedEvent = errors.New("assets: malformed asset event")

// ErrCodeExhausted reports that no free asset code was found after several tries.
var ErrCodeExhausted = errors.New("assets: no free asset code")

// Draft is one draft asset («دارایی ثبت‌نشده») created from a bill line.
type Draft struct {
	ID              uuid.UUID  `json:"id"`
	SourceExpenseID uuid.UUID  `json:"source_expense_id"`
	SourceLineID    uuid.UUID  `json:"source_line_id"`
	UnitIndex       int32      `json:"unit_index"`
	SiteID          uuid.UUID  `json:"site_id"`
	Description     string     `json:"description"`
	Quantity        int32      `json:"quantity"`
	Split           string     `json:"split"`
	CostMinorUnits  *int64     `json:"cost_minor_units"`
	CostMasked      bool       `json:"cost_masked"`
	CurrencyCode    string     `json:"currency_code"`
	AcquiredOn      string     `json:"acquired_on"`
	SellerPartyID   *uuid.UUID `json:"seller_party_id"`
	Status          string     `json:"status"`
	AssetID         *uuid.UUID `json:"asset_id"`
	Version         int        `json:"version"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Link is one reference from an asset to a bill line (acquisition, repair or
// improvement). WarrantyCovered is set on repairs made while the warranty ran.
type Link struct {
	ID               uuid.UUID  `json:"id"`
	AssetID          uuid.UUID  `json:"asset_id"`
	Relation         string     `json:"relation"`
	RemoteExpenseID  uuid.UUID  `json:"remote_expense_id"`
	RemoteLineID     uuid.UUID  `json:"remote_line_id"`
	AmountMinorUnits *int64     `json:"amount_minor_units"`
	CostMasked       bool       `json:"cost_masked"`
	CurrencyCode     *string    `json:"currency_code"`
	OccurredOn       string     `json:"occurred_on"`
	PartyID          *uuid.UUID `json:"party_id"`
	WarrantyCovered  bool       `json:"warranty_covered"`
	CreatedAt        time.Time  `json:"created_at"`
	UnlinkedAt       *time.Time `json:"unlinked_at"`
	UnlinkedReason   *string    `json:"unlinked_reason"`
}

// Reminder is one warranty or service date inside the horizon.
type Reminder struct {
	AssetID  uuid.UUID `json:"asset_id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	SiteID   uuid.UUID `json:"site_id"`
	Kind     string    `json:"kind"`
	DueOn    string    `json:"due_on"`
	DaysLeft int       `json:"days_left"`
}

// CompleteInput is what a manager adds when a draft becomes an asset. The code is
// never supplied: the server assigns it.
type CompleteInput struct {
	ClassID          uuid.UUID
	Name             *string
	Brand            *string
	Model            *string
	Serial           *string
	LocationLabel    *string
	CustodianPartyID *uuid.UUID
	WarrantyUntil    *string
}

// SaleInput is the price and buyer of a sale. Amount is in rials, the minor unit of
// expense entries.
type SaleInput struct {
	AmountMinorUnits *int64
	BuyerPartyID     *uuid.UUID
}

// BillStore is the bill-driven part of the assets store. The handler takes it as a
// separate port so the classes and assets store stays what it was.
type BillStore interface {
	ListDrafts(ctx context.Context, scope SiteScopeFilter) ([]Draft, error)
	GetDraft(ctx context.Context, id uuid.UUID) (Draft, error)
	CompleteDraft(ctx context.Context, id uuid.UUID, in CompleteInput, actor string) (Asset, error)
	DismissDraft(ctx context.Context, id uuid.UUID, actor string) (Draft, error)
	ListLinks(ctx context.Context, assetID uuid.UUID) ([]Link, error)
	Reminders(ctx context.Context, scope SiteScopeFilter, today time.Time, withinDays int) ([]Reminder, error)
	DisposeAsset(ctx context.Context, id uuid.UUID, m Mutation, sale SaleInput) (Asset, error)
}

// assetLinePostedPayload is the consumer side of finance.asset_line.posted. The
// producer keeps its own copy of the struct; neither package imports the other.
type assetLinePostedPayload struct {
	ExpenseID     string                `json:"expense_id"`
	OccurredOn    string                `json:"occurred_on"`
	CurrencyCode  string                `json:"currency_code"`
	SellerPartyID *string               `json:"seller_party_id,omitempty"`
	Lines         []assetLinePostedLine `json:"lines"`
}

type assetLinePostedLine struct {
	LineID           string  `json:"line_id"`
	Kind             string  `json:"kind"`
	Description      string  `json:"description"`
	Quantity         int     `json:"quantity"`
	Split            string  `json:"split"`
	SiteID           string  `json:"site_id"`
	AssetID          *string `json:"asset_id,omitempty"`
	AmountMinorUnits string  `json:"amount_minor_units"`
}

type assetLineVoidedPayload struct {
	ExpenseID string   `json:"expense_id"`
	LineIDs   []string `json:"line_ids"`
}

// assetDisposedPayload is what the disposal publishes. Finance reads it and drafts
// an in entry only for a sale with a positive price.
type assetDisposedPayload struct {
	AssetID              string  `json:"asset_id"`
	Name                 string  `json:"name"`
	SiteID               string  `json:"site_id"`
	DisposalKind         string  `json:"disposal_kind"`
	DisposedOn           string  `json:"disposed_on"`
	SaleAmountMinorUnits *string `json:"sale_amount_minor_units,omitempty"`
	CurrencyCode         *string `json:"currency_code,omitempty"`
	BuyerPartyID         *string `json:"buyer_party_id,omitempty"`
}

// ApplyAssetLinePosted consumes finance.asset_line.posted. The inbox claim, the
// drafts, the links and the cost recomputation share one transaction. Replays are
// no-ops (inbox), a re-emitted line is a no-op (deterministic draft ids and the
// unique link key), and a line voided before this event is skipped (tombstone).
func (s *PostgresStore) ApplyAssetLinePosted(ctx context.Context, env messagebus.Envelope) error {
	org, actor, err := inbox.Ownership(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	var payload assetLinePostedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	expenseID, err := uuid.Parse(payload.ExpenseID)
	if err != nil {
		return fmt.Errorf("%w: expense_id", ErrMalformedEvent)
	}
	occurred, err := time.Parse(time.DateOnly, payload.OccurredOn)
	if err != nil {
		return fmt.Errorf("%w: occurred_on", ErrMalformedEvent)
	}
	var seller *uuid.UUID
	if payload.SellerPartyID != nil && *payload.SellerPartyID != "" {
		id, err := uuid.Parse(*payload.SellerPartyID)
		if err != nil {
			return fmt.Errorf("%w: seller_party_id", ErrMalformedEvent)
		}
		seller = &id
	}
	ctx = tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// The bill's lock comes first: the void consumer of the same bill must not read
	// the tombstones or the drafts of this transaction before it commits.
	if err := lockBillTx(ctx, tx, org, expenseID); err != nil {
		return err
	}
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaAssets, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	q := sqlcgen.New(tx)
	// The assets the repairs and improvements name are locked before any link is
	// written or any cost recomputed (see lockAssetsTx).
	if err := lockAssetsTx(ctx, q, org, payloadAssetIDs(payload)); err != nil {
		return err
	}
	touched := map[uuid.UUID]bool{}
	for _, line := range payload.Lines {
		lineID, err := uuid.Parse(line.LineID)
		if err != nil {
			return fmt.Errorf("%w: line_id", ErrMalformedEvent)
		}
		siteID, err := uuid.Parse(line.SiteID)
		if err != nil {
			return fmt.Errorf("%w: site_id", ErrMalformedEvent)
		}
		amount, err := strconv.ParseInt(strings.TrimSpace(line.AmountMinorUnits), 10, 64)
		if err != nil || amount < 0 {
			return fmt.Errorf("%w: amount_minor_units", ErrMalformedEvent)
		}
		voided, err := lineVoidedTx(ctx, q, org, lineID)
		if err != nil {
			return err
		}
		if voided {
			continue
		}
		switch line.Kind {
		case lineKindRegister:
			if err := insertDraftsTx(ctx, q, org, expenseID, lineID, siteID, line, amount, occurred, currencyOrIRR(payload.CurrencyCode), seller); err != nil {
				return err
			}
		case lineKindRepair, lineKindImprovement:
			assetID, err := parseAssetID(line.AssetID)
			if err != nil {
				return err
			}
			relation := RelationRepairs
			eventKind := EventRepaired
			if line.Kind == lineKindImprovement {
				relation = RelationImproves
				eventKind = EventImproved
			}
			inserted, err := insertLinkTx(ctx, q, org, assetID, relation, expenseID, lineID, amount, payload.CurrencyCode, occurred, seller)
			if err != nil {
				return err
			}
			if inserted {
				if err := insertBillEventTx(ctx, q, org, assetID, eventKind, actor, occurred, amount, seller, "finance", "expense_line", lineID); err != nil {
					return err
				}
				touched[assetID] = true
			}
		default:
			return fmt.Errorf("%w: kind %q", ErrMalformedEvent, line.Kind)
		}
	}
	for assetID := range touched {
		if err := recomputeImprovementTx(ctx, q, org, assetID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ApplyAssetLineVoided consumes finance.asset_line.voided. It tombstones the lines,
// marks their open drafts unlinked, and unlinks their links. Assets that were
// already completed stay where they are; their improvement cost is recomputed
// without the voided links.
func (s *PostgresStore) ApplyAssetLineVoided(ctx context.Context, env messagebus.Envelope) error {
	org, actor, err := inbox.Ownership(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	var payload assetLineVoidedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformedEvent, err)
	}
	expenseID, err := uuid.Parse(payload.ExpenseID)
	if err != nil {
		return fmt.Errorf("%w: expense_id", ErrMalformedEvent)
	}
	lineIDs := make([]uuid.UUID, 0, len(payload.LineIDs))
	for _, raw := range payload.LineIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			return fmt.Errorf("%w: line_ids", ErrMalformedEvent)
		}
		lineIDs = append(lineIDs, id)
	}
	ctx = tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := lockBillTx(ctx, tx, org, expenseID); err != nil {
		return err
	}
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaAssets, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	q := sqlcgen.New(tx)
	// The assets of the links being unlinked are locked before the unlink and the
	// recomputation, so a concurrent improvement on the same asset waits for them.
	if _, err := q.LockAssetsLinkedToBillLines(ctx, sqlcgen.LockAssetsLinkedToBillLinesParams{
		OrgID: org, LineIdsCsv: uuidCSV(lineIDs),
	}); err != nil {
		return fmt.Errorf("assets: lock linked assets: %w", err)
	}
	for _, lineID := range lineIDs {
		if err := q.TombstoneBillLine(ctx, sqlcgen.TombstoneBillLineParams{OrgID: org, LineID: lineID, ExpenseID: expenseID}); err != nil {
			return fmt.Errorf("assets: tombstone line: %w", err)
		}
	}
	csv := uuidCSV(lineIDs)
	if err := q.UnlinkOpenDraftsForBillLines(ctx, sqlcgen.UnlinkOpenDraftsForBillLinesParams{OrgID: org, LineIdsCsv: csv}); err != nil {
		return fmt.Errorf("assets: unlink drafts: %w", err)
	}
	done, err := q.UnlinkLinksForBillLines(ctx, sqlcgen.UnlinkLinksForBillLinesParams{OrgID: org, LineIdsCsv: csv})
	if err != nil {
		return fmt.Errorf("assets: unlink links: %w", err)
	}
	recomputed := map[uuid.UUID]bool{}
	for _, u := range done {
		if err := insertBillEventTx(ctx, q, org, u.AssetID, EventUnlinked, actor, time.Now().UTC(), 0, nil, "finance", "expense_line", u.RemoteLineID); err != nil {
			return err
		}
		if u.Relation == RelationImproves && !recomputed[u.AssetID] {
			recomputed[u.AssetID] = true
			if err := recomputeImprovementTx(ctx, q, org, u.AssetID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// BillLockKey names the advisory lock that serializes the posted and the voided
// consumers of one bill (manovaspace/falak#624). It is the key the consumers take.
func BillLockKey(org, expense uuid.UUID) string {
	return "assets.bill:" + org.String() + ":" + expense.String()
}

// lockBillTx takes the bill's advisory lock for the rest of the transaction.
func lockBillTx(ctx context.Context, tx *sql.Tx, org, expense uuid.UUID) error {
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, BillLockKey(org, expense)); err != nil {
		return fmt.Errorf("assets: bill lock: %w", err)
	}
	return nil
}

// payloadAssetIDs returns the distinct asset ids that a posted event's repair and
// improvement lines name, in ascending order.
func payloadAssetIDs(payload assetLinePostedPayload) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	var ids []uuid.UUID
	for _, line := range payload.Lines {
		if (line.Kind != lineKindRepair && line.Kind != lineKindImprovement) || line.AssetID == nil {
			continue
		}
		id, err := uuid.Parse(*line.AssetID)
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
	return ids
}

// lockAssetsTx locks the asset rows in ascending id order. Two transactions that
// change the links of one asset take the same order, and each waits here before it
// reads the links, so the recomputed improvement total sees the other's commit.
func lockAssetsTx(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := q.LockAssetsForUpdate(ctx, sqlcgen.LockAssetsForUpdateParams{OrgID: org, AssetIdsCsv: uuidCSV(ids)}); err != nil {
		return fmt.Errorf("assets: lock assets: %w", err)
	}
	return nil
}

func currencyOrIRR(code string) string {
	if strings.TrimSpace(code) == "" {
		return "IRR"
	}
	return code
}

func parseAssetID(raw *string) (uuid.UUID, error) {
	if raw == nil {
		return uuid.Nil, fmt.Errorf("%w: asset_id", ErrMalformedEvent)
	}
	id, err := uuid.Parse(*raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: asset_id", ErrMalformedEvent)
	}
	return id, nil
}

// lineVoidedTx reports whether a bill line was voided before this event was
// applied.
func lineVoidedTx(ctx context.Context, q *sqlcgen.Queries, org, lineID uuid.UUID) (bool, error) {
	n, err := q.CountVoidedBillLine(ctx, sqlcgen.CountVoidedBillLineParams{OrgID: org, LineID: lineID})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// insertDraftsTx writes the drafts of one registered line: one per unit for a
// per-unit split (the amount is shared, the first unit takes the remainder), one
// for a group. The deterministic id and the unique unit key make a second write a
// no-op.
func insertDraftsTx(ctx context.Context, q *sqlcgen.Queries, org, expenseID, lineID, siteID uuid.UUID,
	line assetLinePostedLine, amount int64, occurred time.Time, currency string, seller *uuid.UUID) error {
	qty := line.Quantity
	if qty < 1 {
		return fmt.Errorf("%w: quantity", ErrMalformedEvent)
	}
	type unit struct {
		index int
		qty   int
		cost  int64
	}
	var units []unit
	if line.Split == "group" {
		units = []unit{{index: 1, qty: qty, cost: amount}}
	} else {
		per := amount / int64(qty)
		rem := amount - per*int64(qty)
		for i := 1; i <= qty; i++ {
			c := per
			if i == 1 {
				c += rem
			}
			units = append(units, unit{index: i, qty: 1, cost: c})
		}
	}
	description := strings.TrimSpace(line.Description)
	if description == "" {
		description = "دارایی"
	}
	if len([]rune(description)) > 200 {
		description = string([]rune(description)[:200])
	}
	for _, u := range units {
		err := q.InsertAssetDraft(ctx, sqlcgen.InsertAssetDraftParams{
			ID:              refs.AssetDraftID(org, lineID, u.index),
			OrgID:           org,
			SourceExpenseID: expenseID,
			SourceLineID:    lineID,
			UnitIndex:       int32(u.index),
			SiteID:          siteID,
			Description:     description,
			Quantity:        int32(u.qty),
			Split:           line.Split,
			CostMinorUnits:  sql.NullInt64{Int64: u.cost, Valid: true},
			CurrencyCode:    currency,
			AcquiredOn:      occurred,
			SellerPartyID:   uuidNull(seller),
		})
		if err != nil {
			return fmt.Errorf("assets: insert draft: %w", err)
		}
	}
	return nil
}

// insertLinkTx records one link to a bill line. It reports whether the link was new;
// a repeated event for the same line and relation changes nothing.
func insertLinkTx(ctx context.Context, q *sqlcgen.Queries, org, assetID uuid.UUID, relation string, expenseID, lineID uuid.UUID,
	amount int64, currency string, occurred time.Time, seller *uuid.UUID) (bool, error) {
	n, err := q.InsertAssetLink(ctx, sqlcgen.InsertAssetLinkParams{
		OrgID:            org,
		AssetID:          assetID,
		Relation:         relation,
		RemoteExpenseID:  expenseID,
		RemoteLineID:     lineID,
		AmountMinorUnits: sql.NullInt64{Int64: amount, Valid: true},
		CurrencyCode:     sql.NullString{String: currency, Valid: true},
		OccurredOn:       occurred,
		PartyID:          uuidNull(seller),
	})
	if err != nil {
		return false, fmt.Errorf("assets: insert link: %w", err)
	}
	return n == 1, nil
}

// insertBillEventTx appends one history row for a bill-driven change.
func insertBillEventTx(ctx context.Context, q *sqlcgen.Queries, org, assetID uuid.UUID, kind, actor string, occurred time.Time,
	amount int64, party *uuid.UUID, sourceModule, sourceType string, sourceID uuid.UUID) error {
	err := q.InsertBillAssetEvent(ctx, sqlcgen.InsertBillAssetEventParams{
		ID:               uuid.New(),
		OrgID:            org,
		AssetID:          assetID,
		Kind:             kind,
		OccurredAt:       occurred,
		ActorSubject:     actorOrSystem(actor),
		AmountMinorUnits: sql.NullInt64{Int64: amount, Valid: amount > 0},
		PartyID:          uuidNull(party),
		SourceModule:     sql.NullString{String: sourceModule, Valid: true},
		SourceType:       sql.NullString{String: sourceType, Valid: true},
		SourceID:         uuid.NullUUID{UUID: sourceID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("assets: insert event: %w", err)
	}
	return nil
}

func actorOrSystem(actor string) string {
	if strings.TrimSpace(actor) == "" {
		return "system"
	}
	return actor
}

// recomputeImprovementTx sets the asset's improvement total to the sum of its active
// improves links and its cost to the acquisition cost plus that total. The base is
// the stored cost minus the previous total, so the result is the same whatever the
// history of replays, corrections and voids.
func recomputeImprovementTx(ctx context.Context, q *sqlcgen.Queries, org, assetID uuid.UUID) error {
	if err := q.RecomputeAssetImprovementCost(ctx, sqlcgen.RecomputeAssetImprovementCostParams{OrgID: org, AssetID: assetID}); err != nil {
		return fmt.Errorf("assets: recompute cost: %w", err)
	}
	return nil
}

func uuidNull(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

// uuidCSV renders ids as the comma list the queries split with string_to_array.
func uuidCSV(ids []uuid.UUID) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = id.String()
	}
	return strings.Join(parts, ",")
}

// ---- reads and writes used by the handlers ----

// draftFromRow maps a draft row. The draft queries share one column list, so the
// generated row types convert into each other.
func draftFromRow(r sqlcgen.ListOpenAssetDraftsRow) Draft {
	d := Draft{
		ID:              r.ID,
		SourceExpenseID: r.SourceExpenseID,
		SourceLineID:    r.SourceLineID,
		UnitIndex:       r.UnitIndex,
		SiteID:          r.SiteID,
		Description:     r.Description,
		Quantity:        r.Quantity,
		Split:           r.Split,
		CurrencyCode:    r.CurrencyCode,
		AcquiredOn:      r.AcquiredOn,
		Status:          r.Status,
		Version:         int(r.Version),
		CreatedAt:       r.CreatedAt,
	}
	if r.CostMinorUnits.Valid {
		v := r.CostMinorUnits.Int64
		d.CostMinorUnits = &v
	}
	if r.SellerPartyID.Valid {
		v := r.SellerPartyID.UUID
		d.SellerPartyID = &v
	}
	if r.AssetID.Valid {
		v := r.AssetID.UUID
		d.AssetID = &v
	}
	return d
}

// ListDrafts returns the open drafts in the caller's sites.
func (s *PostgresStore) ListDrafts(ctx context.Context, scope SiteScopeFilter) ([]Draft, error) {
	rows, err := s.queries.ListOpenAssetDrafts(ctx, sqlcgen.ListOpenAssetDraftsParams{
		OrgID: orgID(ctx), RestrictSites: scope.Restrict, SiteIdsCsv: siteCSV(scope),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Draft, 0, len(rows))
	for _, r := range rows {
		out = append(out, draftFromRow(r))
	}
	return out, nil
}

func siteCSV(scope SiteScopeFilter) string {
	parts := make([]string, 0, len(scope.SiteIDs))
	for _, id := range scope.SiteIDs {
		parts = append(parts, id.String())
	}
	return strings.Join(parts, ",")
}

// GetDraft returns one draft in the caller's organization.
func (s *PostgresStore) GetDraft(ctx context.Context, id uuid.UUID) (Draft, error) {
	r, err := s.queries.GetAssetDraft(ctx, sqlcgen.GetAssetDraftParams{OrgID: orgID(ctx), ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Draft{}, ErrNotFound
	}
	if err != nil {
		return Draft{}, err
	}
	return draftFromRow(sqlcgen.ListOpenAssetDraftsRow(r)), nil
}

// CompleteDraft turns an open draft into an asset. The draft row is locked, the
// code comes from the organization's counter, and the asset, its acquisition link
// and the draft's new state are written in one transaction. A second completion of
// the same draft finds it no longer open.
func (s *PostgresStore) CompleteDraft(ctx context.Context, id uuid.UUID, in CompleteInput, actor string) (Asset, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)
	locked, err := q.LockAssetDraft(ctx, sqlcgen.LockAssetDraftParams{OrgID: org, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Asset{}, ErrNotFound
	}
	if err != nil {
		return Asset{}, err
	}
	d := draftFromRow(sqlcgen.ListOpenAssetDraftsRow(locked))
	if d.Status != DraftOpen {
		return Asset{}, ErrDraftNotOpen
	}
	expense, lineID := locked.SourceExpenseID, locked.SourceLineID
	var created Asset
	for attempt := 0; attempt < 50; attempt++ {
		code, err := nextAssetCodeTx(ctx, q, org)
		if err != nil {
			return Asset{}, err
		}
		name := d.Description
		if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
			name = strings.TrimSpace(*in.Name)
		}
		a := Asset{
			ID:               uuid.New(),
			ClassID:          in.ClassID,
			Code:             code,
			Name:             name,
			Brand:            trimOrNil(in.Brand),
			Model:            trimOrNil(in.Model),
			Serial:           trimOrNil(in.Serial),
			SiteID:           d.SiteID,
			LocationLabel:    trimOrNil(in.LocationLabel),
			CustodianPartyID: in.CustodianPartyID,
			Ownership:        OwnershipOwned,
			AcquiredOn:       d.AcquiredOn,
			Acquisition:      AcquisitionPurchase,
			Quantity:         d.Quantity,
			WarrantyUntil:    in.WarrantyUntil,
			Status:           StatusInService,
			StatusAt:         time.Now().UTC(),
		}
		if d.CostMinorUnits != nil {
			c := *d.CostMinorUnits
			a.CostMinorUnits = &c
		}
		if a.Quantity > 1 && (a.Serial != nil || a.CustodianPartyID != nil || a.WarrantyUntil != nil) {
			return Asset{}, ErrInvalidUnit
		}
		params, err := assetInsertParams(org, a)
		if err != nil {
			return Asset{}, err
		}
		// SAVEPOINT is transaction control, not a data statement, so it stays in Go.
		if _, err := tx.ExecContext(ctx, `SAVEPOINT complete_asset`); err != nil {
			return Asset{}, err
		}
		created, err = createAssetTx(ctx, tx, org, params, actor, nil)
		if err == nil {
			_, _ = tx.ExecContext(ctx, `RELEASE SAVEPOINT complete_asset`)
			break
		}
		_, _ = tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT complete_asset`)
		if !errors.Is(err, ErrCodeTaken) {
			return Asset{}, err
		}
		created = Asset{}
	}
	if created.ID == uuid.Nil {
		return Asset{}, ErrCodeExhausted
	}
	if err := q.MarkAssetDraftCompleted(ctx, sqlcgen.MarkAssetDraftCompletedParams{
		OrgID:       org,
		ID:          id,
		AssetID:     uuid.NullUUID{UUID: created.ID, Valid: true},
		CompletedBy: sql.NullString{String: actorOrSystem(actor), Valid: true},
	}); err != nil {
		return Asset{}, err
	}
	var amount int64
	if d.CostMinorUnits != nil {
		amount = *d.CostMinorUnits
	}
	if _, err := insertLinkTx(ctx, q, org, created.ID, RelationAcquiredFrom, expense, lineID, amount,
		d.CurrencyCode, mustDate(d.AcquiredOn), d.SellerPartyID); err != nil {
		return Asset{}, err
	}
	if err := insertBillEventTx(ctx, q, org, created.ID, EventCompleted, actor, time.Now().UTC(), 0, nil, "assets", "asset_draft", id); err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	return s.GetAsset(ctx, created.ID)
}

func mustDate(raw string) time.Time {
	t, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return time.Now().UTC()
	}
	return t
}

func trimOrNil(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

// nextAssetCodeTx assigns the next server code (AST-0001 ...) and skips codes that
// clients already used. The counter row is advanced in the caller's transaction.
func nextAssetCodeTx(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID) (string, error) {
	n, err := q.NextAssetCodeNumber(ctx, org)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("AST-%04d", n), nil
}

// DismissDraft closes an open draft without making an asset.
func (s *PostgresStore) DismissDraft(ctx context.Context, id uuid.UUID, actor string) (Draft, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Draft{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)
	status, err := q.LockAssetDraftStatus(ctx, sqlcgen.LockAssetDraftStatusParams{OrgID: org, ID: id})
	if errors.Is(err, sql.ErrNoRows) {
		return Draft{}, ErrNotFound
	}
	if err != nil {
		return Draft{}, err
	}
	if status != DraftOpen {
		return Draft{}, ErrDraftNotOpen
	}
	if err := q.MarkAssetDraftDismissed(ctx, sqlcgen.MarkAssetDraftDismissedParams{
		OrgID:       org,
		ID:          id,
		CompletedBy: sql.NullString{String: actorOrSystem(actor), Valid: true},
	}); err != nil {
		return Draft{}, err
	}
	if err := tx.Commit(); err != nil {
		return Draft{}, err
	}
	return s.GetDraft(ctx, id)
}

// ListLinks returns the links of one asset, newest first.
func (s *PostgresStore) ListLinks(ctx context.Context, assetID uuid.UUID) ([]Link, error) {
	rows, err := s.queries.ListAssetBillLinks(ctx, sqlcgen.ListAssetBillLinksParams{OrgID: orgID(ctx), AssetID: assetID})
	if err != nil {
		return nil, err
	}
	out := make([]Link, 0, len(rows))
	for _, r := range rows {
		l := Link{
			ID:              r.ID,
			AssetID:         r.AssetID,
			Relation:        r.Relation,
			RemoteExpenseID: r.RemoteExpenseID,
			RemoteLineID:    r.RemoteLineID,
			OccurredOn:      r.OccurredOn,
			CreatedAt:       r.CreatedAt,
		}
		if r.AmountMinorUnits.Valid {
			v := r.AmountMinorUnits.Int64
			l.AmountMinorUnits = &v
		}
		if r.CurrencyCode.Valid {
			v := r.CurrencyCode.String
			l.CurrencyCode = &v
		}
		if r.PartyID.Valid {
			v := r.PartyID.UUID
			l.PartyID = &v
		}
		if r.UnlinkedAt.Valid {
			v := r.UnlinkedAt.Time
			l.UnlinkedAt = &v
		}
		if r.UnlinkedReason.Valid {
			v := r.UnlinkedReason.String
			l.UnlinkedReason = &v
		}
		out = append(out, l)
	}
	return out, nil
}

// Reminders lists warranty ends and service due dates within the horizon for the
// assets in scope. A service is due one class interval after the last service or
// repair, or after acquisition when there was none; there are no automatic bills.
func (s *PostgresStore) Reminders(ctx context.Context, scope SiteScopeFilter, today time.Time, withinDays int) ([]Reminder, error) {
	rows, err := s.queries.ListAssetReminderCandidates(ctx, sqlcgen.ListAssetReminderCandidatesParams{
		OrgID: orgID(ctx), RestrictSites: scope.Restrict, SiteIdsCsv: siteCSV(scope),
	})
	if err != nil {
		return nil, err
	}
	horizon := today.AddDate(0, 0, withinDays)
	var out []Reminder
	for _, r := range rows {
		add := func(kind string, due time.Time) {
			if due.After(horizon) {
				return
			}
			out = append(out, Reminder{
				AssetID: r.ID, Code: r.Code, Name: r.Name, SiteID: r.SiteID, Kind: kind,
				DueOn: due.Format(time.DateOnly), DaysLeft: int(due.Sub(today).Hours() / 24),
			})
		}
		if r.WarrantyUntil.Valid {
			add("warranty", r.WarrantyUntil.Time)
		}
		if r.ServiceIntervalDays.Valid && r.ServiceIntervalDays.Int32 > 0 {
			base := mustDate(r.AcquiredOn)
			// The last service time comes from a LEFT JOIN LATERAL, so sqlc types it as
			// interface{}; the driver gives time.Time or nil.
			if last, ok := r.LastServiceAt.(time.Time); ok && last.After(base) {
				base = last
			}
			add("service", base.AddDate(0, 0, int(r.ServiceIntervalDays.Int32)))
		}
	}
	return out, nil
}

// DisposeAsset applies a disposal and publishes assets.asset.disposed in the same
// transaction. The event carries the sale; nothing in this module posts money.
func (s *PostgresStore) DisposeAsset(ctx context.Context, id uuid.UUID, m Mutation, sale SaleInput) (Asset, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()
	after, err := updateAssetTx(ctx, tx, id, m)
	if err != nil {
		return Asset{}, err
	}
	kind := ""
	if after.DisposalKind != nil {
		kind = string(*after.DisposalKind)
	}
	payload := assetDisposedPayload{
		AssetID:      id.String(),
		Name:         after.Name,
		SiteID:       after.SiteID.String(),
		DisposalKind: kind,
		DisposedOn:   time.Now().UTC().Format(time.DateOnly),
	}
	if sale.AmountMinorUnits != nil {
		amount := strconv.FormatInt(*sale.AmountMinorUnits, 10)
		payload.SaleAmountMinorUnits = &amount
		currency := "IRR"
		payload.CurrencyCode = &currency
	}
	if sale.BuyerPartyID != nil {
		buyer := sale.BuyerPartyID.String()
		payload.BuyerPartyID = &buyer
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectAssetDisposed, id, org, m.Actor, payload)
	if err != nil {
		return Asset{}, err
	}
	if err := outbox.Insert(ctx, tx, SubjectAssetDisposed, env); err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	return s.GetAsset(ctx, id)
}

var _ BillStore = (*PostgresStore)(nil)
