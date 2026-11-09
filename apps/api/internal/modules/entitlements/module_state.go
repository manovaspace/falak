package entitlements

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Launcher states. A module the plan does not allow is not_in_plan whatever its
// switch says; a module the plan allows is enabled when its switch is on and
// available when it is off.
const (
	StateEnabled   = "enabled"
	StateAvailable = "available"
	StateNotInPlan = "not_in_plan"
)

// Request statuses, as the database stores them.
const (
	RequestOpen      = "open"
	RequestApproved  = "approved"
	RequestDeclined  = "declined"
	RequestCancelled = "cancelled"
)

// Outbox subjects for a module request and its resolution.
const (
	SubjectModuleRequested       = "falak.module.requested"
	SubjectModuleRequestResolved = "falak.module.request_resolved"
)

// maxRequestNoteCharacters caps the note a tenant writes with a request.
const maxRequestNoteCharacters = 500

var (
	// ErrModuleInPlan is returned when a module is requested although the plan
	// already allows it.
	ErrModuleInPlan = errors.New("module already in plan")
	// ErrRequestExists is returned when the organization already has an open
	// request for the module.
	ErrRequestExists = errors.New("module request already open")
	// ErrRequestNotFound is returned when no open request matches the id, module
	// and organization.
	ErrRequestNotFound = errors.New("module request not found")
	// ErrInvalidRequest is returned when a request note or actor is not
	// acceptable.
	ErrInvalidRequest = errors.New("invalid module request")
	// ErrRequestNoteTooLong is returned when a request note is longer than 500
	// characters. It wraps ErrInvalidRequest, so both checks match it.
	ErrRequestNoteTooLong = fmt.Errorf("%w: note is longer than %d characters", ErrInvalidRequest, maxRequestNoteCharacters)
)

// ModuleState maps the plan and the switch to the launcher state.
func ModuleState(inPlan, enabled bool) string {
	switch {
	case !inPlan:
		return StateNotInPlan
	case enabled:
		return StateEnabled
	default:
		return StateAvailable
	}
}

// OpenRequest is the open request a launcher entry shows: its id and when it
// was made.
type OpenRequest struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

// ModuleStatus is one launcher entry for one organization.
type ModuleStatus struct {
	Descriptor
	State   string
	Request *OpenRequest
}

// ModuleRequest is one row of entitlements.module_requests.
type ModuleRequest struct {
	ID             uuid.UUID
	OrgID          uuid.UUID
	Module         Module
	RequestedBy    string
	Note           string
	Status         string
	ResolvedBy     string
	ResolutionNote string
	CreatedAt      time.Time
	ResolvedAt     *time.Time
}

// ValidateRequestNote trims the note and checks its length. A note longer than
// 500 characters is ErrRequestNoteTooLong.
func ValidateRequestNote(note string) (string, error) {
	trimmed := strings.TrimSpace(note)
	if len([]rune(trimmed)) > maxRequestNoteCharacters {
		return "", ErrRequestNoteTooLong
	}
	return trimmed, nil
}
