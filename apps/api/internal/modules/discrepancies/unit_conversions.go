package discrepancies

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// UpsertUnitConversion creates or updates a supplier/item unit conversion (#675).
func (s *PostgresStore) UpsertUnitConversion(ctx context.Context, in UpsertUnitConversionInput) (SupplierUnitConversion, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return SupplierUnitConversion{}, tenancy.ErrOrgRequired
	}
	if in.SupplierPartyID == uuid.Nil || in.ItemID == uuid.Nil {
		return SupplierUnitConversion{}, fmt.Errorf("%w: supplier_party_id and item_id are required", ErrInvalid)
	}
	supplierUnit := strings.TrimSpace(in.SupplierUnit)
	stockUnit := strings.TrimSpace(in.StockUnit)
	if supplierUnit == "" || len(supplierUnit) > 32 || stockUnit == "" || len(stockUnit) > 32 {
		return SupplierUnitConversion{}, fmt.Errorf("%w: supplier_unit and stock_unit must be 1 to 32 characters", ErrInvalid)
	}
	f, err := parseDecimalRat("factor", in.Factor)
	if err != nil {
		return SupplierUnitConversion{}, err
	}
	if f.Sign() <= 0 {
		return SupplierUnitConversion{}, fmt.Errorf("%w: factor must be positive", ErrInvalid)
	}

	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return SupplierUnitConversion{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := sqlcgen.New(tx).UpsertSupplierUnitConversion(ctx, sqlcgen.UpsertSupplierUnitConversionParams{
		OrgID:           orgID,
		SupplierPartyID: in.SupplierPartyID,
		ItemID:          in.ItemID,
		SupplierUnit:    supplierUnit,
		StockUnit:       stockUnit,
		Factor:          formatRatDecimal(f, 6),
	})
	if err != nil {
		return SupplierUnitConversion{}, err
	}
	if err := tx.Commit(); err != nil {
		return SupplierUnitConversion{}, err
	}
	return SupplierUnitConversion{
		ID:              row.ID,
		OrgID:           row.OrgID,
		SupplierPartyID: row.SupplierPartyID,
		ItemID:          row.ItemID,
		SupplierUnit:    row.SupplierUnit,
		StockUnit:       row.StockUnit,
		Factor:          row.Factor,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}, nil
}

// GetUnitConversion looks up one conversion for (supplier_party_id, item_id, supplier_unit).
func (s *PostgresStore) GetUnitConversion(ctx context.Context, supplierPartyID, itemID uuid.UUID, supplierUnit string) (SupplierUnitConversion, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return SupplierUnitConversion{}, tenancy.ErrOrgRequired
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return SupplierUnitConversion{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row, err := getUnitConversionTx(ctx, tx, orgID, supplierPartyID, itemID, supplierUnit)
	if err != nil {
		return SupplierUnitConversion{}, err
	}
	return row, nil
}

func getUnitConversionTx(ctx context.Context, tx *sql.Tx, orgID, supplierPartyID, itemID uuid.UUID, supplierUnit string) (SupplierUnitConversion, error) {
	row, err := sqlcgen.New(tx).GetSupplierUnitConversion(ctx, sqlcgen.GetSupplierUnitConversionParams{
		OrgID:           orgID,
		SupplierPartyID: supplierPartyID,
		ItemID:          itemID,
		SupplierUnit:    supplierUnit,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return SupplierUnitConversion{}, ErrNotFound
	}
	if err != nil {
		return SupplierUnitConversion{}, err
	}
	return SupplierUnitConversion{
		ID:              row.ID,
		OrgID:           row.OrgID,
		SupplierPartyID: row.SupplierPartyID,
		ItemID:          row.ItemID,
		SupplierUnit:    row.SupplierUnit,
		StockUnit:       row.StockUnit,
		Factor:          row.Factor,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}, nil
}

// ListUnitConversions lists supplier/item unit conversions in the organization.
func (s *PostgresStore) ListUnitConversions(ctx context.Context, filter UnitConversionFilter) ([]SupplierUnitConversion, error) {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return nil, tenancy.ErrOrgRequired
	}
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := sqlcgen.New(tx).ListSupplierUnitConversions(ctx, sqlcgen.ListSupplierUnitConversionsParams{
		OrgID:           orgID,
		SupplierPartyID: nullUUIDFromPtr(filter.SupplierPartyID),
		ItemID:          nullUUIDFromPtr(filter.ItemID),
	})
	if err != nil {
		return nil, err
	}
	out := make([]SupplierUnitConversion, 0, len(rows))
	for _, r := range rows {
		out = append(out, SupplierUnitConversion{
			ID:              r.ID,
			OrgID:           r.OrgID,
			SupplierPartyID: r.SupplierPartyID,
			ItemID:          r.ItemID,
			SupplierUnit:    r.SupplierUnit,
			StockUnit:       r.StockUnit,
			Factor:          r.Factor,
			CreatedAt:       r.CreatedAt,
			UpdatedAt:       r.UpdatedAt,
		})
	}
	return out, nil
}

// DeleteUnitConversion removes a supplier/item unit conversion by id.
func (s *PostgresStore) DeleteUnitConversion(ctx context.Context, id uuid.UUID) error {
	orgID, ok := tenancy.OrgFrom(ctx)
	if !ok {
		return tenancy.ErrOrgRequired
	}
	if id == uuid.Nil {
		return fmt.Errorf("%w: id is required", ErrInvalid)
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	n, err := sqlcgen.New(tx).DeleteSupplierUnitConversion(ctx, sqlcgen.DeleteSupplierUnitConversionParams{
		OrgID: orgID,
		ID:    id,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}
