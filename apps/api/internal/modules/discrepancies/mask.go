package discrepancies

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// maskSensitiveFields hides expected, actual, and difference on monetary discrepancy
// kinds unless the caller holds the underlying module read/cost permission (#1443 Q10A).
// Missing conversions are not monetary values and remain visible.
func maskSensitiveFields(ctx context.Context, items []Discrepancy) {
	if len(items) == 0 || !identity.HasAuthorization(ctx) {
		return
	}
	for i := range items {
		d := &items[i]
		if isMissingConversion(d) {
			continue
		}
		var required authorization.Permission
		switch d.Kind {
		case KindPriceVariance:
			required = identity.PermInventoryCostRead
		case KindCashOverShort, KindReconciliationDifference, KindChequeBounced:
			required = identity.PermFinanceEntriesRead
		default:
			continue
		}
		if hasPermissionForSite(ctx, d.SiteID, required) {
			continue
		}
		d.Expected = ""
		d.Actual = ""
		d.Difference = ""
	}
}

func isMissingConversion(d *Discrepancy) bool {
	for _, ref := range d.SourceRefs {
		if ref.Type == SourceTypeBillLineConversion {
			return true
		}
	}
	return d.ResolutionNote != nil && *d.ResolutionNote == MissingConversionReason
}

func hasPermissionForSite(ctx context.Context, siteID *uuid.UUID, perm authorization.Permission) bool {
	if siteID != nil && *siteID != uuid.Nil {
		ok, err := identity.ContextHasPermission(ctx, perm, identity.SiteScope(siteID.String()))
		return err == nil && ok
	}
	ok, err := identity.ContextHasPermission(ctx, perm)
	return err == nil && ok
}
