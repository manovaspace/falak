package structure

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
)

// LocationSiteLookup resolves the owning site of an inventory location and
// lists locations inside a site through inventory's port so structure never
// reads inventory tables (ADR-052).
type LocationSiteLookup interface {
	LocationSite(ctx context.Context, locationID uuid.UUID) (uuid.UUID, bool, error)
	LocationsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
}

// Port is the cross-module structure facade consumed by inventory (sites list
// and validation), identity (site-to-location containment in ADR-080 / IAM §6),
// and sales/finance (effective business-day cut-off per site).
type Port interface {
	ListSites(ctx context.Context) ([]Site, error)
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
	SiteOfLocation(ctx context.Context, locationID uuid.UUID) (uuid.UUID, bool, error)
	LocationsOfSite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
	BusinessDayCutoff(ctx context.Context, siteID uuid.UUID) (time.Duration, error)
	BusinessDateForSite(ctx context.Context, siteID uuid.UUID, occurredAt time.Time) (businessday.Date, error)
}

type portAdapter struct {
	store     Store
	locations LocationSiteLookup
}

// NewPort builds a cross-module structure Port backed by store and an optional
// inventory LocationSiteLookup (nil when inventory is not wired).
func NewPort(store Store, locations LocationSiteLookup) Port {
	return portAdapter{store: store, locations: locations}
}

func (p portAdapter) ListSites(ctx context.Context) ([]Site, error) {
	return p.store.ListSites(ctx, false)
}

func (p portAdapter) SiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.store.SiteExists(ctx, id)
}

func (p portAdapter) SiteOfLocation(ctx context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	if p.locations == nil || locationID == uuid.Nil {
		return uuid.Nil, false, nil
	}
	return p.locations.LocationSite(ctx, locationID)
}

func (p portAdapter) LocationsOfSite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	if p.locations == nil || siteID == uuid.Nil {
		return nil, nil
	}
	return p.locations.LocationsBySite(ctx, siteID)
}

func (p portAdapter) BusinessDayCutoff(ctx context.Context, siteID uuid.UUID) (time.Duration, error) {
	return p.store.BusinessDayCutoff(ctx, siteID)
}

func (p portAdapter) BusinessDateForSite(ctx context.Context, siteID uuid.UUID, occurredAt time.Time) (businessday.Date, error) {
	cutoff, err := p.store.BusinessDayCutoff(ctx, siteID)
	if err != nil {
		return businessday.Date{}, err
	}
	return businessday.BusinessDate(occurredAt, cutoff), nil
}
