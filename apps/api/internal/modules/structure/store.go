package structure

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// DefaultSiteName is the initial site every organization receives on
// provisioning and migration backfill (ADR-080).
const DefaultSiteName = "مرکز اصلی"

// SiteType is the closed classification of a site.
type SiteType string

const (
	SiteBranch     SiteType = "branch"
	SiteProduction SiteType = "production"
	SiteWarehouse  SiteType = "warehouse"
	SiteOffice     SiteType = "office"
	SiteVirtual    SiteType = "virtual"
)

// DefaultSiteType is assigned to the initial «مرکز اصلی» site.
const DefaultSiteType = SiteBranch

// ValidSiteType reports whether value belongs to the closed site type set.
func ValidSiteType(value SiteType) bool {
	switch value {
	case SiteBranch, SiteProduction, SiteWarehouse, SiteOffice, SiteVirtual:
		return true
	default:
		return false
	}
}

// Site is one organization structural unit («مرکز»).
type Site struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Type      SiteType  `json:"type"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateSiteInput creates one site in the active organization.
type CreateSiteInput struct {
	Name string   `json:"name"`
	Type SiteType `json:"type"`
}

// RenameSiteInput renames an existing site.
type RenameSiteInput struct {
	Name string `json:"name"`
}

// ActiveLocationChecker answers whether a site still holds active inventory
// locations. Inventory implements this port so structure never reads inventory
// tables directly (ADR-052).
type ActiveLocationChecker interface {
	HasActiveLocationsForSite(ctx context.Context, siteID uuid.UUID) (bool, error)
}

// Store owns reads and writes on structure.sites within the caller's tenant.
type Store interface {
	ListSites(ctx context.Context, includeInactive bool) ([]Site, error)
	GetSite(ctx context.Context, id uuid.UUID) (Site, error)
	CreateSite(ctx context.Context, input CreateSiteInput) (Site, error)
	RenameSite(ctx context.Context, id uuid.UUID, input RenameSiteInput) (Site, error)
	SetSiteActive(ctx context.Context, id uuid.UUID, active bool) error
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}

func normalizeSiteName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", invalidError(apierr.NameRequired, "site name is required")
	}
	if len([]rune(name)) > 120 {
		return "", invalidError(apierr.InvalidName, "site name must be at most 120 characters")
	}
	return name, nil
}
