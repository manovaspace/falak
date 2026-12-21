package sales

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

const dayCloseRefType = "day_close"

// DescribeMany implements refs.Describer for sales day closes.
// Callers need sales.day_close.read or discrepancies.read on the day close's site.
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
	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	for i, ref := range targetRefs {
		if ref.Module != "sales" || ref.Type != dayCloseRefType {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		var siteID string
		var businessDate, status string
		err := tx.QueryRowContext(ctx, `
			SELECT site_id::text, to_char(business_date, 'YYYY-MM-DD'), status
			FROM sales.day_closes
			WHERE org_id = $1 AND id = $2`, org, ref.ID).Scan(&siteID, &businessDate, &status)
		if errors.Is(err, sql.ErrNoRows) {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		if err != nil {
			return nil, err
		}
		scope := identity.SiteScope(siteID)
		canRead, err := identity.ContextHasPermission(ctx, identity.PermSalesDayCloseRead, scope)
		if err != nil {
			return nil, err
		}
		if !canRead {
			canDisc, discErr := identity.ContextHasPermission(ctx, identity.PermDiscrepanciesRead, scope)
			if discErr != nil {
				return nil, discErr
			}
			if !canDisc {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
		}
		out[i] = refs.SanitizeSummary(refs.Summary{
			Ref:        ref,
			Accessible: true,
			Label:      fmt.Sprintf("Day close · %s", businessDate),
			Status:     status,
			Path:       "/sales/day-closes?open=" + ref.ID.String(),
		})
	}
	return out, nil
}
