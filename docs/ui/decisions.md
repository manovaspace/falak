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
- **Where applied:** `apps/web/src/lib/i18n.tsx` (`noStockInLocation`, `actionFailedFallback`, `receiveSuccess`, `noItemsYet`); `components/inventory/EmptyStates.tsx`; `components/expenses/ExpenseListEmpty.tsx`.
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
- **Where applied:** `apps/web/src/components/SubscriptionNotice.tsx`, `lib/errors.ts`; payroll in the API. Not built: Jalali payroll periods, member phone and email.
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
- **Where applied:** `apps/web/src/components/expenses/ExpenseDetailDialog.tsx`, `ExpenseHistoryView.tsx`, `ExpenseRevisionView.tsx`, `components/expenses/ExpenseRow.tsx`; `docs/archive/2026-11-15-expense-edit-and-history.md`.
- **Source:** owner request; `docs/archive/2026-11-15-expense-edit-and-history.md` (Decisions table).

### 2026-11-15 · Timestamps print in Asia/Tehran
- **Decision:** Movement, inventory and audit timestamps print in `Asia/Tehran`, not in the viewer's time zone.
- **Why:** Owner decision for the business zone. The PR author's call, accepted in the audit wave.
- **Where applied:** `apps/web/src/lib/format-date.ts` (`BUSINESS_TIME_ZONE`); PRs #252, #253.
- **Source:** owner; manovaspace/falak#252, manovaspace/falak#253.

### 2026-11-15 · Adjust wizard colours: surplus is primary, shortage is destructive
- **Decision:** In the adjust wizard, a surplus uses the tenant primary colour; a shortage uses destructive. Stock badges and confirm dialogs use tenant semantic colours, never palette colours.
- **Why:** Owner decision; a tenant palette never reaches Tailwind palette colours.
- **Where applied:** `apps/web/src/components/wizards/AdjustWizard.tsx`; `components/no-raw-palette.test.ts`.
- **Source:** owner; manovaspace/falak#253.

### 2026-11-15 · A filter chip removes its whole filter
- **Decision:** A filter chip removes its whole filter when clicked. The active period is always a removable chip.
- **Why:** Owner feedback on the period filter; the chip is the thing the user sees.
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; `apps/web/src/components/ActivityFilters.tsx`; manovaspace/falak#252.
- **Source:** owner; manovaspace/falak#252.


### 2026-11-16 · List pages: add button, sticky search, filter sheet, count in placeholder
- **Decision:** FAB below `lg`, labelled header button from `lg`. Search is sticky. The filter icon opens a sheet; only active filters show as removable chips in one scrolling row. `FilterPillBar` is rejected for new pages. No count line; the count lives in the search placeholder and follows the filtered total. Inventory, Catalog and Audit still use pills (open question 1).
- **Why:** Owner's list rules. Pill rows crowded the phone; the sheet keeps the search and the chips visible.
- **Where applied:** `apps/web/src/components/page/ListPage.tsx`, `components/ListToolbar.tsx`, `components/Sheet.tsx`; manovaspace/falak#292, manovaspace/falak#296. Receipts (now expenses) moved from the pill row back to the sheet in #292.
- **Source:** owner; manovaspace/falak#292, manovaspace/falak#296.

### 2026-11-20 · Expense detail, edit and history: one sheet; shared picker; footer order
- **Decision:** Expense detail, edit, history and revision are one full sheet with in-sheet navigation; closing resets to detail. Payer, receiver and category pickers share one bottom-sheet picker, not a page. Cancel is secondary, one primary action (destructive for void). Expense and payment dates use the wheel picker.
- **Why:** Stacked sheets lost scroll and focus.
- **Where applied:** `apps/web/src/components/expenses/ExpenseDetailDialog.tsx`; `components/wizards/EntityPicker.tsx`; `components/PaymentSheet.tsx`, `VoidPaymentSheet.tsx`; manovaspace/falak#317.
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
- **Where applied:** `apps/web/src/components/ListToolbar.tsx`; `components/loading/min-skeleton.ts`; `components/expenses/ExpenseDetailDialog.tsx`; manovaspace/falak#347.
- **Source:** owner; manovaspace/falak#347.

