package database

import (
	"context"
	"database/sql/driver"
	"errors"

	"github.com/manovaspace/orbit-auth/tenancy"
)

// tenantConnector wraps the pgx connector so every statement outside an
// explicit transaction carries the request's organization as app.org_id. The
// database itself enforces tenancy through row-level security (migration
// 00029); a connection that has no organization must fail closed, so this
// wrapper clears the setting instead of leaving another request's value in
// place.
//
// Explicit transactions are left alone: database.BeginTx sets app.org_id with
// SET LOCAL, and a caller that forgets it gets the PostgreSQL error for a
// missing setting. That keeps the "forgotten SET LOCAL" failure visible.
type tenantConnector struct {
	base driver.Connector
}

func (c tenantConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.base.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &tenantConn{Conn: conn}, nil
}

func (c tenantConnector) Driver() driver.Driver {
	return c.base.Driver()
}

// tenantConn tracks the organization set on this physical connection. A pooled
// connection is used by one goroutine at a time, and the value is replaced
// before a statement from another organization runs. The value is intentionally
// session-scoped outside a transaction: database/sql cannot pin a connection
// across an arbitrary QueryRow/Scan pair, and a transaction-level setting would
// disappear before Scan. Inside a transaction the wrapper does not touch the
// setting at all, so SET LOCAL remains authoritative.
type tenantConn struct {
	driver.Conn

	inTx     bool
	orgKnown bool
	orgValue string
}

const resetOrgSQL = "RESET app.org_id"
const setOrgSQL = "SELECT set_config('app.org_id', $1, false)"

func (c *tenantConn) setOrg(ctx context.Context) error {
	if c.inTx {
		return nil
	}
	orgID, ok := tenancy.OrgFrom(ctx)
	value := ""
	if ok {
		value = orgID.String()
	}
	if c.orgKnown && c.orgValue == value {
		return nil
	}
	execer, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return errors.New("database: connection cannot set app.org_id")
	}
	var err error
	if value == "" {
		_, err = execer.ExecContext(ctx, resetOrgSQL, nil)
	} else {
		_, err = execer.ExecContext(ctx, setOrgSQL, []driver.NamedValue{{Ordinal: 1, Value: value}})
	}
	if err != nil {
		return err
	}
	c.orgValue = value
	c.orgKnown = true
	return nil
}

func (c *tenantConn) resetOrg(ctx context.Context) error {
	execer, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return errors.New("database: connection cannot clear app.org_id")
	}
	if _, err := execer.ExecContext(ctx, resetOrgSQL, nil); err != nil {
		return err
	}
	c.orgValue = ""
	c.orgKnown = true
	return nil
}

func (c *tenantConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.setOrg(ctx); err != nil {
		return nil, err
	}
	execer, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return nil, errors.New("database: connection does not support ExecContext")
	}
	return execer.ExecContext(ctx, query, args)
}

func (c *tenantConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := c.setOrg(ctx); err != nil {
		return nil, err
	}
	queryer, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, errors.New("database: connection does not support QueryContext")
	}
	return queryer.QueryContext(ctx, query, args)
}

func (c *tenantConn) Prepare(query string) (driver.Stmt, error) {
	if err := c.setOrg(context.Background()); err != nil {
		return nil, err
	}
	stmt, err := c.Conn.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &tenantStmt{Stmt: stmt, conn: c}, nil
}

func (c *tenantConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := c.setOrg(ctx); err != nil {
		return nil, err
	}
	preparer, ok := c.Conn.(driver.ConnPrepareContext)
	if !ok {
		return nil, errors.New("database: connection does not support PrepareContext")
	}
	stmt, err := preparer.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &tenantStmt{Stmt: stmt, conn: c}, nil
}

func (c *tenantConn) Begin() (driver.Tx, error) {
	//nolint:staticcheck // driver.Conn requires the legacy method; database/sql uses BeginTx.
	return c.begin(context.Background(), driver.TxOptions{}, false)
}

func (c *tenantConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return c.begin(ctx, opts, true)
}

