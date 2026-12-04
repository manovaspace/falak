package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// receiveBatchType is the ref type of a receive batch (ADR-082 drill-down).
const receiveBatchType = "receive_batch"

// DescribeMany implements refs.Describer for inventory receive batches. It runs
// with the caller's principal: a caller without inventory.receive or
// movements.read.all gets a restricted summary and no detail.
func (s *PostgresStore) DescribeMany(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
	if err := refs.ValidateMany(targetRefs); err != nil {
		return nil, err
	}
	out := make([]refs.Summary, len(targetRefs))
	if len(targetRefs) == 0 {
		return out, nil
	}
	canRead, err := identity.ContextHasPermission(ctx, identity.PermInventoryReceive)
	if err != nil {
		return nil, err
	}
	if !canRead {
		canRead, err = identity.ContextHasPermission(ctx, identity.PermMovementsReadAll)
		if err != nil {
			return nil, err
		}
	}
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	for i, ref := range targetRefs {
		if ref.Module != "inventory" || ref.Type != receiveBatchType || !canRead {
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
		status := "received"
		if invoiceLater {
			status = "awaiting_invoice"
		}
		out[i] = refs.Summary{
			Ref:        ref,
			Accessible: true,
			Label:      fmt.Sprintf("Receive · %s · %d lines", created, lines),
			Status:     status,
			Path:       "/inventory/movements",
		}
	}
	return out, nil
}
