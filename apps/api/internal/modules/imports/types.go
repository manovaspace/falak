package imports

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ScopeKind says what a batch belongs to: a site or a money account.
type ScopeKind string

const (
	ScopeSite    ScopeKind = "site"
	ScopeAccount ScopeKind = "account"
)

// BatchStatus is staged while any line is pending and reviewed once none is.
type BatchStatus string

const (
	BatchStaged   BatchStatus = "staged"
	BatchReviewed BatchStatus = "reviewed"
)

// ReviewState is the review state of one staged line.
type ReviewState string

const (
	ReviewPending         ReviewState = "pending"
	ReviewAcceptedAsDraft ReviewState = "accepted_as_draft"
	ReviewMatched         ReviewState = "matched"
	ReviewSkipped         ReviewState = "skipped"
)

// ReviewAction is what a reviewer does with one pending line.
type ReviewAction string

const (
	ActionAcceptAsDraft ReviewAction = "accept_as_draft"
	ActionMatch         ReviewAction = "match"
	ActionSkip          ReviewAction = "skip"
)

// Batch is one source delivery. Dates are calendar days (YYYY-MM-DD).
type Batch struct {
	ID             uuid.UUID   `json:"id"`
	ScopeKind      ScopeKind   `json:"scope_kind"`
	SiteID         *uuid.UUID  `json:"site_id"`
	AccountID      *uuid.UUID  `json:"account_id"`
	SourceKey      string      `json:"source_key"`
	PeriodStart    string      `json:"period_start"`
	PeriodEnd      string      `json:"period_end"`
	IdempotencyKey string      `json:"idempotency_key"`
	Status         BatchStatus `json:"status"`
	LineCount      int         `json:"line_count"`
	CreatedBy      string      `json:"created_by"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	Lines          []Line      `json:"lines,omitempty"`
}

// Line is one external record of a batch. Raw values are kept as sent.
type Line struct {
	ID              uuid.UUID       `json:"id"`
	BatchID         uuid.UUID       `json:"batch_id"`
	SourceKey       string          `json:"source_key"`
	ExternalID      string          `json:"external_id"`
	LineNo          int             `json:"line_no"`
	RawValues       json.RawMessage `json:"raw_values"`
	MappingResult   json.RawMessage `json:"mapping_result"`
	SuggestedMatch  json.RawMessage `json:"suggested_match"`
	ReviewState     ReviewState     `json:"review_state"`
	MatchedRecordID *uuid.UUID      `json:"matched_record_id"`
	ReviewedBy      *string         `json:"reviewed_by"`
	ReviewedAt      *time.Time      `json:"reviewed_at"`
	CreatedAt       time.Time       `json:"created_at"`
}

// LineInput is one line handed in by a source adapter.
type LineInput struct {
	ExternalID     string
	RawValues      json.RawMessage
	MappingResult  json.RawMessage
	SuggestedMatch json.RawMessage
}

// CreateInput is a new batch with its lines. Dates are already validated.
type CreateInput struct {
	IdempotencyKey string
	ScopeKind      ScopeKind
	SiteID         *uuid.UUID
	AccountID      *uuid.UUID
	SourceKey      string
	PeriodStart    string
	PeriodEnd      string
	CreatedBy      string
	Lines          []LineInput
}

// CreateResult reports what a create call did. Replayed is true when the
// idempotency key already named a batch, in which case nothing was written.
// AlreadySeen lists the external ids that an earlier batch already stored.
type CreateResult struct {
	Batch       Batch
	Created     int
	AlreadySeen []string
	Replayed    bool
}

// ReviewInput is one review action on a line.
type ReviewInput struct {
	Action          ReviewAction
	MatchedRecordID *uuid.UUID
	ReviewedBy      string
}

// SiteScopeFilter limits list reads to the sites the caller may see. Restrict
// false means every batch, account-scoped ones included.
type SiteScopeFilter struct {
	Restrict bool
	SiteIDs  []uuid.UUID
}

// ListFilter is the batch list query after parsing.
type ListFilter struct {
	Scope    SiteScopeFilter
	SiteID   *uuid.UUID
	Page     int
	PageSize int
}

var (
	// ErrNotFound is returned when a batch or line does not exist for the organization.
	ErrNotFound = errors.New("imports: not found")
	// ErrLineAlreadyReviewed is returned when a line is no longer pending.
	ErrLineAlreadyReviewed = errors.New("imports: line already reviewed")
	// ErrInvalidAction is returned for an unknown review action.
	ErrInvalidAction = errors.New("imports: invalid review action")
)
