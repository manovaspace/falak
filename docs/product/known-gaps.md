# Known gaps

Status date: 2026-12-10. Code at `main` `a254ae0e`. Issue states read with `gh` on 2026-12-07; selected finance gaps re-verified against code on 2026-12-10.

This file lists what is missing, partly built, or inconsistent between the code and the documents. Where the code and a document disagree, the code is the behaviour. The document needs a fix, or the owner needs to decide (see [open-decisions.md](open-decisions.md)).

Each gap has a short status and the evidence. "Not found" means the search of the code reviewed found nothing. It does not prove the thing is absent everywhere.

## Part 1. Missing or partly built

### Web pages

The web app has pages for finance (expenses, payments, accounts, categories, current accounts, providers, cheques and cheque books under `/finance/cheques` [#1166–#1170], tips, fiscal periods), inventory, people (payroll, staff, KPI), organization (members, roles, parties, audit, plan, brand), `/me`, sign-in, and a few error and privacy pages. Source: `apps/web/src/app/`. The tips page (`/finance/tips`) is gated by `sales.tips.payout` (`apps/web/src/features/finance/FinanceTipsPage.tsx:48`).

It has no pages for:

| Area | Module | API status |
| --- | --- | --- |
| Sales day close and channels | `sales` | Built (`apps/api/internal/modules/sales/handler.go`). |
| Payslips | `people` | Built (`apps/api/internal/modules/people/payslip_handler.go`). |
| Assets | `assets` | Built. |
| Discrepancies | core | Built (`apps/api/internal/modules/discrepancies/handler.go`). |
| Imports | `imports` | Built, but no source adapter (see below). |
| Reports | `finance` | Built (`apps/api/internal/modules/reports/handler.go`). |

The 2026-12-02 owner answer says `sales` is a separate `/sales` top-level module (`docs/ui/decisions.md`, item 4). There is no `/sales` route in the web app. Tracked in #572.

### Imports

- **No source adapter.** The module says so (`apps/api/internal/modules/imports/doc.go`). Batches can only be created through the API by a person with `imports.review`. Tracked in #461 (milestone M9).
- **Accepting a line does not create a draft.** A review with `accept_as_draft` sets the state `accepted_as_draft` and nothing else (`apps/api/internal/modules/imports/store_postgres.go:175` onward). The design says a reviewer "accepts a line as a draft" (`doc.go`). Tracked in #461.

### Assets

- **Depreciation is stored, not calculated.** A class may be `none` or `straight_line` (`apps/api/internal/modules/assets/handler.go:200-203`). No code computes a depreciation amount. Not found in the code reviewed.

### Ledger and reports

- **Report source switch has a reader and a staff writer.** `ledger.report_settings.report_source` is read (`apps/api/internal/sqlcgen/report_source.sql.go:18`; reader in `apps/api/internal/modules/ledger/store/report_reads.go:28-42`) and written via `SetReportSource` (`apps/api/internal/modules/ledger/store/report_settings.go:32`) and `PUT /api/v1/staff/tenants/:id/ledger/report-source` (`apps/api/internal/modules/staff/handler.go:998`, PR #1236). Tenants still default to reading reports from entries until switched.
- **Journal skips by design.** A payment linked to an un-cleared cheque (`apps/api/internal/modules/expenses/ledger_post.go:234-238`), a payment with no counterparty (`ledger_post.go:244-246`) and a payment with no money account (`ledger_post.go:247-249`) are not posted as standalone payment records. Ledger questions Q2 and Q4 (see [open-decisions.md](open-decisions.md)) are decided and built (#1184): Q2 non-cash advance settlements are journaled on the financing-in entry (`ledger_post.go:174-177`), and Q4 cheque-linked payments post when the cheque reaches `cleared` (`ledger_post.go:234-242`).
- **Bill payable journal after a short receive.** Built in PR #854 (#693, closed). The bill journal posts the payable and re-posts when the shortfall moves. Residual: bills journaled before migration `00106` with a shortfall keep the total until repaired (D19 in `docs/design/ledger-posting-table.md`).
- **Balance views and parity.** The Fryto parity test passes with zero tolerance (#836, PR #854). Issue #836 is closed. The shapes the journal still skips (design D18: unpaid non-bill entries, split non-bill payments, cheque-linked payments and drafts) have no open issue of their own. Milestone #460 tracks them.

### Money and permissions

- **Payroll periods are Jalali.** Built in PR #855 (#416, closed). A period key `YYYY-MM` is a Jalali month; a work day belongs to the Jalali month of its Tehran date (`apps/api/internal/platform/jalali`). Existing payroll rows are dev data and need the dev database reset.
- **Cashier limit. Resolved 2026-12-07 (#1102, PR #1152).** The organization default per role is set by `PUT /api/v1/iam/amount-limits/{role}` (`apps/api/internal/modules/identity/iam_handler.go:34`). An assignment can override it with `max_amount_minor_units` on assignment requests, and `PATCH /api/v1/iam/assignments/:id` changes an existing assignment (`iam_handler.go:37`). The cashier default is in `apps/api/internal/modules/identity/store.go:14`. The web UI for the organization default is not built (see D6).
- **Day cut-off. Resolved 2026-12-07.** The owner answered "optional per site" on 2026-11-28. The per-site cut-off is built: migration `00070_business_day_cutoff.sql` adds it to `structure.sites`, and the day close reads it (`apps/api/internal/modules/sales/handler_day_close.go:578-583`). The organization default is 04:00 (`apps/api/internal/platform/businessday/businessday.go:16-18`). See D7.
- **Day-close finalize confirmation.** The owner answered that finalizing with a difference shows a confirmation (2026-12-02, item 3). The note is enforced in the API (`day_close_postgres.go:569-571`). The confirmation is a web matter, and there is no web page.
- **Tip box discrepancy. Resolved 2026-12-07.** The owner answered that a non-zero tip-box difference opens a discrepancy (2026-12-02, item 7). The day close opens it (`apps/api/internal/modules/sales/day_close_postgres.go:567-568, 681-700`) and stores its id on the day close (#1101, PR #1144).
- **Party names for accountants and cashiers.** The owner answered that they pick a party by name and see its name, type and roles (2026-12-01, item 2; issue #491). Resolved 2026-12-07 (#1106): both templates hold `parties.names.read`, and `GET /api/v1/parties/lookup` returns names only. The web pickers still call the old route (see D2).
- **Payroll rows in unnarrowed lists.** They are shown masked, and hidden only in narrowed lists (`payroll_scope.go:142-156`). Decided 2026-12-08: hide them in every list for readers without `people.payroll.read`. Not built yet. See [open-decisions.md](open-decisions.md), item 14.
- **Balances reveal payroll.** Issue #642 (open). See [open-decisions.md](open-decisions.md), item 1.

### People

- **Two stores.** The People state document holds config and KPI records, including pay, in one JSON document per organization (`apps/api/internal/modules/people/handler.go:56-63`). Payslips, work logs, engagement rates and advance settlements are tables. `AGENTS.md` now describes both (D11, resolved 2026-12-07).
- **Payslip finance entry truncates Rial.** The finance entry written for a payslip truncates work-log amounts in Rial. Open, in progress (#1148).

### Sales

- **Delino figures are not set.** Commission and settlement delay for Delino are not set (2026-12-01, item 6). Until the owner gives them, no commission is deducted. The values are entered in the sales channel settings (2026-12-02, item 2), which take `commission_basis_points` and `settlement_delay_days` (`apps/api/internal/modules/sales/handler.go:153-154`). No issue found.

### Module switches

- **`discrepancies`, `structure`, `parties`, `identity` and `ledger` routes are not behind their own module switch.** `RequireModule` is called only for inventory, finance, people, sales, assets and imports (`apps/api/internal/httpapi/routes.go`, lines 398, 411, 587, 799, 858, 885, 1182). The ledger periods routes share the finance prefix (line 440).
- **Write gate.** `RequireWritableSubscription` (the suspended and expired write gate) is applied to the same route groups (`routes.go:399, 412, 588, 800, 859, 886, 1183`). So `parties`, `discrepancies` and `structure`/sites routes also skip it. That is intended (owner, 2026-12-07): a suspended or expired tenant may still edit parties, discrepancies and sites. See [open-decisions.md](open-decisions.md), item 16.

## Part 2. Code and document disagreements

The code wins in each case. The action column says what to fix.

| # | Document says | Code does | Action |
| --- | --- | --- | --- |
| D1 | Falak `AGENTS.md` role table lists finance, inventory and identity rights only. It does not mention the sales, assets, people or discrepancy rights. | The matrix in [permissions-visibility.md](permissions-visibility.md) gives those rights. For example, cashiers hold `sales.day_close.read`, `write` and `finalize`, and accountants hold `sales.day_close.read` (2026-12-02, M2 item 2). | Resolved 2026-12-07: the `AGENTS.md` role table now follows the matrix (#1151). |
| D2 | Owner, 2026-12-01 item 2: accountants and cashiers see party names, types and roles, never contact or payment details. | Closed 2026-12-07 (#1106). Both templates hold `parties.names.read`, and `GET /api/v1/parties/lookup` returns `{id, name, type, roles, status}` only. The web pickers still use the old route `GET /api/v1/parties`, which needs `parties.read` (`apps/web/src/features/finance/api/parties.ts:50, 79`). | None for the API. Switch the web pickers to the lookup in the screen's own slice. |
| D3 | Owner, 2026-11-24 Q8 (#416): payroll periods are Jalali months. | Built in PR #855: `YYYY-MM` is a Jalali month (`payslips.go:59`, `platform/jalali`). | Resolved 2026-12-07 (#416 closed). The dev database reset is an ops step, not a document gap. |
| D4 | `docs/design/ledger-posting-table.md`, section 7 Q3: the code refuses other income in the other direction (E8), and the owner is asked to confirm. | The ledger refuses it (`ledger/chart.go:143`, `OtherAllowed` false). The category rules allow it: `NormalDirection` gives other income an "out" opposite direction (`expenses/categories.go`). | Decided 2026-12-08: refuse it (open decision 7). Make the category rules agree with the ledger. |
| D5 | ADR-089: `developer` is Manova-only, never offered in the tenant editor. It lists seven default templates (`docs/decisions/089-iam.md`, around line 45). | Closed 2026-12-07 (#1103). ADR-089 now records eight seeded system roles, with `developer` Manova-only. `SyncSystemRoles` seeds it into every organization (`apps/api/internal/modules/identity/role_sync.go:16-40`). The tenant IAM API refuses it and `GET /api/v1/iam/roles` omits it. | None. Open decision 10 is closed. |
| D6 | Owner, 2026-11-28: the cashier limit is configurable. | Resolved 2026-12-07 (#1102): the organization default per role is set by `PUT /api/v1/iam/amount-limits/{role}`, and assignments inherit it through `max_amount_source: org_default`. The web UI for this is not built. A follow-up issue is not filed yet. | Done for the API. Build the web UI, or record it as deferred. |
| D7 | Owner, 2026-11-28: the cut-off is optional per site. | Resolved 2026-12-07: per-site cut-off built (migration `00070`; `sales/handler_day_close.go:578-583`). Organization default 04:00 (`businessday.go:16-18`). | None. Open decision 13 is closed. |
| D8 | Imports design: a reviewer "accepts a line as a draft" (`imports/doc.go`). | The review sets a state only (`store_postgres.go:175`). | Build the draft step, or reword the design. Tracked in #461. |
| D9 | ADR-088, ADR-079 and ADR-084 `enforced_by` name `apps/api/internal/modules/finance/` test files (marked "planned"). | No `finance` package exists. The money code is in `expenses` and `ledger`. | Correct the test paths in the ADRs. |
| D10 | Falak `AGENTS.md`: expense drafts use `localStorage`. The same file says expenses are never persisted in the browser. | Resolved 2026-12-07. `AGENTS.md` says drafts are server-side (`/api/v1/expenses/drafts`, `apps/api/internal/modules/expenses/handler.go:194-196`). The draft code has no `localStorage` use (`apps/web/src/lib/expense-draft.test.ts:78-83` asserts it). | None. Decision closed. |
| D11 | Falak `AGENTS.md`: People is one versioned document. | Resolved 2026-12-07 (#1151). `AGENTS.md` now describes the payroll tables as well (see Part 1). | None. |
| D12 | Discrepancy flow spec and M2 layout (`docs/flows/discrepancies/inbox-and-detail.md`, `docs/ui/m2-layouts/`): a note is needed only for "written off" and "dismissed". | Resolved 2026-12-07. The code requires a note for `explained` on `quantity_short`, `quantity_over` and `price_variance` (owner decision of 2026-12-05, issues #666, #667, #668). The flow spec (`inbox-and-detail.md:56`) and the M2 layout (`m2-layouts/discrepancies-inbox-and-detail.md:33`) now state that rule. | None. |
| D13 | Owner, 2026-12-02 item 4: `sales` is a top-level `/sales` module. | No `/sales` web route. | Build the web module, or record it as deferred. Tracked in #572. |

Count of disagreements: 13. Closed: D1, D2 (API part), D3, D5, D6 (API part), D7, D10, D11 and D12. Open: D4, D8, D9 and D13. The web work for D2 and D6 is still open (see those rows).

## Part 3. Resolved on 2026-12-07

Closed since the 2026-12-05 refresh and not listed above. Each row links its issue and PR.

| Item | Resolved by |
| --- | --- |
| `allowed_actions` failed open when no permission checker was present | #1100 (PR #1141). It now fails closed. |
| Tenant domain registration failures were only logged | #1104 (PR #1146). Failures are surfaced and can be retried. |
| Fractional Toman wages were skipped at payslip generation | #1105 (PR #1147). |
| Migration number gaps were not documented | #1107 (PR #1150). |
| Ledger re-post hook listed as not wired in production | Not a gap. `WithLedgerReposter` is wired in the main process (`apps/api/internal/app/run.go:335`). M8 review, #460. |
