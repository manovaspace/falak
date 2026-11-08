package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Pool sizes the connection pool. MaxOpenConns below 1 takes the default 20.
// MaxIdleConns is used as given (0 keeps no idle connection) and is capped at
// MaxOpenConns.
type Pool struct {
	MaxOpenConns int
	MaxIdleConns int
}

// DefaultPool is the size Open and OpenWithRuntimeParams use.
var DefaultPool = Pool{MaxOpenConns: 20, MaxIdleConns: 5}

func Open(ctx context.Context, url string) (*sql.DB, error) {
	return OpenWithRuntimeParams(ctx, url, nil)
}

// OpenPool opens the pool with the given sizes and no extra runtime parameters.
func OpenPool(ctx context.Context, url string, pool Pool) (*sql.DB, error) {
	return openPool(ctx, url, nil, pool)
}

// OpenWithRuntimeParams opens the pool with PostgreSQL runtime parameters set
// on every connection. A migration-time setting such as
// falak.default_org_id must travel in the connection string, because a
// session-level SET is lost when goose discards a connection that carried an
// explicit BEGIN/COMMIT from a NO TRANSACTION migration.
//
// The returned pool carries app.org_id from the request context on every
// statement, so row-level security (migration 00029) sees the tenant even for
// reads that do not open a transaction. Explicit transactions still use
// SET LOCAL through BeginTx.
func OpenWithRuntimeParams(ctx context.Context, url string, runtimeParams map[string]string) (*sql.DB, error) {
	return openPool(ctx, url, runtimeParams, DefaultPool)
}

func openPool(ctx context.Context, url string, runtimeParams map[string]string, pool Pool) (*sql.DB, error) {
	maxOpen := pool.MaxOpenConns
	if maxOpen < 1 {
		maxOpen = DefaultPool.MaxOpenConns
	}
	maxIdle := max(pool.MaxIdleConns, 0)
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	config, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL connection: %w", err)
	}
	if config.RuntimeParams == nil {
		config.RuntimeParams = make(map[string]string, len(runtimeParams))
	}
	for key, value := range runtimeParams {
		config.RuntimeParams[key] = value
	}
	db := sql.OpenDB(tenantConnector{base: stdlib.GetConnector(*config)})
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(30 * time.Minute)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return db, nil
}
