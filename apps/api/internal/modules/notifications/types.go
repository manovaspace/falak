package notifications

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

var (
	// ErrNotFound is returned when a notification does not exist for the
	// caller's organization and subject.
	ErrNotFound = errors.New("notification not found")
	// ErrInvalid is returned when notification input fails validation.
	ErrInvalid = errors.New("invalid notification input")
)

// Notification represents one persisted in-app notification for a single
// recipient subject inside an organization.
type Notification struct {
	ID               uuid.UUID      `json:"id"`
	OrgID            uuid.UUID      `json:"org_id"`
	RecipientSubject string         `json:"recipient_subject"`
	Kind             string         `json:"kind"`
	TitleKey         string         `json:"title_key"`
	Params           map[string]any `json:"params"`
	Link             *refs.Ref      `json:"link,omitempty"`
	DedupKey         *string        `json:"dedup_key,omitempty"`
	ReadAt           *time.Time     `json:"read_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
}

// CreateInput defines one notification batch emitted to one or more recipient
// subjects in the context's organization.
type CreateInput struct {
	RecipientSubjects []string
	Kind              string
	TitleKey          string
	Params            map[string]any
	Link              *refs.Ref
	DedupKey          *string
}

// ListFilter configures listing notifications for one authenticated subject.
type ListFilter struct {
	UnreadOnly bool
	Page       int
	PageSize   int
}

// ListResult is the paginated response for GET /api/v1/me/notifications.
type ListResult struct {
	Items       []Notification `json:"items"`
	Page        int            `json:"page"`
	PageSize    int            `json:"page_size"`
	Total       int            `json:"total"`
	UnreadCount int            `json:"unread_count"`
}
