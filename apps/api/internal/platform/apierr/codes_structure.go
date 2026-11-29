package apierr

// Codes owned by the core structure module (sites).
const (
	InvalidSiteType        Code = "invalid_site_type"
	SiteHasActiveLocations Code = "site_has_active_locations"
	SiteNotFound           Code = "site_not_found"
)

var structureCodes = []Code{
	InvalidSiteType,
	SiteHasActiveLocations,
	SiteNotFound,
}
