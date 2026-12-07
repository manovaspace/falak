# Known gaps

Status date: 2026-12-05. Code at `origin/main` `20f2f067`. Issue states read with `gh` on 2026-12-05.

This file lists what is missing, partly built, or inconsistent between the code and the documents. Where the code and a document disagree, the code is the behaviour. The document needs a fix, or the owner needs to decide (see [open-decisions.md](open-decisions.md)).

Each gap has a short status and the evidence. "Not found" means the search of the code reviewed found nothing. It does not prove the thing is absent everywhere.

## Part 1. Missing or partly built

### Web pages

The web app has pages for finance (expenses, payments, accounts, categories, current accounts, providers), inventory, people (payroll, staff, KPI), organization (members, roles, parties, audit, plan, brand), `/me`, sign-in, and a few error and privacy pages. Source: `apps/web/src/app/`.

It has no pages for:

| Area | Module | API status |
| --- | --- | --- |
| Sales day close and channels | `sales` | Built (`apps/api/internal/modules/sales/handler.go`). |
| Tips and tip payouts | `sales` | Built (`tip_payout_handler.go`). |
| Payslips | `people` | Built (`apps/api/internal/modules/people/payslip_handler.go`). |
| Cheques and cheque books | `expenses` | Built (`apps/api/internal/modules/expenses/handler.go`, cheque routes). |
| Assets | `assets` | Built. |
| Discrepancies | core | Built (`apps/api/internal/modules/discrepancies/handler.go`). |
| Imports | `imports` | Built, but no source adapter (see below). |
| Reports | `finance` | Built (`apps/api/internal/modules/reports/handler.go`). |

The 2026-12-02 owner answer says `sales` is a separate `/sales` top-level module (`docs/ui/decisions.md`, item 4). There is no `/sales` route in the web app.

### Imports

- **No source adapter.** The module says so (`apps/api/internal/modules/imports/doc.go`). Batches can only be created through the API by a person with `imports.review`.
- **Accepting a line does not create a draft.** A review with `accept_as_draft` sets the state `accepted_as_draft` and nothing else (`apps/api/internal/modules/imports/store_postgres.go:175` onward). The design says a reviewer "accepts a line as a draft" (`doc.go`).

### Assets

- **Depreciation is stored, not calculated.** A class may be `none` or `straight_line` (`apps/api/internal/modules/assets/handler.go:200-203`). No code computes a depreciation amount. Not found in the code reviewed.

### Ledger and reports

