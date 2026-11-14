# Plan 001: Staff limit overrides are enforced, not only displayed

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving on. If a
> STOP condition occurs, stop and report; do not improvise. When done, update
> this plan's row in `plans/README.md`.
>
> **Drift check (run first)**: `git diff --stat e8a2b76..HEAD -- apps/api/internal/modules/entitlements`
> If an in-scope file changed, compare the excerpts below with the live code
> first; a mismatch is a STOP condition.

## Status

- **Priority**: P1
- **Effort**: S
- **Risk**: MED (tenants whose override is lower than their plan become capped the moment this ships)
- **Depends on**: none
- **Category**: bug
- **Planned at**: commit `e8a2b76`, 2026-11-14

## Why this matters

Manova staff can raise or lower a tenant's limits in the console (seats, active
items, receipts per month, storage). The override is saved and audited, and the
console shows it as the "effective limit", but the code that admits or refuses
a write reads only the plan's limits. A raised limit never helps the tenant and
a lowered one never binds. The tenant's own plan page ignores the override too.

## Current state

All paths are under `apps/api/internal/modules/entitlements/`.

- `limits.go` — admission. `AdmitTx` (line ~96) locks the subscription row and
  reads plan limits only:

  ```go
  subscription, err := queries.GetOrgSubscriptionForUpdate(ctx, orgID)
  ...
  limits, err := planLimitsTx(ctx, queries, subscription.PlanKey)
  ```

  `Admit` (line ~128) calls `s.planLimits(ctx, orgID)`; `PlanStatus` (line ~155)
  sets `limits = plan.Limits`. `planLimits` (line ~190) and `planLimitsTx`
  (line ~204) return the plan's limits.
- `limits_store.go` — overrides. `GetLimitOverrides` (line ~42) reads the row
  through `s.queries.GetOrgLimitOverrides(tenancy.WithOrg(ctx, orgID), orgID)`
  and returns `(LimitOverrides, found bool, error)`. `EffectiveLimits`
  (line ~166) merges: start from `plan.Limits`, and for each of the four fields
  replace it when the override's pointer is non-nil. Its only caller is the
  staff handler (`internal/modules/staff/handler.go:144`).
- A nil `*int64` limit means "unlimited" everywhere (`limitFor`, line ~218).
- Tests: `limits_integration_test.go` (package `entitlements_test`) already has
  `TestLimitsOverridesAndEffectiveResolution`,
  `TestAdmitTxAdmitsUnderTheLimitAndRefusesAtIt` and
  `TestPlanStatusReportsUsageAboveALoweredLimit`. They open a real database
  through `openEntitlementStore(t)` and skip when none is configured.

Convention: wrapped errors with `fmt.Errorf("...: %w", err)`, sqlc queries via
`sqlcgen.New(tx)` inside a transaction and `s.queries` outside. Match it.

## Commands you will need

Run from `apps/api`, always with `GOWORK=off`.

| Purpose | Command | Expected |
|---|---|---|
| Format | `GOWORK=off gofmt -l internal/modules/entitlements` | no output |
| Build | `GOWORK=off go build ./...` | exit 0 |
| Vet | `GOWORK=off go vet ./internal/modules/entitlements/...` | exit 0 |
| Tests | `GOWORK=off go test ./internal/modules/entitlements/... ./internal/modules/staff/...` | `ok` (database tests skip without a database; CI runs them) |

To run the database tests locally, read `internal/testutil` for the environment
variable it expects; do not read `.env` files.

## Scope

**In scope**: `limits.go`, `limits_store.go`, `limits_integration_test.go` in
`apps/api/internal/modules/entitlements/`.

**Out of scope**: the staff handler and console (they already show effective
limits); subscription status `suspended` (separate decision, see
`plans/README.md`); any migration or sqlc query change. If the override query
cannot run inside the transaction with the existing generated code, STOP.

## Git workflow

Branch `fix/enforce-limit-overrides`. Conventional commits, e.g.
`fix(api): enforce staff limit overrides in plan admission`. Do not push or
open a PR unless told to.

## Steps

### Step 1: failing tests first

In `limits_integration_test.go` add three tests, modelled on
`TestAdmitTxAdmitsUnderTheLimitAndRefusesAtIt` (reuse its helpers):

1. `TestAdmitTxHonoursARaisedOverride`: plan limit 2 seats, override 5 seats
   through `store.SetLimitOverrides`, usage 2 → `AdmitTx` with delta 1 is admitted.
2. `TestAdmitTxHonoursALoweredOverride`: plan limit 10, override 1, usage 1 →
   refused with the same error the plan limit produces.
3. `TestPlanStatusReportsTheOverrideAsTheLimit`: `PlanStatus` returns the
   override value as `Limit` for the overridden meter and the plan value for the
   others.

**Verify**: with a database, the three tests FAIL (1 and 3 on the assertion,
2 by being admitted). Without one they skip; say so in your report.

### Step 2: one merge function

In `limits_store.go` extract the merge from `EffectiveLimits` into a pure
function and use it there:

```go
// mergeLimits applies an override on top of plan limits: a non-nil override
// field replaces the plan's value; nil keeps it.
func mergeLimits(plan Limits, override Limits) Limits
```

**Verify**: build and the existing `TestLimitsOverridesAndEffectiveResolution` pass.

### Step 3: use effective limits in all three readers

In `limits.go`:

- `AdmitTx`: after `planLimitsTx`, read the override in the same transaction
  (`queries.GetOrgLimitOverrides(ctx, orgID)`; `sql.ErrNoRows` means no
  override) and pass both through `mergeLimits`. Keep the lock order: the
  subscription row is locked first, as today.
- `planLimits` (used by `Admit`): after loading the plan, call
  `s.GetLimitOverrides(ctx, orgID)` and merge when found.
- `PlanStatus`: where it sets `limits = plan.Limits`, merge the override the
  same way.

Update the doc comments of the three functions to say "plan limit, or the
staff override when one is set".

**Verify**: all commands in the table succeed; with a database the three new
tests pass.

## Done criteria

- [ ] `GOWORK=off go build ./...` exits 0
- [ ] `GOWORK=off go test ./internal/modules/entitlements/... ./internal/modules/staff/...` prints `ok`
- [ ] `grep -n "mergeLimits" apps/api/internal/modules/entitlements/limits.go` shows three call sites
- [ ] Only the three in-scope files changed (`git status`)
- [ ] `plans/README.md` row updated

## STOP conditions

- The excerpts above do not match the code.
- `GetOrgLimitOverrides` is not available on `sqlcgen.New(tx)`.
- The override read inside `AdmitTx` needs a row-level-security context the
  transaction does not already have (the existing subscription read works, so
  it should; if the query returns a permission error, stop).

## Maintenance notes

- Before deploying, list tenants with an override lower than current usage:
  they are refused new writes from then on. The owner should see that list.
- A reviewer should check that `AdmitTx` still takes the subscription lock
  before any other read.
- Follow-up not in this plan: the console's usage numbers come from metering
  projections while enforcement uses live counters (finding API-4 in the index).
