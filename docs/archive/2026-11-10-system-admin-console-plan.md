> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Staff Console Implementation Plan
> Status (2026-11-14): console built in apps/console; staff sign-in is still a pasted token (no Keycloak flow) and the console is not deployed.

**Spec:** `2026-11-10-system-admin-console-design.md` (reviewed 2026-11-10; read section 6 first)
**Branch:** `feat/staff-console` (rebased on `origin/main` at 00041)
**Execution:** per the workspace rule, Claude plans and reviews; one Haiku implementer per slice; Claude owns git. Slices B1 to B5 are sequential (shared Go packages and migration numbering). F1 to F4 may run in parallel after B4 because they touch disjoint directories.

**Goal:** platform staff sign in with Keycloak and administer tenants (subscription, limit overrides, module toggles, upgrade requests) from `apps/console`, every write with a reason and an audit row.

**Out of scope:** `403 plan_limit_reached` enforcement, Keycloak realm/client provisioning, deployment (compose, Caddy, CI), handbook port registration. Each becomes an issue, listed in the last section.

**Global rules for every slice**
- Reuse `entitlements.PostgresStore` methods; add no second write path.
- Every write: transaction, `iamaudit.InsertTx` in the same transaction, `reason` trimmed and at least 3 characters or `400 reason_required`.
- Go: `make` targets in `apps/api/Makefile`; sqlc regenerated, never hand-edited. Migrations follow the squawk-ignore and `SET lock_timeout` style of 00039 and 00040.
- Frontend: Next 16, Tailwind v4, `@manovaspace/ui` `^1.3.0` and `@manovaspace/tokens`; no raw hex, no inline styles, no emoji icons, Persian default with English, `<DataValue>` for numbers.
- Do not commit; do not read `.env*` files.

---

## Backend

### B1. Migration 00042 and audit reason
**Files:** `apps/api/internal/platform/migrations/00042_staff_console.sql`, `migrate_test.go`, `internal/platform/iamaudit/audit.go`, provisioning queries and sqlc output.
- Add `identity.iam_audit.reason text NOT NULL DEFAULT ''`; add `Reason` to `iamaudit.Entry`, written by `InsertTx`; existing callers unchanged.
- Add `provisioning.orgs.name text NOT NULL DEFAULT ''` and `slug text NOT NULL DEFAULT ''`.
- Create `entitlements.org_limit_overrides` (org_id PK, four nullable bigint limits with `>= 0` checks, `changed_by`, `reason`, `updated_at`), FORCE RLS `tenant_isolation`, runtime-role grants as in 00040, plus `SECURITY DEFINER` readers `entitlements.list_org_limit_overrides()` and `identity.list_iam_audit(org uuid, action text, before timestamptz, lim int)` (row_security off, `GRANT EXECUTE` to PUBLIC like 00040). Include a Down.
- Update `migrate_test.go` expected version and goose chain.
**Accept:** `go test ./internal/platform/...` passes against the test database; migration up, down, up is clean.

### B2. Provisioning keeps name and slug
**Files:** `internal/modules/provisioning/{consumer.go,store.go,queries/provisioning.sql}` and tests.
- The consumer already reads `org_name`; store it with the slug from the event on provision and rename. Check the event payload for the slug field; if the event has none, store the name only and add a `cmd/backfill-orgs` operator command that resolves slugs once via the existing tenant resolver base URL.
- Add `ListOrgs(ctx, search, cursor)` using a readable-without-RLS path (`provisioning.orgs` has no `org_id` RLS today; verify before use).
**Accept:** consumer tests assert name and slug persisted and updated; backfill command has a dry-run flag.

### B3. Limits resolver and overrides
**Files:** `internal/modules/entitlements/limits.go`, `limits_store.go`, `queries/limits.sql`, tests.
- `EffectiveLimits(ctx, orgID)`: override value, else plan value, per meter; nil means unlimited.
- `SetLimitOverrides(ctx, orgID, Limits, actor, reason)` in one transaction with an audit row `limits.overridden` (add the constant to `iamaudit`) carrying before and after.
- `Usage(ctx, orgID)` reads `metering.org_usage_projections` for the four meters.
**Accept:** integration tests: override beats plan; null clears override; negative values rejected; audit row has actor, reason, before, after.

