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

Status values: TODO, IN PROGRESS, DONE, BLOCKED (reason), REJECTED (reason).

Only two plans are written. The findings under "Needs a decision" get a plan
once the owner picks them.

## Fixed in this pull request

| Finding | Evidence | What changed |
|---|---|---|
| Receipt categories called the API without a token: `401 GET /api/v1/receipt-categories` on the live receipts page | `apps/web/src/lib/data/receipt-categories.ts` used the generated SDK's global client | Calls go through `OpsApiClient`; conflict detection uses `OpsApiError.status` |
| Every phone list lost 20 px on both sides of each row (quantities, names, action buttons cut off) | kit `RowList variant="flush"` bleeds by `--page-gutter`; the `EntityBrowser` card is `overflow-hidden` | `[--page-gutter:0px]` on the nine lists inside cards, with a guard test |
| Receipt lightbox spun forever when the download failed | `ReceiptLightbox.tsx` ignored `failed` | Explicit `loading / ready / error` view with retry |
| Double submit possible in wizards | `useSubmitState` guarded on closure state | Synchronous in-flight ref |
| Expired invites showed as pending | `isPendingInvite` never read `expires_at` | `inviteState(invite, now)`; expired invites keep their row and get a badge |
| Console dialogs kept the previous request's reason and error | form state seeded once from props | Dialogs keyed by subject |
| Persian receipt titles refused at about 100 letters | `len(*title) > 200` counts bytes (4 sites) | `utf8.RuneCountInString` |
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
| People, members, roles, audit, history, profile | See the status table in `docs/design/2026-11-14-ux-and-state-review.md` |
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

## Needs a decision (no plan yet)

Ordered by leverage. "API-n" and "WEB-n" are stable ids for this list.

