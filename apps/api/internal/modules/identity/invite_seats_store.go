package identity

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// The seat lock serializes the invitation seat checks of one organization. It
// is a session advisory lock taken on a connection pinned for the whole section,
// so it is released by an explicit unlock on that connection, never by the end
// of a transaction. The section then runs its gateway call and its role grant on
// other pooled connections. Because the lock pins one connection while the
// section uses at least one more, a pool of one connection cannot run a
// section: its inner calls wait for a connection until the section deadline.
// The production pool is 20 connections (database.DefaultPool).
//
// Waiting is bounded and does not use the pool: a request first passes seatGate,
// which admits one section per organization and seatSections sections in all
// within this process, and only then pins a connection. The database lock is
// what excludes sections of another process. A request that is not admitted
// within seatLockWait gets errSeatLockBusy, which the caller answers as 503,
// never a silent admit.
const (
	seatLockWait    = 10 * time.Second
	seatLockPoll    = 25 * time.Millisecond
	seatSectionTime = 30 * time.Second
	seatLockRelease = 5 * time.Second
	// seatSections bounds the connections that seat sections pin at one time.
	seatSections = 4
)

// seatGate limits the seat sections of this process: one per organization, and
// seatSections in all. A waiter holds no database connection.
type seatGate struct {
	slots chan struct{}
	orgs  *sync.Map // uuid.UUID -> chan struct{} of capacity 1
}

func newSeatGate() seatGate {
	return seatGate{slots: make(chan struct{}, seatSections), orgs: &sync.Map{}}
}

// enter waits for the organization and then for a slot. It returns the function
// that gives both back, or false when ctx ends first. An entry stays in the map
// for each organization that ever ran a section; it is one empty channel.
func (g seatGate) enter(ctx context.Context, org uuid.UUID) (func(), bool) {
	value, _ := g.orgs.LoadOrStore(org, make(chan struct{}, 1))
	turn := value.(chan struct{})
	select {
	case turn <- struct{}{}:
	case <-ctx.Done():
		return nil, false
	}
	select {
	case g.slots <- struct{}{}:
	case <-ctx.Done():
		<-turn
		return nil, false
	}
	return func() { <-g.slots; <-turn }, true
}

// errSeatLockBusy is returned when the seat lock is not obtained within
// seatLockWait, or no pooled connection is free for the lock in that time.
var errSeatLockBusy = errors.New("invitation seat lock is busy")

// WithSeatLock runs fn while holding the invitation seat lock of org. The
// context of fn carries org and a deadline of seatSectionTime; fn must use it
// for its own database and gateway work so the section is bounded. The lock is
// released on every path: a normal return, an error, a panic in fn and a
// cancelled request. The release runs on the pinned connection with a context
// that is not cancelled. When the release fails, the connection is closed
// instead of being returned to the pool, which ends the session and drops the
// lock on the server.
//
// It returns errSeatLockBusy when the lock is not obtained within seatLockWait.
// Otherwise it returns fn's error.
func (s *PostgresAccessStore) WithSeatLock(ctx context.Context, org uuid.UUID, fn func(ctx context.Context) error) error {
	waitCtx, cancelWait := context.WithTimeout(ctx, seatLockWait)
	leave, entered := s.seatGate.enter(waitCtx, org)
	if !entered {
		cancelWait()
		return errSeatLockBusy
	}
	defer leave()
	conn, err := s.db.Conn(waitCtx)
	if err != nil {
		cancelWait()
		if waitCtx.Err() != nil {
			return errSeatLockBusy
		}
		return err
	}
	lockCtx := tenancy.WithOrg(waitCtx, org)
	acquired, err := acquireSeatLock(lockCtx, conn, org)
	cancelWait()
	if err != nil {
		// The statement may have been cancelled midway: the connection is not trusted.
		discardConn(conn)
		if ctx.Err() == nil && waitCtx.Err() != nil {
			return errSeatLockBusy
		}
		return err
	}
	if !acquired {
		// The last statement completed, so the connection is clean: nothing is held.
		_ = conn.Close()
		return errSeatLockBusy
	}
	defer releaseSeatLock(ctx, conn, org)

	sectionCtx, cancelSection := context.WithTimeout(tenancy.WithOrg(ctx, org), seatSectionTime)
	defer cancelSection()
	return fn(sectionCtx)
}

// acquireSeatLock polls pg_try_advisory_lock until it succeeds or ctx ends. It
// reports false, without an error, when ctx ends first.
func acquireSeatLock(ctx context.Context, conn *sql.Conn, org uuid.UUID) (bool, error) {
	ticker := time.NewTicker(seatLockPoll)
	defer ticker.Stop()
	for {
		var acquired bool
		if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1, hashtext($2::text))`,
			advisoryLockNamespaceSeats, org.String()).Scan(&acquired); err != nil {
			return false, err
		}
		if acquired {
			return true, nil
		}
		select {
		case <-ctx.Done():
			return false, nil
		case <-ticker.C:
		}
	}
}

// releaseSeatLock unlocks the seat lock on its own connection and returns the
// connection to the pool. A failed or unconfirmed unlock closes the connection.
// The unlock context is derived from the request context without its
// cancellation, so a cancelled request still releases the lock.
func releaseSeatLock(ctx context.Context, conn *sql.Conn, org uuid.UUID) {
	unlockCtx, cancel := context.WithTimeout(tenancy.WithOrg(context.WithoutCancel(ctx), org), seatLockRelease)
	defer cancel()
	var released bool
	err := conn.QueryRowContext(unlockCtx, `SELECT pg_advisory_unlock($1, hashtext($2::text))`,
		advisoryLockNamespaceSeats, org.String()).Scan(&released)
	if err != nil || !released {
		discardConn(conn)
		return
	}
	_ = conn.Close()
}

// discardConn closes a pinned connection instead of returning it to the pool.
// Returning driver.ErrBadConn from Raw makes database/sql drop the driver
// connection, and the server ends the session with it.
func discardConn(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}