### B4. Staff authentication
**Files:** `internal/platform/config/config.go`, `internal/middleware/staff.go` (+ test), `internal/modules/staff/auth.go`.
- Config: `STAFF_JWKS_URL`, `STAFF_ISSUER`, `STAFF_AUDIENCE`; HTTPS required in production, like `ORBIT_JWKS_URL`.
- Middleware verifies the Keycloak JWT (signature, issuer, audience, expiry) and requires the `staff` realm role; puts `staff:<sub>` on the context. Rejects Orbit tenant tokens. No header bypass.
- Dev: `cmd/staff-token` mints a dev token against a dev key set when `DEPLOYMENT_ENVIRONMENT` is not production; staff routes are not mounted in production without `STAFF_JWKS_URL`.
**Accept:** tests for no token 401, tenant token 401, token without role 403, expired 401, wrong audience 401, valid staff 200.

### B5. Staff API
**Files:** `internal/modules/staff/{handler.go,dto.go,reads.go}`, `internal/httpapi/routes.go` (`RegisterStaff`), `apps/api/openapi/*` regenerated, tests, `contract_test.go`.
- Routes exactly as spec section 4: tenants list (search, status, plan filters, cursor) and detail (summary, subscription, effective limits and usage, module states, open requests); subscription PUT, limits PUT, module toggle, requests list and resolve, plans list, audit list.
- `reason_required`, `tenant_not_found`, `module_not_in_plan` (409) mapped to the repository error envelope.
- Resolve calls `ResolveModuleRequest` only; it does not enable the module or change the plan.
- CORS and cookie settings allow only the console origin for staff routes.
**Accept:** integration tests per spec section 5 plus: toggling a module outside the plan returns 409; every write has an audit row with the staff actor and reason; a tenant org cannot reach staff routes; `make openapi-check` passes.

---

## Frontend (`apps/console`, package `@falak/console`)

### F1. Scaffold and shell
**Files:** `apps/console/**` (package.json port 10103, next config, tsconfig, biome, tokens script copied from `apps/web`), root workspace entry, `AGENTS.md`.
- Neutral theme only; `ShellHeader` (logo, env badge, language toggle, staff menu), `NavRail` with Tenants, Requests, Plans, Audit; bottom nav under `lg` with 44 px targets; locale and number helpers shared with `apps/web` where a package exists, else copied with a note.
- Staff session: OIDC code flow with the Keycloak client, server-side session cookie, typed API client generated by `openapi-ts` from the B5 spec. Unauthenticated users redirect to sign-in; a signed-in non-staff user sees a no-permission state.
**Accept:** `bun run typecheck`, `bun run lint`, `bun run build` pass; shell renders at 390, 768, 1440.

### F2. Tenants directory and detail
- `/tenants` as `EntityBrowser`: search, status and plan chips (plan chips from `/staff/plans`), table at `>=md`, card list below; loading, empty, error states.
- `/tenants/[id]`: summary, subscription panel with change dialog (plan, status, `ends_at`, reason of at least 3 characters), limits panel with usage meters and override dialog, module matrix with toggle dialog (disabled for `not_in_plan`, hint to change plan), open requests list.
**Accept:** component tests for the dialogs' reason validation; visual check at three widths.

### F3. Requests inbox
- `/requests` with Open, Approved, Declined, All chips and counts; approve and decline dialogs; approve on a module outside the plan shows the change-plan step; the nav badge counts open requests.
**Accept:** tests for dialog flows and badge; visual check.

### F4. Plans and Audit
- `/plans` read-only table; `/audit` timeline filtered by tenant and action, cursor paging, reason shown.
**Accept:** typecheck, lint, visual check.

---

## Verification (Claude runs)
1. `cd apps/api && make test` and `make openapi-check`; integration tests against the dev Postgres.
2. `bun install && bun run typecheck && bun run lint && bun run build` in `apps/console`.
3. Boundary check: no import from `apps/web`; grep for raw hex and `style=`.
4. Manual: run API and console, mint a dev staff token, exercise each write, confirm the audit page shows each with reason.
5. Screenshots at 390, 768, 1440 for every screen.

## Follow-up issues to file
1. Enforce `403 plan_limit_reached` on seats, active items, receipts per month and storage (uses `EffectiveLimits`).
2. Keycloak: Falak console client, `staff` realm role, staff accounts.
3. Deploy: compose service on 10103, Caddy `console.falak.<env>`, CI build and release-please component.
4. Register port 10103 in handbook `orbit-dev-ports`; remove the duplicate spec copy under `handbook/docs/superpowers/specs/`.
5. Console plan editing (catalog writes) if ever wanted; today by migration only.
