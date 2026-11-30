// Package fieldconfig holds the tenant field configuration shared by the
// inventory and expenses modules (ADR-053). A module stores its own allowlist
// per organization; this package only validates a submitted extras document
// against one.
package fieldconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// MaxCustomFieldsPerOrg caps the number of custom extras fields an
// organization may configure (ADR-079).
const MaxCustomFieldsPerOrg = 10

// ErrInvalidFieldConfig indicates an invalid field definition list.
var ErrInvalidFieldConfig = errors.New("invalid field configuration")

// TooManyFieldsError reports an org field configuration that exceeds the
// per-organization custom field limit.
type TooManyFieldsError struct {
	Count int
	Limit int
}

func (e *TooManyFieldsError) Error() string {
	return fmt.Sprintf("at most %d custom fields are allowed per organization (got %d)", e.Limit, e.Count)
}

func (e *TooManyFieldsError) Unwrap() error {
	return ErrInvalidFieldConfig
}

// NormalizeFieldDefinitions trims, validates, and deduplicates field
// definitions. When maxFields > 0, definitions exceeding maxFields fail with
// *TooManyFieldsError.
func NormalizeFieldDefinitions(fields []FieldDefinition, maxFields int) ([]FieldDefinition, error) {
	if fields == nil {
		return []FieldDefinition{}, nil
	}
	if maxFields > 0 && len(fields) > maxFields {
		return nil, &TooManyFieldsError{Count: len(fields), Limit: maxFields}
	}
	seen := make(map[string]struct{}, len(fields))
	normalized := make([]FieldDefinition, 0, len(fields))
	for _, field := range fields {
		field.Key = strings.TrimSpace(field.Key)
		field.Label = strings.TrimSpace(field.Label)
		field.Type = strings.TrimSpace(strings.ToLower(field.Type))
		if field.Key == "" {
			return nil, fmt.Errorf("%w: optional field key is required", ErrInvalidFieldConfig)
		}
		if _, exists := seen[field.Key]; exists {
			return nil, fmt.Errorf("%w: optional field %q is duplicated", ErrInvalidFieldConfig, field.Key)
		}
		seen[field.Key] = struct{}{}
		switch field.Type {
		case "", "string", "number", "boolean":
		default:
			return nil, fmt.Errorf("%w: optional field %q has an unsupported type", ErrInvalidFieldConfig, field.Key)
		}
		normalized = append(normalized, field)
	}
	return normalized, nil
}

// FieldDefinition is one optional field a tenant may store in extras.
type FieldDefinition struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// OrgFieldConfig is one module's optional-field configuration for an
// organization.
type OrgFieldConfig struct {
	OrgID               uuid.UUID         `json:"org_id,omitempty"`
	ExpenseLinesEnabled bool              `json:"expense_lines_enabled,omitempty"`
	Fields              []FieldDefinition `json:"fields"`
}

// UnknownFieldError reports an extras key the organization has not configured.
type UnknownFieldError struct{ Key string }

func (e *UnknownFieldError) Error() string {
	return fmt.Sprintf("unknown optional field %q", e.Key)
}

// MissingFieldError reports a configured required field that was not supplied.
type MissingFieldError struct{ Key string }

func (e *MissingFieldError) Error() string {
	return fmt.Sprintf("required optional field %q is missing", e.Key)
}

// InvalidFieldTypeError reports a value whose JSON type does not match the
// configured field type.
type InvalidFieldTypeError struct {
	Key  string
	Type string
}

func (e *InvalidFieldTypeError) Error() string {
	return fmt.Sprintf("optional field %q must be a %s", e.Key, e.Type)
}

// ValidateExtras rejects unknown keys, required keys that are absent, and
// values whose type does not match the allowlist. An empty or nil extras
// document is valid when no field is required.
func ValidateExtras(extras map[string]any, allowlist []FieldDefinition) error {
	allowed := make(map[string]FieldDefinition, len(allowlist))
	for _, field := range allowlist {
		if field.Key == "" {
			continue
		}
		allowed[field.Key] = field
	}
	keys := make([]string, 0, len(extras))
	for key := range extras {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		field, ok := allowed[key]
		if !ok {
			return &UnknownFieldError{Key: key}
		}
		if err := validateType(field, extras[key]); err != nil {
			return err
		}
	}
	for _, field := range allowlist {
		if !field.Required {
			continue
		}
		if _, ok := extras[field.Key]; !ok {
			return &MissingFieldError{Key: field.Key}
		}
	}
	return nil
}

func validateType(field FieldDefinition, value any) error {
	switch field.Type {
	case "", "string":
		if field.Type == "" {
			return nil
		}
		if _, ok := value.(string); !ok {
			return &InvalidFieldTypeError{Key: field.Key, Type: "string"}
		}
	case "number":
		switch value.(type) {
		case float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, json.Number:
		default:
			return &InvalidFieldTypeError{Key: field.Key, Type: "number"}
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return &InvalidFieldTypeError{Key: field.Key, Type: "boolean"}
		}
	}
	return nil
}
