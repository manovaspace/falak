package assets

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

const assetCountLineRefType = "asset_count_line"

// DescribeMany implements refs.Describer for asset count lines.
// Callers need assets.read or discrepancies.read on the count's site.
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
		if ref.Module != "assets" || ref.Type != assetCountLineRefType {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		var countID, siteID, result, countStatus string
		err := tx.QueryRowContext(ctx, `
			SELECT l.count_id::text, c.site_id::text, l.result, c.status
			FROM assets.asset_count_lines l
			JOIN assets.asset_counts c ON c.org_id = l.org_id AND c.id = l.count_id
			WHERE l.org_id = $1 AND l.id = $2`, org, ref.ID).Scan(&countID, &siteID, &result, &countStatus)
		if errors.Is(err, sql.ErrNoRows) {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		if err != nil {
			return nil, err
		}
		scope := identity.SiteScope(siteID)
		canRead, err := identity.ContextHasPermission(ctx, identity.PermAssetsRead, scope)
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
			Label:      fmt.Sprintf("Asset count · %s", result),
			Status:     countStatus,
			Path:       "/assets/counts?open=" + countID,
		})
	}
	return out, nil
}
