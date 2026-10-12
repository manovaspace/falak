# Task 6 report: dashboard summary API

## Result

- Added authenticated `GET /api/v1/dashboard-summary` returning active item and location counts, critical and approaching stock counts, logical movement total, and recent logical movement rows.
- Recent activity defaults to 5 rows. `recent_limit` values above 10 are capped at 10; malformed or non-positive values return HTTP 400.
- Dashboard stock alert counts share the balance query CTE and severity predicates, keeping them aligned with the balance filters.
- The generated OpenAPI SDK powers the summary client method. Provider hydration no longer reads movement pages; the dashboard uses only summary fields for counts and recent activity.
- Existing injected authenticated request handling remains the SDK transport boundary. Recent transfer rows retain the movement endpoint's outgoing-row representation and resolved destination.

## Verification

- `make openapi-check` with the task-local `-modfile` and `GOTMPDIR`: passed; semantic validation and Fiber route/operation comparison passed.
- `bun run api:check`: passed; generated API is current.
- `bun run typecheck`: passed.
- `bun run build`: passed.
- `GOWORK=off go build ./...` with the repository `go.mod`: could not resolve Orbit Auth packages because that worktree's relative replacement points outside the workspace. `go build ./...` with `.superpowers/sdd/2026-10-10-fryto-collection-api-client/task-1-2-build/go.mod` and its task-local `GOTMPDIR`: passed.
- `rtk proxy git diff --check`: passed.
- Tests were not run, per task instructions.

## Review fix round 1

- Dashboard recent activity now uses a bounded row-only query. Its select, movement filters, stable ordering, transfer destination lookup, and scan logic are shared with the paged movement query; the row-only query skips `COUNT(*)`, avoiding a second full-ledger count.
- `gofmt` passed.
- Go build with the task-local alternate modfile passed.
- `make openapi-check` with the task-local alternate modfile passed; OpenAPI semantics and Fiber route parity passed.
- `rtk proxy git diff --check` passed.
- Tests were not run, per task instructions.
