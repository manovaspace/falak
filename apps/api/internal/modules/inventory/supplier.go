package inventory

import (
	"context"

	"github.com/google/uuid"
)

// SupplierDirectory is the read-only parties port a receive uses (ADR-052). It
// answers whether a party may be a receive's supplier and gives names; it never
// returns identifiers, payment details or contact fields. Inventory does not read
// the parties tables.
type SupplierDirectory interface {
	// SupplierExists reports whether id is an active supplier party of the org.
	SupplierExists(ctx context.Context, id uuid.UUID) (bool, error)
	// SupplierNames returns the display name keyed by party id.
	SupplierNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
	// SupplierOptions lists active suppliers whose name contains query, by name.
	SupplierOptions(ctx context.Context, query string, limit int) ([]SupplierOption, error)
}

// SupplierOption is one entry of the supplier picker: the party id to submit and
// the name to show. Nothing else is listed.
type SupplierOption struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// WithSuppliers sets the supplier directory used by receive-first movements and
// the supplier picker. Without it a receive cannot name a supplier.
func (s *PostgresStore) WithSuppliers(directory SupplierDirectory) *PostgresStore {
	s.suppliers = directory
	return s
}

// SupplierOptions answers the supplier picker. Without a directory the picker is
// empty and a receive cannot name a supplier.
func (s *PostgresStore) SupplierOptions(ctx context.Context, query string, limit int) ([]SupplierOption, error) {
	if s.suppliers == nil {
		return []SupplierOption{}, nil
	}
	return s.suppliers.SupplierOptions(ctx, query, limit)
}
