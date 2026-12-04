package assets

import "errors"

var (
	// ErrNotFound reports a class or asset missing in the caller's organization.
	ErrNotFound = errors.New("assets: not found")
	// ErrClassNotFound reports a class id that does not exist in the organization.
	ErrClassNotFound = errors.New("assets: class not found")
	// ErrCodeTaken reports a tag code already used in the organization.
	ErrCodeTaken = errors.New("assets: code taken")
	// ErrVersionConflict reports a stale expected_version.
	ErrVersionConflict = errors.New("assets: version conflict")
	// ErrDisposalKindRequired reports a disposal without a closed disposal kind.
	ErrDisposalKindRequired = errors.New("assets: disposal kind required")
	// ErrInvalidUnit reports a quantity above one on an asset that has a serial,
	// a custodian or a warranty, which must be single units.
	ErrInvalidUnit = errors.New("assets: invalid unit")
)
