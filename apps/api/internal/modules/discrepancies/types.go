package discrepancies

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

var (
	// ErrNotFound is returned when a discrepancy or tolerance does not exist in the caller's organization.
	ErrNotFound = errors.New("discrepancy not found")
	// ErrInvalid is returned when input fails domain validation.
	ErrInvalid = errors.New("invalid discrepancy input")
	// ErrAlreadyClosed is returned when attempting to resolve or dismiss a non-open discrepancy.
	ErrAlreadyClosed = errors.New("discrepancy is already resolved or dismissed")
	// ErrResolutionKindRequired is returned when resolving without a resolution_kind.
	ErrResolutionKindRequired = errors.New("resolution_kind is required")
	// ErrDismissReasonRequired is returned when dismissing without a reason.
	ErrDismissReasonRequired = errors.New("reason is required")
	// ErrInvalidKind is returned when kind is not in the closed set.
	ErrInvalidKind = errors.New("invalid discrepancy kind")
)

// Kind identifies one of the nine closed discrepancy categories (Money doc §15, ADR-084).
type Kind string

const (
	KindQuantityShort            Kind = "quantity_short"
	KindQuantityOver             Kind = "quantity_over"
	KindPriceVariance            Kind = "price_variance"
	KindUnbilledReceive          Kind = "unbilled_receive"
	KindCashOverShort            Kind = "cash_over_short"
	KindSettlementMismatch       Kind = "settlement_mismatch"
	KindReconciliationDifference Kind = "reconciliation_difference"
	KindChequeBounced            Kind = "cheque_bounced"
	KindAssetCountDifference     Kind = "asset_count_difference"
)

// ValidKind reports whether k belongs to the closed set of 9 kinds.
func ValidKind(k Kind) bool {
	switch k {
	case KindQuantityShort,
		KindQuantityOver,
		KindPriceVariance,
		KindUnbilledReceive,
		KindCashOverShort,
		KindSettlementMismatch,
		KindReconciliationDifference,
		KindChequeBounced,
		KindAssetCountDifference:
		return true
	default:
		return false
	}
}

// ParseKind parses raw into a valid Kind.
func ParseKind(raw string) (Kind, error) {
	k := Kind(strings.TrimSpace(raw))
	if !ValidKind(k) {
		return "", ErrInvalidKind
	}
	return k, nil
}

// DefaultOwnerRole returns the code-defined default owner role for kind (Money doc §15).
func DefaultOwnerRole(kind Kind) string {
	switch kind {
	case KindQuantityShort, KindQuantityOver, KindUnbilledReceive:
		return "supervisor"
	case KindPriceVariance, KindSettlementMismatch, KindReconciliationDifference, KindChequeBounced:
		return "accountant"
	case KindCashOverShort, KindAssetCountDifference:
		return "site_manager"
	default:
		return ""
	}
}

// Status is the lifecycle state of a discrepancy.
type Status string

const (
	StatusOpen      Status = "open"
	StatusResolved  Status = "resolved"
	StatusDismissed Status = "dismissed"
)

// DiscrepancyStatusSummary exposes only the lifecycle status and resolution
// kind of a discrepancy across module boundaries (ADR-052).
type DiscrepancyStatusSummary struct {
	Status         Status
	ResolutionKind *string
}

// SourceRecordDiscrepancy identifies a discrepancy linked by source ref to a
// caller-owned record without exposing discrepancy internals (ADR-052).
type SourceRecordDiscrepancy struct {
	DiscrepancyID  uuid.UUID
	SourceRecordID uuid.UUID
	SourceVersion  int64
}

// ValidStatus reports whether s is open, resolved, or dismissed.
func ValidStatus(s Status) bool {
	switch s {
	case StatusOpen, StatusResolved, StatusDismissed:
		return true
	default:
		return false
	}
}

// ParseStatus parses raw into a valid Status.
func ParseStatus(raw string) (Status, error) {
	s := Status(strings.TrimSpace(raw))
	if !ValidStatus(s) {
		return "", ErrInvalid
	}
	return s, nil
}

