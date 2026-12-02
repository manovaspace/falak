package notifications

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

// Port is the cross-module Go port (ADR-052) other modules call to emit
// in-app notifications without touching notifications.* SQL tables directly.
type Port interface {
	Notify(ctx context.Context, input CreateInput) (int, error)
}

// Store is the persistence contract used by the HTTP handler and tests.
type Store interface {
	Port
	NotifyTx(ctx context.Context, tx *sql.Tx, input CreateInput) (int, error)
	List(ctx context.Context, subject string, filter ListFilter) (ListResult, error)
	UnreadCount(ctx context.Context, subject string) (int, error)
	MarkRead(ctx context.Context, subject string, id uuid.UUID) (Notification, error)
	MarkAllRead(ctx context.Context, subject string) (int, error)
}
