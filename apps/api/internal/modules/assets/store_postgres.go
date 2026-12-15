package assets

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PostgresStore persists asset classes, assets, history and revisions.
type PostgresStore struct {
	db      *sql.DB
	queries *sqlcgen.Queries
}

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore builds an assets store over an already-open database.
func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db, queries: sqlcgen.New(db)}
}

func orgID(ctx context.Context) uuid.UUID { return tenancy.MustOrg(ctx) }

var assetRecorder = mustAssetRecorder()

func mustAssetRecorder() *revisions.Recorder {
	rec, err := revisions.NewRecorder(revisions.Config{
		EntityTable:      "assets.assets",
		RevisionTable:    "assets.asset_revisions",
		EntityIDColumn:   "asset_id",
		StatusColumn:     "status",
		TerminalStatuses: []string{string(StatusDisposed)},
	})
	if err != nil {
		panic(err)
	}
	return rec
}

func mapRecorderError(err error) error {
	switch {
	case errors.Is(err, revisions.ErrEntityNotFound):
		return ErrNotFound
	case errors.Is(err, revisions.ErrTerminalState):
		return fmt.Errorf("%w: asset is disposed", ErrInvalidTransition)
	case errors.Is(err, revisions.ErrVersionConflict):
		return ErrVersionConflict
	default:
		return err
	}
}

func dateString(t time.Time) string { return t.Format(time.DateOnly) }

func parseDate(raw string) (time.Time, error) { return time.Parse(time.DateOnly, raw) }

func optString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func nullString(v *string) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}

func optDate(v sql.NullTime) *string {
	if !v.Valid {
		return nil
	}
	s := dateString(v.Time)
	return &s
}

func nullDate(raw *string) (sql.NullTime, error) {
	if raw == nil {
		return sql.NullTime{}, nil
	}
	t, err := parseDate(*raw)
	if err != nil {
		return sql.NullTime{}, err
	}
	return sql.NullTime{Time: t, Valid: true}, nil
}

