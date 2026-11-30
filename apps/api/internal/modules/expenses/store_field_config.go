package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// GetFieldConfig returns the organization's optional expense field allowlist
// and expense-line capability. A missing row is an empty, disabled
// configuration, not an error (ADR-053).
func (s *PostgresStore) GetFieldConfig(ctx context.Context) (OrgFieldConfig, error) {
	org := tenancy.MustOrg(ctx)
	row, err := s.queries.GetExpenseFieldConfig(ctx, org)
	if errors.Is(err, sql.ErrNoRows) {
		return OrgFieldConfig{OrgID: org, ExpenseLinesEnabled: false, Fields: []FieldDefinition{}}, nil
	}
	if err != nil {
		return OrgFieldConfig{}, err
	}
	fields, err := decodeExpenseFieldDefinitions(row.Fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	return OrgFieldConfig{
		OrgID: row.OrgID, ExpenseLinesEnabled: row.ExpenseLinesEnabled, Fields: fields,
	}, nil
}

// SaveFieldConfig replaces the organization's optional expense field allowlist
// and capability flag.
func (s *PostgresStore) SaveFieldConfig(ctx context.Context, config OrgFieldConfig) (OrgFieldConfig, error) {
	fields, err := normalizeExpenseFieldDefinitions(config.Fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return OrgFieldConfig{}, err
	}
	if err := s.queries.UpsertExpenseFieldConfig(ctx, sqlcgen.UpsertExpenseFieldConfigParams{
		OrgID: tenancy.MustOrg(ctx), ExpenseLinesEnabled: config.ExpenseLinesEnabled, Fields: encoded,
	}); err != nil {
		return OrgFieldConfig{}, err
	}
	return s.GetFieldConfig(ctx)
}

func decodeExpenseFieldDefinitions(raw json.RawMessage) ([]FieldDefinition, error) {
	if len(raw) == 0 {
		return []FieldDefinition{}, nil
	}
	var fields []FieldDefinition
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("decode expense field configuration: %w", err)
	}
	if fields == nil {
		fields = []FieldDefinition{}
	}
	return fields, nil
}

func normalizeExpenseFieldDefinitions(fields []FieldDefinition) ([]FieldDefinition, error) {
	normalized, err := ValidateFieldDefinitions(fields)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errExpenseLineInvalid, err)
	}
	return normalized, nil
}
