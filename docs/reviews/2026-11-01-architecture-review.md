# Architecture review and People status

Date: 2026-11-01. Commit reviewed: `23f544e`. Scope: Fryto Ops only (`apps/api`, `apps/web`, `packages`). This covered module boundaries, data access and automated checks, not every line of code. No other Orbit service was reviewed.

## People status

People is not implemented on the server. There is no API module, table or permission for it; the newest migration is `00015`, and `00016_people.sql` from the spec has not been written.

What exists:

- The design in `docs/superpowers/specs/2026-11-01-people-api-design.md`, whose five open questions are unanswered.
- The `/people` screen, which calculates pay in the browser and saves to `localStorage` under `fryto-ops.people.v1`.

The screen's data is lost when the browser is cleared, is not shared between devices, and has no change history. Do not enter real salaries in it.

Inventory, receipts and reports do not depend on People. Recommendation: do not build it until the business plans to run payroll in this app.

## Check results

| Check | Result |
| --- | --- |
| Go tests with a real Postgres and the race detector | 184 passed, 0 failed, 0 skipped, no races |
| Go tests without a database | 30 skipped |
| Web tests | 579 passed |
| Typecheck and lint | Clean |

The database run was done by hand on a throwaway Postgres container. It does not run in CI.

## What is solid

- A modular monolith suits a product this size, and `internal/httpapi/routes.go` is the one place modules are wired together.
- `inventory` and `receipts` do not import each other. Modules depend only on `identity` and shared platform code.
- Web server calls go through `apps/web/src/lib/data/*` with TanStack Query rather than from components.
- Risky paths have tests, including concurrent payments, retries of the same request and failed uploads.

## Findings

| # | Finding | Evidence | Recommendation |
| --- | --- | --- | --- |
| 1 | CI skips the database tests | 30 Go tests skip without `FRYTO_TEST_DATABASE_URL`; `.github/workflows/ci.yml` has no Postgres | Add Postgres to CI. Do this first; People needs it too |
| 2 | Modules are layered differently | `inventory` has a handler and a store; `receipts/handler.go:86` and `identity/auth_handler.go:281` run SQL in the handler | Move this SQL behind stores, receipts first because it handles money |
| 3 | Modules share a table | `inventory` and `receipts` query `fryto_access_subjects`, owned by `identity` | Accept it for now: it only supplies display names, and splitting it adds work for little gain at this size |
| 4 | Boundaries are not enforced | `apps/api/.golangci.yml` has no import rules | Add an import rule to the Go linter |
| 5 | Some files are too large | `InventoryPage.tsx` 1,086 lines, `ReceiptsPage.tsx` 946, `repository.go` 947 | Split them only when a change needs to touch them |
| 6 | The web has one catch-all store | 12 non-test files call `useStore()`, which mixes inventory data with receipt actions | Narrow it when those screens next change |
| 7 | Old demo data is still in that store | `apps/web/src/lib/local-seed.ts` supplies fake users that `lib/store.ts` merges with real operators; where they appear on screen was not checked | Remove the seeded users from the web store |

## Recommended order

1. Add Postgres to CI.
2. Move the receipts and identity SQL behind stores.
3. Add the Go import rule.
4. Remove the seeded users.

## Other open items

From the review hardening run (`docs/superpowers/plans/2026-10-31-fryto-ops-review-hardening.md`):

- An expired session loses the wizard draft.
- Catalog screens show English API errors through `describeError`.
- The `ProgressiveDialog` overrides in `globals.css` belong in `@manovaspace/ui`.
- The `SearchableSelect` search field stays at 36 px.
- The on-screen keyboard check was only simulated by shrinking the viewport.

Demo data: three real 1 kg spaghetti transfers from that run (2026-11-01, 11:26 to 11:27 UTC) remain in the demo.