- **Report source switch has a reader and no writer.** `ledger.report_settings.report_source` is read (`apps/api/internal/sqlcgen/report_source.sql.go:18`). No Go code writes it. Every tenant reads reports from entries. Issue #836 covers balance views and parity.
- **The journal re-post hook is not wired in production code.** `WithLedgerReposter` sets the hook (`apps/api/internal/modules/expenses/store_postgres.go:115-117`). No non-test caller was found. The hook is called from the day close and cheque write paths (`day_close.go:450, 560, 709, 830`; `store_cheques.go:1222`). When it is nil, `repostTx` does nothing (`store_postgres.go:279-284`). The expense write paths write the journal directly (`resyncLedgerEntryTx`, `postLedgerPaymentTx`). Whether day-close and cheque events reach the journal is not confirmed.
- **Journal skips by design.** A payment linked to a cheque, a payment with no counterparty, and a payment with no money account are not posted (`apps/api/internal/modules/expenses/ledger_post.go`, about lines 214-225). The skip reasons cite ledger questions Q2 and Q4 (see [open-decisions.md](open-decisions.md)).
- **Bill payable journal after a short receive.** Built in PR #854 (#693). The bill journal posts the payable and re-posts when the shortfall moves. Residual: bills journaled before migration `00106` with a shortfall keep the total until repaired (D19 in `docs/design/ledger-posting-table.md`).
- **Balance views and parity.** The Fryto parity test passes with zero tolerance (#836, PR #854). Issue #836 stays open: the report-source flag has no writer, and unpaid non-bill entries, split non-bill payments, cheque-linked payments and drafts are not journaled yet (D18).

### Money and permissions

- **Payroll periods are Jalali.** Built in PR #855 (#416). A period key `YYYY-MM` is a Jalali month; a work day belongs to the Jalali month of its Tehran date (`apps/api/internal/platform/jalali`). Existing payroll rows are dev data and need the dev database reset.
- **Cashier limit has no setter found.** The default is set (`apps/api/internal/modules/identity/store.go:14`). The owner answered "configurable" on 2026-11-28. No code that changes it was found.
- **Day cut-off has one value.** The default is 04:00 (`apps/api/internal/platform/businessday/businessday.go:16-18`). The owner answered "optional per site" on 2026-11-28. Not built.
- **Day-close finalize confirmation.** The owner answered that finalizing with a difference shows a confirmation (2026-12-02, item 3). The note is enforced in the API (`day_close_postgres.go:566-570`). The confirmation is a web matter, and there is no web page.
- **Tip box discrepancy.** The owner answered that a non-zero tip-box difference opens a discrepancy (2026-12-02, item 7). The code has a hook that opens cash over-short discrepancies (`apps/api/internal/httpapi/routes.go:88`). Whether that hook covers the tip box was not confirmed.
- **Party names for accountants and cashiers.** The owner answered that they pick a party by name and see its name, type and roles (2026-12-01, item 2; issue #491). Resolved 2026-12-07 (#1106): both templates hold `parties.names.read`, and `GET /api/v1/parties/lookup` returns names only. The web pickers still call the old route (see D2).
- **Payroll rows in unnarrowed lists.** They are shown masked, and hidden only in narrowed lists (`payroll_scope.go:142-156`). Owner answer not recorded. See [open-decisions.md](open-decisions.md), item 14.
- **Balances reveal payroll.** Issue #642. See [open-decisions.md](open-decisions.md), item 1.

### People

- **Two stores.** The People state document holds pay in one JSON document per organization (`apps/api/internal/modules/people/handler.go:56-63`). Payslips and advances are tables. The `AGENTS.md` describes only the document. Both are live.
- **No payslip page.** See "Web pages" above.

### Sales

- **Delino figures are not set.** Commission and settlement delay for Delino are not set (2026-12-01, item 6). Until the owner gives them, no commission is deducted. The values are entered in the sales channel settings (2026-12-02, item 2).

### Module switches

- **`discrepancies`, `structure`, `parties`, `identity` and `ledger` routes are not behind their own module switch.** `RequireModule` is called only for inventory, finance, people, sales, assets and imports (`apps/api/internal/httpapi/routes.go`, lines 393, 406, 582, 787, 846, 873, 1170). The ledger periods routes share the finance prefix (line 435).

## Part 2. Code and document disagreements

The code wins in each case. The action column says what to fix.

| # | Document says | Code does | Action |
| --- | --- | --- | --- |
| D1 | Falak `AGENTS.md` role table lists finance, inventory and identity rights only. It does not mention the sales, assets, people or discrepancy rights. | The matrix in [permissions-visibility.md](permissions-visibility.md) gives those rights. For example, cashiers hold `sales.day_close.read`, `write` and `finalize`, and accountants hold `sales.day_close.read` (2026-12-02, M2 item 2). | Update the `AGENTS.md` table from the matrix. |
| D2 | Owner, 2026-12-01 item 2: accountants and cashiers see party names, types and roles, never contact or payment details. | Closed 2026-12-07 (#1106). Both templates hold `parties.names.read`, and `GET /api/v1/parties/lookup` returns `{id, name, type, roles, status}` only. The web pickers still use the old route `GET /api/v1/parties`, which needs `parties.read`. | None for the API. Switch the web pickers to the lookup in the screen's own slice. |
| D3 | Owner, 2026-11-24 Q8 (#416): payroll periods are Jalali months. | Built in PR #855: `YYYY-MM` is a Jalali month (`payslips.go:59`, `platform/jalali`). | Reset the dev database once; no data migration. |
| D4 | `docs/design/ledger-posting-table.md`, section 7 Q3: the code refuses other income in the other direction (E8), and the owner is asked to confirm. | The ledger refuses it (`ledger/chart.go`, `OtherAllowed` false). The category rules allow it: `NormalDirection` gives other income an "out" opposite direction (`expenses/categories.go`). | Make the two agree (open decision 7). |
| D5 | ADR-089: `developer` is Manova-only, never offered in the tenant editor. It lists seven default templates (`docs/decisions/089-iam.md`, around line 45). | Closed 2026-12-07 (#1103). ADR-089 now records eight seeded system roles, with `developer` Manova-only. `SyncSystemRoles` seeds it into every organization (`apps/api/internal/modules/identity/role_sync.go:16-40`). The tenant IAM API refuses it and `GET /api/v1/iam/roles` omits it. | None. Open decision 10 is closed. |
| D6 | Owner, 2026-11-28: the cashier limit is configurable. | Resolved 2026-12-07 (#1102): the organization default per role is set by `PUT /api/v1/iam/amount-limits/{role}`, and assignments inherit it through `max_amount_source: org_default`. The web UI for this is not built. A follow-up issue is not filed yet. | Done for the API. Build the web UI, or record it as deferred. |
| D7 | Owner, 2026-11-28: the cut-off is optional per site. | One default (`businessday.go:16-18`). | Build per-site cut-off, or record it as deferred. |
| D8 | Imports design: a reviewer "accepts a line as a draft" (`imports/doc.go`). | The review sets a state only (`store_postgres.go:175`). | Build the draft step, or reword the design. |
| D9 | ADR-088 and ADR-079 `enforced_by` name `apps/api/internal/modules/finance/` test files (marked "planned"). | No `finance` package exists. The money code is in `expenses` and `ledger`. | Correct the test paths in the ADRs. |
| D10 | Falak `AGENTS.md`: expense drafts use `localStorage`. The same file says expenses are never persisted in the browser. | Not checked in the web code. | Fix the `AGENTS.md`. Decide where drafts live. |
| D11 | Falak `AGENTS.md`: People is one versioned document. | Payslips and advances are tables as well (see Part 1). | Add the payroll tables to `AGENTS.md`. |
| D12 | Discrepancy flow spec and M2 layout (`docs/flows/discrepancies/inbox-and-detail.md`, `docs/ui/m2-layouts/`): a note is needed only for "written off" and "dismissed". | The code requires a note for `explained` on `quantity_short`, `quantity_over` and `price_variance` (owner decision of 2026-12-05, issues #666, #667, #668). | Align the flow spec and layout with the code rule, as the owner decided. |
| D13 | Owner, 2026-12-02 item 4: `sales` is a top-level `/sales` module. | No `/sales` web route. | Build the web module, or record it as deferred. |

Count of disagreements: 13, of which D6 is resolved. The first ten are the ones most likely to mislead a reader of this set.
