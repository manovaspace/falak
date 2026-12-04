package assets

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

func countFromRow(r sqlcgen.AssetsAssetCount) AssetCount {
	c := AssetCount{
		ID:        r.ID,
		SiteID:    r.SiteID,
		Status:    r.Status,
		OpenedBy:  r.OpenedBy,
		OpenedAt:  r.OpenedAt,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	if r.ClosedBy.Valid {
		v := r.ClosedBy.String
		c.ClosedBy = &v
	}
	if r.ClosedAt.Valid {
		v := r.ClosedAt.Time
		c.ClosedAt = &v
	}
	return c
}

func lineFromRow(r sqlcgen.AssetsAssetCountLine) AssetCountLine {
	l := AssetCountLine{
		ID:         r.ID,
		CountID:    r.CountID,
		AssetID:    r.AssetID,
		Result:     r.Result,
		RecordedBy: r.RecordedBy,
		RecordedAt: r.RecordedAt,
	}
	if r.Note.Valid {
		v := r.Note.String
		l.Note = &v
	}
	if r.FoundLocationLabel.Valid {
		v := r.FoundLocationLabel.String
		l.FoundLocationLabel = &v
	}
	return l
}

// ListCounts returns counts newest first, limited to the sites in scope.
func (s *PostgresStore) ListCounts(ctx context.Context, scope SiteScopeFilter, siteID *uuid.UUID) ([]AssetCount, error) {
	csv := make([]string, 0, len(scope.SiteIDs))
	for _, id := range scope.SiteIDs {
		csv = append(csv, id.String())
	}
	rows, err := s.queries.ListAssetCounts(ctx, sqlcgen.ListAssetCountsParams{
		OrgID:         orgID(ctx),
		RestrictSites: scope.Restrict,
		SiteIdsCsv:    strings.Join(csv, ","),
		SiteID:        uuid.NullUUID{UUID: derefUUID(siteID), Valid: siteID != nil},
	})
	if err != nil {
		return nil, err
	}
	out := make([]AssetCount, 0, len(rows))
	for _, r := range rows {
		out = append(out, countFromRow(r))
	}
	return out, nil
}

func derefUUID(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

// GetCount returns one count, or ErrCountNotFound.
func (s *PostgresStore) GetCount(ctx context.Context, id uuid.UUID) (AssetCount, error) {
	r, err := s.queries.GetAssetCount(ctx, sqlcgen.GetAssetCountParams{ID: id, OrgID: orgID(ctx)})
	if errors.Is(err, sql.ErrNoRows) {
		return AssetCount{}, ErrCountNotFound
	}
	if err != nil {
		return AssetCount{}, err
	}
	return countFromRow(r), nil
}

// ListCountLines returns the lines of one count in recording order.
func (s *PostgresStore) ListCountLines(ctx context.Context, countID uuid.UUID) ([]AssetCountLine, error) {
	rows, err := s.queries.ListAssetCountLines(ctx, sqlcgen.ListAssetCountLinesParams{OrgID: orgID(ctx), CountID: countID})
	if err != nil {
		return nil, err
	}
	out := make([]AssetCountLine, 0, len(rows))
	for _, r := range rows {
		out = append(out, lineFromRow(r))
	}
	return out, nil
}

// OpenCount opens a count for a site. A second open count for the same site
// returns ErrCountAlreadyOpen.
func (s *PostgresStore) OpenCount(ctx context.Context, siteID uuid.UUID, actor string) (AssetCount, error) {
	r, err := s.queries.InsertAssetCount(ctx, sqlcgen.InsertAssetCountParams{
		ID:       uuid.New(),
		OrgID:    orgID(ctx),
		SiteID:   siteID,
		OpenedBy: actor,
	})
	if err != nil {
		return AssetCount{}, mapWriteError(err)
	}
	return countFromRow(r), nil
}

// RecordCountLine writes or replaces the line for one asset in an open count.
// An asset at the count's site takes found, missing, damaged or wrong_location;
// an asset at another site (or none of this site's list) takes unexpected.
func (s *PostgresStore) RecordCountLine(ctx context.Context, countID uuid.UUID, actor string, in LineInput) (AssetCountLine, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return AssetCountLine{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)

	count, err := lockCount(ctx, q, org, countID)
	if err != nil {
		return AssetCountLine{}, err
	}
	if count.Status != CountOpen {
		return AssetCountLine{}, ErrCountNotOpen
	}
	asset, err := q.GetAsset(ctx, sqlcgen.GetAssetParams{ID: in.AssetID, OrgID: org})
	if errors.Is(err, sql.ErrNoRows) {
		return AssetCountLine{}, ErrNotFound
	}
	if err != nil {
		return AssetCountLine{}, err
	}
	atSite := asset.SiteID == count.SiteID
	if atSite {
		switch in.Result {
		case ResultFound, ResultMissing, ResultDamaged:
		case ResultWrongLocation:
			if in.FoundLocationLabel == nil || strings.TrimSpace(*in.FoundLocationLabel) == "" {
				return AssetCountLine{}, fmt.Errorf("%w: found_location_label is required for wrong_location", ErrCountLineInvalid)
			}
		default:
			return AssetCountLine{}, fmt.Errorf("%w: result %s is not valid for an asset at this site", ErrCountLineInvalid, in.Result)
		}
		if asset.Status == string(StatusDisposed) {
			return AssetCountLine{}, fmt.Errorf("%w: disposed asset", ErrCountLineInvalid)
		}
	} else if in.Result != ResultUnexpected {
		return AssetCountLine{}, fmt.Errorf("%w: an asset at another site is unexpected", ErrCountLineInvalid)
	}
	loc := in.FoundLocationLabel
	if in.Result != ResultWrongLocation {
		loc = nil
	}
	row, err := q.UpsertAssetCountLine(ctx, sqlcgen.UpsertAssetCountLineParams{
		ID:                 uuid.New(),
		OrgID:              org,
		CountID:            countID,
		AssetID:            in.AssetID,
		Result:             in.Result,
		Note:               nullString(in.Note),
		FoundLocationLabel: nullString(loc),
		RecordedBy:         actor,
	})
	if err != nil {
		return AssetCountLine{}, mapWriteError(err)
	}
	if err := tx.Commit(); err != nil {
		return AssetCountLine{}, err
	}
	return lineFromRow(row), nil
}

func lockCount(ctx context.Context, q *sqlcgen.Queries, org, countID uuid.UUID) (sqlcgen.AssetsAssetCount, error) {
	row, err := q.GetAssetCountForUpdate(ctx, sqlcgen.GetAssetCountForUpdateParams{ID: countID, OrgID: org})
	if errors.Is(err, sql.ErrNoRows) {
		return sqlcgen.AssetsAssetCount{}, ErrCountNotFound
	}
	return row, err
}

// CloseCount closes an open count once. The row lock serializes concurrent
// closes: the second caller sees the closed count and creates nothing. Close
// adds a missing line for every expected asset at the site (in service, idle
// or in repair) with no line, then opens one discrepancy per line that is not
// found. It returns the number of discrepancies this call opened.
func (s *PostgresStore) CloseCount(ctx context.Context, countID uuid.UUID, actor string, disc CountDiscrepancies) (AssetCount, int, error) {
	org := orgID(ctx)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return AssetCount{}, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	q := sqlcgen.New(tx)

	if disc == nil {
		return AssetCount{}, 0, fmt.Errorf("assets: count close needs the discrepancies port")
	}
	count, err := lockCount(ctx, q, org, countID)
	if err != nil {
		return AssetCount{}, 0, err
	}
	if count.Status == CountClosed {
		if err := tx.Commit(); err != nil {
			return AssetCount{}, 0, err
		}
		return countFromRow(count), 0, nil
	}
	if _, err := q.InsertMissingCountLines(ctx, sqlcgen.InsertMissingCountLinesParams{
		OrgID:      org,
		CountID:    countID,
		SiteID:     count.SiteID,
		RecordedBy: actor,
	}); err != nil {
		return AssetCount{}, 0, err
	}
	lines, err := q.ListAssetCountLines(ctx, sqlcgen.ListAssetCountLinesParams{OrgID: org, CountID: countID})
	if err != nil {
		return AssetCount{}, 0, err
	}
	now := time.Now().UTC()
	opened := 0
	for _, line := range lines {
		if line.Result == ResultFound {
			continue
		}
		var expected, actual int64 = 1, 1
		if line.Result == ResultMissing {
			actual = 0
		}
		if line.Result == ResultUnexpected {
			expected = 0
		}
		if _, err := disc.OpenCountDiscrepancyTx(ctx, tx, CountDiscrepancy{
			LineID:     line.ID,
			SiteID:     count.SiteID,
			Result:     line.Result,
			Expected:   expected,
			Actual:     actual,
			DetectedAt: now,
		}); err != nil {
			return AssetCount{}, 0, err
		}
		opened++
	}
	if err := q.CloseAssetCount(ctx, sqlcgen.CloseAssetCountParams{ID: countID, OrgID: org, ClosedBy: sql.NullString{String: actor, Valid: true}}); err != nil {
		return AssetCount{}, 0, err
	}
	closed, err := q.GetAssetCount(ctx, sqlcgen.GetAssetCountParams{ID: countID, OrgID: org})
	if err != nil {
		return AssetCount{}, 0, err
	}
	if err := tx.Commit(); err != nil {
		return AssetCount{}, 0, err
	}
	return countFromRow(closed), opened, nil
}

// ApplyCountResolutionTx applies one resolved asset-count discrepancy inside
// the discrepancies resolve transaction. Only a corrected resolution changes an
// asset: a missing asset becomes lost, a damaged asset goes to repair and a
// wrong-location asset moves to the location found. Each change goes through
// updateAssetTx, so it writes the same revision and event rows as the status
// and move endpoints. The caller needs assets.counts.manage on the count's site.
func (s *PostgresStore) ApplyCountResolutionTx(ctx context.Context, tx *sql.Tx, r CountResolution) error {
	org := orgID(ctx)
	q := sqlcgen.New(tx)
	lineRow, err := q.GetAssetCountLine(ctx, sqlcgen.GetAssetCountLineParams{ID: r.LineID, OrgID: org})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCountLineNotFound
	}
	if err != nil {
		return err
	}
	count, err := q.GetAssetCount(ctx, sqlcgen.GetAssetCountParams{ID: lineRow.CountID, OrgID: org})
	if err != nil {
		return err
	}
	allowed, err := identity.ContextHasPermission(ctx, identity.PermAssetsCountsManage, identity.SiteScope(count.SiteID.String()))
	if err != nil || !allowed {
		return ErrCountResolutionForbidden
	}
	if r.ResolutionKind != resolutionCorrected {
		return nil
	}
	line := lineFromRow(lineRow)
	if line.Result == ResultUnexpected {
		return fmt.Errorf("%w: an unexpected asset is moved with the move action, not corrected here", ErrCountResolutionRefused)
	}
	apply := func(a *Asset) error {
		if a.SiteID != count.SiteID {
			return fmt.Errorf("%w: asset is no longer at the counted site", ErrCountResolutionRefused)
		}
		switch line.Result {
		case ResultMissing:
			a.Status = StatusLost
		case ResultDamaged:
			a.Status = StatusInRepair
		case ResultWrongLocation:
			if line.FoundLocationLabel == nil {
				return fmt.Errorf("%w: no location recorded", ErrCountResolutionRefused)
			}
			a.LocationLabel = line.FoundLocationLabel
		default:
			return fmt.Errorf("%w: nothing to correct", ErrCountResolutionRefused)
		}
		return nil
	}
	_, err = updateAssetTx(ctx, tx, lineRow.AssetID, Mutation{
		Actor: r.Actor,
		Note:  r.Note,
		Apply: apply,
	})
	if errors.Is(err, ErrInvalidTransition) {
		return fmt.Errorf("%w: %v", ErrCountResolutionRefused, err)
	}
	return err
}
