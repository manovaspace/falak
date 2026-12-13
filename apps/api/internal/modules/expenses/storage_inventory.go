package expenses

import (
	"context"

	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// StoredObject describes retained attachment metadata for storage reconciliation.
type StoredObject struct {
	ObjectKey    string
	Filename     string
	MediaType    string
	SHA256       string
	SizeBytes    int64
	ResourceType string
	ResourceID   string
}

// ListStorageObjects includes active and removed attachments for the tenant.
func (s *PostgresStore) ListStorageObjects(ctx context.Context) ([]StoredObject, error) {
	rows, err := sqlcgen.New(s.db).ListExpenseStorageObjects(ctx, tenancy.MustOrg(ctx))
	if err != nil {
		return nil, err
	}
	objects := make([]StoredObject, 0, len(rows))
	for _, row := range rows {
		objects = append(objects, StoredObject{
			ObjectKey: row.ObjectKey, Filename: row.OriginalFilename, MediaType: row.MediaType,
			SHA256: row.Sha256.String, SizeBytes: row.SizeBytes,
			ResourceType: "attachment", ResourceID: row.ID.String(),
		})
	}
	return objects, nil
}
