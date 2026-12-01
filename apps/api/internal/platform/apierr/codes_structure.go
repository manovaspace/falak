package apierr

// Codes owned by the core structure module (sites and business-day settings).
const (
	InvalidBusinessDayCutoff Code = "invalid_business_day_cutoff"
	InvalidSiteType          Code = "invalid_site_type"
	SiteHasActiveLocations   Code = "site_has_active_locations"
	SiteNotFound             Code = "site_not_found"
)

var structureCodes = []Code{
	InvalidBusinessDayCutoff,
	InvalidSiteType,
	SiteHasActiveLocations,
	SiteNotFound,
}
