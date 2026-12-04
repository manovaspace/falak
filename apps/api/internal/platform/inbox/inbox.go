// Package inbox is the idempotent consumer inbox (ADR-082).
//
// A consumer calls Claim first inside the transaction that holds its effect.
// The envelope id is the primary key of <schema>.processed_events, so a replayed
// or concurrently delivered envelope inserts nothing and the caller returns
// without writing. Two consumers racing on one envelope serialize on the unique
// index: the second insert waits for the first commit and then affects no row.
package inbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Schemas that own a processed_events inbox. The name is interpolated into SQL,
// so only these constants are accepted.
const (
	SchemaInventory = "inventory"
	SchemaExpenses  = "expenses"
	SchemaAssets    = "assets"
)

// ErrOrgRequired is returned when the envelope carries no valid metadata.org_id.
var ErrOrgRequired = errors.New("inbox: envelope metadata.org_id is required")

// ErrUnknownSchema is returned for a schema without an inbox table.
var ErrUnknownSchema = errors.New("inbox: unknown schema")

// Claim records the envelope in the schema's inbox inside tx. It returns true
// when this transaction is the first to process the envelope, and false when the
// envelope was already processed; the caller must then do nothing and commit or
// roll back. The organization is set on the transaction so the row-level policy
// admits the insert.
func Claim(ctx context.Context, tx *sql.Tx, schema string, env messagebus.Envelope) (bool, error) {
	if schema != SchemaInventory && schema != SchemaExpenses && schema != SchemaAssets {
		return false, fmt.Errorf("%w: %q", ErrUnknownSchema, schema)
	}
	orgID, err := uuid.Parse(env.Metadata["org_id"])
	if err != nil || orgID == uuid.Nil {
		return false, ErrOrgRequired
	}
	envelopeID, err := uuid.Parse(env.ID)
	if err != nil {
		return false, fmt.Errorf("inbox: envelope id must be a uuid: %w", err)
	}
	if err := tenancy.SetLocalOrg(tenancy.WithOrg(ctx, orgID), tx); err != nil {
		return false, fmt.Errorf("inbox: set organization: %w", err)
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO `+schema+`.processed_events (envelope_id, org_id, subject, processed_at)
		 VALUES ($1, $2, $3, now())
		 ON CONFLICT (envelope_id) DO NOTHING`,
		envelopeID, orgID, env.Type,
	)
	if err != nil {
		return false, fmt.Errorf("inbox: claim %s: %w", env.ID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("inbox: claim rows: %w", err)
	}
	return n == 1, nil
}

// Ownership returns the organization and the acting subject that an envelope
// carries in its metadata. A consumer uses them to set the tenant on its
// transaction and to name the operator of any derived write.
func Ownership(env messagebus.Envelope) (uuid.UUID, string, error) {
	orgID, err := uuid.Parse(env.Metadata["org_id"])
	if err != nil || orgID == uuid.Nil {
		return uuid.Nil, "", ErrOrgRequired
	}
	actor := env.Metadata["actor_subject"]
	if actor == "" {
		return uuid.Nil, "", ErrActorRequired
	}
	return orgID, actor, nil
}

// ErrActorRequired is returned when the envelope carries no metadata.actor_subject.
var ErrActorRequired = errors.New("inbox: envelope metadata.actor_subject is required")
