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
- **Where applied:** `apps/web/src/lib/i18n.tsx` (`noStockInLocation`, `actionFailedFallback`, `receiveSuccess`, `noItemsYet`); `features/inventory/EmptyStates.tsx`; `features/finance/expenses/ExpenseListEmpty.tsx`.
- **Source:** owner, Fryto Ops era, carried into Falak.

### 2026-11-09 · Workspace of modules chosen from three options
- **Decision:** The Falak structure is "Workspace of modules": the first screen lists the modules, one card per module.
- **Why:** The owner chose it from three clickable options. The business state and the next action sit on one screen.
- **Where applied:** `/` launcher (`apps/web/src/components/ModuleLauncher.tsx`, `components/ModuleGrid.tsx`). Not built yet: the module cards with live figures and states (on, off, not in plan, limit reached), the 248 px rail and the phone dock from the spec. The launcher shows enabled modules only.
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
- **Where applied:** `apps/web/src/components/SubscriptionNotice.tsx`, `shared/errors.ts`; payroll in the API. Not built: Jalali payroll periods, member phone and email.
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
- **Where applied:** `apps/web/src/features/finance/expenses/ExpenseDetailDialog.tsx`, `ExpenseHistoryView.tsx`, `ExpenseRevisionView.tsx`, `features/finance/expenses/ExpenseRow.tsx`; `docs/archive/2026-11-15-expense-edit-and-history.md`.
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
- **Where applied:** `apps/web/src/features/finance/expenses/ExpenseDetailDialog.tsx`; `components/wizards/EntityPicker.tsx`; `features/finance/expenses/PaymentSheet.tsx`, `VoidPaymentSheet.tsx`; manovaspace/falak#317.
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
- **Where applied:** `apps/web/src/components/AppShell.tsx`; manovaspace/falak#326.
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
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; `components/loading/min-skeleton.ts`; `features/finance/expenses/ExpenseDetailDialog.tsx`; manovaspace/falak#347.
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
- **Where applied:** `apps/web/src/features/finance/expenses/ExpensesToolbar.tsx`, `expense-provider-filter.ts`; `apps/web/src/components/PickerPagination.tsx`; `docs/flows/finance/expenses-list.md`.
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
  - Flow specs covered: `docs/flows/finance/home.md`, `docs/flows/finance/expenses-list.md`, `docs/flows/finance/expense-create.md`, `docs/flows/finance/expense-edit-and-history.md`, `docs/flows/finance/expense-pay.md`, `docs/flows/finance/accounts-and-providers.md`, `docs/flows/finance/categories.md`, and `docs/flows/org/members-and-invite.md` (`docs/flows/finance/account-reconcile.md` remains an M2 draft under `#532`).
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

## Open questions for the owner

Maintained, not append-only. When a question is answered, add a dated entry above and delete the question here.

None open. The 13 questions of 2026-11-24 were answered; see the entry of that date.