func nullTimePtr(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func optUUID(v uuid.NullUUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	id := v.UUID
	return &id
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func optInt32(v sql.NullInt32) *int32 {
	if !v.Valid {
		return nil
	}
	n := v.Int32
	return &n
}

func nullInt32(v *int32) sql.NullInt32 {
	if v == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *v, Valid: true}
}

func mapClass(id, org uuid.UUID, name string, ulm sql.NullInt32, method string, residual, interval sql.NullInt32, active bool, created, updated time.Time) Class {
	_ = org
	return Class{
		ID:                  id,
		Name:                name,
		UsefulLifeMonths:    optInt32(ulm),
		DepreciationMethod:  method,
		ResidualPercent:     optInt32(residual),
		ServiceIntervalDays: optInt32(interval),
		IsActive:            active,
		CreatedAt:           created,
		UpdatedAt:           updated,
	}
}

func mapAssetRow(row sqlcgen.GetAssetRow) Asset {
	var cost *int64
	if row.CostMinorUnits.Valid {
		v := row.CostMinorUnits.Int64
		cost = &v
	}
	var disposal *DisposalKind
	if row.DisposalKind.Valid {
		k := DisposalKind(row.DisposalKind.String)
		disposal = &k
	}
	return Asset{
		ID:               row.ID,
		ClassID:          row.ClassID,
		Code:             row.Code,
		Name:             row.Name,
		Brand:            optString(row.Brand),
		Model:            optString(row.Model),
		Serial:           optString(row.Serial),
		SiteID:           row.SiteID,
		LocationLabel:    optString(row.LocationLabel),
		CustodianPartyID: optUUID(row.CustodianPartyID),
		Ownership:        row.Ownership,
		AcquiredOn:       dateString(row.AcquiredOn),
		Acquisition:      row.Acquisition,
		CostMinorUnits:   cost,
		Quantity:         row.Quantity,
		WarrantyUntil:    optDate(row.WarrantyUntil),
		InsuredUntil:     optDate(row.InsuredUntil),
		InsuranceRef:     optString(row.InsuranceRef),
		Status:           Status(row.Status),
		StatusAt:         row.StatusAt,
		DisposalKind:     disposal,
		Notes:            optString(row.Notes),
		Version:          int(row.Version),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

// assetSnapshot is the JSON-shaped state a revision stores. Version and the
// timestamps are excluded: the revision number is the version.
func assetSnapshot(a Asset) map[string]any {
	return map[string]any{
		"class_id":           a.ClassID.String(),
		"code":               a.Code,
		"name":               a.Name,
		"brand":              a.Brand,
		"model":              a.Model,
		"serial":             a.Serial,
		"site_id":            a.SiteID.String(),
		"location_label":     a.LocationLabel,
		"custodian_party_id": uuidPtrString(a.CustodianPartyID),
		"ownership":          a.Ownership,
		"acquired_on":        a.AcquiredOn,
		"acquisition":        a.Acquisition,
		"cost_minor_units":   a.CostMinorUnits,
		"quantity":           a.Quantity,
		"warranty_until":     a.WarrantyUntil,
		"insured_until":      a.InsuredUntil,
		"insurance_ref":      a.InsuranceRef,
		"status":             string(a.Status),
		"disposal_kind":      disposalPtrString(a.DisposalKind),
		"notes":              a.Notes,
	}
}

func uuidPtrString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func disposalPtrString(k *DisposalKind) *string {
	if k == nil {
		return nil
	}
	s := string(*k)
	return &s
}

// ListClasses lists the organization's asset classes by name.
func (s *PostgresStore) ListClasses(ctx context.Context, includeInactive bool) ([]Class, error) {
	rows, err := s.queries.ListAssetClasses(ctx, sqlcgen.ListAssetClassesParams{OrgID: orgID(ctx), IncludeInactive: includeInactive})
	if err != nil {
		return nil, err
	}
	out := make([]Class, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapClass(r.ID, r.OrgID, r.Name, r.UsefulLifeMonths, r.DepreciationMethod, r.ResidualPercent, r.ServiceIntervalDays, r.IsActive, r.CreatedAt, r.UpdatedAt))
	}
	return out, nil
}

// GetClass returns one asset class in the caller's organization.
func (s *PostgresStore) GetClass(ctx context.Context, id uuid.UUID) (Class, error) {
	r, err := s.queries.GetAssetClass(ctx, sqlcgen.GetAssetClassParams{ID: id, OrgID: orgID(ctx)})
	if errors.Is(err, sql.ErrNoRows) {
		return Class{}, ErrClassNotFound
	}
	if err != nil {
		return Class{}, err
	}
	return mapClass(r.ID, r.OrgID, r.Name, r.UsefulLifeMonths, r.DepreciationMethod, r.ResidualPercent, r.ServiceIntervalDays, r.IsActive, r.CreatedAt, r.UpdatedAt), nil
}

// CreateClass inserts a new asset class.
func (s *PostgresStore) CreateClass(ctx context.Context, c Class) (Class, error) {
	r, err := s.queries.InsertAssetClass(ctx, sqlcgen.InsertAssetClassParams{
		ID:                  uuid.New(),
		OrgID:               orgID(ctx),
		Name:                c.Name,
		UsefulLifeMonths:    nullInt32(c.UsefulLifeMonths),
		DepreciationMethod:  c.DepreciationMethod,
		ResidualPercent:     nullInt32(c.ResidualPercent),
		ServiceIntervalDays: nullInt32(c.ServiceIntervalDays),
		IsActive:            c.IsActive,
	})
	if err != nil {
		return Class{}, err
	}
	return mapClass(r.ID, r.OrgID, r.Name, r.UsefulLifeMonths, r.DepreciationMethod, r.ResidualPercent, r.ServiceIntervalDays, r.IsActive, r.CreatedAt, r.UpdatedAt), nil
}

// UpdateClass locks the class, applies the change and writes it back.
func (s *PostgresStore) UpdateClass(ctx context.Context, id uuid.UUID, apply func(c *Class) error) (Class, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Class{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)
	r, err := q.GetAssetClass(ctx, sqlcgen.GetAssetClassParams{ID: id, OrgID: org})
	if errors.Is(err, sql.ErrNoRows) {
		return Class{}, ErrClassNotFound
	}
	if err != nil {
		return Class{}, err
	}
	current := mapClass(r.ID, r.OrgID, r.Name, r.UsefulLifeMonths, r.DepreciationMethod, r.ResidualPercent, r.ServiceIntervalDays, r.IsActive, r.CreatedAt, r.UpdatedAt)
	if err := apply(&current); err != nil {
		return Class{}, err
	}
	u, err := q.UpdateAssetClass(ctx, sqlcgen.UpdateAssetClassParams{
		ID:                  id,
		OrgID:               org,
		Name:                current.Name,
		UsefulLifeMonths:    nullInt32(current.UsefulLifeMonths),
		DepreciationMethod:  current.DepreciationMethod,
		ResidualPercent:     nullInt32(current.ResidualPercent),
		ServiceIntervalDays: nullInt32(current.ServiceIntervalDays),
		IsActive:            current.IsActive,
	})
	if err != nil {
		return Class{}, err
	}
	if err := tx.Commit(); err != nil {
		return Class{}, err
	}
	return mapClass(u.ID, u.OrgID, u.Name, u.UsefulLifeMonths, u.DepreciationMethod, u.ResidualPercent, u.ServiceIntervalDays, u.IsActive, u.CreatedAt, u.UpdatedAt), nil
}

// ListAssets returns one page of assets in the scope and the total count.
func (s *PostgresStore) ListAssets(ctx context.Context, f ListFilter) ([]Asset, int, error) {
	org := orgID(ctx)
	parts := make([]string, 0, len(f.Scope.SiteIDs))
	for _, id := range f.Scope.SiteIDs {
		parts = append(parts, id.String())
	}
	siteCSV := strings.Join(parts, ",")
	base := sqlcgen.CountAssetsParams{
		OrgID:         org,
		RestrictSites: f.Scope.Restrict,
		SiteIdsCsv:    siteCSV,
		SiteID:        nullUUID(f.SiteID),
		ClassID:       nullUUID(f.ClassID),
		Status:        f.Status,
		Search:        f.Search,
		FromDate:      nullTimePtr(f.From),
		ToDate:        nullTimePtr(f.To),
	}
	total, err := s.queries.CountAssets(ctx, base)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.queries.ListAssets(ctx, sqlcgen.ListAssetsParams{
		OrgID:         base.OrgID,
		RestrictSites: base.RestrictSites,
		SiteIdsCsv:    base.SiteIdsCsv,
		SiteID:        base.SiteID,
		ClassID:       base.ClassID,
		Status:        base.Status,
		Search:        base.Search,
		FromDate:      base.FromDate,
		ToDate:        base.ToDate,
		PageOffset:    int32((f.Page - 1) * f.PageSize),
		PageLimit:     int32(f.PageSize),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]Asset, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapAssetRow(sqlcgen.GetAssetRow(r)))
	}
	return out, int(total), nil
}

// GetAsset returns one asset in the caller's organization.
func (s *PostgresStore) GetAsset(ctx context.Context, id uuid.UUID) (Asset, error) {
	r, err := s.queries.GetAsset(ctx, sqlcgen.GetAssetParams{ID: id, OrgID: orgID(ctx)})
	if errors.Is(err, sql.ErrNoRows) {
		return Asset{}, ErrNotFound
	}
	if err != nil {
		return Asset{}, err
	}
	return mapAssetRow(sqlcgen.GetAssetRow(r)), nil
}

// GetAssetByCode returns the asset with this tag code in the caller's
// organization. (org_id, code) is unique (assets_org_code_key), so the lookup
// is exact and returns at most one row.
func (s *PostgresStore) GetAssetByCode(ctx context.Context, code string) (Asset, error) {
	r, err := s.queries.GetAssetByCode(ctx, sqlcgen.GetAssetByCodeParams{OrgID: orgID(ctx), Code: code})
	if errors.Is(err, sql.ErrNoRows) {
		return Asset{}, ErrNotFound
	}
	if err != nil {
		return Asset{}, err
	}
	return mapAssetRow(sqlcgen.GetAssetRow(r)), nil
}

func assetInsertParams(org uuid.UUID, a Asset) (sqlcgen.InsertAssetParams, error) {
	acquired, err := parseDate(a.AcquiredOn)
	if err != nil {
		return sqlcgen.InsertAssetParams{}, err
	}
	warranty, err := nullDate(a.WarrantyUntil)
	if err != nil {
		return sqlcgen.InsertAssetParams{}, err
	}
	insured, err := nullDate(a.InsuredUntil)
	if err != nil {
		return sqlcgen.InsertAssetParams{}, err
	}
	var cost sql.NullInt64
	if a.CostMinorUnits != nil {
		cost = sql.NullInt64{Int64: *a.CostMinorUnits, Valid: true}
	}
	return sqlcgen.InsertAssetParams{
		ID:               a.ID,
		OrgID:            org,
		ClassID:          a.ClassID,
		Code:             a.Code,
		Name:             a.Name,
		Brand:            nullString(a.Brand),
		Model:            nullString(a.Model),
		Serial:           nullString(a.Serial),
		SiteID:           a.SiteID,
		LocationLabel:    nullString(a.LocationLabel),
		CustodianPartyID: nullUUID(a.CustodianPartyID),
		Ownership:        a.Ownership,
		AcquiredOn:       acquired,
		Acquisition:      a.Acquisition,
		CostMinorUnits:   cost,
		Quantity:         a.Quantity,
		WarrantyUntil:    warranty,
		InsuredUntil:     insured,
		InsuranceRef:     nullString(a.InsuranceRef),
		Status:           string(a.Status),
		StatusAt:         a.StatusAt,
		DisposalKind:     disposalNullString(a.DisposalKind),
		Notes:            nullString(a.Notes),
	}, nil
}

func disposalNullString(k *DisposalKind) sql.NullString {
	if k == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(*k), Valid: true}
}

