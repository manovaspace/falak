package assets

import (
	"context"

	"github.com/google/uuid"
)

// SiteReader checks that a site exists in the caller's organization. The
// composition root supplies it; assets never reads the structure tables.
type SiteReader interface {
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// PartyReader checks that a party exists in the caller's organization. The
// composition root supplies it; assets never reads the parties tables.
type PartyReader interface {
	PartyExists(ctx context.Context, id uuid.UUID) (bool, error)
}
