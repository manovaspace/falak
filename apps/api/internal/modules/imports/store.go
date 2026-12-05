package imports

import (
	"context"

	"github.com/google/uuid"
)

// Store persists import batches and staged lines. Every method reads the
// organization from the request context.
type Store interface {
	// CreateBatch stores a batch and its lines in one transaction. A repeated
	// idempotency key returns the existing batch with Replayed set. A repeated
	// external id is skipped and listed in AlreadySeen.
	CreateBatch(ctx context.Context, in CreateInput) (CreateResult, error)
	// BatchHeader returns one batch without its lines. It is the scope read that
	// access checks use.
	BatchHeader(ctx context.Context, id uuid.UUID) (Batch, error)
	// ListBatches returns one page of batches (without lines) and the total.
	ListBatches(ctx context.Context, filter ListFilter) ([]Batch, int, error)
	// GetBatch returns one batch with all its staged lines.
	GetBatch(ctx context.Context, id uuid.UUID) (Batch, error)
	// ReviewLine applies one review action to a pending line of the batch.
	ReviewLine(ctx context.Context, batchID, lineID uuid.UUID, in ReviewInput) (Line, error)
}
