---
id: sales/day-close
module: sales
personas: [owner, admin, site_manager, cashier, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/sales/day-closes]
permissions: [sales.day_close.read, sales.day_close.write, sales.day_close.close, sales.day_close.reopen, sales.channels.read, finance.accounts.read, parties.read]
entitlement: sales
status: draft
---

# Day close per site and business date

> Proposed M2 flow spec and layout draft for owner review (#532). Copy uses catalog keys only (`dayClose.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Record and finalize one business day of sales, cash-box count, tip-box count, and per-method tips for a single site (`sales.day_closes` unique per `(org_id, site_id, business_date)`). Closing locks the day, posts `in` revenue entries (`sales`) per mapped money account, posts `held_for_others` tip entries, takes the valuation snapshot, and creates an adjustment entry plus a `cash_over_short` discrepancy when counted cash differs from expected cash. Reopening is permission-gated, requires a reason, appends a revision, and reverses prior postings so the day can be corrected and re-closed.

Users by role (from `AGENTS.md` and `docs/design/2026-11-27-iam-design.md`):

- **Developer:** Full org-wide access (`sales.day_close.read`, `.write`, `.close`, `.reopen`) when `sales` is enabled.
- **Owner:** Full org-wide read, create/edit open day closes, close, and reopen across all sites.
- **Admin:** Same org-wide day-close access as Owner.
- **Site manager:** Site-scoped read, create/edit, close, and reopen for assigned sites only (`AllowedScopes`). Cannot view or act on other sites.
- **Cashier:** Site-scoped create/edit of open day closes (`sales.day_close.write`, `sales.day_close.read` within assigned site). Whether Cashier also holds `sales.day_close.close` is an open owner question.
- **Accountant:** Proposed read-only access (`sales.day_close.read`) across sites to verify bank, POS, and marketplace settlements; cannot edit, close, or reopen. (Pending owner confirmation.)
- **Supervisor:** Hidden (no `sales.day_close.*` permissions).
- **Staff:** Hidden (no `sales.day_close.*` permissions).

## Entry points

- Workspace launcher `/` -> `sales` module tile (when `sales` entitlement is enabled and user holds `sales.day_close.read`) -> `/sales/day-closes` (or `/sales` overview tile `sales.nav.dayCloses`).
- Needs-attention strip on `/` or `/sales` (if open/unclosed day closes are surfaced there; see owner questions).
- Direct URL `/sales/day-closes` (with optional `?site=<id>&from=<date>&to=<date>&status=<open|closed>&open=<id>`).

## Steps

1. **Open list (`/sales/day-closes`):** User views day closes for permitted sites, newest `business_date` first. Multi-site org-scoped users can filter by `site` and Jalali `business_date` range or `status` (`open` | `closed`) via `FilterSheet`, and search by site or note via sticky `SearchInput`.
2. **Start or open a day close:**
   - Tap `dayClose.new` (FAB on phone/tablet `< lg`; header button on desktop `>= lg`) to open the `full` `Sheet` for a new `(site_id, business_date)`, OR tap an existing row to open its `full` `Sheet`.
   - Select `site` (auto-selected and read-only for single-site orgs or single-site-scoped users) and `business_date` (Jalali date-only picker, defaulting to the current business date computed from `Asia/Tehran` time and the site's effective `business_day_cutoff`).
3. **Enter sales lines (`dayClose.salesSection`):**
   - For each active channel (`sales.channels`) and payment method (from `GET /api/v1/sales/payment-methods`), enter `amount` (whole toman) and optional `order_count`.
   - The sheet displays live subtotals per channel, per payment method, and `dayClose.totalSales`.
4. **Count cash box (`dayClose.cashBoxSection`):**
   - Review `opening_cash` (pre-filled from the site cash box's derived balance; editable if permitted) and system cash movements for that business date (`cash_sales`, `cash_in`, `cash_out`).
   - Review computed `expected_cash = opening_cash + cash_sales + cash_in - cash_out`.
   - Enter `counted_cash`. The sheet computes and highlights `over_or_short = counted_cash - expected_cash` (`dayClose.overShortZero`, `dayClose.overShortSurplus`, or `dayClose.overShortShortage`).
5. **Enter tips and count tip box (`dayClose.tipsSection`):**
   - For each payment method with tips, enter `tips_amount` and optionally split across one or more `person` parties or `dayClose.tipSplitShared` (`"shared"`).
   - Review `tip_box_opening_cash` and `tip_box_expected_cash`, and enter `tip_box_counted_cash`.
6. **Save draft/open state (`dayClose.saveAction`):**
   - Tapping `dayClose.saveAction` creates (`POST /api/v1/sales/day-closes`) or updates (`PATCH` / `PUT` with `expected_version`) the open day close, appending a revision without posting ledger/money entries yet. Inline saved notice (`dayClose.savedOpen`) appears in the sheet.
7. **Close day (`dayClose.closeAction`):**
   - User with `sales.day_close.close` taps `dayClose.closeAction`.
   - API validates that every active payment method / marketplace channel used in `day_close_lines` has a configured money-account mapping for that site (if missing, returns `400` naming the unmapped method).
   - API posts `in` entries (`sales` nature) per money account at `occurred_at` = end of `business_date`, posts `held_for_others` tip entries, takes the valuation snapshot (USD and 18k gold), posts an `adjustment` entry + `cash_over_short` discrepancy if `over_or_short != 0`, and locks the day close (`status = closed`).
   - Sheet transitions in-place to the read-only **Closed** state and shows inline saved notice `dayClose.closedSuccess` (with a link to the opened discrepancy if `over_or_short != 0`).
8. **View revisions or reopen (`dayClose.historyAction` / `dayClose.reopenAction`):**
   - Inside the same `full` `Sheet`, tapping `dayClose.historyAction` switches to the revision timeline view (`open`, `edited`, `closed`, `reopened`).
   - A user with `sales.day_close.reopen` on a `closed` day taps `dayClose.reopenAction`, enters a required `reopen_reason` in a confirm `Sheet` / `AlertDialog` (cancel first, confirm last), and submits.
   - API reverses prior posted sales, tip, and adjustment entries (system `reversal`), voids/re-evaluates the linked `cash_over_short` discrepancy, appends a revision, and returns the day close to `open` (reopened) state so fields become editable again.

## States

- **Loading:** List shows row skeletons (minimum display duration, no flash). Opening a day-close sheet shows form skeletons until detail, channels, payment methods, and site cash/tip box defaults resolve.
- **Empty:** No day closes exist for the permitted sites/filter. List renders `EmptyState` with `dayClose.emptyTitle`, `dayClose.emptyHint`, and `dayClose.new` CTA when `sales.day_close.write` is held. No-match filter state renders `dayClose.noMatch` + `common.clearFilters`.
- **Error:**
  - List or detail load failure: `InlineLoadError` with `common.retry`.
  - Duplicate `(site_id, business_date)` on create (`409`): inline alert `dayClose.duplicateDate` with a direct link to open the existing day close for that site and date.
  - Missing payment-method or marketplace money-account mapping on close (`400`): inline error `dayClose.missingAccountMapping` naming the unmapped method/channel.
  - Optimistic concurrency conflict (`409` on stale `expected_version`): inline error `dayClose.versionConflict` prompting reload of latest values.
  - Edit attempted while `closed` (`409`): inline error `dayClose.alreadyClosed`.
  - Subscription read-only / `forbidden` / `module_not_enabled`: handled via `SubscriptionNotice` or shell gate (`errors.moduleNotEnabled`, `errors.forbidden`).
- **Ready (Open):** Day close is `open`; editable fields accept input for holders of `sales.day_close.write`; live totals (`totalSales`, `expected_cash`, `over_or_short`, `tip_box_expected_cash`) recalculate as user types.
- **Saved (Open):** Inline banner `dayClose.savedOpen` inside sheet; version increments; list row refreshes.
- **Closed:** `status === "closed"`. All form inputs become `read-only`; `dayClose.saveAction` and `dayClose.closeAction` are hidden; header/footer displays closed metadata (`closed_at` in `Asia/Tehran`, `closed_by`), valuation snapshot summary (USD and 18k gold), posted entry refs, and any generated `cash_over_short` discrepancy link. `dayClose.reopenAction` is shown when `sales.day_close.reopen` is in `allowed_actions`.
- **Reopened:** Day close returns to `open` with `reopened_at`, `reopened_by`, and `reopened_reason` displayed in a visible notice banner (`dayClose.reopenedBanner`) above the form so the editor sees why it was reopened before editing and re-closing.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Site | `dayClose.site` | Required | `sales.day_close.read` / `.write` scoped to `AllowedScopes`; multi-site vs single-site | `hidden` for single-site orgs; `read-only` when user has 1 permitted site or day close already exists; `editable` on new day close when user has >1 permitted site |
| Business date | `dayClose.businessDate` | Required | `sales.day_close.write` on site; unique per `(site, date)` | `editable` (Jalali date-only picker) on new open day close; `read-only` once created or `closed` |
| Effective cut-off hint | `dayClose.cutoffHint` | Derived | Organization `business_day_cutoff` or site override (#525) | `hidden` unless changed from default `04:00` (per #525 / money §17); `read-only` when non-default |
| Sales line: channel | `dayClose.channel` | Required per line | `sales.channels.read` + `sales.day_close.write` | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role |
| Sales line: payment method | `dayClose.paymentMethod` | Required per line | `GET /api/v1/sales/payment-methods` + `sales.day_close.write` | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role |
| Sales line: amount | `dayClose.lineAmount` | Required per line | `sales.day_close.write` on site | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role |
| Sales line: order count | `dayClose.orderCount` | Optional | `sales.day_close.write` on site | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role |
| Cash box: opening cash | `dayClose.openingCash` | Required | `sales.day_close.write` + `finance.accounts.read` on site | `editable` while `open` for `.write` (pre-filled from derived cash box balance); `read-only` when `closed` or read-only role; `hidden` if user lacks cash-count read? (see Owner questions) |
| Cash box: system cash in/out & expected cash | `dayClose.expectedCash` | Derived | Computed server-side (`opening + cash_sales + cash_in - cash_out`) | `read-only` for all permitted viewers while `open` and `closed` |
| Cash box: counted cash | `dayClose.countedCash` | Required before close | `sales.day_close.write` on site | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role |
| Cash box: over or short | `dayClose.overShort` | Derived | Computed (`counted_cash - expected_cash`) | `read-only` for all permitted viewers; links to discrepancy when `closed` and `!= 0` |
| Tips: amount per method | `dayClose.tipsAmount` | Optional | `sales.day_close.write` on site | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role |
| Tips: split (person / shared) | `dayClose.tipSplit` | Optional | `sales.day_close.write` + `parties.read` (names only) | `editable` while `open` for `.write`; `read-only` when `closed` or read-only role; party sensitive contact/payment fields stay `hidden` / `half-hidden` |
| Tip box: opening / expected / counted | `dayClose.tipBoxCount` | Optional / Required if tip box active | `sales.day_close.write` on site | Opening & expected `read-only` (or opening `editable` like cash box); counted `editable` while `open` for `.write`; all `read-only` when `closed` |
| Valuation snapshot (USD, 18k gold) | `dayClose.valuationSnapshot` | Derived on close | Recorded on close (#529, #497) | `hidden` while `open`; `read-only` once `closed` |
| Mapped money account ref | `dayClose.mappedAccount` | Derived | `finance.accounts.read` on site | `read-only` when `finance.accounts.read` is held (card/IBAN `half-hidden` without `parties.sensitive.read`); `hidden` without `finance.accounts.read` |
| Reopen reason | `dayClose.reopenReason` | Required on reopen | `sales.day_close.reopen` on site | `hidden` until reopen dialog opens; `editable` (required) in reopen confirm; `read-only` in reopened banner and history |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu trigger, module icon, dayClose.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with total count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow (site, status, date range; shown only when active)
│   ├── DayCloseCardList (AdaptiveEntityTable mobile cards: site, Jalali business_date, status badge, totalSales, overShort badge)
│   └── InfiniteScrollTrigger / ShowMoreButton
├── FloatingActionButton (dayClose.new; shown when sales.day_close.write is held)
└── DayCloseFullSheet (opens on row tap or FAB)
    ├── SheetHeader (close X, dayClose.sheetTitle, dayClose.historyAction icon)
    ├── ReopenedBanner / ClosedSummaryBanner (conditional)
    ├── InlineAlert (errors or saved notice)
    ├── ContextSection (site selector, Jalali business_date picker, conditional cutoffHint)
    ├── SalesLinesSection (stacked channel + payment_method cards, amount, optional order_count, totalSales summary)
    ├── CashBoxSection (opening, cash movements summary, expected_cash, counted_cash, over_or_short readout)
    ├── TipsAndTipBoxSection (tips per method + person/shared split; tip_box opening/expected/counted)
    ├── ClosedArtifactsSection (valuation snapshot, posted entries, linked discrepancy; shown when closed)
    └── StickySheetFooter (secondary: dayClose.saveAction or common.cancel | primary: dayClose.closeAction or dayClose.reopenAction)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, module icon, dayClose.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with total count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow
│   ├── DayCloseCardList (2-column adaptive card grid for day close summaries)
│   └── InfiniteScrollTrigger / ShowMoreButton
├── FloatingActionButton (dayClose.new; shown when sales.day_close.write is held)
└── DayCloseFullSheet
    ├── SheetHeader (close X, dayClose.sheetTitle, dayClose.historyAction icon)
    ├── ReopenedBanner / ClosedSummaryBanner (conditional)
    ├── InlineAlert (errors or saved notice)
    ├── ContextRow (site + Jalali business_date side by side, cutoffHint)
    ├── SalesLinesSection (compact multi-field rows: channel, payment_method, amount, order_count + subtotal)
    ├── TwoColumnCountsRow
    │   ├── CashBoxSection
    │   └── TipBoxSection
    ├── TipsSplitSection (per-method tips and person/shared allocations)
    ├── ClosedArtifactsSection (shown when closed)
    └── StickySheetFooter (secondary first | primary last)
```

### 1440 px (desktop)

```text
AppShell
├── Breadcrumb (sales.title -> dayClose.title)
├── ShellHeader (dayClose.title, allModules launcher, OrgWorkspaceSwitcher, notification bell, user menu)
├── ModuleNavbar (sales sections)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── PageHeaderActions (primary button: dayClose.new; no FAB)
│   ├── StickySearchToolbar (SearchInput with total count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow
│   ├── DayCloseDataTable (AdaptiveEntityTable, <= 5 Essential columns: Jalali business_date, site, status, totalSales, overShort; Standard: closed_at/by)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DayCloseFullSheet (wide sheet / side-by-side detail + history navigation inside one Sheet)
    ├── SheetHeader (close X, dayClose.sheetTitle, dayClose.historyAction icon)
    ├── ReopenedBanner / ClosedSummaryBanner (conditional)
    ├── InlineAlert (errors or saved notice)
    ├── ContextHeader (site, Jalali business_date, status badge, cutoffHint)
    ├── SalesLinesTable (channel, payment_method, amount, order_count, mapped account hint, totals footer)
    ├── TwoColumnCountsGrid
    │   ├── CashBoxCard (opening, cash_sales, cash_in, cash_out, expected, counted, over_or_short)
    │   └── TipBoxAndTipsCard (tips per method + split rows; tip_box opening, expected, counted)
    ├── ClosedArtifactsGrid (valuation snapshot + posted entries + linked cash_over_short discrepancy)
    └── SheetFooter (secondary first | primary last)
```

## Money and time rules

- **Business date attribution & cut-off hour (Money §17, §21; #525):** `business_date` is a civil `date` in `Asia/Tehran` (`+03:30`, no DST) computed from `occurred_at` using the site's effective `business_day_cutoff` (organization default `04:00`, optional per-site override). A sale at `01:30` belongs to the previous calendar day. The cut-off setting stays hidden in UI unless changed from `04:00`.
- **Day close as source fact & summary vs itemized (Money §17, §17.1; #529):** One day close per `(org_id, site_id, business_date)`. Summary day closes and itemized orders never both feed revenue for the same site and business date.
- **Closed payment methods, open channels & account mapping (Money §17.1; #524, #529):** Payment methods come from the closed 9-value enum (`GET /api/v1/sales/payment-methods`); channels come from `sales.channels`. Closing posts one `in` entry (`nature = sales`) per mapped money account with `source_module = 'sales'`, `source_type = 'day_close'`, `source_id`, `source_version`, and `occurred_at` = end of `business_date`.
- **Cash box expected balance & over/short (Money §15, §17; #530):** `expected_cash = opening_cash + cash_sales + cash_in - cash_out` for that site and business date. When `counted_cash != expected_cash`, closing posts an `adjustment` entry on the site cash box and opens a `cash_over_short` discrepancy assigned to `site_manager`. Never hard-blocks close.
- **Tips & separate tip box (Money §8, §17; #530):** Tips post `in` entries with `nature = held_for_others` (never `sales` or `staff`) into the site's tip box (cash tips) or receiving account (card/non-cash tips), tagged to a person party or `"shared"`. The tip box is counted separately from the cash box.
- **Valuation snapshot (Money §16; #529, #497):** Closing records USD and 18k gold per gram equivalents at `occurred_at`; later rate changes never alter a closed day's stored valuation.
- **Edit, lock, revisions & reopen (Money §13; #529, #530):** Editable while `open` with optimistic concurrency (`expected_version`, `409` on conflict); locked when `closed`; reopening requires `sales.day_close.reopen` + a required reason, writes a revision, reverses posted sales/tip/adjustment entries, and voids/re-evaluates the linked discrepancy.
- **Date/time display (Money §21):** `business_date` uses a Jalali date-only picker (`date`); `closed_at`, `reopened_at`, and revision timestamps are `timestamptz` shown in `Asia/Tehran` with Persian digits on `fa` and Latin digits sent to the API.

## Owner questions

1. **Owner question:** Should `cashier` be allowed to finalize (`sales.day_close.close`) a day close, or only save an open day close (`sales.day_close.write`) for the `site_manager` to review and close?
2. **Owner question:** Should `accountant` have read-only access (`sales.day_close.read`) to day closes to verify bank, POS, and marketplace settlements?
3. **Owner question:** When closing a day where `over_or_short != 0`, should the UI show an extra confirmation warning naming the difference (which will create an adjustment entry and a `cash_over_short` discrepancy), or close directly in one tap?
4. **Owner question:** Does `sales` appear as its own top-level module tile (`/sales` -> `/sales/day-closes`, `/sales/channels`) on `/`, or inside `/finance`? (Note: `docs/ui/rules.md` route map and `apps/web/src/lib/modules.ts` do not list `/sales` yet.)
5. **Owner question:** If a payment method or marketplace channel lacks a site money-account mapping on close (`400`), should the error alert offer a direct shortcut to configure the mapping, or leave mapping setup in admin settings only?
6. **Owner question:** Should `order_count` on each sales line be visible by default on every row or tucked behind an optional toggle so shift staff only fill amounts?
7. **Owner question:** When `tip_box_counted_cash != tip_box_expected_cash`, should the UI only display the tip-box difference, or does the owner expect a tip-box mismatch to open a discrepancy as well?
8. **Owner question:** Issue #529 defines permission keys `sales.day_close.*`, whereas `docs/design/2026-11-27-iam-design.md` §3.2 listed `sales.close.*`. Confirm `sales.day_close.*` is the canonical key set.
