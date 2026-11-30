package refs

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

var (
	// ErrInvalidRef is returned when a Ref fails field validation.
	ErrInvalidRef = errors.New("invalid ref")
	// ErrInvalidRelation is returned when a Relation is outside the closed set.
	ErrInvalidRelation = errors.New("invalid relation")
	// ErrUnauthorized means the remote service rejected the internal token.
	ErrUnauthorized = errors.New("refs service rejected the internal token")
	// ErrNotFound means the remote describe endpoint was not found.
	ErrNotFound = errors.New("refs service endpoint not found")
	// ErrRejected means the remote service rejected the request as invalid.
	ErrRejected = errors.New("refs service rejected the request")
	// ErrUnavailable means the remote service could not be reached or failed.
	ErrUnavailable = errors.New("refs service unavailable")
)

// GenericRestrictedLabel is the non-disclosing label returned in Summary when
// the caller is not authorized to view the target record.
const GenericRestrictedLabel = "Restricted record"

// Ref identifies a record owned by another module without cross-module SQL.
// Version records the source record's version when the reference was captured,
// or 0 for immutable records.
type Ref struct {
	Module  string    `json:"module"`
	Type    string    `json:"type"`
	ID      uuid.UUID `json:"id"`
	Version int64     `json:"version"`
}

// Validate checks that Module and Type are non-empty (with no surrounding
// whitespace), ID is non-nil, and Version is >= 0.
func (r Ref) Validate() error {
	trimmedModule := strings.TrimSpace(r.Module)
	if trimmedModule == "" {
		return fmt.Errorf("%w: module is required", ErrInvalidRef)
	}
	if trimmedModule != r.Module {
		return fmt.Errorf("%w: module must not have leading or trailing whitespace", ErrInvalidRef)
	}
	trimmedType := strings.TrimSpace(r.Type)
	if trimmedType == "" {
		return fmt.Errorf("%w: type is required", ErrInvalidRef)
	}
	if trimmedType != r.Type {
		return fmt.Errorf("%w: type must not have leading or trailing whitespace", ErrInvalidRef)
	}
	if r.ID == uuid.Nil {
		return fmt.Errorf("%w: id is required", ErrInvalidRef)
	}
	if r.Version < 0 {
		return fmt.Errorf("%w: version must be >= 0", ErrInvalidRef)
	}
	return nil
}

// Valid reports whether r passes Validate.
func (r Ref) Valid() bool {
	return r.Validate() == nil
}

// ValidateMany validates every Ref in refs, returning an error wrapping
// ErrInvalidRef on the first invalid entry.
func ValidateMany(refs []Ref) error {
	for i, ref := range refs {
		if err := ref.Validate(); err != nil {
			return fmt.Errorf("refs[%d]: %w", i, err)
		}
	}
	return nil
}

// Relation is the closed set of cross-module link semantics (ADR-082).
type Relation string

const (
	// RelationDerivedFrom links a derived record to its source fact.
	RelationDerivedFrom Relation = "derived_from"
	// RelationMatches links corresponding independent facts across modules.
	RelationMatches Relation = "matches"
	// RelationSettles links a payment or credit note that settles an obligation.
	RelationSettles Relation = "settles"
	// RelationReverses links a reversing record to the record it reverses.
	RelationReverses Relation = "reverses"
	// RelationReturns links a return movement or credit note to its source.
	RelationReturns Relation = "returns"
)

var closedRelations = []Relation{
	RelationDerivedFrom,
	RelationMatches,
	RelationSettles,
	RelationReverses,
	RelationReturns,
}

// Relations returns the closed set of link relations as a new slice.
func Relations() []Relation {
	out := make([]Relation, len(closedRelations))
	copy(out, closedRelations)
	return out
}

// Valid reports whether r belongs to the closed relation set.
func (r Relation) Valid() bool {
	switch r {
	case RelationDerivedFrom, RelationMatches, RelationSettles, RelationReverses, RelationReturns:
		return true
	default:
		return false
	}
}

// Validate returns an error wrapping ErrInvalidRelation if r is not in the
// closed relation set.
func (r Relation) Validate() error {
	if !r.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidRelation, r)
	}
	return nil
}

// ParseRelation parses raw into a valid Relation from the closed set.
func ParseRelation(raw string) (Relation, error) {
	rel := Relation(strings.TrimSpace(raw))
	if err := rel.Validate(); err != nil {
		return "", err
	}
	return rel, nil
}

// Money is an exact monetary amount in minor units with its currency code.
type Money struct {
	AmountMinorUnits string `json:"amount_minor_units"`
	Currency         string `json:"currency"`
}

// Summary is a cross-module drill-down summary for one Ref, evaluated under the
// caller's principal. When Accessible is false, Label is generic, Status and
// Path are empty, and Amount is nil.
type Summary struct {
	Ref        Ref    `json:"ref"`
	Accessible bool   `json:"accessible"`
	Label      string `json:"label"`
	Status     string `json:"status,omitempty"`
	Path       string `json:"path,omitempty"`
	Amount     *Money `json:"amount,omitempty"`
}

// RestrictedSummary constructs a non-disclosing Summary for an unauthorized or
// unavailable target reference.
func RestrictedSummary(ref Ref) Summary {
	return Summary{
		Ref:        ref,
		Accessible: false,
		Label:      GenericRestrictedLabel,
		Amount:     nil,
	}
}

// SanitizeSummary enforces the unauthorized summary invariant: when Accessible
// is false, Amount is cleared to nil, Status and Path are cleared, and an empty
// Label is replaced with GenericRestrictedLabel.
func SanitizeSummary(s Summary) Summary {
	if !s.Accessible {
		s.Status = ""
		s.Path = ""
		s.Amount = nil
		if strings.TrimSpace(s.Label) == "" {
			s.Label = GenericRestrictedLabel
		}
	}
	return s
}

// Describer resolves summaries for a batch of cross-module Refs under the
// caller's principal in ctx.
type Describer interface {
	DescribeMany(ctx context.Context, refs []Ref) ([]Summary, error)
}

// DescriberFunc adapts a function to the Describer interface.
type DescriberFunc func(ctx context.Context, refs []Ref) ([]Summary, error)

// DescribeMany calls f(ctx, refs).
func (f DescriberFunc) DescribeMany(ctx context.Context, refs []Ref) ([]Summary, error) {
	return f(ctx, refs)
}