func (c *tenantConn) begin(ctx context.Context, opts driver.TxOptions, withOptions bool) (driver.Tx, error) {
	// Clear any session value from the previous request before the transaction
	// starts. SET LOCAL then decides what the transaction sees; a forgotten
	// SET LOCAL fails instead of inheriting the connection's old organization.
	if err := c.resetOrg(ctx); err != nil {
		return nil, err
	}
	c.inTx = true
	var (
		tx  driver.Tx
		err error
	)
	if withOptions {
		beginner, ok := c.Conn.(driver.ConnBeginTx)
		if !ok {
			c.inTx = false
			return nil, errors.New("database: connection does not support BeginTx")
		}
		tx, err = beginner.BeginTx(ctx, opts)
	} else {
		//nolint:staticcheck // fallback for a driver.Conn that does not implement ConnBeginTx.
		tx, err = c.Conn.Begin()
	}
	if err != nil {
		c.inTx = false
		return nil, err
	}
	return &tenantTx{Tx: tx, conn: c}, nil
}

func (c *tenantConn) Ping(ctx context.Context) error {
	if pinger, ok := c.Conn.(driver.Pinger); ok {
		return pinger.Ping(ctx)
	}
	return nil
}

func (c *tenantConn) ResetSession(ctx context.Context) error {
	c.orgKnown = false
	c.inTx = false
	if resetter, ok := c.Conn.(driver.SessionResetter); ok {
		return resetter.ResetSession(ctx)
	}
	return nil
}

func (c *tenantConn) IsValid() bool {
	if validator, ok := c.Conn.(driver.Validator); ok {
		return validator.IsValid()
	}
	return true
}

func (c *tenantConn) CheckNamedValue(value *driver.NamedValue) error {
	if checker, ok := c.Conn.(driver.NamedValueChecker); ok {
		return checker.CheckNamedValue(value)
	}
	return driver.ErrSkip
}

type tenantTx struct {
	driver.Tx
	conn *tenantConn
}

func (t *tenantTx) Commit() error {
	err := t.Tx.Commit()
	t.conn.inTx = false
	// The session value after a commit is whatever it was before BEGIN (empty
	// because begin reset it), but a caller may have issued SET in the
	// transaction. Force the next statement to set the value again.
	t.conn.orgKnown = false
	return err
}

func (t *tenantTx) Rollback() error {
	err := t.Tx.Rollback()
	t.conn.inTx = false
	t.conn.orgKnown = false
	return err
}

type tenantStmt struct {
	driver.Stmt
	conn *tenantConn
}

func (s *tenantStmt) Exec(args []driver.Value) (driver.Result, error) {
	if err := s.conn.setOrg(context.Background()); err != nil {
		return nil, err
	}
	//nolint:staticcheck // driver.Stmt requires the legacy method; database/sql uses ExecContext.
	return s.Stmt.Exec(args)
}

func (s *tenantStmt) Query(args []driver.Value) (driver.Rows, error) {
	if err := s.conn.setOrg(context.Background()); err != nil {
		return nil, err
	}
	//nolint:staticcheck // driver.Stmt requires the legacy method; database/sql uses QueryContext.
	return s.Stmt.Query(args)
}

func (s *tenantStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := s.conn.setOrg(ctx); err != nil {
		return nil, err
	}
	execer, ok := s.Stmt.(driver.StmtExecContext)
	if !ok {
		return nil, errors.New("database: statement does not support ExecContext")
	}
	return execer.ExecContext(ctx, args)
}

func (s *tenantStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if err := s.conn.setOrg(ctx); err != nil {
		return nil, err
	}
	queryer, ok := s.Stmt.(driver.StmtQueryContext)
	if !ok {
		return nil, errors.New("database: statement does not support QueryContext")
	}
	return queryer.QueryContext(ctx, args)
}

func (s *tenantStmt) CheckNamedValue(value *driver.NamedValue) error {
	if checker, ok := s.Stmt.(driver.NamedValueChecker); ok {
		return checker.CheckNamedValue(value)
	}
	return driver.ErrSkip
}
