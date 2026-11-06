package receipts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// GetFieldConfig returns the organization's optional receipt field allowlist
// and receipt-line capability. A missing row is an empty, disabled
// configuration, not an error (ADR-053).
func (s *PostgresStore) GetFieldConfig(ctx context.Context) (OrgFieldConfig, error) {
	org := tenancy.MustOrg(ctx)
	row, err := s.queries.GetReceiptFieldConfig(ctx, org)
	if errors.Is(err, sql.ErrNoRows) {
		return OrgFieldConfig{OrgID: org, ReceiptLinesEnabled: false, Fields: []FieldDefinition{}}, nil
	}
	if err != nil {
		return OrgFieldConfig{}, err
	}
	fields, err := decodeReceiptFieldDefinitions(row.Fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	return OrgFieldConfig{
		OrgID: row.OrgID, ReceiptLinesEnabled: row.ReceiptLinesEnabled, Fields: fields,
	}, nil
}

// SaveFieldConfig replaces the organization's optional receipt field allowlist
// and capability flag.
func (s *PostgresStore) SaveFieldConfig(ctx context.Context, config OrgFieldConfig) (OrgFieldConfig, error) {
	fields, err := normalizeReceiptFieldDefinitions(config.Fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	if err := s.queries.UpsertReceiptFieldConfig(ctx, sqlcgen.UpsertReceiptFieldConfigParams{
		OrgID: tenancy.MustOrg(ctx), ReceiptLinesEnabled: config.ReceiptLinesEnabled, Fields: encoded,
	}); err != nil {
		return OrgFieldConfig{}, err
	}
	return s.GetFieldConfig(ctx)
}

func decodeReceiptFieldDefinitions(raw json.RawMessage) ([]FieldDefinition, error) {
	if len(raw) == 0 {
		return []FieldDefinition{}, nil
	}
	var fields []FieldDefinition
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("decode receipt field configuration: %w", err)
	}
	if fields == nil {
		fields = []FieldDefinition{}
	}
	return fields, nil
}

func normalizeReceiptFieldDefinitions(fields []FieldDefinition) ([]FieldDefinition, error) {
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
			return nil, fmt.Errorf("%w: optional field key is required", errReceiptLineInvalid)
		}
		if _, exists := seen[field.Key]; exists {
			return nil, fmt.Errorf("%w: optional field %q is duplicated", errReceiptLineInvalid, field.Key)
		}
		seen[field.Key] = struct{}{}
		switch field.Type {
		case "", "string", "number", "boolean":
		default:
			return nil, fmt.Errorf("%w: optional field %q has an unsupported type", errReceiptLineInvalid, field.Key)
		}
		normalized = append(normalized, field)
	}
	return normalized, nil
}
