# Task 7: Static contract and build review

Date: 2026-10-10

## Verification results

- `GOWORK=off GOFLAGS='-modfile=/home/opmc/Dev/Manova/clients/fryto/ops-backend-worktree/.superpowers/sdd/2026-10-10-fryto-collection-api-client/task-1-2-build/go.mod' GOTMPDIR=/home/opmc/Dev/Manova/clients/fryto/ops-backend-worktree/.superpowers/sdd/2026-10-10-fryto-collection-api-client/task-1-2-build/tmp go build ./...` from `apps/api`: **passed**.
- `gofmt -d` over all `apps/api/**/*.go`: **passed**, no formatting output.
- `make openapi-check` with the task-local Go modfile and `GOTMPDIR`: **passed**. Canonical export completed; semantic validation reported 37 operations and 37 unique operation IDs, and route parity reported that OpenAPI paths and operation IDs match the Fiber route table.
- `bun run api:check`: **passed**; generated API is current across 16 TypeScript files.
- `bun run typecheck`: **passed** for all workspace packages, including `@fryto/ops-web`.
- `bun run build`: **passed**; Next.js production build compiled and generated all 20 static pages.
- `rtk proxy git diff --check`: **passed**.
- No tests were run.

## Formatting check

The read-only Biome formatter check (`bunx biome check --formatter-enabled=true --linter-enabled=false --assist-enabled=false .`) failed with 24 formatting diagnostics. Most are in the canonical OpenAPI JSON and generated API files, whose formatting differs from Biome's output. A narrower frontend check still reports 6 existing source formatting diagnostics in:

- `apps/web/src/app/settings/page.tsx`
- `apps/web/src/components/layout/staff-picker-modal.tsx`
- `apps/web/src/components/ops/app-shell.tsx`
- `apps/web/src/components/ops/bottom-tab-bar.tsx`
- `apps/web/src/components/ops/nav-tabs.ts`
- `apps/web/src/components/ops/ops-header.tsx`

The repository's format script writes changes, so no formatter was run in write mode. No implementation or generated files were changed by these checks.

### Follow-up Biome configuration check

Updated `biome.json` to exclude only `apps/api/openapi/openapi.json` and `packages/core/src/api/generated/**`, which are produced by the OpenAPI exporter and SDK generator. After the change, `bunx biome format --reporter=summary .` checked 114 files and no longer reported either generated path. It still reports seven existing formatting diagnostics: the six UI files listed above plus `apps/web/next.config.ts`. All seven were left untouched. Before the config change, the formatter check reported 24 errors, including the canonical OpenAPI JSON and generated SDK files.

## Canonical Go build limitation

The canonical `apps/api/go.mod` build, without the task-local modfile, fails at dependency resolution:

```text
internal/platform/config/config.go:10:2: no required module provides package github.com/manovaspace/orbit-auth/token
internal/modules/identity/identity.go:9:2: no required module provides package github.com/manovaspace/orbit-auth/authorization
```

The task-local module file points `github.com/manovaspace/orbit-auth` at `/home/opmc/Dev/Manova/orbit/orbit-auth-worktree`, allowing the dependency-aware build to pass. This is recorded as an existing canonical module replacement limitation; the API implementation build itself passed with the supplied task-local module files.

## Static contract audit

Eight paged collection operations use the shared `{ items, page, page_size, total }` envelope: categories, locations, items, item-location settings, inventory balances, movements, receipts, and Admin role assignments. Their OpenAPI success schemas point to the corresponding `*Page` schemas. List handlers initialize empty item slices and return the requested page metadata with the count, so empty collections and pages beyond `total` retain the same envelope.

Filters are endpoint-specific and represented by typed OpenAPI parameters: categories/locations accept `is_active`; items accept `q`, `category_id`, and `is_active`; item-location settings accept `item_id` and `location_id`; balances accept `q`, `item_id`, `location_id`, and severity `status`; movements accept `q`, `item_id`, `movement_type`, `from`, and `to`; receipts accept `q`, `category_id`, `from`, and `to`; role assignments accept `q`, `role`, and `access_state`. Handlers validate values before querying and SQL filter/pagination values are bound parameters.

Stable query orders append unique tie-breakers: category `(path, sort_order, id)`, location `(path, id)`, item `(sku, id)`, item-location settings `(item_id, location_id, id)`, balances `(sku, path, item_id, location_id)`, movements `(created_at DESC, id DESC)`, receipts `(purchase_at DESC, created_at DESC, id DESC)`, and role assignments `(pending, last_seen_at, subject_id)`.

The active receipt-category lookup remains an unpaged array. Receipt CSV calls the same filter builder as the list endpoint and runs an unbounded query without page or page-size arguments; its deterministic order ends in receipt ID. OpenAPI documents that CSV ignores page parameters and emits every filtered row.

The dashboard requests `getDashboardSummary()` once during provider refresh. Its API query supplies aggregate counts and recent activity with a default of 5 rows and a maximum of 10. The dashboard screen reads those summary fields and does not iterate through movement pages. The provider's separate `loadItemBalances` helper does page through balances for an item-specific workflow; it is not used to reconstruct dashboard counts or activity.

## Worktree state

The worktree was already broadly dirty before verification. The final `git status --short` was inspected; it contains existing modifications/deletions across API, web, and core files plus untracked API/module/docs files. The verification commands introduced no tracked implementation changes; the report is the only file added by this audit. Build artifacts are ignored.
