package apierr

// Codes owned by the assets module.
const (
	AssetClassNotFound        Code = "asset_class_not_found"
	AssetNotFound             Code = "asset_not_found"
	AssetCodeTaken            Code = "asset_code_taken"
	AssetInvalidStatus        Code = "asset_invalid_status"
	AssetInvalidTransition    Code = "asset_invalid_transition"
	AssetDisposalKindRequired Code = "asset_disposal_kind_required"
	AssetInvalidUnit          Code = "asset_invalid_unit"
	AssetVersionConflict      Code = "asset_version_conflict"
	AssetSiteNotFound         Code = "asset_site_not_found"
	AssetCustodianNotFound    Code = "asset_custodian_not_found"
	AssetCountNotFound        Code = "asset_count_not_found"
	AssetCountNotOpen         Code = "asset_count_not_open"
	AssetCountAlreadyOpen     Code = "asset_count_already_open"
	AssetCountLineInvalid     Code = "asset_count_line_invalid"
)

var assetsCodes = []Code{
	AssetClassNotFound,
	AssetNotFound,
	AssetCodeTaken,
	AssetInvalidStatus,
	AssetInvalidTransition,
	AssetDisposalKindRequired,
	AssetInvalidUnit,
	AssetVersionConflict,
	AssetSiteNotFound,
	AssetCustodianNotFound,
	AssetCountNotFound,
	AssetCountNotOpen,
	AssetCountAlreadyOpen,
	AssetCountLineInvalid,
}
