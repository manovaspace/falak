# Implementation plans

Written on 2026-11-14 with the `improve` skill workflow (github.com/shadcn/improve)
against commit `e8a2b76`: recon, parallel read-only audits, then every finding
below was re-read in the code before it was listed. Findings were fixed in the
same pull request when the fix was certain; the rest wait for a decision.

Scope audited: `apps/api`, `apps/web/src`, `apps/console/src`, `packages/*`,
repo docs, the Falak handbook pages. Not audited: sqlc queries and migrations
in depth, IAM role sync, provisioning consumers, storage adapters, people
validation, `cmd/*` tools, `packages/versioning` internals, CI workflows.
`knip`, `jscpd`, `staticcheck` and `deadcode` were not run (the tool run was
refused by the permission classifier); dead code below was found by reading.

## Execution order and status

| Plan | Title | Priority | Effort | Depends on | Status |
|---|---|---|---|---|---|
| [001](001-enforce-limit-overrides.md) | Staff limit overrides are enforced, not only displayed | P1 | S | — | DONE (wave 2; database tests run in CI only) |
| [002](002-outbox-poison-row.md) | One bad outbox event no longer blocks every later event | P1 | M | — | DONE (wave 2, migration 00046; database tests run in CI only) |
| [004](004-frontend-architecture.md) | A clean, solid frontend: one styling path, feature folders, forms, behaviour tests | P1 | XL | owner decisions in the plan | IN PROGRESS: waves 0.2–0.5, 1.1, 1.2, 1.4, 1.5a–b (`report-card`, `section-block`, `management-list`, `review-*`/`split-card`, `swatch`, `item-avatar--*` done), 2.1, 2.3 (top 24 files), 3.1–3.4, 4.1–4.4 (wave 4 done), 6.1, 6.2 (`shell/`, `components/`, `features/*`, `app/` done), 6.3 (Inventory, Finance, Org/People, Workspace done), 7 (done, #883 closed); remaining waves 1.5, 2.4–2.5, 6.3 (auth) in "Handoff: remaining slices"; 0.1 and 1.3 blocked on the owner |

Status values: TODO, IN PROGRESS, DONE, BLOCKED (reason), REJECTED (reason).

Only two plans are written. The findings under "Needs a decision" get a plan
once the owner picks them.

## Fixed in this pull request

| Finding | Evidence | What changed |
|---|---|---|
| Expense categories called the API without a token: `401 GET /api/v1/expense-categories` on the live expenses page | `apps/web/src/lib/data/expense-categories.ts` used the generated SDK's global client | Calls go through `OpsApiClient`; conflict detection uses `OpsApiError.status` |
| Every phone list lost 20 px on both sides of each row (quantities, names, action buttons cut off) | kit `RowList variant="flush"` bleeds by `--page-gutter`; the `EntityBrowser` card is `overflow-hidden` | `[--page-gutter:0px]` on the nine lists inside cards, with a guard test |
| Expense lightbox spun forever when the download failed | `ExpenseLightbox.tsx` ignored `failed` | Explicit `loading / ready / error` view with retry |
| Double submit possible in wizards | `useSubmitState` guarded on closure state | Synchronous in-flight ref |
| Expired invites showed as pending | `isPendingInvite` never read `expires_at` | `inviteState(invite, now)`; expired invites keep their row and get a badge |
| Console dialogs kept the previous request's reason and error | form state seeded once from props | Dialogs keyed by subject |
| Persian expense titles refused at about 100 letters | `len(*title) > 200` counts bytes (4 sites) | `utf8.RuneCountInString` |
| Malformed staff audit filter ran the query across all tenants | `staff/handler.go` ignored parse errors | 400 `invalid_filter` |
| A panic in any handler stopped the API for every tenant | no recover middleware | Fiber recover first in `NewRouter` |
| Staff tokens without `exp` accepted; nil subscription dereferenced | `staff/auth.go`, `staff/handler.go` | `WithExpirationRequired`; nil guards |
| Unused code | `MainNav.tsx`, `ModuleSectionTabs.tsx`, `useUpdateAccountRoles` had no non-test importers | Deleted with their tests |
| Unnamed checkboxes on the history item picker | 12 controls without an accessible name | `aria-label` per row |
| Stale docs | routes, roles, commands, deploy services, pinned versions | Corrected; implemented design plans carry a status line |

## Fixed in the follow-up pull request (wave 2)

| Finding | What changed |
|---|---|
| Plans 001 and 002 | Limit overrides enforced in `AdmitTx`, `Admit` and `PlanStatus`; undeliverable outbox events are parked (`failed_at`, migration 00046) |
| API-4 console usage | Tenant detail reads the live counters enforcement uses (`PlanStatus`), and returns the error instead of dropping it |
| API-13 toggle reason | Staff module toggles record the reason in the audit entry (`EnableByStaff` / `DisableByStaff`) |
| Payment sent twice after close and reopen | `PaymentSheet` and `VoidPaymentSheet` run on `reduceSubmit`; close is refused while a request is in flight and the idempotency key is kept |
| Organization switch implemented three times | One `useOrgSwitch` state; a failure no longer shows on a different screen |
| Brand asset upload and remove could overlap | `reduceAsset` phases |
| Unsaved employee edits overwritten | Draft adopts the stored employee only when clean or a different person |
| `/org/plan` was a stub | Plan name and the four meters from `GET /api/v1/plan` |
| People, members, roles, audit, history, profile | See the status table in `docs/archive/2026-11-14-ux-and-state-review.md` |
| API-8 staff issuer and audience | Staff tokens are refused while issuer or audience is unset (fail closed), with one startup warning; startup itself does not fail |
| WEB-11 owner role | `owner` is a session role on the web and ranks above admin |
| WEB-6 (part) | One `formatDateTime` (Persian calendar, business time zone) and one `localizedName`; the remaining `Intl.DateTimeFormat` sites are listed in the pull request |
| WEB-3 (part) | 38 characterization tests pin `calculatePay` |
| Members overlays | One overlay state on the members page |

## Fixed in wave 4

| Finding | What changed |
|---|---|
| WEB-1 (part) | The stock page says when the inventory preload was cut short at its cap. The caps and the serial preload are unchanged: that redesign still waits |
| WEB-9 (part) | No raw palette classes remain (`no-raw-palette.test.ts` guards it). Raw `<button>` / `<input>` elements remain |
| U4 | The history item picker's confirm button is pinned above the dock; its controls are 44 px |

## Decided on 2026-11-15

The owner answered the open findings on 2026-11-15 and delegated the rest with
"choose the best options for long-term SaaS". Work runs in waves, one pull
request per wave.

| Id | Decision | Status |
|---|---|---|
| API-2 | Suspended or expired subscription: writes refused with 403 `subscription_suspended` / `subscription_expired`; reads and the plan page stay open; the web shows a read-only notice | DONE (wave 5) |
| API-3 | Entitlements returns matching organization ids; provisioning pages and counts over an allow-list or exclusion list. No cross-module join | DONE (wave 5) |
| API-6, API-7 | Expense idempotency key; stored payment request hash | WAITS for the expenses branches |
| API-9 | Authenticate once per module request | DONE (#262) |
| API-10 | Exact fixed-point quantities (`int64` thousandths) in Go; JSON contract unchanged | DONE (ledger branch) |
| API-11 | Transactional `stock_balances` table kept with each movement, plus a reconcile test against the ledger | DONE (ledger branch) |
| API-12 | Stable error codes in the envelope and OpenAPI enums for closed sets | DONE: every refusal carries a code from the `apierr` catalog (OpenAPI `ErrorEnvelope.error` enum, guarded by tests); the web picks copy by code |
| WEB-1 | Page and search everywhere; no preload | IN PROGRESS: [plan 003](003-web-1-page-and-search.md) |
| WEB-4 | Console sign-in through Keycloak OIDC (code + PKCE) with an httpOnly session cookie | TODO; creating the Keycloak client is shared infrastructure and asks first |
| WEB-5 | Shared workspace package for i18n and shell parts; digits and icons from the kit | TODO |
| WEB-7 | Kit `DateTimePicker` and `Combobox` gain Jalali and min date, then the local pickers go | TODO (kit first) |
| WEB-8 | Drafts keyed by organization and cleared on sign-out | WAITS for the expenses branches |
| WEB-10 | The catalog is the single Next.js version (16.4.6); apps use `catalog:` | DONE (wave 6) |
| WEB-12 | Do the organization switch server-side in the login response; the Orbit Auth grace window is a separate issue | TODO |
| KIT-1 | `Row` is always an `li`; `onPress` and `asChild` render the action inside it | DONE (`@manovaspace/ui` 1.5.0; adopted in wave 6) |
| KIT-2 | `EntityBrowser` zeroes `--page-gutter` in its body | DONE (`@manovaspace/ui` 1.5.0; call-site patches removed in wave 6) |
| OPS-1 | Deploy `main` to the demo | DONE (2026-11-15) |
| OPS-2 | Delete `deploy/split/Caddyfile` | DONE (wave 6) |
| Copy | Hard-coded Persian text outside the catalogs moves into the catalogs; a test refuses new occurrences | DONE (wave 6) |

Still open from this list: WEB-3 (behavioural tests instead of source-text
tests) and WEB-9 (raw `<button>` / `<input>` elements).

State-machine findings not done here (expenses overlays, expense wizard pages,
organization switch, members overlays, branding asset, staff draft, status
vocabulary) and the page-by-page UX review are in
`docs/archive/2026-11-14-ux-and-state-review.md`.

## Payroll behaviour (decided 2026-11-15, done in wave 5)

- Deductions above gross keep the negative net pay and flag it (`negative_net_pay`).
- An inactive employee is paid nothing.
- An evaluation for another employee or another period is refused (`PayrollInputError`).
- Job level is descriptive and does not affect pay.

## Findings considered and rejected

- `react-hook-form`, `zod` and `@hookform/resolvers` look unused (no imports) but are peer dependencies of `@manovaspace/ui`; they must stay. (Was WEB-2.)
- Four API process modes for one demo: recorded decision (ADR-052 rehearsal). Listed as a simplification option only.
- People stored as one JSON document per organization: recorded decision.
- No browser test suite: factory decision; the audit used a throwaway capture script instead.
- `Sheet.tsx` and `Dialog.tsx` local wrappers: legitimate compositions over kit primitives, not duplicates.
- Inline `style` for dynamic widths in `ExpensePaymentProgress` and `ActivityChart`: the only way to set a computed width; not a token violation.