| Id | Finding | Evidence | Effort | Why it waits |
|---|---|---|---|---|
| API-2 | Subscription status `suspended` and `ends_at` change nothing: a suspended tenant works as before | no non-test reader of `SubscriptionSuspended`; `entitlements/store_postgres.go` `Enabled` checks the module row only | M | What should suspension block (recommended: writes refused with `subscription_suspended`, reads and the plan page stay open)? |
| API-3 | Staff tenant list filters after paging and runs about 3 queries per tenant; `total` ignores the filter | `staff/handler.go:66-111`, `:275`, `:313` | M | Tenants live in `provisioning` and subscriptions in `entitlements`; filtering in SQL needs a join across the two modules, which the module boundary forbids. Needs a port that returns the matching organization ids first |
| API-6 | Creating a receipt has no idempotency key, so a retry duplicates the receipt and its first payment | `receipts/handler.go:267-378`, `application.go:61-199` | M | Needs a migration and a client change |
| API-7 | A reused payment idempotency key with a different amount returns the earlier payment as success | `receipts/store_postgres.go:490-500` compares the receipt id only | S | Needs a stored request hash (migration) |
| API-9 | Each module request authenticates twice (prefix guard plus per-route middleware) | `httpapi/routes.go:152-155,171-174,218-221` | S | Certain; plan on request |
| API-10 | Stock arithmetic in `float64` over a `NUMERIC(12,3)` ledger | `inventory/movement_batches.go:105-114`, `store_movements.go:248-251` | M | Medium confidence; needs a reproduction first |
| API-11 | Balances are summed from the whole ledger on each read | `inventory/store_balances.go:14-30` | L | Measure with `EXPLAIN` before acting |
| API-12 | Error envelope code is always `API_ERROR`; staff routes use real codes | `middleware/error_envelope.go:122`, `staff/handler.go:456-467` | M | Client-visible contract change |
| WEB-1 | The shell loads the whole inventory in serial 100-row pages and silently stops at 1,000 items / 3,000 balances | `lib/data/inventory.ts:45-63`, `lib/store.ts:190` | M-L | Design choice: page and search everywhere, or show "truncated" |
| WEB-3 | 60 of 132 test files assert on source text; payroll math, `OpsApiClient` and the inventory hooks have no behavioural test | e.g. `lib/no-toasts.test.ts`; `packages/people/src/domain/payroll.ts` | M-L | Four such tests had to be edited in this PR for harmless changes |
| WEB-4 | Console staff token lives in `localStorage` and a script-set cookie; `NEXT_PUBLIC_STAFF_DEV_TOKEN` is inlined into the bundle | `apps/console/src/lib/auth.ts:12-36` | M | Tied to the missing Keycloak flow |
| WEB-5 | Console re-implements web i18n, numerals, Icon map, error pages and token generation | `apps/console/src/lib/i18n.tsx`, `components/Icon.tsx` | M | Extract a shared package, or accept |
| WEB-7 | Local `DatePicker` and `SearchableSelect` overlap kit `DateTimePicker` and `Combobox`; two extra date libraries ship | `components/DatePicker.tsx` | M | Kit parity (Jalali, min date) unverified |
| WEB-8 | Receipt drafts (with the photo) survive sign-out and are keyed by user, not by organization | `lib/receipt-draft.ts:11,154` | S | Receipt wizard is being reworked on another branch |
| WEB-9 | 16 raw palette classes and 65 raw `<button>/<input>` sites bypass tenant theming | `StockStatusBadge.tsx`, `ReceiptWizard.tsx` | S-M | Mostly in files under active redesign |
| WEB-10 | Root dependency catalog pins `next 16.4.3` while both apps hard-code `16.4.6` | root `package.json`, `apps/*/package.json` | S | Renovate owns versions; choose catalog or literals |
| WEB-12 | Reloading during the organization switch right after sign-in logs the user out | refresh token rotates in the switch; the aborted response never stores the new cookie (reproduced with a browser script) | S-M | Low severity; needs a grace window in Orbit Auth or a deferred switch |
| KIT-1 | Row list semantics: `ul` whose `li` carry a role | axe `aria-required-children` (critical) on every list page | S | Fix belongs in `@manovaspace/ui` |
| KIT-2 | `EntityBrowser` card should zero `--page-gutter` itself | this PR patches nine call sites | S | Fix belongs in `@manovaspace/ui` |
| OPS-1 | Demo API (`demo` branch) is behind `main`: web shows Finance → Categories, the API has no `receipts.categories.manage` | session of the developer persona on 2026-11-14 | — | Deploy `main` to `demo` |
| OPS-2 | `deploy/split/Caddyfile` routes prefixes that no longer exist and nothing references it | `deploy/split/Caddyfile` | S | Delete or rewrite; infra file |

State-machine findings not done here (receipts overlays, receipt wizard pages,
organization switch, members overlays, branding asset, staff draft, status
vocabulary) and the page-by-page UX review are in
`docs/design/2026-11-14-ux-and-state-review.md`.

## Payroll behaviour worth a decision

Pinned by the new characterization tests, not changed:

- Deductions above gross give a negative net pay (base 1,000,000, deductions 1,100,000: net -100,000).
- An inactive employee is paid in full.
- An evaluation for another employee or another period is applied without a check.
- Job level does not affect pay.

## Findings considered and rejected

- `react-hook-form`, `zod` and `@hookform/resolvers` look unused (no imports) but are peer dependencies of `@manovaspace/ui`; they must stay. (Was WEB-2.)
- Four API process modes for one demo: recorded decision (ADR-052 rehearsal). Listed as a simplification option only.
- People stored as one JSON document per organization: recorded decision.
- No browser test suite: factory decision; the audit used a throwaway capture script instead.
- `Sheet.tsx` and `Dialog.tsx` local wrappers: legitimate compositions over kit primitives, not duplicates.
- Inline `style` for dynamic widths in `ReceiptPaymentProgress` and `ActivityChart`: the only way to set a computed width; not a token violation.
