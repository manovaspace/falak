package apierr

import "slices"

// Code is a stable machine error code. It is the `error` field of the envelope.
type Code string

// Failure is a refusal with a status, a stable code and a client-safe message.
// For 403 refusals it may also carry structured reason, missing_permission and
// fixable_by fields so clients never hit a dead end.
type Failure struct {
	Status            int
	Code              Code
	Message           string
	Reason            string
	MissingPermission string
	FixableBy         []string
	Module            string
	LimitMinorUnits   any
	Details           map[string]any
}

// Error implements error.
func (f *Failure) Error() string {
	return f.Message
}

// New returns a *Failure with the given status, code and message.
func New(status int, code Code, message string) error {
	return &Failure{Status: status, Code: code, Message: message}
}

// NewForbidden returns a 403 *Failure carrying structured authorization context.
func NewForbidden(code Code, message, reason, missingPermission string, fixableBy []string) error {
	return &Failure{
		Status:            403,
		Code:              code,
		Message:           message,
		Reason:            reason,
		MissingPermission: missingPermission,
		FixableBy:         fixableBy,
	}
}

// FromStatus returns the generic code for an HTTP status.
func FromStatus(status int) Code {
	switch status {
	case 400:
		return InvalidRequest
	case 401:
		return AuthenticationRequired
	case 403:
		return Forbidden
	case 404:
		return NotFound
	case 405:
		return MethodNotAllowed
	case 409:
		return Conflict
	case 410:
		return Gone
	case 413:
		return PayloadTooLarge
	case 415:
		return UnsupportedMediaType
	case 422:
		return InvalidRequest
	case 429:
		return RateLimited
	case 500:
		return InternalError
	case 502:
		return UpstreamUnavailable
	case 503:
		return ServiceUnavailable
	case 504:
		return UpstreamUnavailable
	default:
		return RequestFailed
	}
}

// All returns every code in the catalog, sorted, as a new slice.
func All() []Code {
	codes := make([]Code, 0, len(commonCodes)+len(inventoryCodes)+len(expensesCodes)+len(identityCodes)+len(platformCodes)+len(structureCodes)+len(partiesCodes)+len(salesCodes)+len(discrepanciesCodes)+len(assetsCodes)+len(payslipsCodes))
	codes = append(codes, commonCodes...)
	codes = append(codes, inventoryCodes...)
	codes = append(codes, expensesCodes...)
	codes = append(codes, identityCodes...)
	codes = append(codes, platformCodes...)
	codes = append(codes, structureCodes...)
	codes = append(codes, partiesCodes...)
	codes = append(codes, salesCodes...)
	codes = append(codes, discrepanciesCodes...)
	codes = append(codes, assetsCodes...)
	codes = append(codes, payslipsCodes...)
	slices.Sort(codes)
	return codes
}