// CreateAsset inserts an asset, its acquired event and its created revision.
func (s *PostgresStore) CreateAsset(ctx context.Context, a Asset, actor string, note *string) (Asset, error) {
	org := orgID(ctx)
	params, err := assetInsertParams(org, a)
	if err != nil {
		return Asset{}, err
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()
	created, err := createAssetTx(ctx, tx, org, params, actor, note)
	if err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	// The recorder bumped nothing on create (version 1), so the row is current.
	return created, nil
}

// createAssetTx inserts an asset, its revision and its acquired event inside the
// caller's transaction. Commit belongs to the caller.
func createAssetTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, params sqlcgen.InsertAssetParams, actor string, note *string) (Asset, error) {
	q := sqlcgen.New(tx)
	row, err := q.InsertAsset(ctx, params)
	if err != nil {
		return Asset{}, mapWriteError(err)
	}
	created := mapAssetRow(sqlcgen.GetAssetRow(row))
	if _, err := assetRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           org,
		EntityID:        created.ID,
		Action:          revisions.ActionCreated,
		Actor:           actor,
		After:           assetSnapshot(created),
		RecordUnchanged: true,
	}); err != nil {
		return Asset{}, mapRecorderError(err)
	}
	if err := q.InsertAssetEvent(ctx, sqlcgen.InsertAssetEventParams{
		ID:           uuid.New(),
		OrgID:        org,
		AssetID:      created.ID,
		Kind:         EventAcquired,
		OccurredAt:   time.Now().UTC(),
		ActorSubject: actor,
		ToSiteID:     uuid.NullUUID{UUID: created.SiteID, Valid: true},
		ToStatus:     sql.NullString{String: string(created.Status), Valid: true},
		Note:         nullString(note),
	}); err != nil {
		return Asset{}, err
	}
	return created, nil
}

