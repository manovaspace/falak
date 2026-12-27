---
title: Falak UI and product decisions
description: Dated, append-only log of owner decisions.
---

# Falak UI and product decisions

Append-only: never edit an old entry. To change one, add a new entry that names the old date and says what it supersedes.
Newest entry at the bottom. Every entry has Decision, Why, Where applied and Source.
Agents add an entry the same day the owner decides something; the open questions section below is the only part that is maintained.

### 2026-10-28 · Search always visible on every list, picker and dropdown
- **Decision:** Search is always visible on every list, picker and dropdown. There is no count threshold.
- **Why:** Owner rule from the Fryto Ops era, carried into Falak. Short lists still need search.
- **Where applied:** `apps/web/src/components/ListToolbar.tsx` (search always rendered); `components/page/ListPage.tsx`.
- **Source:** owner, Fryto Ops era, carried into Falak.

### 2026-10-28 · Empty states and operation notices: playful Persian, Mazandarani on fa
- **Decision:** Empty states are playful and warm; they say what this is and give the next step. The empty location line is Mazandarani «هیچی ونه دله دنیه». On `fa` pages, error and success notices of operation flows use playful Mazandarani lines, for example «کارش جور ونشد. یه دفه دیگه امتحان کنین.» (generic failure) and «کالاها رسیدن و سر جاشون نشستن!» (receive success). Other empty states use playful standard Persian. English stays plain.
- **Why:** Owner voice for the product. Empty states must tell the user the next step.
- **Where applied:** `apps/web/src/lib/i18n.tsx` (`noStockInLocation`, `actionFailedFallback`, `receiveSuccess`, `noItemsYet`); `features/inventory/EmptyStates.tsx`; `features/finance/transactions/TransactionListEmpty.tsx`.
- **Source:** owner, Fryto Ops era, carried into Falak.

### 2026-11-09 · Workspace of modules chosen from three options
- **Decision:** The Falak structure is "Workspace of modules": the first screen lists the modules, one card per module.
- **Why:** The owner chose it from three clickable options. The business state and the next action sit on one screen.
- **Where applied:** `/` launcher (`apps/web/src/shell/ModuleLauncher.tsx`, `shell/ModuleGrid.tsx`). Not built yet: the module cards with live figures and states (on, off, not in plan, limit reached), the 248 px rail and the phone dock from the spec. The launcher shows enabled modules only.
- **Source:** owner; manovaspace/falak#208; spec `docs/archive/web-redesign.md`.

### 2026-11-09 · Shift staff and managers or owners are served equally
- **Decision:** Shift staff and managers or owners are both primary users. Neither is served at the other's expense.
- **Why:** Stated audience for every screen.
- **Where applied:** Product truth in `PRODUCT.md`. No separate code rule; apply in layout and density.
- **Source:** owner; `PRODUCT.md`.

### 2026-11-09 · Verify every UI change at 390, 768 and 1440 px
- **Decision:** Every UI change is designed and verified at 390 px and 768 px before 1440 px, in light theme, RTL and LTR.
- **Why:** Mobile and tablet are the primary target as one group; desktop is second.
- **Where applied:** `docs/ui/rules.md` section 9 (formerly `docs/PRODUCT-CONSTRAINTS.md`).
- **Source:** owner directive.

