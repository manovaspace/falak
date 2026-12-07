package apierr

// Platform codes are owned by the platform modules: branding, launcher, people,
// tenantentry, entitlements, provisioning, staff, middleware and httpapi.
const (
	// Branding: the settings body, colors, display name and image uploads.
	InvalidBranding       Code = "invalid_branding"
	PrimaryRequired       Code = "primary_required"
	InvalidColor          Code = "invalid_color"
	ColorLowContrast      Code = "color_low_contrast"
	AssetRequired         Code = "asset_required"
	AssetTooLarge         Code = "asset_too_large"
	UnreadableAsset       Code = "unreadable_asset"
	InvalidSvg            Code = "invalid_svg"
	InvalidImage          Code = "invalid_image"
	IconNotSquare         Code = "icon_not_square"
	UnsupportedAssetType  Code = "unsupported_asset_type"
	InvalidAssetKind      Code = "invalid_asset_kind"
	BrandingAssetNotFound Code = "branding_asset_not_found"

	// Launcher, tenant entry and people.
	ModuleNotFound      Code = "module_not_found"
	TenantNotFound      Code = "tenant_not_found"
	InvalidPeopleRecord Code = "invalid_people_record"
	// FractionalToman means a People amount is not a whole Toman.
	FractionalToman Code = "fractional_toman"

	// Middleware tenancy: the org claim the request must carry.
	OrgRequired Code = "org_required"
	InvalidOrg  Code = "invalid_org"

	// Staff console: filters, limits, modules, plans and module requests.
	InvalidLimits          Code = "invalid_limits"
	InvalidModule          Code = "invalid_module"
	ModuleNotInPlan        Code = "module_not_in_plan"
	PlanNotFound           Code = "plan_not_found"
	RequestNotFound        Code = "request_not_found"
	RequestAlreadyResolved Code = "request_already_resolved"

	// Launcher module requests and conflicts.
	InvalidModuleRequest Code = "invalid_module_request"
	NoteTooLong          Code = "note_too_long"
	NoSubscription       Code = "no_subscription"
	ModuleInPlan         Code = "module_in_plan"
	RequestExists        Code = "request_exists"

	// Staff tenant creation and owner invitations.
	OwnerContactInvalid       Code = "owner_contact_invalid"
	SlugTaken                 Code = "slug_taken"
	InvalidIdempotencyKey     Code = "invalid_idempotency_key"
	TenantProvisionIncomplete Code = "tenant_provision_incomplete"

	// Staff console: accounts. A state change the account cannot take is a conflict.
	UserNotFound      Code = "user_not_found"
	UserStateConflict Code = "user_state_conflict"
)

var platformCodes = []Code{
	InvalidBranding,
	PrimaryRequired,
	InvalidColor,
	ColorLowContrast,
	AssetRequired,
	AssetTooLarge,
	UnreadableAsset,
	InvalidSvg,
	InvalidImage,
	IconNotSquare,
	UnsupportedAssetType,
	InvalidAssetKind,
	BrandingAssetNotFound,
	ModuleNotFound,
	TenantNotFound,
	InvalidPeopleRecord,
	FractionalToman,
	OrgRequired,
	InvalidOrg,
	InvalidLimits,
	InvalidModule,
	ModuleNotInPlan,
	PlanNotFound,
	RequestNotFound,
	RequestAlreadyResolved,
	InvalidModuleRequest,
	NoteTooLong,
	NoSubscription,
	ModuleInPlan,
	RequestExists,
	OwnerContactInvalid,
	SlugTaken,
	InvalidIdempotencyKey,
	TenantProvisionIncomplete,
	UserNotFound,
	UserStateConflict,
}
