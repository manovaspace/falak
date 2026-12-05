package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// receiveBatchType is the ref type of a receive batch (ADR-082 drill-down).
const receiveBatchType = "receive_batch"

// receiveBatchSummaryPermissions are the permissions that show a receive batch to a caller
// who cannot read inventory: discrepancy and finance readers (#679, ADR-082). Such a caller
// gets the label, status and path only, and only for the sites the permission covers.
var receiveBatchSummaryPermissions = []authorization.Permission{
	identity.PermDiscrepanciesRead,
	identity.PermFinanceEntriesRead,
}

// DescribeMany implements refs.Describer for inventory receive batches. A caller with
// inventory.receive or movements.read.all gets the full label (with the line count). A
// caller with only a summary permission gets the date label, status and path, when one of
// those permissions covers every site the receive touched. Anyone else gets a restricted
// summary.
func (s *PostgresStore) DescribeMany(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
	if err := refs.ValidateMany(targetRefs); err != nil {
		return nil, err
	}
	out := make([]refs.Summary, len(targetRefs))
	if len(targetRefs) == 0 {
		return out, nil
	}
	if !identity.HasAuthorization(ctx) {
		for i, ref := range targetRefs {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	}
	full, err := receiveBatchFullAccess(ctx)
	if err != nil {
		return nil, err
	}
	var grants []siteGrant
	if !full {
		grants, err = receiveBatchSummaryGrants(ctx)
		if err != nil {
			return nil, err
		}
		if len(grants) == 0 {
			for i, ref := range targetRefs {
				out[i] = refs.RestrictedSummary(ref)
			}
			return out, nil
		}
	}
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	for i, ref := range targetRefs {
		if ref.Module != "inventory" || ref.Type != receiveBatchType {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		var lines int
		var created string
		var invoiceLater bool
		err := tx.QueryRowContext(ctx, `SELECT b.invoice_later, to_char(b.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD'),
			(SELECT count(*) FROM inventory.stock_movements sm WHERE sm.org_id=b.org_id AND sm.batch_id=b.id)
			FROM inventory.inventory_movement_batches b WHERE b.org_id=$1 AND b.id=$2 AND b.action='receive'`,
			org, ref.ID).Scan(&invoiceLater, &created, &lines)
		if errors.Is(err, sql.ErrNoRows) {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		if err != nil {
			return nil, err
		}
		label := fmt.Sprintf("Receive · %s · %d lines", created, lines)
		if !full {
			sites, err := receiveBatchSites(ctx, tx, org, ref.ID)
			if err != nil {
				return nil, err
			}
			if !receiveBatchVisible(grants, sites) {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
			label = fmt.Sprintf("Receive · %s", created)
		}
		status := "received"
		if invoiceLater {
			status = "awaiting_invoice"
		}
		out[i] = refs.Summary{
			Ref:        ref,
			Accessible: true,
			Label:      label,
			Status:     status,
			Path:       "/inventory/movements",
		}
	}
	return out, nil
}

// receiveBatchFullAccess reports whether the caller may read a receive batch's detail.
func receiveBatchFullAccess(ctx context.Context) (bool, error) {
	canRead, err := identity.ContextHasPermission(ctx, identity.PermInventoryReceive)
	if err != nil || canRead {
		return canRead, err
	}
	return identity.ContextHasPermission(ctx, identity.PermMovementsReadAll)
}

// siteGrant is the set of sites one permission covers: every site, or the listed ones.
type siteGrant struct {
	all   bool
	sites map[uuid.UUID]struct{}
}

// receiveBatchSummaryGrants returns the site grants of the summary permissions the caller holds.
func receiveBatchSummaryGrants(ctx context.Context) ([]siteGrant, error) {
	var grants []siteGrant
	for _, perm := range receiveBatchSummaryPermissions {
		all, values, err := identity.AllowedSites(ctx, perm)
		if err != nil {
			return nil, err
		}
		if !all && len(values) == 0 {
			continue
		}
		grant := siteGrant{all: all, sites: make(map[uuid.UUID]struct{}, len(values))}
		for _, value := range values {
			if id, err := uuid.Parse(value); err == nil {
				grant.sites[id] = struct{}{}
			}
		}
		grants = append(grants, grant)
	}
	return grants, nil
}

// receiveBatchVisible reports whether one grant covers every site the receive touched. A
// receive with no stock movement touches no site, so only an organization-wide grant shows it.
func receiveBatchVisible(grants []siteGrant, sites []uuid.UUID) bool {
	for _, grant := range grants {
		if grant.all {
			return true
		}
		if len(sites) == 0 {
			continue
		}
		covered := true
		for _, site := range sites {
			if _, ok := grant.sites[site]; !ok {
				covered = false
				break
			}
		}
		if covered {
			return true
		}
	}
	return false
}

// receiveBatchSites returns the distinct sites of the locations a receive batch moved stock into.
func receiveBatchSites(ctx context.Context, tx *sql.Tx, org, batchID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT l.site_id
		FROM inventory.stock_movements sm
		JOIN inventory.locations l ON l.org_id=sm.org_id AND l.id=sm.location_id
		WHERE sm.org_id=$1 AND sm.batch_id=$2`, org, batchID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var sites []uuid.UUID
	for rows.Next() {
		var site uuid.UUID
		if err := rows.Scan(&site); err != nil {
			return nil, err
		}
		sites = append(sites, site)
	}
	return sites, rows.Err()
}
