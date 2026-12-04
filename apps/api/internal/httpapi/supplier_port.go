package httpapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
)

// supplierDirectoryPort adapts the parties store to the inventory supplier
// directory (ADR-052): inventory reads supplier existence and names through it,
// never through the parties tables.
type supplierDirectoryPort struct{ store *parties.PostgresStore }

// NewSupplierDirectoryPort adapts the parties store for the inventory receive.
func NewSupplierDirectoryPort(store *parties.PostgresStore) inventory.SupplierDirectory {
	return supplierDirectoryPort{store: store}
}

func (p supplierDirectoryPort) SupplierExists(ctx context.Context, id uuid.UUID) (bool, error) {
	exists, err := p.store.PartyExists(ctx, id)
	if err != nil || !exists {
		return false, err
	}
	roles, err := p.store.PartyRoles(ctx, []uuid.UUID{id})
	if err != nil {
		return false, err
	}
	for _, role := range roles[id] {
		if role == parties.RoleSupplier {
			return true, nil
		}
	}
	return false, nil
}

func (p supplierDirectoryPort) SupplierNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return p.store.PartyNames(ctx, ids)
}

func (p supplierDirectoryPort) SupplierOptions(ctx context.Context, query string, limit int) ([]inventory.SupplierOption, error) {
	options, err := p.store.SupplierOptions(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SupplierOption, 0, len(options))
	for _, option := range options {
		out = append(out, inventory.SupplierOption{ID: option.ID, Name: option.Name})
	}
	return out, nil
}
