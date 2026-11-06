package inventory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// GetFieldConfig returns the organization's optional item field allowlist.
// A missing row is an empty allowlist, not an error (ADR-053).
func (s *PostgresStore) GetFieldConfig(ctx context.Context) (OrgFieldConfig, error) {
	org := orgID(ctx)
	row, err := s.queries.GetOrgFieldConfig(ctx, org)
	if errors.Is(err, sql.ErrNoRows) {
		return OrgFieldConfig{OrgID: org, Fields: []FieldDefinition{}}, nil
	}
	if err != nil {
		return OrgFieldConfig{}, err
	}
	fields, err := decodeFieldDefinitions(row.Fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	return OrgFieldConfig{OrgID: row.OrgID, Fields: fields}, nil
}

// SaveFieldConfig replaces the organization's optional item field allowlist.
func (s *PostgresStore) SaveFieldConfig(ctx context.Context, fields []FieldDefinition) (OrgFieldConfig, error) {
	normalized, err := normalizeFieldDefinitions(fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	if err := s.queries.UpsertOrgFieldConfig(ctx, sqlcgen.UpsertOrgFieldConfigParams{
		OrgID: orgID(ctx), Fields: encoded,
	}); err != nil {
		return OrgFieldConfig{}, err
	}
	return s.GetFieldConfig(ctx)
}

func decodeFieldDefinitions(raw json.RawMessage) ([]FieldDefinition, error) {
	if len(raw) == 0 {
		return []FieldDefinition{}, nil
	}
	var fields []FieldDefinition
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("decode field configuration: %w", err)
	}
	if fields == nil {
		fields = []FieldDefinition{}
	}
	return fields, nil
}

func normalizeFieldDefinitions(fields []FieldDefinition) ([]FieldDefinition, error) {
	if fields == nil {
		return []FieldDefinition{}, nil
	}
	seen := make(map[string]struct{}, len(fields))
	normalized := make([]FieldDefinition, 0, len(fields))
	for _, field := range fields {
		field.Key = strings.TrimSpace(field.Key)
		field.Label = strings.TrimSpace(field.Label)
		field.Type = strings.TrimSpace(strings.ToLower(field.Type))
		if field.Key == "" {
			return nil, fmt.Errorf("%w: optional field key is required", ErrInvalid)
		}
		if _, exists := seen[field.Key]; exists {
			return nil, fmt.Errorf("%w: optional field %q is duplicated", ErrInvalid, field.Key)
		}
		seen[field.Key] = struct{}{}
		switch field.Type {
		case "", "string", "number", "boolean":
		default:
			return nil, fmt.Errorf("%w: optional field %q has an unsupported type", ErrInvalid, field.Key)
		}
		normalized = append(normalized, field)
	}
	return normalized, nil
}