### 2026-11-22 · Sign-in is a plain form; Google sign-in shown
- **Decision:** Sign-in is a plain mobile-and-password form. The Google button is shown on the login and invitation pages; an email invitation is accepted with Google only when the address matches.
- **Why:** Owner decision for the sign-in step until OAuth lands; Google is wired now.
- **Where applied:** `apps/web/src/components/LoginPage.tsx`; `components/me/SignInMethods.tsx`; manovaspace/falak#352, manovaspace/falak#370.
- **Source:** owner; manovaspace/falak#352, manovaspace/falak#370.

### 2026-11-22 · Invitations are the gate; an invited member needs a Falak role
- **Decision:** Invitations and seats follow the accounts plan. An invited member needs a Falak role the inviter can assign, never owner, admin or developer.
- **Why:** Invitations and seats follow the accounts plan decided on 2026-11-22.
- **Where applied:** `apps/web/src/components/members/MembersPage.tsx`; manovaspace/falak#371.
- **Source:** owner; manovaspace/falak#371; `docs/accounts-and-access.md`.

### 2026-11-23 · Demo-only quick sign-in buttons come back
- **Decision:** Demo-only quick sign-in buttons are back on the demo login page, one per role, server-side. They never appear in production.
- **Why:** Owner reversed the removal in #352 for the demo; the shared password no longer sits in browser code.
- **Where applied:** `apps/web/src/components/LoginPage.tsx`; manovaspace/falak#392.
- **Source:** owner; manovaspace/falak#392.

## Open questions for the owner

Maintained, not append-only. When a question is answered, add a dated entry above and delete the question here.

Each question carries the agent's recommendation (2026-11-24). A recommendation is not a decision: the owner confirms or changes it, then it becomes a dated entry above.

1. **Pill row on Inventory, Catalog and Audit.** Convert items, locations, catalog and audit to the filter sheet with active chips?
   - Context: `ListPage` rule (2026-11-16) rejects `FilterPillBar` for new pages; these pages still use it.
   - Options: (a) convert all four to the sheet and chips; (b) keep pills on these pages only.
   - Recommended: (a). One list pattern with no exceptions; the kit filter sheet exists, and pills take a full row on phone even when no filter is set.
   - Shows at: `/inventory/items`, `/inventory/locations`, `/inventory/catalog`, `/org/audit`.
2. **Item filter in history.** Keep `/inventory/history/items` as a page, or move it into a full-screen sheet?
   - Context: review U4 asked for a sheet with a sticky confirm button; the page is the picker today.
   - Options: (a) keep the page; (b) move into the shared picker sheet.
   - Recommended: (b). The wizards already use the shared picker; the user stays on history and the back button cannot break.
   - Shows at: `/inventory/history/items`.
3. **Module homes.** Summary pages (2026-11-15 delegated choice) and workspace cards with live figures (2026-11-09 spec) are not built; homes are tile grids. Which first?
   - Context: the spec needs `GET /api/v1/modules` figures and summary endpoints.
   - Options: (a) summary pages first; (b) module cards with figures first; (c) keep tile grids.
   - Recommended: (c), plus one "needs attention" strip under the tiles on each module home (unpaid expenses, items below stock, pending invitations). It gives most of a summary page and answers U16. Workspace cards with figures wait: they need a figures endpoint per module.
   - Shows at: `/`, `/inventory`, `/finance`, `/people`.
4. **Navigation target.** The 2026-11-09 spec drew a 248 px rail and a phone dock (Workspace, up to three modules, Me). Code has the header and module bar on desktop and the current module's pinned sections on phone. Keep today's shell or build the spec?
   - Context: the spec was superseded in part by #230 (2026-11-11), which removed the rail and dock.
   - Options: (a) keep today's shell; (b) build the rail and dock.
   - Recommended: (a). #230 removed the rail and dock on purpose and today's shell works; rebuilding costs a lot for little gain.
   - Shows at: every route (shell).