// mapWriteError turns database refusals on asset writes into domain errors.
func mapWriteError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch {
	case pgErr.Code == "23505" && pgErr.ConstraintName == "asset_counts_one_open_per_site":
		return ErrCountAlreadyOpen
	case pgErr.Code == "23505" && pgErr.ConstraintName == "asset_count_lines_org_count_asset_key":
		return ErrCountLineInvalid
	case pgErr.Code == "23505" && pgErr.ConstraintName == "assets_org_code_key":
		return ErrCodeTaken
	case pgErr.Code == "23514" && pgErr.ConstraintName == "assets_unit_check":
		return ErrInvalidUnit
	case pgErr.Code == "23503" && pgErr.ConstraintName == "assets_org_class_fkey":
		return ErrClassNotFound
	}
	return err
}

// UpdateAsset locks the asset, applies the mutation, records the revision,
// writes the row and appends one event per kind of change (moved, assigned,
// status_changed or disposed, edited). Nothing is written when Apply refuses.
func (s *PostgresStore) UpdateAsset(ctx context.Context, id uuid.UUID, m Mutation) (Asset, error) {
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Asset{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := updateAssetTx(ctx, tx, id, m); err != nil {
		return Asset{}, err
	}
	if err := tx.Commit(); err != nil {
		return Asset{}, err
	}
	return s.GetAsset(ctx, id)
}

// updateAssetTx applies one mutation inside the caller's transaction: it locks
// the row, runs the status rule, writes the revision and the events, and
// returns the stored state. Commit belongs to the caller.
func updateAssetTx(ctx context.Context, tx *sql.Tx, id uuid.UUID, m Mutation) (Asset, error) {
	org := orgID(ctx)
	q := sqlcgen.New(tx)

	row, err := q.GetAsset(ctx, sqlcgen.GetAssetParams{ID: id, OrgID: org})
	if errors.Is(err, sql.ErrNoRows) {
		return Asset{}, ErrNotFound
	}
	if err != nil {
		return Asset{}, err
	}
	before := mapAssetRow(sqlcgen.GetAssetRow(row))
	after := before
	if err := m.Apply(&after); err != nil {
		return Asset{}, err
	}
	if after.Status != before.Status {
		if err := checkStatusChange(before.Status, after.Status); err != nil {
			return Asset{}, err
		}
		after.StatusAt = time.Now().UTC()
	}
	if after.Status == StatusDisposed && after.DisposalKind == nil {
		return Asset{}, ErrDisposalKindRequired
	}
	if after.Status != StatusDisposed {
		after.DisposalKind = nil
	}
	if after.Quantity < 1 {
		return Asset{}, ErrInvalidUnit
	}

	beforeSnap, afterSnap := assetSnapshot(before), assetSnapshot(after)
	if len(revisions.Diff(beforeSnap, afterSnap)) == 0 {
		return before, nil
	}
	if _, err := assetRecorder.Record(ctx, tx, revisions.RecordInput{
		OrgID:           org,
		EntityID:        id,
		ExpectedVersion: m.ExpectedVersion,
		Action:          revisions.ActionUpdated,
		Actor:           m.Actor,
		Before:          beforeSnap,
		After:           afterSnap,
	}); err != nil {
		return Asset{}, mapRecorderError(err)
	}

	params, err := assetInsertParams(org, after)
	if err != nil {
		return Asset{}, err
	}
	if err := q.UpdateAssetState(ctx, sqlcgen.UpdateAssetStateParams{
		ID:               id,
		OrgID:            org,
		ClassID:          params.ClassID,
		Code:             params.Code,
		Name:             params.Name,
		Brand:            params.Brand,
		Model:            params.Model,
		Serial:           params.Serial,
		SiteID:           params.SiteID,
		LocationLabel:    params.LocationLabel,
		CustodianPartyID: params.CustodianPartyID,
		Ownership:        params.Ownership,
		AcquiredOn:       params.AcquiredOn,
		Acquisition:      params.Acquisition,
		CostMinorUnits:   params.CostMinorUnits,
		Quantity:         params.Quantity,
		WarrantyUntil:    params.WarrantyUntil,
		InsuredUntil:     params.InsuredUntil,
		InsuranceRef:     params.InsuranceRef,
		Status:           params.Status,
		StatusAt:         params.StatusAt,
		DisposalKind:     params.DisposalKind,
		Notes:            params.Notes,
	}); err != nil {
		return Asset{}, mapWriteError(err)
	}
	for _, ev := range assetEvents(before, after, m.Actor, m.Note) {
		ev.ID = uuid.New()
		ev.OrgID = org
		ev.AssetID = id
		if err := q.InsertAssetEvent(ctx, ev); err != nil {
			return Asset{}, err
		}
	}
	return after, nil
}

func checkStatusChange(from, to Status) error {
	return CheckTransition(from, to)
}

func strPtrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func uuidPtrEqual(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// assetEvents derives the history rows for one change. Each kind of change
// gets its own event so a move that also reassigns the custodian reads as two
// facts. ID, OrgID and AssetID are filled by the caller.
func assetEvents(before, after Asset, actor string, note *string) []sqlcgen.InsertAssetEventParams {
	now := time.Now().UTC()
	var out []sqlcgen.InsertAssetEventParams
	base := func(kind string) sqlcgen.InsertAssetEventParams {
		return sqlcgen.InsertAssetEventParams{OccurredAt: now, ActorSubject: actor, Kind: kind, Note: nullString(note)}
	}
	if before.SiteID != after.SiteID || !strPtrEqual(before.LocationLabel, after.LocationLabel) {
		ev := base(EventMoved)
		ev.FromSiteID = uuid.NullUUID{UUID: before.SiteID, Valid: true}
		ev.ToSiteID = uuid.NullUUID{UUID: after.SiteID, Valid: true}
		ev.FromLocationLabel = nullString(before.LocationLabel)
		ev.ToLocationLabel = nullString(after.LocationLabel)
		out = append(out, ev)
	}
	if !uuidPtrEqual(before.CustodianPartyID, after.CustodianPartyID) {
		ev := base(EventAssigned)
		ev.FromCustodianPartyID = nullUUID(before.CustodianPartyID)
		ev.ToCustodianPartyID = nullUUID(after.CustodianPartyID)
		out = append(out, ev)
	}
	if before.Status != after.Status {
		kind := EventStatusChanged
		if after.Status == StatusDisposed {
			kind = EventDisposed
		}
		ev := base(kind)
		ev.FromStatus = sql.NullString{String: string(before.Status), Valid: true}
		ev.ToStatus = sql.NullString{String: string(after.Status), Valid: true}
		ev.DisposalKind = disposalNullString(after.DisposalKind)
		out = append(out, ev)
	}
	if editedFieldsChanged(before, after) {
		out = append(out, base(EventEdited))
	}
	return out
}

// editedFieldsChanged reports whether any field other than the ones that have
// their own event kinds changed.
func editedFieldsChanged(before, after Asset) bool {
	b, a := assetSnapshot(before), assetSnapshot(after)
	for _, skip := range []string{"site_id", "location_label", "custodian_party_id", "status", "disposal_kind"} {
		delete(b, skip)
		delete(a, skip)
	}
	return len(revisions.Diff(b, a)) > 0
}

// ListEvents returns the asset's history, newest first.
func (s *PostgresStore) ListEvents(ctx context.Context, assetID uuid.UUID) ([]Event, error) {
	rows, err := s.queries.ListAssetEvents(ctx, sqlcgen.ListAssetEventsParams{OrgID: orgID(ctx), AssetID: assetID})
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(rows))
	for _, r := range rows {
		out = append(out, Event{
			ID:                r.ID,
			AssetID:           r.AssetID,
			Kind:              r.Kind,
			OccurredAt:        r.OccurredAt,
			ActorSubject:      r.ActorSubject,
			FromSiteID:        optUUID(r.FromSiteID),
			ToSiteID:          optUUID(r.ToSiteID),
			FromLocationLabel: optString(r.FromLocationLabel),
			ToLocationLabel:   optString(r.ToLocationLabel),
			FromCustodianID:   optUUID(r.FromCustodianPartyID),
			ToCustodianID:     optUUID(r.ToCustodianPartyID),
			FromStatus:        optString(r.FromStatus),
			ToStatus:          optString(r.ToStatus),
			DisposalKind:      optString(r.DisposalKind),
			Note:              optString(r.Note),
		})
	}
	return out, nil
}

// ListRevisions returns the asset's revisions, newest first.
func (s *PostgresStore) ListRevisions(ctx context.Context, assetID uuid.UUID) ([]Revision, error) {
	rows, err := s.queries.ListAssetRevisions(ctx, sqlcgen.ListAssetRevisionsParams{OrgID: orgID(ctx), AssetID: assetID})
	if err != nil {
		return nil, err
	}
	out := make([]Revision, 0, len(rows))
	for _, r := range rows {
		rev := Revision{
			ID:           r.ID,
			AssetID:      r.AssetID,
			Revision:     int(r.Revision),
			Action:       r.Action,
			ActorSubject: r.ActorSubject,
			CreatedAt:    r.CreatedAt,
		}
		if r.ParentRevision.Valid {
			p := int(r.ParentRevision.Int32)
			rev.ParentRevision = &p
		}
		if r.RestoredFrom.Valid {
			p := int(r.RestoredFrom.Int32)
			rev.RestoredFrom = &p
		}
		if err := json.Unmarshal(r.Snapshot, &rev.Snapshot); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(r.Changes, &rev.Changes); err != nil {
			return nil, err
		}
		out = append(out, rev)
	}
	return out, nil
}
