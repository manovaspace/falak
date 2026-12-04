package httpapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// assetPort adapts the assets store's read-only lookup to the expenses module's
// AssetPort (ADR-052). Expenses never reads the assets tables; this adapter is the
// only path, and it answers "not enabled" before any asset row is read.
type assetPort struct {
	store        assets.Store
	entitlements entitlements.Entitlements
}

// NewAssetPort builds the expenses asset port over the assets store and the
// entitlement checker of the same process.
func NewAssetPort(store assets.Store, checker entitlements.Entitlements) expenses.AssetPort {
	return assetPort{store: store, entitlements: checker}
}

// AssetsEnabled reports the assets entitlement of the caller's organization.
func (p assetPort) AssetsEnabled(ctx context.Context) (bool, error) {
	if p.entitlements == nil {
		return false, nil
	}
	return p.entitlements.Enabled(ctx, tenancy.MustOrg(ctx), entitlements.ModuleAssets)
}

// LookupAsset answers whether the asset exists in the caller's organization and
// which site it belongs to. It reads through the assets store only.
func (p assetPort) LookupAsset(ctx context.Context, id uuid.UUID) (expenses.AssetVerdict, error) {
	enabled, err := p.AssetsEnabled(ctx)
	if err != nil {
		return expenses.AssetVerdict{}, err
	}
	if !enabled || p.store == nil {
		return expenses.AssetVerdict{}, expenses.ErrAssetsModuleNotEnabled
	}
	asset, err := p.store.GetAsset(ctx, id)
	if err != nil {
		if err == assets.ErrNotFound {
			return expenses.AssetVerdict{}, nil
		}
		return expenses.AssetVerdict{}, err
	}
	return expenses.AssetVerdict{Found: true, SiteID: asset.SiteID}, nil
}
