package inventory

import (
	"context"

	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ListItemLogoSlugs returns referenced logo slugs, including inactive items.
func (s *PostgresStore) ListItemLogoSlugs(ctx context.Context) ([]string, error) {
	rows, err := sqlcgen.New(s.db).ListStorageItemLogoSlugs(ctx, tenancy.MustOrg(ctx))
	if err != nil {
		return nil, err
	}
	slugs := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Valid {
			slugs = append(slugs, row.String)
		}
	}
	return slugs, nil
}
