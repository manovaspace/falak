// Package inventory owns catalog, location, stock-movement, and balance
// behavior. Simple catalog CRUD calls Store directly; movement batches enter
// through MovementBatchApplication for workflow validation and ledger rules.
// Store owns PostgreSQL transactions, idempotency reservation and replay, sorted
// row locks, and immutable ledger writes. Application rules use a transaction
// read contract without Fiber or SQL and receive the caller's context and
// verified Orbit subject from the transport adapter.
package inventory
