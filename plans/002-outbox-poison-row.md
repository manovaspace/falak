# Plan 002: One bad outbox event no longer blocks every later event

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving on. If a
> STOP condition occurs, stop and report; do not improvise. When done, update
> this plan's row in `plans/README.md`.
>
> **Drift check (run first)**: `git diff --stat e8a2b76..HEAD -- apps/api/internal/platform/outbox apps/api/internal/platform/migrations`
> If an in-scope file changed, compare the excerpts below with the live code
> first; a mismatch is a STOP condition.

## Status

- **Priority**: P1
- **Effort**: M
- **Risk**: MED (changes delivery order for events behind a failing one)
- **Depends on**: none
- **Category**: bug
- **Planned at**: commit `e8a2b76`, 2026-11-14

## Why this matters

The outbox relay publishes events in id order and stops the batch at the first
failure. It counts attempts but has no limit, so an event that can never be
published (for example an envelope that fails `UnmarshalEnvelope`) is retried
forever and nothing after it is ever sent: payment, metering and subscription
events all wait behind it until someone edits the table by hand.

## Current state

`apps/api/internal/platform/outbox/outbox.go`, `RunOnce`:

```go
`SELECT id, subject, envelope::text FROM `+Table+
    ` WHERE published_at IS NULL ORDER BY id FOR UPDATE SKIP LOCKED LIMIT $1`,
...
for _, p := range pending {
    env, err := messagebus.UnmarshalEnvelope([]byte(p.envelope))
    if err == nil {
        err = r.Bus.Publish(ctx, p.subject, env)
    }
    if err != nil {
        failedID = p.id
        publishErr = err
        break
    }
    published = append(published, p.id)
}
...
`UPDATE `+Table+` SET attempts = attempts + 1, last_error = $2 WHERE id = $1`
```

The table has `attempts` and `last_error` columns (migration
`apps/api/internal/platform/migrations/00032_payment_outbox.sql`; read it for
the exact table definition and name). Tests live in
`apps/api/internal/platform/outbox/outbox_test.go`. Migrations are goose files,
numbered; the next free number is one above the highest file in that directory.
Runtime-role grants for new columns follow `00037_runtime_role_grants.sql`.

Two kinds of failure exist and must be treated differently:

- **Permanent**: `UnmarshalEnvelope` fails. Retrying cannot help.
- **Transient**: `Bus.Publish` fails (bus down). Retrying is right, and order
  should be kept while the bus is down.

## Commands you will need

Run from `apps/api`, always with `GOWORK=off`.

| Purpose | Command | Expected |
|---|---|---|
| Format | `GOWORK=off gofmt -l internal/platform/outbox` | no output |
| Build | `GOWORK=off go build ./...` | exit 0 |
| Tests | `GOWORK=off go test ./internal/platform/outbox/... ./internal/platform/migrations/...` | `ok` (database tests skip without a database) |
| Migration lint | see `apps/api/docs/migrations.md` for the squawk command | no new warnings |

## Scope

**In scope**: `internal/platform/outbox/outbox.go`, `outbox_test.go`, one new
migration file in `internal/platform/migrations/`, and one paragraph in
`apps/api/docs/migrations.md` describing it.

**Out of scope**: the message bus, event producers, consumers, and any change
to the envelope format.

## Git workflow

Branch `fix/outbox-dead-letter`. Conventional commits, e.g.
`fix(api): park undeliverable outbox events instead of blocking the relay`.
Do not push or open a PR unless told to.

## Steps

### Step 1: migration

Add a nullable `failed_at timestamptz` column to the outbox table (expand only;
no backfill, no default that rewrites the table). Follow the style and the
down-migration convention of `00032_payment_outbox.sql`.

**Verify**: the migrations package tests pass; the squawk lint is clean.

### Step 2: tests first

In `outbox_test.go`, following the existing test style, add:

1. A row whose envelope cannot be unmarshalled is marked `failed_at` on the
   first run, and the rows after it in the same batch are published.
2. A publish error (fake bus returns an error) leaves `failed_at` NULL,
   increments `attempts`, and stops the batch (order preserved), as today.
3. A row that has reached `MaxAttempts` publish failures is marked `failed_at`
   and the next run publishes the rows behind it.
4. Rows with `failed_at` set are never selected again.

**Verify**: the new tests fail before step 3.

### Step 3: relay

- Add `MaxAttempts int` to `Relay` (default 20 when zero).
- Select only `published_at IS NULL AND failed_at IS NULL`.
- In the loop: an unmarshal error marks that row failed
  (`failed_at = now(), attempts = attempts + 1, last_error = ...`) and
  `continue`s. A publish error keeps today's behaviour (record, `break`), except
  that when `attempts + 1 >= MaxAttempts` the row is marked failed and the loop
  continues.
- Log every row marked failed at error level with its id and subject (never
  the envelope body), using the relay's logger.
- `RunOnce` still returns an error for a transient publish failure so `Run`
  sleeps as it does today.

**Verify**: all commands in the table succeed.

## Done criteria

- [ ] Build and tests in the table pass
- [ ] `grep -n "failed_at" apps/api/internal/platform/outbox/outbox.go` shows the select filter and both updates
- [ ] No file outside the in-scope list changed
- [ ] `plans/README.md` row updated

## STOP conditions

- The outbox table definition differs from what the excerpts imply (no
  `attempts`/`last_error`, different name).
- More than one relay or table uses this code with different ordering needs
  (search for `outbox.Relay{`); report what you find instead of choosing.
- The migration needs to run as a role other than the usual migration owner.

## Maintenance notes

- Someone must watch for parked rows: add a count of `failed_at IS NOT NULL`
  to the health or metrics output in a follow-up.
- Consumers must already tolerate out-of-order delivery after a parked event;
  a reviewer should confirm that for payment and metering consumers.