// Tolerance configures acceptable percent and/or absolute difference for an item or category.
type Tolerance struct {
	ID             uuid.UUID `json:"id,omitempty"`
	TargetType     string    `json:"target_type,omitempty"`
	TargetID       uuid.UUID `json:"target_id,omitempty"`
	Percent        *string   `json:"percent,omitempty"`
	AbsoluteAmount *string   `json:"absolute_amount,omitempty"`
	Unit           *string   `json:"unit,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

// Discrepancy represents one persistent mismatch record with its source and resulting refs.
type Discrepancy struct {
	ID                uuid.UUID      `json:"id"`
	OrgID             uuid.UUID      `json:"org_id"`
	SiteID            *uuid.UUID     `json:"site_id,omitempty"`
	Kind              Kind           `json:"kind"`
	Status            Status         `json:"status"`
	Expected          string         `json:"expected"`
	Actual            string         `json:"actual"`
	Difference        string         `json:"difference"`
	Unit              string         `json:"unit"`
	DetectedAt        time.Time      `json:"detected_at"`
	AssignedRole      string         `json:"assigned_role"`
	AssigneeSubject   *string        `json:"assignee_subject,omitempty"`
	DueOn             *string        `json:"due_on,omitempty"`
	ResolutionKind    *string        `json:"resolution_kind,omitempty"`
	ResolutionNote    *string        `json:"resolution_note,omitempty"`
	ResolvedBySubject *string        `json:"resolved_by_subject,omitempty"`
	ResolvedAt        *time.Time     `json:"resolved_at,omitempty"`
	SourceRefs        []refs.Ref     `json:"source_refs"`
	ResultingRefs     []refs.Ref     `json:"resulting_refs"`
	RefSummaries      []refs.Summary `json:"ref_summaries,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

// OpenInput contains the fields required to open a discrepancy record.
type OpenInput struct {
	SiteID          *uuid.UUID
	Kind            Kind
	SourceRefs      []refs.Ref
	Expected        string
	Actual          string
	Difference      string
	Unit            string
	DetectedAt      *time.Time
	AssignedRole    string
	AssigneeSubject *string
	DueOn           *time.Time
}

// ResolveInput resolves an open discrepancy with an explicit resolution kind.
type ResolveInput struct {
	ResolutionKind string     `json:"resolution_kind"`
	ResolutionNote *string    `json:"resolution_note"`
	ResultingRefs  []refs.Ref `json:"resulting_refs"`
	ActorSubject   string     `json:"-"`
}

// DismissInput dismisses an open discrepancy with a required reason.
type DismissInput struct {
	Reason       string `json:"reason"`
	ActorSubject string `json:"-"`
}

// ReassignInput updates the assigned role and/or specific assignee subject of an open discrepancy.
type ReassignInput struct {
	AssignedRole    *string `json:"assigned_role,omitempty"`
	AssigneeSubject *string `json:"assignee_subject,omitempty"`
	ClearAssignee   bool    `json:"clear_assignee,omitempty"`
	ActorSubject    string  `json:"-"`
}

// NotificationInput is the port payload emitted when a discrepancy is opened,
// reassigned, or ages past its due date.
type NotificationInput struct {
	RecipientSubjects []string
	Kind              string
	TitleKey          string
	Params            map[string]any
	Link              *refs.Ref
	DedupKey          *string
}

// SiteScopeFilter restricts list and summary queries to the caller's allowed sites.
type SiteScopeFilter struct {
	Restrict bool
	SiteIDs  []uuid.UUID
}

// ListFilter filters the discrepancy inbox query.
type ListFilter struct {
	Status    *Status
	Kind      *Kind
	SiteID    *uuid.UUID
	Module    *string
	Assignee  *string
	Due       *time.Time
	DueBefore *time.Time
	Overdue   bool
	SiteScope SiteScopeFilter
	Page      int
	PageSize  int
}

// ModuleSummaryCount holds open discrepancy count for a source module.
type ModuleSummaryCount struct {
	Module    string `json:"module"`
	OpenCount int    `json:"open_count"`
}

// SiteSummaryCount holds open discrepancy count for a site (or nil for org-level).
type SiteSummaryCount struct {
	SiteID    *uuid.UUID `json:"site_id"`
	OpenCount int        `json:"open_count"`
}

// Summary reports open discrepancy counts across modules and sites for the needs-attention strip.
type Summary struct {
	TotalOpen    int                  `json:"total_open"`
	OverdueCount int                  `json:"overdue_count"`
	ByModule     []ModuleSummaryCount `json:"by_module"`
	BySite       []SiteSummaryCount   `json:"by_site"`
}