### 2026-11-09 · Owners turn modules on and off within the plan; outside it, request an upgrade
- **Decision:** Holders of `settings.modules.manage` (owner, developer) turn a module on or off within the plan; turning it off keeps its data. A module outside the plan offers "request upgrade", which staff resolve in the console. Plans are data (modules and limits).
- **Why:** The owner delegated the choice ("choose the solid best"); the agent chose owner toggles plus upgrade requests, recorded in ADR-061.
- **Where applied:** API only (`GET /api/v1/modules`, `POST /api/v1/modules/{key}/enable|disable|requests`; manovaspace/falak#213) and the staff console. Not built in the web app: no module list, toggle or upgrade request on `/` or `/org/plan` (open question 12).
- **Source:** owner delegated ("choose the solid best"); choice made by the agent; `docs/decisions/061-falak-platform-administration.md`.

### 2026-11-15 · Kit first for UI gaps
- **Decision:** A UI gap is fixed in `@manovaspace/ui` first, released, then adopted in the product. No product-local copy of something general.
- **Why:** Owner's words: "always for these kinds of problems first update the manova [ui toolkit]".
- **Where applied:** `@manovaspace/ui` 1.5.0 for KIT-1 (`Row`) and KIT-2 (`EntityBrowser` gutter), per `plans/README.md`. Not built yet: kit `DateTimePicker` and `Combobox` with Jalali (WEB-7).
- **Source:** owner.

### 2026-11-15 · Answers to the audit (plans/README.md "Decided on 2026-11-15")
- **Decision:**
  - Suspended or expired subscription: writes refused with 403, reads kept, read-only notice links to the plan page (#255).
  - Page and search everywhere, no preload (WEB-1, done #297).
  - Every refusal carries a stable error code; copy is chosen by code, never server text (#255, #260, #263).
  - Payroll: inactive employees are paid nothing; negative net pay is kept and flagged.
  - Payroll periods stored as Jalali: owner answer, NOT built. The payroll month is still Gregorian.
  - Member record shows phone and email: owner answer, NOT built. Needs a storage design.
- **Why:** Audit wave answers from the owner.
- **Where applied:** `apps/web/src/shell/SubscriptionNotice.tsx`, `shared/errors.ts`; payroll in the API. Not built: Jalali payroll periods, member phone and email.
- **Source:** owner; `plans/README.md` "Decided on 2026-11-15".

### 2026-11-15 · Delegated choices: summary homes, full English, no beta, Persian in catalogs
- **Decision:**
  - Module homes become summary pages (kit `Stat`, attention list, section rows). Not built yet.
  - English is a full translation with the same keys, with no "beta" label.
  - Hard-coded Persian outside the catalogs is a bug; a test refuses new occurrences.
- **Why:** Owner delegated these choices with "choose the best options for long-term SaaS". The choice was made by the agent.
- **Where applied:** `apps/web/src/lib/i18n.tsx` (applied in #256); `lib/no-hardcoded-persian.test.ts`; `components/shell-landmarks.test.ts`. Not built: summary module homes.
- **Source:** owner delegated ("choose the best options for long-term SaaS"); choice made by the agent.

### 2026-11-15 · Expenses list and detail review
- **Decision:**
  - L1: scroll-to-load, with "load more" as fallback. Page and size leave the URL.
  - L2 (filter pill row): superseded on 2026-11-16.
  - L3: the shell header shows the page title at every width; pages stop drawing their own `h1`.
  - L4: expense card has its own title line; the whole card is one press target.
  - D1: one close control, the header X.
  - D2: edits send the version they started from; a stale edit gets `409 expense_version_conflict`.
  - D3: append-only history with restore. Restore appends a revision; no redo or branch browser.
- **Why:** Owner review of `/finance/expenses` and the expense detail.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionDetailDialog.tsx`, `ExpenseHistoryView.tsx`, `ExpenseRevisionView.tsx`, `features/finance/transactions/TransactionRow.tsx`; `docs/archive/2026-11-15-expense-edit-and-history.md`.
- **Source:** owner request; `docs/archive/2026-11-15-expense-edit-and-history.md` (Decisions table).

### 2026-11-15 · Timestamps print in Asia/Tehran
- **Decision:** Movement, inventory and audit timestamps print in `Asia/Tehran`, not in the viewer's time zone.
- **Why:** Owner decision for the business zone. The PR author's call, accepted in the audit wave.
- **Where applied:** `apps/web/src/shared/format-date.ts` (`BUSINESS_TIME_ZONE`); PRs #252, #253.
- **Source:** owner; manovaspace/falak#252, manovaspace/falak#253.

### 2026-11-15 · Adjust wizard colours: surplus is primary, shortage is destructive
- **Decision:** In the adjust wizard, a surplus uses the tenant primary colour; a shortage uses destructive. Stock badges and confirm dialogs use tenant semantic colours, never palette colours.
- **Why:** Owner decision; a tenant palette never reaches Tailwind palette colours.
- **Where applied:** `apps/web/src/features/inventory/wizards/AdjustWizard.tsx`; `components/no-raw-palette.test.ts`.
- **Source:** owner; manovaspace/falak#253.

### 2026-11-15 · A filter chip removes its whole filter
- **Decision:** A filter chip removes its whole filter when clicked. The active period is always a removable chip.
- **Why:** Owner feedback on the period filter; the chip is the thing the user sees.
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; `apps/web/src/features/inventory/ActivityFilters.tsx`; manovaspace/falak#252.
- **Source:** owner; manovaspace/falak#252.


### 2026-11-16 · List pages: add button, sticky search, filter sheet, count in placeholder
- **Decision:** FAB below `lg`, labelled header button from `lg`. Search is sticky. The filter icon opens a sheet; only active filters show as removable chips in one scrolling row. `FilterPillBar` is rejected for new pages. No count line; the count lives in the search placeholder and follows the filtered total. Inventory, Catalog and Audit still use pills (open question 1).
- **Why:** Owner's list rules. Pill rows crowded the phone; the sheet keeps the search and the chips visible.
- **Where applied:** `apps/web/src/components/page/ListPage.tsx`, `components/ListToolbar.tsx`, `components/Sheet.tsx`; manovaspace/falak#292, manovaspace/falak#296. Receipts (now expenses) moved from the pill row back to the sheet in #292.
- **Source:** owner; manovaspace/falak#292, manovaspace/falak#296.

### 2026-11-20 · Expense detail, edit and history: one sheet; shared picker; footer order
- **Decision:** Expense detail, edit, history and revision are one full sheet with in-sheet navigation; closing resets to detail. Payer, receiver and category pickers share one bottom-sheet picker, not a page. Cancel is secondary, one primary action (destructive for void). Expense and payment dates use the wheel picker.
- **Why:** Stacked sheets lost scroll and focus.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionDetailDialog.tsx`; `components/wizards/EntityPicker.tsx`; `features/finance/transactions/PaymentSheet.tsx`, `VoidPaymentSheet.tsx`; manovaspace/falak#317.
- **Source:** owner; manovaspace/falak#317.

### 2026-11-20 · Dates use the wheel picker
- **Decision:** Expense, payment and due dates use the kit `WheelDatePicker`. Clearable dates use `OptionalWheelDatePicker`. The experimental `DatePicker` is no longer used in the app.
- **Why:** PR #329 reversed the due-date choice made in #317, so every expense date uses one picker.
- **Where applied:** `apps/web/src/components/OptionalWheelDatePicker.tsx`; manovaspace/falak#317, manovaspace/falak#329.
- **Source:** owner; manovaspace/falak#317, manovaspace/falak#329.

### 2026-11-20 · Shared shell for list pages, sheet footers, wizard titles and brand shades
- **Decision:** Every list page uses `ListPage` and `PageAddButton`. Sheet footers put secondary first, primary last. A wizard title equals its launching button; stock-in is «ورود کالا». `--brand-soft` and `--brand-dark` derive from `--primary`, not from the tenant accent.
- **Why:** One shell for every list and sheet; brand stays limited to its four jobs.
- **Where applied:** `apps/web/src/components/page/ListPage.tsx`; `components/Sheet.tsx`; `apps/web/src/app/globals.css` (`--brand-soft`, `--brand-dark`); manovaspace/falak#321.
- **Source:** owner; manovaspace/falak#321.

### 2026-11-20 · Update notice is a modal dialog
- **Decision:** The app update notice is a modal `AlertDialog`, not an inline alert and not an overlay on the bottom bar.
- **Why:** Final state after three attempts (#320, #321, #326).
- **Where applied:** `apps/web/src/shell/AppShell.tsx`; manovaspace/falak#326.
- **Source:** owner; manovaspace/falak#320, manovaspace/falak#321, manovaspace/falak#326 (final).

### 2026-11-21 · Filter sheet is a short list of rows
- **Decision:** List filters are a short list of rows in the kit `FilterSheet`. Each row shows its value and opens a sub-page or picker. The footer has reset and «مشاهده N مورد».
- **Why:** Approved plan for the filter sheet redesign; matches the filter pattern of large catalog apps.
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; plan `docs/archive/2026-11-21-filter-sheet-redesign-plan.md`; manovaspace/falak#334.
- **Source:** owner (plan approved); manovaspace/falak#334.

### 2026-11-21 · Count back in the search placeholder
- **Decision:** The count returns to the search placeholder, following the filtered total. The count under the header is removed. A divider sits under the sticky search.
- **Why:** Supersedes the header count of #336; the placeholder keeps the title area clear.
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; manovaspace/falak#338.
- **Source:** owner; manovaspace/falak#338.

### 2026-11-21 · Owner feedback on expense list and sheet
- **Decision:**
  - The sticky search sits 16 px under the header at rest and when pinned.
  - The filter button is outlined, like the sort button.
  - Skeletons stay at least 0.4 s and never flash.
  - The version-history skeleton is neutral, not the red brand accent.
  - The edit pen shows from the first frame of the expense sheet.
- **Why:** Owner feedback on #336 and the expense sheet.
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; `components/loading/min-skeleton.ts`; `features/finance/transactions/TransactionDetailDialog.tsx`; manovaspace/falak#347.
- **Source:** owner; manovaspace/falak#347.

### 2026-11-22 · Sign-in is a plain form; Google sign-in shown
- **Decision:** Sign-in is a plain mobile-and-password form. The Google button is shown on the login and invitation pages; an email invitation is accepted with Google only when the address matches.
- **Why:** Owner decision for the sign-in step until OAuth lands; Google is wired now.
- **Where applied:** `apps/web/src/components/LoginPage.tsx`; `features/me/SignInMethods.tsx`; manovaspace/falak#352, manovaspace/falak#370.
- **Source:** owner; manovaspace/falak#352, manovaspace/falak#370.

### 2026-11-22 · Invitations are the gate; an invited member needs a Falak role
- **Decision:** Invitations and seats follow the accounts plan. An invited member needs a Falak role the inviter can assign, never owner, admin or developer.
- **Why:** Invitations and seats follow the accounts plan decided on 2026-11-22.
- **Where applied:** `apps/web/src/features/org/members/MembersPage.tsx`; manovaspace/falak#371.
- **Source:** owner; manovaspace/falak#371; `docs/accounts-and-access.md`.

### 2026-11-23 · Demo-only quick sign-in buttons come back
- **Decision:** Demo-only quick sign-in buttons are back on the demo login page, one per role, server-side. They never appear in production.
- **Why:** Owner reversed the removal in #352 for the demo; the shared password no longer sits in browser code.
- **Where applied:** `apps/web/src/components/LoginPage.tsx`; manovaspace/falak#392.
- **Source:** owner; manovaspace/falak#392.

### 2026-11-24 · Answers to the 13 open questions
- **Decision:**
  - Q1: Items, locations, catalog and audit lists move from the pill row to the filter sheet with active chips. One list pattern, no exceptions (manovaspace/falak#411).
  - Q2: The history item filter opens the shared picker sheet; `/inventory/history/items` stops being a page (manovaspace/falak#412).
  - Q3: Module homes keep the tile grid and get one "needs attention" strip under the tiles (unpaid expenses, items below stock, pending invitations). This supersedes the 2026-11-15 summary-page choice for now. Workspace cards with live figures wait for a figures endpoint per module (manovaspace/falak#413).
  - Q4: Keep today's shell (header and module bar on desktop, pinned sections on phone). The 248 px rail and phone dock from the 2026-11-09 spec are dropped.
  - Q5: Confirm dialogs put cancel first and the action last, like sheet footers (manovaspace/falak#414).
  - Q6: The two role systems stay separate. The organization tier is renamed (for example «سطح دسترسی سازمان») and shown apart from product roles. A merge is revisited only if the confusion survives the rename (manovaspace/falak#415).
  - Q7: Finance keeps its home tile grid; it has four sections. It gets the needs-attention strip from Q3.
  - Q8: Payroll periods move to Jalali months; the domain design is scheduled now (manovaspace/falak#416).
  - Q9: A member shows as the first of name, phone and email, never an id (manovaspace/falak#417).
  - Q10: No undo. Stock and money mistakes are fixed by a new record that leaves a trace; success steps may link to the right correction flow.
  - Q11: Review U14 (nested interactive controls in expense rows) is fixed now (manovaspace/falak#418). U16 is folded into the Q3 strip.
  - Q12: The `/` launcher keeps showing enabled modules only. Owners see module states, turn modules on and off and request upgrades on `/org/plan`, with copy for `module_not_in_plan` (manovaspace/falak#419).
  - Q13: List URLs use words for fixed values (status, sort, category) and ids for user-created parties (expenses `account` and `provider`). This is an accepted exception to the "words, never ids" rule.
- **Why:** The owner accepted the agent's recommendation on each of the 13 questions.
- **Where applied:** `docs/ui/rules.md` and the flow specs in `docs/flows/` updated the same day. Code follows in the linked issues; Q4, Q7, Q10 and Q13 need no code change.
- **Source:** owner, 2026-11-24 ("Accept all").

### 2026-11-24 · Every list uses the kit ListPage through AppListPage
- **Decision:** All list pages render through the kit experimental `ListPage` (`@manovaspace/ui` 1.18.0), via the Falak wrapper `components/page/AppListPage.tsx`. Controls are framed on every list. Control order is search · filter · sort on every list (the old framed order was sort · search · filter). The old local `ListPage` and `PageAddButton` are deleted; `ListToolbar` is no longer used by list pages.
- **Why:** One list shell, owned by the kit (ADR-077, kit first). Falak keeps only its strings and shell settings. Closes the gaps in manovaspace/design-system#151 (merged as #152, released as 1.18.0).
- **Where applied:** `apps/web/src/components/page/AppListPage.tsx`; `apps/web/src/app/globals.css` (`.list-page-frame`); the list pages under `apps/web/src/app/(ops)/` and `apps/web/src/components/`; `scripts/check-ui.allow.mjs` (the `KIT_CLASH` entry for the old `page/ListPage.tsx` is removed).
- **Consequence:** Activity search and filter controls change from unframed to framed. Payroll gains an employee-name search, and its pay period moves into the filter sheet, the same as the staff page; the period was always visible before.
- **Source:** Owner brief for the Falak kit list adoption (2026-11-24), kit issue manovaspace/design-system#151.

### 2026-11-24 · Long filter option lists are searchable and paged
- **Decision:** A filter field whose options can run past one page has a search box and pages of 20 with previous and next. The expenses provider filter is the first. Its search and paging run on the provider list the page already holds, so the server contract stays an unpaged array.
- **Why:** The provider list is longer than one screen, and the owner asked for search and pages in the filter.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionsToolbar.tsx`, `transaction-provider-filter.ts`; `apps/web/src/components/PickerPagination.tsx`; `docs/flows/finance/transactions-list.md`.
- **Source:** owner request in chat, 2026-11-24.

### 2026-11-28 · Money, IAM and assets designs accepted
- **Decision:** The owner accepted every decision of the money domain model (revision 3), the IAM design and the assets module design, and answered the open questions: payments by cheque are supported; one day cut-off hour per organization (default 04:00, optional per site); purchases may be recorded without a receipt photo; reference units are USD and gold; whether a site manager may invite staff is a role permission, and every page and field is hidden, masked, read-only or editable per person by permission; the cashier amount limit defaults to 10,000,000 toman and is configurable; assets are marked with a «ثبت به‌عنوان دارایی» checkbox with no amount threshold; a second factor is optional and admins can require it. Tips paid as food and Delino settlement terms are unknown and use the documented defaults.
- **Why:** Owner review of the Persian design in the Fryto Docs Design tab.
- **Where applied:** `docs/design/2026-11-26-money-domain-model.md` (sections 0, 27, 29), `docs/design/2026-11-27-iam-design.md` (sections 7, 10, 16), `docs/design/2026-11-27-assets-module.md`; manovaspace/falak#448, manovaspace/falak#449.
- **Source:** owner in chat, 2026-11-28.

### 2026-11-30 · Rate feed source: tgju.org with fallback to last quote and staff manual quotes
- **Decision:** Platform reference rates for `USD` and `GOLD_18K_GRAM` use `tgju.org` (`https://call1.tgju.org/ajax.json`, adapter `tgju-ajax-v1`), falling back to the last stored quote when the feed is unreachable or omits a unit (marking valuations stale once older than 24 hours), plus staff-authored manual quotes via `POST /api/v1/staff/rate-quotes` to cover feed outages or unscheduled market shifts.
- **Why:** Resolves open question #3 in the money domain model so valuation snapshots work automatically across all tenants while keeping an audited manual escape hatch for staff.
- **Where applied:** `apps/api/internal/platform/rates/`, `apps/api/internal/modules/expenses/`, `apps/api/internal/modules/staff/`, `docs/design/2026-11-26-money-domain-model.md` (§16, §29); manovaspace/falak#497.
- **Source:** owner, 2026-11-30 (`manovaspace/falak#497`).

### 2026-12-01 · Owner answers on six open money questions
- **Decision:**
  1. Voiding an expense that has active payments is refused. Its payments must be voided first (manovaspace/falak#488).
  2. Accountants and cashiers pick a party by name, from a search. They see the name, the party type and the roles, and never the contact or payment details (manovaspace/falak#491).
  3. A site-scoped writer pays only from money accounts that belong to their own site. Org-wide money accounts need an org-level permission (manovaspace/falak#522).
  4. The M1 screen designs are not approved yet; approval is still pending (manovaspace/falak#489). Review copies: the flow specs in `docs/flows/finance/` and `docs/design/2026-11-26-money-domain-model.md` on main, plus the Persian design in the Fryto Docs Design tab.
  5. Tips paid as food use the "in kind" payout, recorded as a sale paid from the tip balance (money doc §29, item 1). Confirmed.
  6. Delino commission and settlement delay are not set. Until the owner gives figures, no commission is deducted, a Delino sale counts as received when it is paid, and the screen shows the values as "not set".
- **Why:** The owner chose the safest option where a choice was offered, and the most reasonable default where the owner did not know the detail.
- **Source:** owner in chat, 2026-12-01.

### 2026-12-02 · Money domain model section 29 questions confirmed
- **Decision:** On 2026-12-02 (11 Azar 1405), the owner confirmed the three open questions in section 29 of `docs/design/2026-11-26-money-domain-model.md` (superseding the provisional "until owner answers" framing from 2026-11-28 and 2026-12-01):
  1. Food tips: recorded as food at menu value, charged against the tip balance that paid it.
  2. Delino commission and settlement time: entered in the sales channel settings once known.
  3. Gold and dollar rate source: a free-market source chosen at build time, shown on every valuation, swappable.
- **Why:** Owner confirmation of the three remaining items in section 29 of the money domain model.
- **Where applied:** `docs/design/2026-11-26-money-domain-model.md` (section 29); manovaspace/falak#448.
- **Source:** owner, 2026-12-02 (11 Azar 1405).

### 2026-12-02 · M1 money screens approved
- **Decision:** The owner approved the M1 money screens on 2026-12-02 (superseding the pending status in item 4 of 2026-12-01): entries (`in`, `out`, `transfer`, attachments, valuation snapshots), payments and supplier spreading (allocations and prepayments), money accounts (closed kinds and derived balances), categories with natures (closed natures, hierarchy, core-field toggles), and parties and current accounts (party directory, payment details masking, member linking, current account balances).
- **Why:** Completes the M1 UI design gate (`manovaspace/falak#489`) so per-screen UI build slices can start under `#453`.
- **Where applied:**
  - Flow specs covered: `docs/flows/finance/home.md`, `docs/flows/finance/transactions-list.md`, `docs/flows/finance/transaction-create.md`, `docs/flows/finance/transaction-edit-and-history.md`, `docs/flows/finance/transaction-pay.md`, `docs/flows/finance/accounts-and-providers.md`, `docs/flows/finance/categories.md`, and `docs/flows/org/members-and-invite.md` (`docs/flows/finance/account-reconcile.md` remains an M2 draft under `#532`).
  - Tracking: `manovaspace/falak#489`, `manovaspace/falak#453`.
- **Source:** owner, 2026-12-02.

### 2026-12-02 · M2 owner answers
- **Decision:**
  1. Cashier can finalize a day close (permission `sales.day_close.finalize`, default on for `cashier`).
  2. Accountant can read day closes (`sales.day_close.read`; `accountant` is a role).
  3. Finalizing a day close when the difference is not 0 shows a confirmation warning and requires a note.
  4. `sales` is a separate `/sales` top-level module.
  5. Unmapped payment method or marketplace channel shows `"not mapped"`; the fix shortcut link appears only with the settings permission.
  6. Order count (`order_count`) is visible on every sales line row by default, with no toggle.
  7. A non-zero tip-box difference (`tip_box_counted_cash != tip_box_expected_cash`) opens a discrepancy.
  8. Use `sales.day_close.*` as the canonical permission key set (with `sales.day_close.finalize` per item 1).
  9. Discrepancies inbox route is `/discrepancies` (workspace level).
  10. Discrepancies inbox defaults to `status=open`, sorted oldest first.
  11. Assignee (`assignee_subject`) and due date (`due_on`) can be changed from the discrepancy detail sheet, with both changes logged in history.
  12. Accountant and supervisor hold `discrepancies.read`; resolving requires `discrepancies.resolve`.
  13. After resolving or dismissing a discrepancy, stay on the item in the detail sheet showing `"Resolved"` (or dismissed state) and a `"Next"` action.
  14. Resolution uses a fixed list (`corrected`, `explained`, `written off`, `dismissed`); a note is required for `written off` and `dismissed`.
  15. The needs-attention strip appears on `/` and module homes, above the module tiles, with one row per kind, hidden when zero.
  16. Open discrepancies render as one combined row in the needs-attention strip; the per-site split lives in the `/discrepancies` list.
  17. Accounts not reconciled after 7 days appear in the needs-attention strip; the threshold is already configurable via the `not_reconciled_days` query param (API and strip, default 7) and related presets.
  18. Include unclosed previous-day day closes in the needs-attention strip.
  19. On summary request failure, the needs-attention strip shows an inline `"couldn't load, retry"` notice while the rest of the page renders.
  20. The shell notification bell opens a unified feed combining stock alerts and assigned discrepancies, with assigned discrepancies (`/api/v1/me/notifications`) first.
  21. The notification bell is shown to all signed-in members; items inside are filtered by permission on read.
  22. Tapping a notification marks it as read and navigates to its target.
  23. Navigation and actions are gated via one `can(permission)` check and declarative config; no builder pattern.
  24. A bell unread badge over 99 shows `"99+"`.
  25. Accountant holds `finance.accounts.reconcile`.
  26. The "not reconciled for N days" filter on `/finance/accounts` offers day-threshold presets: `3`, `7`, `14`, `30`.
  27. When reconciliation difference is 0, hide the `reason` field.
  28. When reconciliation difference is not 0, show a confirmation dialog with the difference amount, and require `reason`.
  29. Reconciliation stamps the current time only (no custom past timestamp).
  30. Tip-box accounts (`is_tip_box = true`) are reconciled only through Day Close, not from `/finance/accounts`.
- **Why:** Owner answers to all 30 questions in `docs/ui/m2-owner-review.md` (#532) so the five M2 flow specs can move to implementation.
- **Where applied:** `docs/flows/sales/day-close.md`, `docs/flows/discrepancies/inbox-and-detail.md`, `docs/flows/workspace/needs-attention-strip.md`, `docs/flows/workspace/notification-bell.md`, `docs/flows/finance/account-reconcile.md`, `docs/ui/m2-owner-review.md`.
- **Source:** owner, 2026-12-02.

### 2026-12-05 · Accepting a variance as explained needs a note (supersedes item 14 of 2026-12-02)
- **Decision:** Resolving a `quantity_short`, `quantity_over` or `price_variance` discrepancy as `explained` needs a non-empty `resolution_note`. Without it the API refuses the request with `400 discrepancy_resolution_note_required`. `corrected` and `explained` on the other kinds keep the note optional. `written off` and `dismissed` still need a note. Item 14 of 2026-12-02 said a note was required only for `written off` and `dismissed`; that wording is superseded by this entry.
- **Why:** Accepting a purchase variance is a decision the owner records, so the reason must be written down. The code (`Resolve` and `IsVarianceKind`) and the API docs already enforced this; the flow spec, this log and the M2 layout drafted the older rule. Tracked in `manovaspace/falak#666`, `#667` and `#668`.
- **Where applied:** `docs/flows/discrepancies/inbox-and-detail.md`; `docs/ui/m2-layouts/discrepancies-inbox-and-detail.md`; `apps/api/internal/modules/discrepancies/types.go` (`IsVarianceKind`) and `store_postgres.go` (`Resolve`).
- **Source:** maintainer decision on 2026-12-05 for `manovaspace/falak#666`, `#667` and `#668` (keep the code rule, align docs and tests).

### 2026-12-05 · Minimal finance pages: periods and tip payouts (agent build, owner review pending)
- **Decision:** Two minimal pages ship before their flow specs exist: `/finance/periods` (close and reopen a Jalali fiscal month by year and month, no list endpoint yet) and `/finance/tips` (per-staff tip balance and a cash payout for the whole balance; the server computes the amount). Refusals show localized copy from `apiErrorMessageKey`, never raw server text, as `docs/ui/rules.md` requires.
- **Why:** The owner asked for a minimal working finance UI to react to. Layouts are not approved; they are draft.
- **Where applied:** `apps/web/src/app/(ops)/finance/periods`, `.../tips`, `apps/web/src/features/finance/FinancePeriodsPage.tsx`, `FinanceTipsPage.tsx`.
- **Source:** owner request, 2026-12-05. Open for the owner: a periods list page, an amount input for person payouts, and the staff-level owed and paid columns.

### 2026-12-08 · M2 layouts approved
- **Decision:** The owner approved all five M2 layouts: day close, discrepancies inbox and detail, the needs-attention strip, the notification bell, and reconcile a money account. The 30 answers of 2026-12-02 stand. They are not repeated here; see the entry "2026-12-02 · M2 owner answers".
- **Why:** Owner approval of the M2 flow designs (#532). The owner said to approve all five.
- **Where applied:** Flow specs `docs/flows/sales/day-close.md`, `docs/flows/discrepancies/inbox-and-detail.md`, `docs/flows/workspace/needs-attention-strip.md`, `docs/flows/workspace/notification-bell.md` and `docs/flows/finance/account-reconcile.md` (status approved). Layouts in `docs/ui/m2-layouts/` (status approved). Review: `docs/ui/m2-owner-review.md`.
- **Source:** owner, 2026-12-08.

### 2026-12-08 · M3 answers and layouts approved
- **Decision:** The owner answered questions 1 to 12 in `docs/ui/m3-owner-review.md` one by one. Each answer is the recommended default in that table:
  1. Default period on first open for the P&L: the current Jalali month (`Asia/Tehran`).
  2. Reports: one `/finance/reports` route with `Tabs`.
  3. Unit switch: do not offer `IRR` (ریال). Keep Toman as the local unit.
  4. Cash: Toman or native currency in v1.
  5. Cash: show all non-zero accounts. Hide zero-balance inactive accounts.
  6. Totals: default `group_by` on first open is `site`.
  7. Access review: own nav section `/org/access-review` under Org.
  8. Access review: default mode on open is By permission.
  9. Offboarding: when `total_open == 0`, skip straight to `ConfirmDialog`.
  10. Offboarding: "Select all" is unchecked by default.
  11. Request access: the incoming queue is a section on `/org/members`; the notification bell links to it. There is no separate `/org/access-requests` page. This replaces Part B of the M3 refusal layout, which named that route.
  12. Request access: offer «درخواست دسترسی» for `forbidden` and `scope` only in v1.

  The owner approved all six M3 layouts.
- **API gaps closed:** #1123 added `POST /api/v1/iam/access-requests/{id}/resolve` (PR #1157). #1124 lets `reports.read` read the reference units; the cash report stays Toman or native currency (PR #1158), which matches answer 4.
- **Why:** Owner review of the M3 reports, access review, offboarding and refusal screens (#541).
- **Where applied:** Flow specs `docs/flows/finance/reports-profit-and-loss.md`, `docs/flows/finance/reports-cash.md`, `docs/flows/finance/reports-totals.md`, `docs/flows/org/access-review.md`, `docs/flows/org/offboarding.md` and `docs/flows/workspace/refusal-and-request-access.md` (status approved). Layouts in `docs/ui/m3-layouts/` (status approved). Review: `docs/ui/m3-owner-review.md`.
- **Source:** owner, 2026-12-08.

### 2026-12-08 · M4 layouts approved and defaults taken
- **Decision:** The owner accepted the recommended default for questions 1 to 15 in `docs/ui/m4-owner-review.md`. The owner approved all five M4 layouts. The answers:
  1. Register: default direction tab is Issued.
  2. Register: default status filter is All statuses.
  3. Register: do not offer «ثبت پرداخت همین چک» in the create-received sheet. Use two steps.
  4. Register: do not create issued cheques outside a book from this page in v1.
  5. Books: book managers may cancel a book.
  6. Transitions: transfer and the supplier payment are two steps until the API gap is decided.
  7. Transitions: bounce certificate is optional when a bank reason is given, as the design says.
  8. Transitions: bank fee uses the default category with a read-only name.
  9. Transitions: do not show the owner reverse-bounce action to the Developer role. The API allows only the owner role.
  10. Guarantees: enforce changes status only in v1. The copy says no payment.
  11. Guarantees: a new guarantee has no default direction. Ask the user.
  12. Guarantees: reason labels are rent deposit, employment and contract, as the design gives them.
  13. Calendar: default range is 30 days.
  14. Calendar: keep the "delivered, not registered in Sayad" reminder with the design wording. The row stays hidden when zero.
  15. Calendar: the reminder strip shows for every role with `finance.cheques.read`, scoped to their sites.

  The owner accepted the recommended fixes for the three API gaps named in the review:
  - Add an optional `cheque_id` to the expense payment request.
  - Add `allowed_actions` to cheques and guarantees.
  - Make the owner-only reverse bounce an `allowed_actions` entry.
- **Not decided:** The other M4 API gaps in the flow specs: transfer records no supplier payment, attachment kinds do not cover the front and back photos or the Sayad screenshot, no sort, free-text search or multi-status filter on `GET /api/v1/cheques`, and enforce moves no money. The review gives no fix for them.
- **Why:** Owner review of the M4 cheque screens (#608, ADR-086).
- **Where applied:** Flow specs `docs/flows/finance/cheques-register.md`, `docs/flows/finance/cheque-books.md`, `docs/flows/finance/cheque-payments-and-transitions.md`, `docs/flows/finance/guarantees.md` and `docs/flows/finance/cheque-calendar-and-reminders.md` (status approved). Layouts in `docs/ui/m4-layouts/` (status approved). Review: `docs/ui/m4-owner-review.md`.
- **Source:** owner, 2026-12-08.

### 2026-12-08 · M6 layouts approved and defaults taken
- **Decision:** The owner accepted the recommended default for questions 1 to 22 in `docs/ui/m6-owner-review.md`. The owner approved all eight M6 layouts. The answers:
  1. Payslips: replace the local pay view on `/people/payroll` with server payslips for the Jalali month. Keep the route and replace the content. The local view stays on the employee page until payslips ship.
  2. Work logs: own route `/people/work-logs`, gated by `people.work_logs.record` alone, so site managers reach it without `people.manage`. This changes the People manifest and the route map in `docs/ui/rules.md`.
  3. Work logs: allow a wrong log to be voided with a reason, and recorded again for the same day (G9). This is an API change, approved before build.
  4. Work logs: add a rate read route (G7), so the owner sees the rate in effect and its history.
  5. Work logs: add an engagement-type filter to the party lookup (G8), so the record sheet lists only hourly and daily staff at a site.
  6. Work logs: one log per engagement per day, as the API does now.
  7. Employee: expose `party_id` and `engagement_id` as read-only fields on the existing People state response (G1). No new route.
  8. Employee: a site manager with `people.work_logs.record` does not see an employee's hours on the employee page. They use the work logs screen at their sites.
  9. Payslips: approve, pay, void and patch return the reduced state for callers without `people.payroll.read` (G4), as the void-payment route already does.
  10. Payslips: add `advance_settlement_minor_units` to the payslip detail (G5).
  11. Payslips: the code is the rule for owner approval gates. The API checks `finance.entries.write` to approve, `finance.entries.void` to void, and the finance payment keys to pay and reverse.
  12. Refusals: use `fractional_toman` for advances and settlements. Give each refusal its own code.
  13. Rates: an owner-approved correction procedure in the operations docs, written before the period is generated. No UI.
  14. Tips: apply #1105 to tips. Refuse `fractional_toman`, and split in whole Toman units.
  15. Tips: cash to one person and the shared pool (equal and hours) in v1. Food deferred to a later slice.
  16. Tips: the whole balance only. A partial amount needs an API change.
  17. Tips: no paid amounts per person in v1. Show the owed balance only.
  18. Tips: replace the plain table with the list shape.
  19. Masking: option A. Balances stay visible to readers without `people.payroll.read`. This entry is the record that the review asked for.
  20. Permissions: keep the code keys (`people.manage`, `people.payroll.read`, `people.work_logs.record`). Update the IAM design to match.
  21. Advances: record advances from the employee page only, not from the payslip.
  22. Advances: a viewer without `finance.entries.read` still records an advance. The owed figure stays hidden, and the server still enforces the limits.

  Narrowed against earlier entries:
  - Question 15 defers food in kind, which decision 2026-12-01 item 5 asked for, to a later slice.
  - Questions 16 and 17 narrow the minimal tips page of 2026-12-05. That entry asked for an amount input for person payouts and a paid column. Both wait for an API change or a later slice.
  - Question 18 takes the list shape that decision 2026-11-24 Q1 asked for.
- **Not decided:** M6 API gaps G10 (`recorded_by` is a subject id) and G14 (no dry run for tips splits). The review gives no answer for them. The kit question on product wrappers (`AppListPage` and the other wrappers) has no default in the review.
- **Why:** Owner review of the M6 People and tips screens (#548, milestone #458).
- **Where applied:** Flow specs `docs/flows/people/employee-party.md`, `docs/flows/people/payslips.md`, `docs/flows/people/work-logs.md`, `docs/flows/people/advances.md` and `docs/flows/finance/tips-payout.md` (status approved). Layouts in `docs/ui/m6-layouts/` (status approved). Review: `docs/ui/m6-owner-review.md`.
- **Source:** owner, 2026-12-08.

### 2026-12-08 · Ledger questions and open decisions
- **Decision:** These open items take their recommended default:
  - Open decision 5 (ledger Q1): a supplier bill is always a bill, paid or not. The write path never posts money on the bill.
  - Open decision 6 (ledger Q2): an advance settlement through a payslip posts debit salary payable (2101) and credit the employee advance account (1210), with no money line. Not built yet.
  - Open decision 7 (ledger Q3): other income in the "out" direction is refused. The category rules still allow it (`docs/product/known-gaps.md`, D4).
  - Open decision 8 (ledger Q4): a payment linked to a cheque posts when the cheque clears. Not built yet. The case of a cheque issued but not delivered has no decision.
  - Open decision 9: a site-scope refusal is 403 with reason `scope`.
  - Open decision 11: the first import adapter is a bank statement. Decided by default on 2026-12-08. The owner may change it. The reason: the owner deferred POS integration (answer 18 in `docs/design/2026-11-26-money-domain-model.md`, section 0 and section 20).
  - Open decision 14: hide payroll rows in every list for readers without `people.payroll.read`. Not built yet.
  - Open decision 15: the M2, M4 and M6 designs are approved (see the three entries above).
  - Ledger Q5: a payment from a personal account is a liability to its holder (account 2210).
  - Ledger Q6: withdrawals and contributions share one owner account (3101).
  - Ledger Q8: a supplier or customer credit note uses the payable or the receivable.
  - Ledger Q7 (asset sale on credit): no decision. The source gives no rule.
- **Why:** The owner accepted the recommended defaults in `docs/product/open-decisions.md` and in section 7 of `docs/design/ledger-posting-table.md`.
- **Where applied:** `docs/product/open-decisions.md` (items 5 to 9, 11, 14 and 15), `docs/design/ledger-posting-table.md` (section 7), `docs/product/known-gaps.md`.
- **Source:** owner, 2026-12-08.

### 2026-12-08 · Supplier unit conversion and missing conversions
- **Decision:** Keep the nine kinds of ADR-084. A missing conversion opens a `price_variance` discrepancy with reason `missing_conversion`. The conversion table is per supplier party and item, and `inventory.catalog.manage` edits it. Until a conversion exists, the bill matches with factor 1 and the discrepancy. That is today's behaviour. First step: add a supplier unit to the bill line.
- **Why:** The engineering default in manovaspace/falak#675. #658 decided not to add a tenth kind.
- **Where applied:** Not built yet. Tracked in manovaspace/falak#675.
- **Source:** owner, 2026-12-08; engineering default in manovaspace/falak#675.

### 2026-12-09 · Masked and read-only field states in finance forms
- **Decision:** Finance forms governed by `CapabilityManifest.fields` (`PartyForm` for `parties.national_code`; `MoneyAccountForm` / `MoneyAccountBankFields` for `parties.card_number` and `parties.iban`) render via `CapabilityFormField` using `fieldModes` and strip unwritable fields on submit via `payloadWithoutUnwritable`:
  - `absent` (`hidden`): omitted from the DOM and from the submit payload.
  - `masked` (`masked`): non-editable read-only `Input` (`readOnly`, `aria-readonly="true"`, `dir="ltr"`) showing the last-4 masked value (or `—` when empty) with `partySensitiveMaskedHint`; omitted from the submit payload.
  - `readonly` (`read_only`): non-editable read-only `Input` (`readOnly`, `aria-readonly="true"`) showing the formatted value (or `—` when empty) with `fieldReadOnlyHint`; omitted from the submit payload.
  - `editable`: standard controlled input via `FormControlField`.
- **Why:** Aligns form presentation with `payloadWithoutUnwritable` so users cannot edit fields that the manifest marks unwritable (#1160).
- **Where applied:** `apps/web/src/components/forms/CapabilityFormField.tsx`, `apps/web/src/features/finance/parties/PartyForm.tsx`, `apps/web/src/features/finance/MoneyAccountForm.tsx`, `apps/web/src/features/finance/MoneyAccountBankFields.tsx`.
- **Source:** owner, 2026-12-09 (manovaspace/falak#1160).

### 2026-12-09 · Product wrappers stay in Falak; ResponsiveSheet from kit
- **Decision:** Keep Falak's product wrappers (`AppShell`, `AppListPage`, `AdaptiveEntityTable`, `NotAllowed`, `InlineLoadError`, `ToneBadge`) in Falak rather than moving them into `@manovaspace/ui`. Consume `ResponsiveSheet` directly from `@manovaspace/ui` (`manovaspace/design-system#197`, `@manovaspace/ui@1.23.0`).
- **Why:** Product wrappers encode Falak-specific contracts (`useShellTitle`, `AppListPage.test.ts`, `apps/web/src/lib/i18n.tsx`, `SubscriptionNotice`, Falak error codes), whereas `ResponsiveSheet` is already a generic kit primitive.
- **Where applied:** `docs/ui/rules.md`, `docs/ui/m6-owner-review.md` (resolves the kit wrapper question).
- **Source:** owner, 2026-12-09.

### 2026-12-09 · M4 API gaps — fix and ship now
- **Decision:** Fix and ship the four previously deferred M4 API gaps in M4 rather than deferring them:
  1. Support creating/linking the supplier payment as part of the cheque transfer flow.
  2. Extend cheque attachment kinds beyond `receipt`, `other`, `non_payment_certificate` to include front photo, back photo, and Sayad screenshot.
  3. Add sort, free-text search, and multi-status filter on `GET /api/v1/cheques`.
  4. Post the money movement when enforcing a guarantee instead of changing status only.
- **Why:** Owner prefers shipping complete M4 cheque flows without two-step workarounds or later UI rework.
- **Where applied:** `docs/ui/m4-owner-review.md`, `docs/flows/finance/cheques-register.md`, `docs/flows/finance/cheque-payments-and-transitions.md`, `docs/flows/finance/guarantees.md` (milestone #456).
- **Source:** owner, 2026-12-09.

### 2026-12-10 · Supplier unit conversions and bank statement import flow specs approved
- **Decision:** The owner approved `docs/flows/discrepancies/supplier-unit-conversion.md` (#675) and `docs/flows/finance/imports-bank-statement.md` (#461), and confirmed that the 1-week Fryto trial is not required to close completed milestones (#454, #455, #456, #458).
- **Where applied:** `apps/web/src/features/inventory/catalog-detail/ItemUnitConversions.tsx` (`ItemDetailCards`), `docs/flows/discrepancies/supplier-unit-conversion.md`, `docs/flows/finance/imports-bank-statement.md`.
- **Source:** owner, 2026-12-10.

### 2026-12-10 · M7 purchases linking flow spec approved
- **Decision:** The owner approved `docs/flows/finance/purchases-linking.md` (#459) for UI implementation.
- **Where applied:** `docs/flows/finance/purchases-linking.md`, `apps/web/src/features/finance/transactions/`, `packages/core/src/api/client.ts`.
- **Source:** owner, 2026-12-10.

### 2026-12-10 · M5 assets flow spec approved
- **Decision:** The owner approved `docs/flows/assets/assets-list-and-detail.md` (#457) for UI implementation.
- **Where applied:** `docs/flows/assets/assets-list-and-detail.md`, `apps/web/src/features/assets/`, `apps/web/src/app/(ops)/assets/`, `apps/web/src/modules/assets/manifest.ts`, `packages/core/src/api/client.ts`.
- **Source:** owner, 2026-12-10.

### 2026-12-10 · M8 closing gate waived and Ledger Q7 decided
- **Decision:**
  1. Waive the production parity + 1-month close gate for M8 (`#460`) and close `#460` and `#452` now that all M0–M9 code slices are merged.
  2. Ledger Q7 (asset sale on credit): Allow asset sale on credit (post receivable to counterparty party).
- **Where applied:** `docs/ui/decisions.md`, `manovaspace/falak#460`, `manovaspace/falak#452`.
- **Source:** owner, 2026-12-10.

### 2026-12-10 · Expenses row: one hierarchy for six entry types
- **Decision:** The expenses row has a leading entry-type marker, title plus category on one line, date plus a paperclip with count, and a money column (signed total, remaining, status pill). System entries (opening, adjustment, reversal) and transfers show no payment status; a voided entry shows only a void pill. The row has no receipt chip; the has-receipt toolbar filter stays. Transfers show a short route; the detail sheet shows full account names.
- **Why:** One hierarchy across all types, minimal noise, colour-independent meaning.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionRow.tsx`, `docs/flows/finance/transactions-list.md`, `apps/api/internal/modules/expenses/entries.go`.
- **Source:** owner, 2026-12-10; manovaspace/falak#1249.

### 2026-12-10 · Money domain gaps (D1–D8, manovaspace/falak#1255)
- **Decision (owner-delegated):**
  - **D1 (Wizard payment method):** Add «روش پرداخت» selector (`cash`, `bank_transfer`, `card_on_pos`, `other`) in `TransactionWizard` when `paid > 0`, defaulting from the selected money account kind (`cash` → `cash`, `bank` → `bank_transfer`, `card` → `card_on_pos`, else `other`); cheque payments remain in `PaymentSheet` («ثبت پرداخت»).
  - **D2 (Wizard payment date):** Add optional «تاریخ پرداخت» (`WheelDateTimePicker`, `Asia/Tehran`) in `TransactionWizard` when `paid > 0`, defaulting to the purchase date.
  - **D3 (Party balances & aging):** Add a party balances & aging tab in `/finance/reports` plus a summary in `ProviderDetailSheet`. Payables and receivables are shown separately (never netted), with aging buckets (`current`, `1–30`, `31–60`, `61–90`, `90+`) and #642 salary visibility respected.
  - **D4 (Credit-note / refund allocation):** Allow linking an `in` credit/refund entry to open `out` bill(s) of the same counterparty (`expenses.credit_allocations`).
  - **D5 (Installment schedule):** Support an optional installment schedule (`expenses.entry_installments`, sum = entry total, FIFO paid status) on bills and financing entries; no separate loan-interest entity.
  - **D6 (Entry `reference_no`):** Add first-class `reference_no` on entries, unique per `(org_id, counterparty_party_id)` for non-void entries (`409 duplicate_reference_no`).
  - **D7 (Party lookup migration):** Migrate web pickers to `GET /api/v1/parties/lookup` (`parties.names.read || parties.read`); keep `/api/v1/providers` mirror for one-release compatibility.
  - **D8 (Wizard notes label):** Standardize the wizard notes field label as «توضیحات» (distinct from «اقلام فاکتور و تحویل انبار»).
- **Where applied:** `docs/product/open-decisions.md`, `docs/flows/finance/transaction-create.md`, `apps/api/internal/modules/expenses/`, `apps/web/src/features/finance/`.
- **Source:** owner-delegated, 2026-12-10 (manovaspace/falak#1255).

### 2026-12-11 · Transaction detail account and provider cards open stacked sheets
- **Decision:** Tapping an account card («حساب», «از حساب», or «به حساب») or the provider card («تامین‌کننده») inside «جزئیات تراکنش» opens `FinanceAccountDetailSheet` or `ProviderDetailSheet` on top of the transaction detail sheet instead of navigating away to `/finance/accounts?open=<id>` or `/finance/providers?open=<id>`. Closing the stacked sheet returns to the same transaction detail, still open.
- **Why:** Keeps users in context on one `full` sheet (`docs/ui/rules.md`), matching payment sheets and avoiding lost transaction detail state on route change.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionDetailMeta.tsx`, `apps/web/src/features/finance/transactions/TransactionDetailView.tsx`, `docs/flows/finance/transaction-edit-and-history.md` (manovaspace/falak#1283).
- **Source:** owner, 2026-12-11 (manovaspace/falak#1283 Option A).

### 2026-12-11 · Expenses row: line-1 title, RTL sign, 44 px row, current-year date
- **Decision:** Update the expenses list row from `2026-12-10` as follows:
  1. **Title-only line 1:** Line 1 holds only the marker, title, and category/route across the full width; the end-aligned money column starts on line 2 (the date line).
  2. **Sign placement & color:** In `MoneyAmount`, wrap sign + digits together in `dir="ltr"` with a small gap (`mr-0.5`) so `−` / `+` always sits directly to the left of the digits in both RTL and LTR (`−۱۰٬۰۰۰٬۰۰۰ تومان`). Color `+` with `text-success-ink` and `−` with `text-destructive` (voided entries stay `line-through text-muted-foreground`).
  3. **Tighter density:** Use `py-1.5` (6 px top/bottom) and `min-h-11` (44 px minimum touch target) on `TransactionRow` and `TransactionRowsSkeleton`.
  4. **Current-year date omission:** `formatExpenseDate` omits the current year in `Asia/Tehran` (Jalali for `fa`, Gregorian for `en`) by default across all callers, with an `omitCurrentYear` option to override.
- **Why:** Prevents narrow mobile title truncation, fixes RTL bidi sign placement, increases list density while preserving the 44 px touch target, and reduces date noise for current-year entries.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionRow.tsx`, `apps/web/src/features/finance/transactions/MoneyAmount.tsx`, `apps/web/src/features/finance/transactions/TransactionRowsSkeleton.tsx`, `apps/web/src/lib/transaction-payments.ts`, `docs/flows/finance/transactions-list.md`.
- **Source:** owner, 2026-12-11; manovaspace/falak#1282.

### 2026-12-12 · Transaction detail metadata fields render as full-width rows without truncation
- **Decision:** In «جزئیات تراکنش» (`TransactionDetailMeta` and the transfer summary in `ExpenseDetailSummary`), render every metadata field and transfer account («از حساب» / «به حساب») as its own full-width row (`grid-cols-1`) and wrap long values (`break-words`, `h-auto min-h-11 whitespace-normal p-2.5` on `MetaCardButton`) instead of a two-column grid with `truncate`. Keep the non-transfer paid/remaining summary two-column and keep stacked-sheet navigation (`#1283`) unchanged.
- **Why:** Half-width cards and `truncate` cut off long account, provider, site, person, and reference values—especially on transfers with two long account names—and created uneven half-row gaps when optional fields were absent.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionDetailMeta.tsx`, `apps/web/src/features/finance/transactions/ExpenseDetailSummary.tsx`, `docs/flows/finance/transaction-edit-and-history.md`.
- **Source:** owner, 2026-12-12; manovaspace/falak#1306.

### 2026-12-12 · Expenses row: move entry-type marker into Row's leading slot
- **Decision:** Pass `EntryTypeMarker` (and `TransactionRowsSkeleton`'s marker placeholder) through the `@manovaspace/ui` `Row` `leading` prop instead of rendering it inside the row's content flex. Keep `min-h-11` and `py-1.5` on the inner content, and accept the kit's standard `data-has-leading` divider inset (starting after the leading slot).
- **Why:** Rows without `leading` receive `padding-block: 0.75rem` (12 px) from both `@manovaspace/ui` (`.ui-row:not([data-has-leading])`) and `globals.css` (`.ui-row[data-interactive]:not([data-has-leading]) > .ui-row__action`), adding 24 px of unintended vertical padding per side on top of `py-1.5`. Using `leading` removes both outer padding layers so only the 6 px inner padding remains, while keeping the kit's 56 px minimum row height and leaving text-only lists untouched.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionRow.tsx`, `apps/web/src/features/finance/transactions/TransactionRowsSkeleton.tsx`, `docs/flows/finance/transactions-list.md` (manovaspace/falak#1305).
- **Source:** owner, 2026-12-12 (manovaspace/falak#1305).

### 2026-12-12 · 3-step expense wizard, multi-file compressed attachments, and disabled-vs-hidden rule
- **Decision:**
  1. Split `TransactionWizard` into three steps: Step 1 «فاکتور» (optional multi-file upload & camera capture, including for transfers), Step 2 «نوع تراکنش» (focused single-page picker with only the 3 transaction types), and Step 3 «جزئیات تراکنش» (details).
  2. Compress JPEG/PNG receipt images client-side (`createImageBitmap` + `<canvas>`, max `1920px` longest edge, JPEG quality `0.8`, skipping PNGs `< 1 MiB` and keeping original if larger) and leave PDFs untouched.
  3. **Disabled vs hidden:** Show all 3 transaction types on Step 2 even when a role lacks permission for one, rendering disallowed options muted/disabled with a brief reason instead of hiding them or skipping Step 2; hide optional features/modules/sensitive fields when unpermitted.
- **Why:** Keeps type selection focused, shrinks mobile camera photos before upload, lets transfers carry attachments, and establishes a consistent rule for fixed choice sets vs unpermitted features.
- **Where applied:** `apps/web/src/features/finance/transactions/TransactionWizard.tsx`, `TransactionWizardImageStep.tsx`, `TransactionWizardTypeStep.tsx`, `EntryExtraAttachmentsPanel.tsx`, `use-transaction-wizard-receipt.ts`, `use-transaction-wizard-submit.ts`, `apps/web/src/features/finance/model/image-compression.ts`, `docs/ui/rules.md`, `docs/flows/finance/transaction-create.md` (manovaspace/falak#1312).
- **Source:** owner, 2026-12-12 (manovaspace/falak#1312).

### 2026-12-12 · Unified attachment state, multi-file draft sync, and retry-safe submission
- **Decision:** Replace split primary/extra attachment state in `TransactionWizard` with a single `WizardAttachment[]` model (`kindOverride`/`captionOverride` inheritance, `URL.createObjectURL` previews, PDF badge/open-document card, 500-char caption validation, required-attachment Step 1/Step 3 warning, transfer attachment visibility, multi-file server draft sync via `useDraftAttachmentActions`, and entry-ID tracking across upload retries), and remove the dead `EntryExtraAttachmentsPanel.tsx`.
- **Why:** Prevents PDFs from disappearing, preserves attachment kinds/captions across autosave and reload, avoids duplicate financial entries when retrying failed attachment uploads, and keeps defaults/overrides predictable.
- **Where applied:** `apps/web/src/features/finance/model/transaction-attachments.ts`, `apps/web/src/features/finance/transactions/use-transaction-wizard-receipt.ts`, `use-transaction-wizard-draft.ts`, `use-transaction-wizard-submit.ts`, `TransactionWizardAttachmentCard.tsx`, `TransactionWizardImageStep.tsx`, `TransactionWizardFieldsStep.tsx`, `TransactionWizard.tsx`, `apps/web/src/lib/entry-rules.ts` (manovaspace/falak#1317).
- **Source:** owner, 2026-12-12 (manovaspace/falak#1317).

### 2026-12-12 · Durable transaction drafts and attachment posting
- **Decision:** Apply the owner-approved reliability plan in manovaspace/falak#1320. Keep the approved three-step flow, photo cards, type sheet, defaults section, and compact attachment strip.
  1. Extend the existing expense draft resource with a versioned `wizard_state` and `draft_revision`. Restore every field, transaction type, exact step, line, installment, attachment default, and explicit override.
  2. Preserve stable client draft and attachment UUIDs and a stable posting key. Identical retries return the stored result. Changed content under the same key conflicts.
  3. Flush fields, uploads, metadata, and removals before posting. Any unresolved save failure prevents posting. Freeze the submitted snapshot until the result is known.
  4. Promote the same draft row atomically. Preserve attachment IDs and object keys. Record financial effects and receive allocations once.
  5. Permit transfer-only callers to manage only their own transfer drafts. Check both account sites. Transfer permission does not grant access to ordinary expense drafts.
  6. Preserve local input after a revision conflict. Stop automatic writes and reload the server version only after an explicit action.
  7. Preserve explicit blank descriptions and independent overrides after reload. Repair queued selections, removal during upload, preview retry, URL cleanup, and authenticated PDF opening.
  8. Distinguish preview state from saved state. Show translated save errors and per-file retry actions. Confirm dirty discard and prevent discard while posting remains uncertain.
- **Why:** In-memory entry-ID tracking cannot resolve lost creation or upload responses. Partial snapshots and hidden save failures can lose work or post mismatched attachments.
- **Where applied:** `docs/flows/finance/transaction-create.md`, the expense wizard state and draft hooks, attachment components, typed API contracts, and expense draft/attachment stores under `apps/api/internal/modules/expenses/`.
- **Source:** owner-approved attachment reliability plan, 2026-12-12, manovaspace/falak#1320. These decisions supersede the in-memory retry mechanism in the preceding 2026-12-12 entry for #1317. The owner did not provide separate answers for each implementation detail.

### 2026-12-14 · App-wide active «مرکز» selector and transaction form default
- **Decision:** Add a shell-wide active site selector (`ActiveSiteSwitcher`) in the desktop header and mobile drawer (`AppDrawer`), backed by per-device `localStorage` (`falak-active-site:${orgId}:${subject}`), and wire it to `TransactionWizard`:
  1. **Storage:** Per device in browser `localStorage`, scoped by organization and user subject.
  2. **Scope:** Transaction creation (`TransactionWizard`) only; other modules (inventory, sales day close, assets, people) keep their existing local/URL filters for now.
  3. **Create vs edit:** Applies to new transactions in `TransactionWizard` only; «ویرایش» (`TransactionEditView`) preserves the entry's saved site.
  4. **Lists and reports:** Does not pre-filter lists or reports.
  5. **Initial default:** None («کل کسب‌وکار» / `""`) on first use until the user picks a site.
  6. **Transfers and hidden-site categories:** Transfers and categories with `field_toggles.site = "hidden"` (such as «برداشت مدیر» and «آورده شرکا») never auto-fill `siteId` and clear any existing `siteId`.
  7. **Permissions and drafts:** Single-site tenants and users whose grants cover at most one active site see no selector. `TransactionWizard` never auto-fills a site the user may not write to (`finance.entries.write` or `finance.entries.write.own`), and draft restore preserves the draft's saved `siteId`.
  8. **Override warning:** When the user overrides `siteId` in `TransactionWizard` to differ from the active site, `TransactionSiteField` shows an inline `role="status"` warning («ثبت برای {chosen}، در حالی که مرکز فعال شما {active} است.»).
- **Why:** Eliminates repetitive branch selection in multi-site tenants while preserving server-side draft state, site-scoped permissions, and hidden-site category invariants.
- **Where applied:** `apps/web/src/lib/active-site.tsx`, `apps/web/src/shell/ActiveSiteSwitcher.tsx`, `apps/web/src/shell/OpsFrame.tsx`, `apps/web/src/shell/AppShell.tsx`, `apps/web/src/shell/AppDrawer.tsx`, `apps/web/src/features/finance/transactions/TransactionWizard.tsx`, `TransactionSiteField.tsx`, `docs/flows/workspace/active-site-selector.md`, `docs/flows/finance/transaction-create.md`.
- **Source:** manovaspace/falak#1354 (2026-12-14).

### 2026-12-15 · Full-width list row separators and uniform finance row layout
- **Decision:** Redesign list rows across Falak list pages:
  1. **Full-width separators:** Remove the leading-slot inset on `.ui-row[data-has-leading]::after` (`inset-inline-start: 0`) and bleed flush `RowList`s inside `.list-page-frame` (`AppListPage`) across `--list-page-gutter` (while aligning `--ui-row-gutter` to `--list-page-gutter`), so row dividers fill the full width.
  2. **Same-line remaining and status:** Place `RemainingLine` next to `StatusPill` on the same horizontal row (`min-h-5.5`), keeping every `TransactionRow` the same height even when `StatusPill` is absent (e.g. transfers).
  3. **Minimal transfer category:** Show the minimal type label (`جابه‌جایی` / `Transfer`) in `entryRowSlot` for transfers instead of the long account route; full transfer account details remain in the transaction detail sheet.
  4. **Unpaid remaining omitted:** Do not emit `RemainingLine` when unpaid (`paid === 0`, remaining equals total).
- **Why:** Full-width dividers scan cleanly across list pages, keeping `RemainingLine` + `StatusPill` on one fixed-height row makes all items uniform in height, and removing the route from transfer rows prevents title truncation.
- **Where applied:** `apps/web/src/app/globals.css`, `apps/web/src/features/finance/model/entry-row.ts`, `apps/web/src/features/finance/transactions/TransactionRow.tsx`, `apps/web/src/features/finance/transactions/RemainingLine.tsx`.
- **Source:** owner, 2026-12-15.

### 2026-12-15 · A list page has one list; secondary sections share the list gutter
- **Decision:** A list page has one list. Secondary sections sit below `AppListPage` in a sibling wrapper aligned to the list content edge (`mx-auto max-w-6xl`) and use the same gutter as the list, or they get their own route. Never put a `Card` inside the `EntityBrowser` body.
- **Why:** `EntityBrowser` body has `overflow-hidden` and no horizontal padding, so cards inside it clip their shadows and sections drift to different gutters. One list per page keeps every section aligned at 390, 768 and 1440 px.
- **Where applied:** `apps/web/src/features/org/members/MembersPage.tsx`, `AccessRequestsSection.tsx`, `McpConnectionsSection.tsx`, `PendingInvites.tsx`; `MemberListTable.tsx` and `MemberListItems.tsx` use the kit entity table classes.
- **Source:** owner, 2026-12-15; manovaspace/falak#1411.

### 2026-12-15 · Org overview page and MCP governance route
- **Decision:** Add `/org` as an overview page with `ModuleHome` and `ModuleHomeGrid`, like Finance. Move MCP write settings, connected assistants, and the MCP audit log from `/org/members` to `/org/mcp`. Keep the access request queue on `/org/members` per M3 Q11.
- **Why:** `/org/members` hosted unrelated sections and grew into a long stack. One route per concern matches the Finance module and keeps each page focused.
- **Where applied:** `apps/web/src/app/(ops)/org/page.tsx`, `apps/web/src/app/(ops)/org/mcp/page.tsx`, `apps/web/src/features/org/OrgHomePage.tsx`, `apps/web/src/features/org/members/McpGovernancePage.tsx`, `apps/web/src/modules/org/manifest.ts`, `apps/web/src/features/org/members/MembersPage.tsx`, `docs/ui/rules.md`.
- **Source:** owner default accepted, 2026-12-15; manovaspace/falak#1418.

### 2026-12-20 · Canonical counterparty_party_id, single ProviderDetailSheet balance, credit/cheque parity (#1442)
- **Decision:**
  1. **Canonical supplier link (1A, 1i):** Treat `counterparty_party_id` as canonical across all reads and filters (`ProviderExpenseSummary`, `ListEntryList`/`CountEntryList`, `ListExpenseList`, `ListExpensesForExport`, `expenseFilters`, `GetBillLineForDiscrepancies`). Mirror `provider_id` during transition (clearing stale `provider_id` when `counterparty_party_id` changes on `PUT /api/v1/entries/:id`), and deprecate `provider_id` for future column removal in a follow-up migration/PR.
  2. **Single balance widget (1ii):** Show one unified balance widget on `ProviderDetailSheet.tsx` (single source of truth matching `ListPartyBalances`), removing duplicate balance figures. Unblocks `#1438` (`ProviderStatusSheet`).
  3. **Issued cheque reservations (2A):** Exclude amounts reserved by `drafted` and `registered` issued-cheque allocations in `ListOpenEntriesForCounterparty` (matching `CommittedPaidMinorForEntries`) so `SpreadPayment` never proposes allocations that `CreateFinancePayment` rejects.
  4. **Credit allocations parity (3A):** Include `expenses.credit_allocations` in the shared settled/remaining definition (`payment_allocations` + `credit_allocations` + `payable_reduction_minor_units`) across `ListOpenEntriesForCounterparty`, `CommittedPaidMinorForEntries`, and expense/provider/account summaries.
  5. **Spread draft UX (4A clear):** Clear `spreadRows` and reset `spreadLoaded = false` when payment `amount` changes after clicking "Spread bills" (matching `direction` and `counterpartyId`).
  6. **Seed and backfill migration (5A):** Update `preview_seed.go` to set `ProviderID` alongside `CounterpartyPartyID`, and prepare a backfill migration for rows where `provider_id IS NULL` and a matching `expenses.providers` row exists. Executing any live DB backfill requires separate explicit owner confirmation.
- **Why:** Resolves the live `2026-12-17` mismatch where `پروتئین پگاه` showed `10.4M` vs `22.3M` Toman on the same `ProviderDetailSheet` (and `بسته‌بندی نوین` showed `30.0M` vs `51.5M`), prevents credit/cheque over-allocation bugs, and clears stale caches after payment writes.
- **Where applied:** `apps/api/internal/modules/expenses/queries/*.sql`, `entries.go`, `store_entries.go`, `handler.go`, `preview_seed.go`, `apps/api/internal/platform/migrations/`, `apps/web/src/features/finance/ProviderDetailSheet.tsx`, `apps/web/src/features/finance/api/payments.ts`, `apps/web/src/features/finance/RecordFinancePaymentFields.tsx` / `use-record-finance-payment-sheet.ts`.
- **Source:** owner decision, 2026-12-20; manovaspace/falak#1442.

### 2026-12-20 · Categories architecture, hybrid Finance–Inventory link, and bug fixes (#1449)
- **Decision:** Keep `expenses.expense_categories` and `inventory.categories` as two separate trees under ADR-052 (do not unify the tables) and adopt a **hybrid** UX link on bill lines (`2B`):
  1. **Line-level Finance categories (1A):** Keep `expense_lines.category_id` and wire it end-to-end — picker per line in the bill wizard, and P&L, GL journal posting, entry list filters, and CSV export aggregate/filter at line category grain (falling back to header `category_id` when null).
  2. **Hybrid Finance ↔ Inventory bridge (2B):** Add an **Inventory category filter** to the bill-line item picker (matching `ItemPicker.tsx`) plus an optional default Finance category suggestion (`standard_category_code`) via a cross-module Go port when picking an item. No cross-schema foreign keys or SQL joins.
  3. **Seed `inventory.categories` on org provisioning (3A):** Seed the 22-row restaurant `inventory.categories` tree (`00005_inventory_categories.sql`) idempotently in `ProvisionOrgWithMetadataCreated` via `inventory.EnsureRestaurantTemplateTx` (mirroring `expenses` and `sales`). Any live DB backfill for existing orgs with zero categories requires separate explicit owner confirmation before running.
  4. **Inventory category hierarchy & fields (4A):** Expose the 2-level tree (`parent_id` / indentation), optional `name_en`, and `icon` in Inventory catalog UI, fix `saveEntry` edit overwrites, preserve `name_en` on save, and match descendants (`c.path <@ root.path`) in `GET /api/v1/items?category_id=`.
  5. **Finance parent-category rollup & inactive URLs (5A):** Include descendant child categories when filtering transactions, CSV export, and reports by a parent category, and preserve inactive category slugs in transaction list URLs.
  6. **Direction rules (6A):** Align `expenses/categories.go` and web `categories.ts` with `ledger/chart.go` (refuse `out` on `other_income`, closing `known-gaps.md` D4); stop tying custom `owner` categories to `standard_category_code === "owner_contribution"`.
  7. **Finance category detail UX & sorting (7A):** Align the `?open=<id>` sheet vs `/finance/categories/[id]` route with `#1441` URL routing RFC (defer route removal/redirect until `#1441` decides), standardize category transactions to infinite scroll, and keep `ORDER BY sort_order, slug`.
  8. **Inventory deactivation copy & reasons (8A):** Return specific deactivation refusal reasons (active child categories vs active items) with matching UI copy; keep `inventory.reasons` read-only for now.
- **Why:** Unifying the two trees would break ADR-052 module entitlements, pollute stock and accounting pickers, and risk moving P&L items during kitchen reorganizations. The hybrid link keeps both modules clean and independent while removing friction on bill lines.
- **Where applied:** `apps/api/internal/modules/inventory/`, `apps/api/internal/modules/provisioning/`, `apps/api/internal/modules/expenses/`, `apps/web/src/features/inventory/`, `apps/web/src/features/finance/`, `docs/flows/finance/categories.md`, `docs/flows/inventory/catalog.md`.
- **Source:** owner decision, 2026-12-20; manovaspace/falak#1449.

### 2026-12-20 · Sheet routing (intercepting routes), proxy RSC cache, delayed skeletons, and client perf (#1441)
- **Decision:** Owner locked in all seven defaults (`1A, 2A, 3A, 4A, 5A (60s TTL), 6A, 7A`):
  1. **Canonical URL pattern (`1A`):** Migrate record detail sheets to Next.js Parallel + Intercepting Routes (`/[id]` with `@sheet` slot, `(.)[id]/page.tsx` keeping `ResponsiveSheet` `variant="full"` over the mounted list with clean `router.back()` close, and standalone `[id]/page.tsx` for cold deep links without full-list fetches).
  2. **Rollout scope (`2A`):** Pilot on `/finance/accounts` first (also establishing link targets for `#1444`, `#1445`, and `#1449`), then roll out uniformly to the remaining 11 query-driven pages (`providers`, `parties`, `current-accounts`, `payments`, `categories`, `cheques`, `cheques/books`, `cheques/guarantees`, `discrepancies`, `sales/day-closes`, `transactions?transaction=`).
  3. **Backward compatibility and rules (`3A`):** Keep `?open=<id>` → `/[id]` redirects on migrated routes so existing notifications and bookmarks keep working, and update `docs/ui/rules.md` plus `legacy-routes.test.ts` / `navigation.test.ts`.
  4. **Skeleton loading (`4A`):** Replace forced `useMinimumVisible(..., MIN_SKELETON_MS)` (`400` ms floor) with `useDelayedLoading(..., 150)` across Falak so fast responses render immediately without skeleton flash, updating specs that cite `MIN_SKELETON_MS`.
  5. **Tenant proxy caching (`5A`):** Skip `lookupTenant(slug)` on client-side RSC prefetches/navigations (`?_rsc=...` / `RSC: 1`) where the shell already resolved the tenant, and add a `60_000` ms TTL cache on cold document lookups (do not cache errors; accept up to 60 s lag on renamed/retired slug redirects).
  6. **Cold-boot auth bootstrap (`6A`):** Add a combined bootstrap payload in `apps/api` (or enrich `GET /api/v1/auth/session` with orgs and capabilities) so cold loads collapse from serial `refresh` → `session` → `orgs` + `capabilities` to `refresh` → 1 call.
  7. **Bundle and pagination phasing (`7A`):** Phase 1 = low-risk frontend-only wins (`next/dynamic` wizards/sheets, move `useInventoryStore()` out of `OpsFrame.tsx`, tier `staleTime` for reference catalogs while keeping financial balances short, prefetch `moneyAccountReconciliations`). Phase 2 = split `lib/i18n/messages.ts` by locale/feature and add server-side filtering/pagination to `useMoneyAccounts`.
- **Why:** Fixes Back-button sheet dismissal and heavy cold deep links, removes artificial 400 ms skeleton stalls and per-click uncached tenant lookups, shrinks the root `(ops)` bundle, and keeps rollout phased without big-bang regressions.
- **Where applied:** Phase 1 in `apps/web/src/proxy.ts`, `apps/web/src/lib/tenant/proxy-logic.ts`, `apps/web/src/shell/OpsFrame.tsx`, `apps/web/src/shell/AppShell.tsx`, `apps/web/src/features/finance/api/account-reconciliations.ts`, `apps/web/src/features/finance/FinanceAccountsPage.tsx`, `apps/web/src/features/inventory/use-inventory-store.ts`, `apps/web/src/components/loading/min-skeleton.ts`. Follow-up PRs cover the `/finance/accounts/[id]` pilot (`1A`–`3A`) and `apps/api` combined bootstrap (`6A`).
- **Source:** owner decision, 2026-12-20; manovaspace/falak#1441.

### 2026-12-20 — Provider status moves from bottom toggle to status field and `ProviderStatusSheet` (#1438)

- **Decision:** In `ProviderDetailSheet`, remove the bottom `PartyStatusToggle` button and turn the «وضعیت» field into an interactive `MetaCardButton` (`ToneBadge` + trailing directional chevron, `min-h-11` touch target) when `canWrite` (`finance.entries.write`); keep a static `PartyFact` when read-only. Clicking «وضعیت» opens a dedicated bottom `ProviderStatusSheet` (`ResponsiveSheet` with `presentation="bottom"`, `preventClose` while pending, `returnFocus` to the trigger) containing two `SelectableOptionCard` radios («فعال» / «غیرفعال»), a contextual warning `Alert` with open-balance reassurance when unpaid count or remaining balance is positive, a reactivation `Alert`, inline error mapping including `409 provider_name_taken` (sheet stays open), and a footer commit button disabled until selection changes (destructive on deactivate, primary on activate, no nested `ConfirmDialog`). `useUpdateProvider()` also invalidates `queryRoots.parties`. Sibling sheets (`FinanceAccountDetailSheet`, `PartyDetailSheet`, `TransactionCategoryDetailSheet`) keep `PartyStatusToggle` for now. Copy matches the existing conversational Persian register in `finance-parties.ts`.
- **Why:** Deactivating a provider is an infrequent lifecycle action; moving it off the bottom primary-CTA zone keeps `ProviderDetailSheet` focused while giving status changes clear consequence copy and conflict handling.
- **Source:** recommended defaults, 2026-12-20; manovaspace/falak#1438.

### 2026-12-21 · Scoped payment methods per flow and preserve saved method (#1448)

- **Decision:** Owner locked in all nine recommended defaults for `#1448`:
  1. **General payment methods (`1A`):** 5 methods — `cash`, `card_to_card`, `bank_transfer`, `cheque` (only where a cheque picker is present), and `other`.
  2. **Wizard / PaymentSheet parity:** Align `WIZARD_PAYMENT_METHODS` with the same 4 non-cheque methods (`cash`, `card_to_card`, `bank_transfer`, `other`).
  3. **`marketplace` and `wallet`:** Remove both from all Finance/People forms; keep `marketplace` in Sales Day Close only until `#1437` wires channel-account mapping; drop `wallet` everywhere once Day Close settings settle.
  4. **`online_gateway`:** Hide on outgoing payments (`PaymentSheet`, `PayslipActionPanel`, `AdvanceRecordSheet`); keep only for Sales Day Close (and optionally incoming receipts).
  5. **`cheque_id` pairing:** Hide `cheque` on flows without a cheque picker (`RecordFinancePaymentSheet` until `PaymentChequePicker` is wired, `PayslipActionPanel`, `AdvanceRecordSheet`), and enforce `cheque_id != nil` when `method == "cheque"` in a follow-up backend check after legacy rows are verified.
  6. **Account-to-method coupling:** Auto-default `method` from `MoneyAccount.Kind` across payment forms (`bank_card`/`pos_terminal` → `card_to_card`).
  7. **Reports role:** Keep `payment_method` as lightweight operational metadata (no ledger branching).
  8. **Canonical Persian labels:** Align Go API and Web i18n to one label per key (`دستگاه کارت‌خوان`, `پلتفرم فروش`).
  9. **DB schema:** Keep the 9-value DB enum backward-compatible in Phase 1 (zero downtime); revisit DB deprecation after `#1437`.
- **Why:** Removes irrelevant sales-tender pills from outgoing expense/payroll forms and fixes silent loss of saved methods when rendering expense payment timelines.
- **Where applied:** `apps/web/src/lib/payment-rules.ts`, `apps/web/src/lib/store.ts`, `apps/web/src/features/finance/model/mappers.ts`, `apps/web/src/features/finance/model/expense-wizard-form.ts`, `apps/web/src/features/finance/expenses/PaymentMethodFields.tsx`, `apps/web/src/features/finance/RecordFinancePaymentFields.tsx`, `apps/web/src/features/people/payslips/PayslipActionPanel.tsx`, `apps/web/src/features/people/advances/AdvanceRecordSheet.tsx`, `apps/web/src/lib/i18n/copy/finance-payments.ts`.
- **Source:** owner decision, 2026-12-21; manovaspace/falak#1448.

### 2026-12-21 · Current accounts scope, naming, cash total exclusion, and defect fixes (#1444)

- **Decision:** Owner approved the following direction for `/finance/current-accounts` (`1B`, `2`, `3`, `6`, with `4` and `5` deferred to Phase 2):
  1. **Route & tile (`1B`):** Keep `/finance/current-accounts` as a standalone Finance module route and launcher tile.
  2. **Naming (`2`):** Rename «حساب جاری اشخاص» to «حساب جاری شرکا و پرسنل» (English: `Partners & staff current accounts`) so users do not expect suppliers, landlords, or unpaid bills to appear there.
  3. **Cash report exclusion (`3`):** Exclude `kind = 'personal'` accounts from `CashReport.TotalBalanceMinor` so owner/staff personal card IOUs do not distort company cash on hand.
  4. **In-context settlement action (`4`, Phase 2 follow-up):** Add a quick «تسویه حساب» shortcut in `CurrentAccountDetailSheet` (and/or `PartyDetailSheet`) in a follow-up PR.
  5. **People-scoped advance balance endpoint (`5`, Phase 2 follow-up):** Expose staff advance owed balance via a People-gated endpoint (`people.payroll.read`) and deep-link `?open=${partyId}` in a follow-up PR.
  6. **Bug fixes (`6`, Phase 1):** Ship all four concrete defects unconditionally:
     - Support `q` query search in `GET /api/v1/current-accounts` (case-insensitive substring match on party display name).
     - Link `emp-neda` in `apps/api/cmd/seed/preview_people.go` to the existing `staff-neda` party instead of creating a duplicate «ندا حسینی» party.
     - Use signed RTL formatting (`−` / `+` matching `MoneyAmount`) and non-colliding `ToneBadge` semantics for `business_owes` (`danger`) vs `party_owes` (`success`) vs `settled` (`neutral`).
     - Fix `nature: "operating"` in `apps/storybook/src/mocks/fixtures.ts` to `"financing"`.
- **Why:** Removes the mental-model collision with `PartyBalancesTab` («مانده طرف‌حساب‌ها»), keeps `CashReport.TotalBalanceMinor` focused on business cash, and fixes the search, duplicate seed, badge/sign formatting, and mock fixture defects.
- **Where applied:** Phase 1 in `apps/api/internal/modules/expenses/current_accounts.go`, `apps/api/internal/modules/reports/engine.go`, `apps/api/cmd/seed/preview_people.go`, `apps/api/openapi/openapi.yaml`, `apps/web/src/lib/i18n/copy/common.ts`, `apps/web/src/lib/i18n/copy/finance-accounts.ts`, `apps/web/src/features/finance/CurrentAccountsPage.tsx`, `apps/web/src/features/finance/CurrentAccountDetailSheet.tsx`, `apps/storybook/src/mocks/fixtures.ts`.
- **Source:** owner decision, 2026-12-21; manovaspace/falak#1444.

### 2026-12-20 · Discrepancies routing, unit-conversion math, permissions, and scope (#1443, #1445)
- **Decision:** Owner accepted all 16 recommended defaults (with `toman` as the stored unit for `price_variance`):
  1. **Permanent nav & module ownership (1A):** Keep `/discrepancies` and `/api/v1/discrepancies` as cross-module workspace infrastructure (not inside `finance`, un-gated by `finance` entitlement so `supervisor` and non-finance tenants retain access). Add a permanent entry in `ModuleLauncher`, `AllModulesPage`, and `AppDrawer` gated on `discrepancies.read` using `discrepancyNavTitle`, plus contextual links from Finance and sibling module homes.
  2. **`AttentionStrip` placement & scopes (2A):** Mount `AttentionStrip` on `/sales` (`DayClosesPage.tsx`) and `/assets` (`AssetsPage.tsx`), add `assets` to `ATTENTION_SCOPES`, and remove `discrepancies` from `people` (no producer).
  3. **Module attribution for `quantity_short` / `quantity_over` (3A):** Count and filter `quantity_short` and `quantity_over` under both `inventory` and `finance` in `SummaryOpenByModule` and `buildListWhere`.
  4. **404 `Describer` routes & `#1441` sequencing (4A):** Update `expenses`, `inventory`, and `parties` `Describer`s now to emit current live routes (`/finance/expenses?expense=<id>`, `/finance/cheques?open=<id>`, `/finance/payments?open=<id>`, `/finance/accounts?open=<id>`, `/inventory/history`, `/org/parties?open=<id>`). Revisit after `#1441` decides `?open=<id>` vs `/[id]` intercepting routes.
  5. **Missing `Describer`s & `missing_conversion` UX (5A):** Implement `DescribeMany` for `sales:day_close` (`/sales/day-closes?open=<id>`), `assets:asset_count_line` (`/assets/counts?open=<id>` with `?open=` support in `AssetCountsPage`), and `finance:document_line_conversion`; replace synthetic `1 / 0 / -1` display on `missing_conversion` with clear guidance and a direct "Add unit conversion" link.
  6. **Short-receive `payableReduction` & UI display (6A, #674, #675):** Apply supplier unit conversion factor and compare per-stock-unit price in `payableReduction`, and show `payable_reduction_minor_units` alongside original total and remaining payable in `ExpenseDetailSummary` / `TransactionDetailSummary`.
  7. **Auto-reconcile on unit conversion write + price baseline (7A):** Trigger `ReconcileBillLinesAfterCommit` on matching open bills for `(supplier_party_id, item_id, supplier_unit)` on `PUT /api/v1/discrepancies/unit-conversions`, and normalize `GetPriceBaselineForItem` to stock unit.
  8. **Money display & `price_variance` unit (8A, `toman`):** Render `cash_over_short`, `reconciliation_difference`, and `cheque_bounced` in Toman via `minorUnitsToToman` / `PriceValue`, and store `toman` on `price_variance` instead of the item stock unit.
  9. **Cheque bounce self-close on non-cheque payment (9A):** Auto-close `cheque_bounced` when the reopened bill/payment link is fully settled via cash, transfer, or card.
  10. **Sensitive-field masking for non-cost roles (10A):** Mask `expected`, `actual`, and `difference` on `price_variance` and finance kinds (`cash_over_short`, `reconciliation_difference`, `cheque_bounced`) unless the caller holds `inventory.cost.read` / `finance.entries.read`.
  11. **Member/assignee lookup without `iam.*` (11A):** Gate `useMemberPage` on IAM member-read permissions when read-only, and add a narrow active-member lookup endpoint returning minimal `{subject, display_name}` records for `discrepancies.read` / `discrepancies.resolve`.
  12. **`/api/v1/discrepancies/unit-conversions` entitlement gating (12A):** Gate `GET/PUT/DELETE /api/v1/discrepancies/unit-conversions` with `RequireModule(ModuleInventory)` and `RequireWritableSubscription`, while keeping `/api/v1/discrepancies` itself un-gated.
  13. **Default owner roles (13A):** Keep current `DefaultOwnerRole` mapping (`supervisor` for `quantity_short`, `quantity_over`, `unbilled_receive`; `accountant` for `price_variance`, `settlement_mismatch`, `reconciliation_difference`, `cheque_bounced`).
  14. **Tolerances API, UI & category fallback (14A):** Expose tolerance HTTP routes and UI under Inventory item/category settings (managed by `inventory.catalog.manage` / `admin`), with item tolerance overriding category tolerance.
  15. **`settlement_mismatch` timing (15A):** Defer producer to M9 bank/marketplace import adapters (`#461`).
  16. **Resolution side effects & `resulting_refs` (16A):** Keep accounting/stock fixes in owning modules (no automatic entries from `/discrepancies` beyond `assets` `corrected`), add a `resulting_refs` picker / fix-link UX in `DiscrepancyResolveForm.tsx`, and map `409 discrepancy_resolution_refused` on `unexpected` asset counts to clear error copy.
- **Why:** Fixes the orphaned route, 404 drill-downs, crate/kg payable overstatement, member-lookup 403s, and unmasked monetary fields while keeping Discrepancies as cross-module workspace infrastructure.
- **Where applied:** `apps/api/internal/modules/discrepancies/`, `expenses/`, `inventory/`, `parties/`, `sales/`, `assets/`, `apps/api/internal/app/`, `apps/web/src/features/discrepancies/`, `apps/web/src/shell/`, `apps/web/src/lib/attention.ts`, `docs/ui/rules.md`, `docs/flows/discrepancies/`.
- **Source:** owner (`all defaults`), 2026-12-20; manovaspace/falak#1443, manovaspace/falak#1445.

### 2026-12-21 · Cheques navigation consolidation and post-M4 gap fixes (#1446)

- **Decision:** Adopt the recommended defaults from #1446 (phased; Phase 1 ships now):
  1. **Navigation consolidation (Option 1):** Keep 2 visible Finance nav entries — «چک‌ها» (`/finance/cheques`, `icon: "receipt"`, `finance.cheques.read`) and «چک‌های ضمانت» (`/finance/cheques/guarantees`, `icon: "lock"`, `finance.guarantees.manage`). Hide `chequeBooks` (`/finance/cheques/books`) and `chequeCalendar` (`/finance/cheques/calendar`) from the flat Finance menu (`hidden: true`) while preserving their routes, permissions, and deep links. Add a shared `ChequeSectionNav` strip across all three cheque views.
  2. **Contextual account links (Option 4):** On `FinanceAccountDetailSheet` for `bank_account` and `bank_card`, show links to `/finance/cheques/calendar?account=<id>` and `/finance/cheques/books` when `finance.cheques.read` is held.
  3. **Guarantee `enforce` alignment (Option 3, #1239):** Keep the backend ledger posting implemented in `store_guarantees.go` (`in` / `out` entry + immediate payment + ledger repost) and align `GuaranteeDetailSheet` / `GuaranteeTransitionDialog` + copy + flow spec to require/pre-fill `money_account_id` and state the real money effect clearly.
  4. **Leaf status localization:** Render `STATUS_LABEL_KEYS[leaf.status]` with `statusTone(leaf.status)` in `ChequeBookDetailSheet` instead of raw enum text.
  5. **Sayad reminder (Option 5):** Keep `delivered_unregistered_sayad` as legacy/import safety only.
  6. **Phase 2 follow-ups (deferred from this slice):** Drafted cheque-book leaf editing (`PATCH /api/v1/cheques/:id` + payment-time binding in `PaymentSheet`, Option A), OpenAPI sync + UI wiring for cheque search/sort/multi-status (#1240) and atomic `supplier_payment` (#1241), general cheque attachment upload/edit/remove (#1231), party/provider cross-links (Option 6), and `handbook` finance doc sync.
- **Why:** Reduces Finance top-level nav clutter from 4 identical-icon cheque items to 2 distinct entries, fixes the misleading guarantee `enforce` dialog/copy that contradicted `#1239`, and eliminates raw status enums in cheque books.
- **Where applied:** Phase 1 in `apps/web/src/modules/finance/manifest.ts`, `apps/web/src/modules/finance/manifest.test.ts`, `apps/web/src/features/finance/cheques/ChequeSectionNav.tsx`, `apps/web/src/features/finance/cheques/ChequesRegisterPage.tsx`, `apps/web/src/features/finance/cheques/books/ChequeBooksPage.tsx`, `apps/web/src/features/finance/cheques/books/ChequeBookDetailSheet.tsx`, `apps/web/src/features/finance/cheques/calendar/ChequeCalendarPage.tsx`, `apps/web/src/features/finance/cheques/guarantees/api/guarantees.ts`, `apps/web/src/features/finance/cheques/guarantees/GuaranteeTransitionDialog.tsx`, `apps/web/src/features/finance/cheques/guarantees/GuaranteeDetailSheet.tsx`, `apps/web/src/features/finance/FinanceAccountDetailSheet.tsx`, `apps/web/src/lib/i18n/copy/guarantees.ts`, `docs/flows/finance/guarantees.md`.
- **Source:** recommended defaults, 2026-12-21; manovaspace/falak#1446.

### 2026-12-21 · Sales day close review defaults (#1437)
- **Decision:** Recommended defaults from `manovaspace/falak#1437` applied for the sales day-close scope (tips-only items `#4`, `#7`, and moving `/finance/tips` -> `/sales/tips` are handled in `#1447` to avoid overlap):
  1. **Setup screen:** Add `/sales/settings` for sales channels (`sales.channels.manage`) and per-site payment method account mappings (`sales.channels.manage` or `sales.day_close.finalize`), and link to it from unmapped lines and `sales_payment_method_account_missing` errors via `dayCloseFixMapping`.
  2. **Failed close after create:** Keep the newly created record in `DayCloseSheet` state when `closeDayClose` fails after `createDayClose` succeeds, so retrying updates that record instead of triggering a duplicate error. Provide `dayCloseOpenExisting` on `dayCloseDuplicate` to jump to the existing record.
  3. **Cashier lookups:** Load sales channels with `sales.day_close.read || sales.channels.read` and person options via `GET /api/v1/parties/lookup` (`parties.read || parties.names.read`). Discrepancy links in closed artifacts stay gated on `discrepancies.read`.
  4. **Counted cash required:** Require `counted_cash_minor` before closing on both server (`day_close_postgres.go`) and client (`DayCloseSheet.tsx`).
  5. **Tip-box difference adjustment:** Post a tip-box adjustment entry (`TipBoxAdjustment`) on close when `tip_box_counted_minor != tip_box_expected_minor`, matching cash-box behavior.
  6. **Closed fiscal period error:** Wrap `expenses.ErrPeriodClosed` as `sales.ErrPeriodClosed` in `salesFinancePort` and return `403 period_closed` instead of `500`.
  7. **Business date default & future rejection:** Default new multi-site day closes to `summary.by_site[0].current_business_date` instead of raw Tehran calendar date, and reject future `business_date` on `POST /api/v1/sales/day-closes`.
  8. **Sheet UX details:** Replace version-conflict draft on "Reload", show delayed `Skeleton` loading state (`useDelayedLoading` / `SKELETON_DELAY_MS`), and use «مرکز» and clearer Persian labels (`dayCloseSaveAction`, `dayCloseNotMapped`, `dayCloseSearchPlaceholder`) across `sales` copy.
  9. **Left for `#1447`:** Shared tip pool recipient selection (`#4`), negative tip balance guard on reopen (`#7`), and moving `/finance/tips` -> `/sales/tips` (`#8`).
- **Why:** Resolves the high/medium/low day-close gaps from `#1437` without conflicting with the parallel `#1447` tips review branch.
- **Where applied:** `apps/api/internal/modules/sales/`, `apps/api/internal/modules/expenses/day_close.go`, `apps/api/internal/httpapi/routes.go`, `packages/core/src/api/client.ts`, `apps/web/src/features/sales/`, `apps/web/src/app/(ops)/sales/settings/`, `apps/web/src/modules/sales/manifest.ts`, `apps/web/src/lib/i18n/copy/sales.ts`, `apps/api/docs/modules/sales.md`, `docs/product/sales-tips.md`, `docs/product/README.md`.
- **Source:** recommended defaults, 2026-12-21; manovaspace/falak#1437.

### 2026-12-21 · Payment attachments in `PaymentSheet`, standalone payments, and transaction detail (#1440)

- **Decision:** Applied all recommended defaults for `#1440`:
  1. **Ownership (`owner_type = 'payment'`):** Widen `expenses.attachments.owner_type` to `('entry', 'cheque', 'payment')` with a stored generated `payment_id` column and org-scoped FK to `expenses.payments (org_id, id)` (`00123_payment_attachments.sql`). Payment attachments stay separate from entry invoices and do **not** satisfy `has_receipt` or category `field_toggles.attachment = 'required'`.
  2. **Multi-file limit:** Reuse `MaxAttachmentsPerOwner` (20) per payment, defaulting `kind = 'receipt'` with no extra kind/caption inputs during creation.
  3. **Cheque payments:** Keep payment attachments allowed when `method === 'cheque'` (e.g., signed cheque handover receipt).
  4. **Upload reliability (Option B):** Create the payment first, then upload queued files sequentially to `POST /api/v1/payments/:id/attachments`. On partial failure, lock the sheet into a retry-only state (`paymentSavedAttachFailed`) so `POST /api/v1/payments` is never re-submitted.
  5. **Post-record management (Option 1):** Render view-only preview/download chips inline in `ExpensePaymentsTimeline`, with a «جزئیات و پیوست‌ها» action opening `FinancePaymentDetailSheet` stacked on top for adding, captioning, and soft-removing attachments.
  6. **Transaction wizard & list counter:** Keep Step 1 as the only upload step during transaction creation (`paidAmount > 0`), keep `attachment_count` on list rows as `entry` attachments only, and keep payment attachments always optional.
  7. **Permissions & locking:** Gate writes with `finance.payments.record` on active, non-payroll payments in open fiscal months (`allowed_actions` emits `"attach"`); voided payments, voided entries, payroll payments, and closed fiscal periods make payment attachments read-only. Reads require `finance.entries.read` and respect payroll masking.
- **Why:** Keeps proof of payment (e.g. card-to-card screenshots, transfer slips) attached 1-to-1 to the payment record instead of mixing into entry invoices, while keeping mobile payment entry fast and resilient.
- **Where applied:** `apps/api/internal/platform/migrations/00123_payment_attachments.sql`, `apps/api/internal/modules/expenses/{attachments,attachments_presign,store_attachments,store_payments,store_entries,store,handler,allowed_actions}.go`, `apps/api/internal/modules/expenses/queries/attachments_locks.sql`, `apps/api/openapi/openapi.yaml`, `packages/core/src/api/client.ts`, `apps/web/src/features/finance/api/payment-attachments.ts`, `apps/web/src/features/finance/payments/*`, `apps/web/src/features/finance/expenses/{PaymentSheet,ExpensePaymentsTimeline,ExpenseDetailView,ExpenseDetailRelatedSheets,ExpensesPage}.tsx`, `apps/web/src/features/finance/{RecordFinancePaymentSheet,use-record-finance-payment-sheet,FinancePaymentDetailSheet,use-finance-payment-detail-sheet}.tsx`, `apps/web/src/lib/i18n/copy/finance-payments.ts`.
- **Source:** recommended defaults, 2026-12-21; manovaspace/falak#1440.

### 2026-12-21 · Tips moved into a `/sales/day-closes` sheet, permissions, and accounting/bug fixes (#1447)
- **Decision:** All recommended defaults for manovaspace/falak#1447 are adopted:
  1. **No dedicated `/finance/tips` page (Option A for v1):** Retire `/finance/tips` (temporary 307 redirect in `next.config.ts` to `/sales/day-closes`) and open Tips inside a single multi-view `ResponsiveSheet` (`TipsSheet`) from `/sales/day-closes`, inheriting the page's active site and switching views in-sheet (`balances` → `shared` / `confirm` / `result`, no stacked sheets).
  2. **Permissions (`sales.tips.payout`):** Gate the Tips UI on `sales.tips.payout` only (never `sales.day_close.read` alone) so cashiers do not see colleague tip balances. Grant `sales.tips.payout` (site-scoped) to `RoleSiteManager`.
  3. **POS/card tips payout source (v1):** Keep `tip_box` as the default payout source in `PostTipPayout` for v1 (card/POS tips require an explicit transfer into `tip_box`); optional `source money_account_id` remains a future accounting slice if needed.
  4. **Settled `0`-balance rows:** Omit `0`-balance persons from `GET /api/v1/sales/tips/balances` so settled staff do not linger in the owed list.
  5. **Tip Box cross-link:** Link `TipBoxReconcileNotice` in `/finance/accounts` to `/sales/day-closes` when the viewer holds `sales.day_close.read`.
  6. **Bug fixes & M6 components:** Source shared-pool recipients from `GET /api/v1/parties/lookup` (merged with balance persons) so shared-only sites can pay out; translate `expenses.ErrTipBoxNotFound` (`400 sales_tip_box_not_found`) and `expenses.ErrPeriodClosed` (`403 period_closed`) in `sales`; render `t("toman")` beside `PriceValue`; always show the active site; remove duplicate shared-payout CTA; use kit `Stat` and `Skeleton` delayed by `useDelayedLoading(..., SKELETON_DELAY_MS)` (`150` ms).
  7. **Deferred v1+ scope:** Whole-balance-only cash payouts stand for v1; food-in-kind (`kind: "food"`), payroll tip settlement (`money-domain-model.md §8`), `G14` dry-run split preview, and `G16` payout history remain follow-up work. Re-evaluate a dedicated `/sales/tips` register only once `G16` payout history ships.
- **Why:** Removes Finance/Sales entitlement mismatch and cashier visibility leak, fixes unpayable shared-only sites and `500` errors on closed periods / missing tip boxes, and replaces an almost-empty standalone page with a focused in-context sheet.
- **Where applied:** `apps/api/internal/modules/sales/{errors.go,handler.go,tip_payout_handler.go,tip_payout_handler_test.go}`, `apps/api/internal/httpapi/routes.go`, `apps/api/internal/modules/identity/{permissions.go,role_templates_test.go}`, `apps/web/next.config.ts`, `apps/web/src/modules/finance/manifest.ts`, `apps/web/src/features/sales/{DayClosesPage.tsx,api/tips.ts,tips/TipsSheet.tsx,tips/TipsSharedView.tsx,tips/tips-helpers.ts,tips/TipsSheet.test.tsx}`, `apps/web/src/features/finance/AccountReconcileParts.tsx`, `apps/web/src/lib/i18n/copy/{tips-payout.ts,finance-reconcile.ts}`, `docs/ui/rules.md`, `docs/flows/finance/tips-payout.md`, `docs/ui/m6-owner-review.md`.
- **Source:** recommended defaults accepted; manovaspace/falak#1447.

### 2026-12-21 · Cheques Phase 2: draft leaf editing, search/sort, attachments, and OpenAPI sync (#1446)
- **Decision:** Follow-up to `#1463` closing the remaining post-M4 cheque gaps in `#1446`:
  1. **Draft cheque-book leaf editing (`Option 2A`):** Add `PATCH /api/v1/cheques/{id}` (`updateChequeDraft`, gated by `finance.cheques.write`, `status IN ('drafted', 'received')`, refuses cheques already linked to a payment, optimistic `expected_version`, 16-digit Sayad check, `due_date >= issue_date`). Wire `ChequeEditDialog` from `ChequeDetailSheet`, and link blank leaves (`amount_minor_units <= 0`) from `PaymentChequePicker` directly to `/finance/cheques?open=<id>`.
  2. **Search & sort (`#1240`):** Remove `searchHidden` on `ChequesRegisterPage` and wire `q` and `sort` (`due_asc`, `due_desc`, `amount_desc`, `amount_asc`, `newest`, `oldest`) in `register-query.ts` and `ChequeFilters.tsx`.
  3. **General cheque attachments (`#1231`):** Enable upload (`front_photo`, `back_photo`, `sayad_screenshot`, `non_payment_certificate`, `other`) and delete in `ChequeDetailSections.tsx` for callers with `finance.cheques.write` or `finance.cheques.settle`.
  4. **OpenAPI sync:** Document `PATCH /api/v1/cheques/{id}`, `GET /api/v1/cheques` `q`/`sort`, and `GuaranteeTransitionInput` `money_account_id`/`category_id` in `apps/api/openapi/openapi.yaml` and regenerate `@falak/core` client types.
  5. **Sayad reminder (`Option 5A`):** Keep `delivered_unregistered_sayad` checking `sayad_registered_at == nil` as legacy/import safety and document it in `docs/flows/finance/cheque-calendar-and-reminders.md`.
- **Why:** Unblocks end-to-end issued cheque-book payments (leaves start at `amount_minor_units = 0` and `validateAndLockChequeForPaymentTx` requires `amount > 0`), exposes already-shipped `#1231`/`#1240` backend features in the UI, and keeps OpenAPI types aligned with the server.
- **Where applied:** `apps/api/internal/modules/expenses/{cheques,store,store_cheques,handler,handler_cheques}.go`, `apps/api/internal/modules/expenses/queries/{cheque_reads,cheque_writes}.sql`, `apps/api/openapi/openapi.yaml`, `packages/core/src/api/client.ts`, `apps/web/src/features/finance/cheques/{ChequeEditDialog,ChequeDetailSheet,ChequeDetailSections,ChequeFilters,ChequesRegisterPage,api/cheques,model/register-query}.tsx`, `apps/web/src/features/finance/expenses/PaymentChequePicker.tsx`, `apps/web/src/lib/i18n/copy/cheques.ts`, `docs/flows/finance/{cheques-register,cheque-calendar-and-reminders}.md`.
- **Source:** owner delegation to pick best option, 2026-12-21; manovaspace/falak#1446.

### 2026-12-15 · Expense renamed to transaction; one row convention
- **Decision:**
  1. **Name:** Retire "expense" in the web product vocabulary. The route is `/finance/transactions`; `/finance/expenses`, `/receipts`, and `/finance/receipts` redirect there. Components, files, hooks, copy keys, and tests use `Transaction*` / `transaction*`. The API contract keeps its legacy `/api/v1/expenses` paths and `expense_*` codes for compatibility.
  2. **Rows:** List rows have no chevron arrow. A clickable row is one whole-row press target (`Row` with `onPress` or `asChild`). Interactive rows use the same `min-h-11 py-1.5` density and control their own block padding; the app CSS removes the kit's outer block padding for interactive rows without a leading slot. Clickable desktop table rows use `TableRow interactive` + `TableRowAction`.
- **Why:** One name and one row shape across finance and the rest of the app remove a dead arrow affordance and stop rows from drifting in padding, keyboard access, and press behavior.
- **Where applied:** `apps/web/src/app/(ops)/finance/transactions/page.tsx`, `apps/web/src/features/finance/transactions/`, `apps/web/src/app/globals.css`, `apps/web/src/features/**` row components, `apps/web/src/components/**` row components, `apps/web/src/lib/i18n/copy/finance-transactions.ts`, `apps/web/next.config.ts`, `docs/flows/finance/transaction-*.md`, `docs/ui/rules.md`.
- **Source:** owner, 2026-12-15.

## Open questions for the owner

Maintained, not append-only. When a question is answered, add a dated entry above and delete the question here.

None open. The 13 questions of 2026-11-24 were answered; see the entry of that date.

### 2026-12-22 · Simplified Money Account model (expand-first)
- **Decision:** Consolidate the 7 `MoneyAccountKind` options in the create UI into 5 kinds (`bank_account`, `cash_box`, `pos_terminal`, `marketplace`, `personal`) plus composable flags:
  - `bank_card` folds into `bank_account` (optional `card_number` field).
  - `petty_cash` becomes `is_petty_cash` (requires `holder_party_id`) on `bank_account` or `cash_box`.
  - `personal` stays distinct for now because it is excluded from company cash totals (`#1461`).
  - `cash_box` keeps `is_tip_box` (requires `site_id`).
  - `pos_terminal` and `marketplace` stay distinct for inflow/day-close/settlement flows and are deprioritized on outgoing payment pickers.
- **Rollout:** Expand-first. Migration `00125_money_account_petty_flag.sql` adds `is_petty_cash boolean NOT NULL DEFAULT false`, backfills from `kind = 'petty_cash'`, and enforces `NOT is_petty_cash OR holder_party_id IS NOT NULL`. Existing rows with `kind IN ('petty_cash', 'bank_card')` remain valid and editable; the create dropdown offers the 5 canonical kinds only.
- **Payment method defaults:** `defaultPaymentMethodForAccount` picks `card_to_card` for `bank_card`, `personal`, or `bank_account` with `cardNumber`; `bank_transfer` for `bank_account` without `cardNumber`; `cash` for `cash_box`/`petty_cash`; `other` for `pos_terminal`/`marketplace`. Manual override is always allowed.
- **Source:** owner approval, 2026-12-22.

### 2026-12-22 · Keep `?transaction=<id>` in URL while transaction sheet is open
- **Decision:** Keep `?transaction=<id>` in the URL of `/finance/transactions` while the transaction detail sheet is open. Opening a sheet from the list pushes a history entry (`history.pushState` with a marker) and listens to `popstate` so mobile swipe-back / Android back and desktop Back/Forward close or reopen the sheet cleanly; switching between open items replaces the entry; closing an in-app sheet calls `history.back()` (cold deep links use `replaceState` so closing stays on the list). Extract the shared `useSheetUrlParam` hook for non-migrated sheet routes, and drop the legacy `?open=<id>` redirect in `FinanceAccountsPage` (updating `expenses/describer.go` to emit `/finance/accounts/<id>` directly).
- **Where applied:** `apps/web/src/lib/list/use-sheet-url-param.ts`, `apps/web/src/features/finance/transactions/TransactionsPage.tsx`, `apps/web/src/features/finance/transactions/use-transactions-query.ts`, `apps/web/src/features/finance/transactions/TransactionCategoriesPage.tsx`, `apps/web/src/features/finance/cheques/ChequesRegisterPage.tsx`, `apps/web/src/features/finance/cheques/books/ChequeBooksPage.tsx`, `apps/web/src/features/finance/cheques/guarantees/GuaranteesPage.tsx`, `apps/web/src/features/assets/counts/AssetCountsPage.tsx`, `apps/web/src/features/finance/use-party-list-state.ts` (`PartiesDirectoryPage`, `CurrentAccountsPage`), `apps/web/src/features/discrepancies/use-inbox-state.ts`, `apps/web/src/features/finance/FinanceAccountsPage.tsx`, `apps/api/internal/modules/expenses/describer.go`, `docs/flows/finance/transactions-list.md`, `docs/ui/rules.md`.
- **Source:** owner, 2026-12-22.

### 2026-12-24 · Interactive detail field buttons always show a trailing directional chevron
- **Decision:** Keep the no-chevron rule for list rows (`Row` / `TableRow`), and explicitly require a trailing directional chevron (`<Icon name="chevron" className="size-4 shrink-0 text-muted-foreground rtl:-scale-x-100" />`) on interactive detail fact/field buttons inside sheets that open a picker or sub-sheet (e.g., «وضعیت» in `ProviderDetailSheet`, restoring `#1438`). Static read-only `PartyFact` cells show no chevron.
- **Why:** On mobile there is no hover state; without a trailing directional chevron, an interactive field styled like surrounding `PartyFact` cells looks read-only.
- **Where applied:** `docs/ui/rules.md`, `apps/web/src/features/finance/ProviderDetailSheet.tsx`, `apps/web/src/features/finance/ProviderStatusSheet.test.tsx`.
- **Source:** owner decision, 2026-12-24.

### 2026-12-26 · Per-module discrepancies routes replace unified `/discrepancies`
- **Decision:** Remove the unified `/discrepancies` route, its `ModuleLauncher` tile, and its orphaned global `AppDrawer` entry. Each producing module owns its own discrepancies section and route — `/finance/discrepancies`, `/inventory/discrepancies`, `/sales/discrepancies`, and `/assets/discrepancies` — gated on `discrepancies.read` inside that module's manifest so users stay inside the module navbar and drawer. All four routes reuse the single `DiscrepanciesPage` component (via `lockedModule`) and the single `/api/v1/discrepancies` backend (no data denormalization). Contextual links stay inside their module; offboarding links resolve through `discrepancyModuleForKind`; notification bell items open `DiscrepancyDetailSheet` directly in `AppShell`. On `/` (`workspace`), remove the unified `discrepancies` row from `ATTENTION_SCOPES.workspace` and render the permitted modules + organization in `AppDrawer` (with no `switchModule` chevron and no literal `"Falak"` fallback wordmark next to `tenantName`). Supersedes item 1A of the 2026-12-20 decision (`#1443`).
- **Why:** Opening the `/` mobile drawer showed a lone `مغایرت‌ها` item under a stray divider next to a `Falak فلک` bilingual header, and jumping to `/discrepancies?module=<key>` kicked users out of their active module shell.
- **Where applied:** `apps/web/src/app/(ops)/{finance,inventory,sales,assets}/discrepancies/page.tsx` (added), `apps/web/src/app/(ops)/discrepancies/page.tsx` (removed), `apps/web/src/features/discrepancies/`, `apps/web/src/modules/{finance,inventory,sales,assets}/manifest.ts`, `apps/web/src/shell/{AppShell,AppDrawer,ModuleLauncher,NotificationsSheet}.tsx`, `apps/web/src/lib/{access,navigation,attention}.ts`, `apps/web/src/features/{finance,sales,assets,org,notifications}/`, `docs/ui/rules.md`.
- **Source:** owner decision, 2026-12-26.

### 2026-12-26 · Hide blank drafted cheque-book leaves by default on `/finance/cheques`
- **Decision:** Update the 2026-12-08 register default: keep `status=all`, but pass `exclude_blank=true` on `GET /api/v1/cheques` by default for the issued register so unused blank cheque-book leaves (`status = 'drafted' AND amount_minor_units = 0 AND payee_party_id IS NULL`) are hidden from the main list. Filled-out `drafted` cheques remain visible. Add a «نمایش برگ‌های خام» (`?show_blank=1`) toggle in the filter sheet, and automatically include blank leaves when filtering by `status=drafted` or viewing a book via `?book=<id>`.
- **Why:** Creating a cheque book pre-inserts all `leaf_count` blank leaves as `drafted` rows with zero amount and the book's receipt date, which flooded the top of `/finance/cheques`.
- **Where applied:** `apps/api/internal/modules/expenses/{cheques,handler_cheques,store_cheques}.go`, `apps/api/internal/modules/expenses/queries/cheque_lists.sql`, `apps/api/openapi/openapi.yaml`, `packages/core/src/api/generated/`, `apps/web/src/features/finance/cheques/{model/register-query,ChequeFilters}.ts(x)`, `apps/web/src/lib/i18n/copy/cheques.ts`, `docs/flows/finance/cheques-register.md`.
- **Source:** owner, 2026-12-26.

### 2026-12-27 · `EntityStatusSheet` drops radio cards for a single toggle action button
- **Decision:** In `EntityStatusSheet` (used by providers, accounts, parties, and transaction categories), remove the two `SelectableOptionCard` radio rows («فعال» / «غیرفعال») and disabled-until-changed draft state. The sheet now shows a compact current-status row («وضعیت فعلی» + `ToneBadge`), the relevant contextual `Alert` for the opposite state (deactivation warning + optional open-balance reassurance when active; reactivation hint when inactive), inline error alerts, and one enabled footer toggle action button beside «انصراف» (destructive deactivate when active; primary activate when inactive). Removed unused `radioName`, `activeDescription`, and `inactiveDescription` props and their 8 copy keys.
- **Why:** The two radio cards added unnecessary clutter and showed a confusing disabled button matching the current state. Supersedes the radio-card layout from `#1438` while keeping the sheet, consequence copy, and inline error handling.
- **Where applied:** `apps/web/src/features/finance/{EntityStatusSheet,ProviderStatusSheet,FinanceAccountDetailSheet}.tsx`, `apps/web/src/features/finance/parties/PartyDetailSheet.tsx`, `apps/web/src/features/finance/transactions/CategoryDetailContent.tsx`, `apps/web/src/lib/i18n/copy/{common,finance-parties,finance-accounts,finance-categories}.ts`, and the four status sheet test suites.
- **Source:** owner, 2026-12-27.