5. **Confirm dialog order.** `components/Dialog.tsx` `ConfirmDialog` renders the action before cancel; sheet footers put the primary last. Align confirm dialogs to the sheet order?
   - Options: (a) align to sheet order; (b) keep dialog order.
   - Recommended: (a). One order for every button row (cancel first, action last); a small change in one component plus a test.
   - Shows at: destructive confirms (for example `components/wizards/MovementWizard.tsx` exit confirm).
6. **Two role systems.** Tiers (owner, admin, member) and product roles (Owner, Admin, and others) look alike on members and roles (review 4.1, U9). Merge them as the 2026-11-15 delegated choice suggests, with an ADR and migration?
   - Options: (a) merge; (b) keep both and relabel tiers.
   - Recommended: (b) now: rename the tier (for example «سطح دسترسی سازمان», organization access level) and show it apart from roles. Merging needs an ADR, a data migration and auth changes on a live system; revisit only if the confusion survives the rename.
   - Shows at: `/org/members`, `/org/roles`.
7. **Finance home.** Review U5 asked to open expenses directly because finance had one section. Finance now has four sections (expenses, accounts, providers, categories in `apps/web/src/modules/finance/manifest.ts`), so the premise is gone. Keep the home?
   - Options: (a) keep the home tile grid; (b) open expenses directly.
   - Recommended: (a). With four sections the tile grid earns its place; it gets the "needs attention" strip from question 3.
   - Shows at: `/finance`.
8. **Payroll month.** The payroll month is Gregorian; the owner chose Jalali periods. Needs a domain design. Schedule it?
   - Options: (a) schedule the design now; (b) defer.
   - Recommended: (a). Every payroll record saved on Gregorian months is data to convert later; the cost only grows.
   - Shows at: `/people/payroll`.
9. **Member names.** Members without a name show an id fragment (U8). The owner chose phone or email, which needs storage. Schedule it?
   - Options: (a) schedule the storage change; (b) show phone only when present.
   - Recommended: (a), showing the first of name, phone, email and never the id. Invitations go by phone, so the phone is usually known.
   - Shows at: `/org/members`, `/org/audit`.
10. **Undo.** The 2026-11-09 spec promised "success toast with undo". The app bans toasts and has no undo. Drop undo for good?
    - Options: (a) drop undo; (b) add undo for the APIs that support void.
    - Recommended: (a). Stock and money mistakes are fixed by a new record that leaves a trace (adjust, expense edit history); undo would need a banned toast and a timed reversal API. Success steps can link to the right correction flow.
    - Shows at: wizard success steps (`components/wizards/MovementWizard.tsx`).
11. **Open review items.** U14 (nested interactive controls in expense rows, axe) and U16 (empty area under home tiles, use it for "needs attention"). Fix now or schedule?
    - Options: (a) fix now; (b) schedule.
    - Recommended: fix U14 now (accessibility bug, small fix); fold U16 into question 3's "needs attention" strip.
    - Shows at: `/finance/expenses`, `/`.
12. **Module toggles, upgrade requests and the launcher.** The 2026-11-09 decisions say owners turn modules on and off and request upgrades, and the launcher shows every module with its state. The API has it all; the web shows only enabled modules and has no toggle, no upgrade request and no copy for `module_not_in_plan`. Build it on `/` and `/org/plan`?
    - Options: (a) build module states, toggles and upgrade request in the web; (b) keep the launcher to enabled modules and do it only on `/org/plan`; (c) keep it console-only.
    - Recommended: (b). Shift staff open `/` daily and should not see locked modules; owners manage modules on `/org/plan`. Add the `module_not_in_plan` copy in the same work.
    - Shows at: `/`, `/org/plan`.
13. **Ids in list URLs.** The expenses `account` and `provider` filters are written as ids, which breaks the "words, never ids" URL rule. Give accounts and providers slugs, or accept ids for them?
    - Options: (a) add slugs; (b) accept ids for parties.
    - Recommended: (b). Accounts and providers are user-created and renamed; slugs from Persian names are unreadable once encoded and need a migration. Keep words for fixed values (status, sort, category) and add the exception to the rule.
    - Shows at: `/finance/expenses?account=…`, `/finance/expenses?provider=…`.
