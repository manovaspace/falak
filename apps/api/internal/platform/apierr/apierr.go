package apierr

import "slices"

// Code is a stable machine error code. It is the `error` field of the envelope.
type Code string

// Failure is a refusal with a status, a stable code and a client-safe message.
// Details optionally carries structured fields such as fixable_by.
type Failure struct {
	Status  int
	Code    Code
	Message string
	Details map[string]any
}

// Error implements error.
func (f *Failure) Error() string {
	return f.Message
}

// New returns a *Failure with the given status, code and message.
func New(status int, code Code, message string) error {
	return &Failure{Status: status, Code: code, Message: message}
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
	codes := make([]Code, 0, len(commonCodes)+len(inventoryCodes)+len(expensesCodes)+len(identityCodes)+len(platformCodes)+len(structureCodes)+len(partiesCodes)+len(salesCodes)+len(discrepanciesCodes))
	codes = append(codes, commonCodes...)
	codes = append(codes, inventoryCodes...)
	codes = append(codes, expensesCodes...)
	codes = append(codes, identityCodes...)
	codes = append(codes, platformCodes...)
	codes = append(codes, structureCodes...)
	codes = append(codes, partiesCodes...)
	codes = append(codes, salesCodes...)
	codes = append(codes, discrepanciesCodes...)
	slices.Sort(codes)
	return codes
}
