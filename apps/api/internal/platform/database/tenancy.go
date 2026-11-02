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
