package database

import (
	"context"
	"database/sql"

	"github.com/manovaspace/orbit-auth/tenancy"
)

// BeginTx opens a transaction and binds the context's organization to it as
// app.org_id before any query runs. It returns tenancy.ErrOrgRequired when the
// context has no organization; a background job or seed must add one with
// tenancy.WithOrg instead of relying on a request context.
func BeginTx(ctx context.Context, db *sql.DB, opts *sql.TxOptions) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	if err := tenancy.SetLocalOrg(ctx, tx); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	return tx, nil
}

// Queryer is the query subset shared by *sql.DB and *sql.Tx so cross-module
// port calls can reuse an open transaction instead of acquiring a second pool
// connection.
type Queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type txContextKey struct{}

// WithTx attaches tx to ctx so cross-module port queries inside an existing
// transaction reuse tx rather than exhausting a bounded connection pool.
func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
	if tx == nil {
		return ctx
	}
	return context.WithValue(ctx, txContextKey{}, tx)
}

// TxFrom returns the transaction attached to ctx by WithTx, if any.
func TxFrom(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txContextKey{}).(*sql.Tx)
	return tx, ok && tx != nil
}

// Conn returns the active transaction from ctx when present, otherwise db.
func Conn(ctx context.Context, db *sql.DB) Queryer {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	return db
}
