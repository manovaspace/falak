# Task 5 Report: Server Queried Inventory Lists

## Changes

- Added typed page methods to `OpsApiClient` for movements, balances, items, locations, and categories. The client continues to route generated SDK requests through the injected authenticated request adapter.
- Removed balances and movements from initial inventory snapshot hydration. The provider keeps the bounded category, location, item, and item-location lookups needed by forms.
- Moved audit movements to server pages with logical `intake`, `transfer`, `usage`, `waste`, and `adjust` filters, item/date/search filters, and page totals. Transfer rows use their optional `to_location_id` directly.
- Moved balances, alerts, item catalog, and location catalog browsing to page requests. Added loading, error, and empty states while retaining the existing bilingual UI patterns and number formatting.
- Preserved receipt screens and receipt lookup behavior.

## Verification

- `bun run typecheck` — passed.
- `bun run build` — passed.
- Targeted `bunx biome check` on the seven changed UI/client files — passed.
- `rtk proxy git diff --check` — passed.
- `bun run lint` — failed on repository-wide generated OpenAPI formatting and generated `void` diagnostics already present in the dirty tree. No generated files were changed by Task 5.
- Tests were not run, as instructed.

## Staging Note

The provider, dashboard, wizard pages, item catalog editor, and location editor already contained dirty API-cutover changes before Task 5. The provider, dashboard, wizard, and location editor now directly implement the review fixes; those complete scoped files are staged because their existing and review-fix edits cannot be separated safely. No unrelated auth or settings files are staged.

## Review Fixes

- The provider now hydrates all pages of compact categories, locations, items, and item-location settings, while loading only the latest 50 logical movements. Dashboard recent rows use that bounded feed and movement counts use the API page total.
- Movement wizards load current server balances for the selected item; adjustment writes also query the exact item/location balance before calculating the physical count. No movement ledger pages are fetched to reconstruct balances or totals.
- Balance queries now accept `critical`, `approaching`, `ok`, and `alert`. The API applies threshold severity before pagination and uses the same predicate for page totals. Severity follows location overrides and the domain mapping: critical at/below minimum, approaching above minimum through warning, and alert for either.
- Balance chips and the alerts page use server filters; the alerts pager uses the filtered total. Category and location trees consume all reference pages so parent rows remain available across page boundaries.
- Updated the Task 2 report to record why the initially omitted severity filter is required for coherent paginated results.

## Review Verification

- `bun run typecheck` — passed.
- `bun run build` — passed.
- `bun run api:codegen` and `bun run api:check` — passed.
- Targeted `bunx biome check` on changed UI/client files — passed.
- `git diff --check` — passed.
- Go build could not run in this worktree: its pre-existing `apps/api/go.mod` replacement resolves to a missing local `orbit-auth` module, and this worktree is not listed in the workspace `go.work` file. No Go dependency files were changed for this fix.
- Tests were not run, as instructed.
