---
title: Falak UI rules
description: The one canonical UI rules file for the Falak web app. Read before any UI work.
---

# Falak UI rules

This file owns UI rules. `docs/ui/decisions.md` owns the dated owner decisions behind them. `docs/flows/` owns the behaviour of each flow. `@manovaspace/ui` owns components; its page templates own shared page conventions. `PRODUCT.md` owns product truth. When code and this file disagree, fix one of them in the same pull request; when the owner decides something new, add it to `decisions.md` first, then change the rule here.

## 1. Device and layout

- Design and verify phone and tablet first, desktop second: 390 px, then 768 px, then 1440 px.
- No horizontal scroll at 390 px.
- Lists are rows or cards below `lg` and a table from `lg` (`AdaptiveEntityTable`). Older docs that say `md` are wrong.
- Touch targets are at least 44 px below `lg` (`touch-targets.test.ts`).
- No hover-only affordance; every action has a visible, tappable control.
- The focused input and the primary action stay above the on-screen keyboard; no fixed footer covers them.
- Respect safe-area insets on every edge.
- RTL at every width; use logical start and end, not left and right.
- Never frame desktop as a phone mock-up.
- Shell content is `max-w-7xl`; list pages are `max-w-6xl`.

## 2. Shell and navigation

- Phone (below `lg`): `MobileTopBar` shows the page title, a back action on child pages, and the alerts bell (`AppShell.tsx`).
- Phone menu: `AppDrawer` opens as a sheet with the module switcher; its body lists only the current module's sections.
- Phone module bar: `ModuleNavbar` shows the current module's pinned sections, and only when at least 3 are pinned.
- Desktop (`lg` and up): `ShellHeader` at the top, with the module bar under it.
- The rail and phone dock from the 2026-11-09 spec are dropped (D: 2026-11-24). The shell is the header and module bar on desktop and the pinned sections on phone.
- The page title lives in the shell header (`useShellTitle`). Pages never draw their own `h1` (D: 2026-11-15).
- Child pages show a back action. Today it is `router.back()`; `parentHref` in `lib/navigation.ts` has no caller.
- `/` is the module launcher: one tile per enabled module the user can see, then the organization tile. Off and not-in-plan modules are not shown. Module states, toggles and upgrade requests live on `/org/plan` (manovaspace/falak#419) (D: 2026-11-24).
- Each module has its own navigation. Organization settings and profile (`/me`) are reachable from every module.
- When a route moves, add a redirect in `next.config.ts`. `lib/legacy-routes.test.ts` holds the expected redirect list.

Route map (`apps/web/src/app/(ops)/**/page.tsx`, plus public pages):

```text
/                           module launcher (all modules)
/inventory                  inventory home
/inventory/items
/inventory/locations
/inventory/history
/inventory/history/[id]
/inventory/catalog
/inventory/catalog/[kind]
/inventory/reports
/finance
/finance/expenses
/finance/categories
/finance/categories/[id]
/finance/accounts
/finance/providers
/people
/people/staff
/people/staff/[id]
/people/payroll
/people/kpi
/org/members
/org/roles
/org/audit
/org/brand
/org/plan
/me
/login                      public
/invite                     public
/privacy                    public
```

## 3. Page types

- Workspace launcher (`/`): one tile per enabled module (D: 2026-11-09).
- Module home: a tile grid today. The inventory home adds quick actions «ورود کالا»، انتقال، مصرف، ضایعات.
- Module home: the tile grid plus one «needs attention» strip under the tiles (`AttentionStrip`). Each row is a tappable kit row (at least 44 px tall) with a count that opens its filtered list; the strip is hidden when no row has a count, and a row the account cannot read is not shown. `/finance` shows unpaid expenses; `/inventory` shows out-of-stock and low-stock items; `/people` shows pending invitations (to `/org/members`). Workspace cards with live figures wait for a figures endpoint per module. This supersedes the 2026-11-15 summary-page target (D: 2026-11-24, manovaspace/falak#413). Not yet: the `/` launcher has no strip.
- List page: renders through `ListPage`; see section 4.
- Record detail: one sheet with in-sheet navigation; closing resets to detail (D: 2026-11-20). Routes that are pages today stay pages.
- Flow: a wizard in a sheet; see section 5.
- Settings page: `/org/*` and `/me`; the header carries the page title and actions.
- One primary action per screen.

## 4. Lists

- Every list page renders through `components/page/AppListPage.tsx` (`AppListPage`), a thin Falak wrapper over the kit experimental `ListPage` (`@manovaspace/ui/experimental`). It takes kit-shaped `search`, `sort`, `filters` and `addAction`, fills the Falak strings and sets the framed controls and the shell inset (D: 2026-11-24; supersedes D: 2026-11-20 `ListPage`/`PageAddButton`).
- Below `lg`, the add action is the kit `FloatingActionButton` at the bottom inline-end, which is bottom-left in RTL (D: 2026-11-16).
- From `lg`, the labelled header button is the add action; the kit renders it from `addAction` (D: 2026-11-16, D: 2026-11-24).
- One create action per page (`single-create-action.test.ts`).
- Search is always visible, including on short lists; no count threshold (D: 2026-10-28).
- Search is sticky (`EntityBrowser stickyToolbar`), 16 px under the header at rest and when pinned (D: 2026-11-21).
- No count line under the title. The count lives in the search placeholder, for example «جستجو در {n} خرید», and follows the filtered total (D: 2026-11-16).
- Do not use the `ListPage` `count` prop; no caller passes it.
- Controls are framed on every list: a bordered search field, then an outlined filter button, then an outlined sort button (D: 2026-11-24). The filter button opens the kit `FilterSheet`, a list of rows with reset and «مشاهده N مورد» in the footer (D: 2026-11-21). The filter button shows a numeric badge with the active count.
- Only active filters show, as removable chips in one horizontally scrolling row. Clicking a chip removes its whole filter. With two or more chips, a «پاک کردن همه» control leads the row (D: 2026-11-16, D: 2026-11-24).
- A filter field whose options can run past one page is searchable and paged: a search box, 20 options a page, «قبلی» and «بعدی» (D: 2026-11-24). Expenses provider is the first (`components/expenses/expense-provider-filter.ts`).
- Sort uses the same outlined style as the filter button and opens a bottom sheet. Arrow keys move focus between options; Enter selects (D: 2026-11-21, D: 2026-11-24).
- The pill row (`FilterPillBar`) is used nowhere. Items, catalog and audit use the filter sheet with active chips; locations has no filter (manovaspace/falak#411) (D: 2026-11-24).
- Rows are kit `Row` / `RowList`; the whole row is one press target (D: 2026-11-15).
- Returning from a detail focuses the row's action (D: 2026-11-15).
- Paging is scroll-to-load, with a "load more" fallback and a retry after a failed page (D: 2026-11-15).
- Page-size controls are usable with a thumb, not only with a pointer.

### List URLs

- List state (search, filters, sort) lives in the query string, written as words, never as database ids. Categories use their slug: `/finance/expenses?category=ingredients`.
- Defaults are omitted. A fresh list has no query string. `sort` appears only when it differs from `newest`.
- A slug that matches no loaded category is dropped from the URL, not shown as an unfiltered list.
- The API still receives ids. The web resolves the slug to `category_id`; a filtered list requests no data until the category resolves.
- Expenses: page and page size are not in the URL; search, filters and sort are (D: 2026-11-15).
- Accepted exception: user-created parties (expenses `account`, `provider`) use ids; fixed values (status, sort, category) use words (D: 2026-11-24).

## 5. Sheets, dialogs and wizards

- Multi-step flows and pickers are full-screen sheets below `md` (`components/Sheet.tsx`, variant `full`). From `md` they are a tall bottom panel.
- Centred dialogs only from `md`; the kit `ProgressiveDialog` switches at 768 px.
- Sheet footer: secondary action first, primary last. Cancel is `secondary`; exactly one primary; destructive for void (D: 2026-11-20).
- One close control: the header X (D: 2026-11-15).
- Pickers are one shared bottom-sheet picker, not a separate page (D: 2026-11-20). The history item filter opens the shared picker sheet with a sticky confirm; the old `/inventory/history/items` page is gone (manovaspace/falak#412) (D: 2026-11-24).
- A wizard's title equals the label of the button that opened it. Stock-in is «ورود کالا» (D: 2026-11-20).
- A record's detail, edit, history and revision are one sheet with in-sheet navigation; closing resets to detail (D: 2026-11-20).
- The edit control shows from the first frame of the sheet, not after the detail request (D: 2026-11-21).
- Wizards guard against double submit and confirm before discarding entered data.
- Entity pickers (items, locations, categories, parties) use one search pattern: server search, results as cards with a full-width hit area.
- An item card shows its logo, localized name and category, and its balance only for users who can read balances.
- Single-select pickers continue on tap; multi-select pickers have a continue action. Selected entities stay visible where quantities or destinations are assigned.
- Success is shown inline: a success step or a saved notice. No toasts (`no-toasts.test.ts`). No undo (D: 2026-11-24). Success steps may link to the right correction flow.
- Confirm dialogs put cancel first and the action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).
- The app update notice is a modal dialog (D: 2026-11-20).

## 6. States

- Loading: a skeleton that matches the final layout, in neutral colour, shown at least 0.4 s and never flashing (`min-skeleton.ts`) (D: 2026-11-21).
- Empty: say what this is and give the next step, in playful Persian. The empty location line stays «هیچی ونه دله دنیه» (D: 2026-10-28).
- Operation notices on `fa` pages use playful Mazandarani lines, for example «کارش جور ونشد. یه دفه دیگه امتحان کنین.». English stays plain (D: 2026-10-28).
- Error: say what failed and offer retry (`InlineLoadError`).
- No permission: say who can grant it.
- Module off: say who can turn it on.
- Not in plan: offer "request upgrade".
- Plan limit reached: say which limit is reached and who can raise it.
- Suspended or expired subscription: reads stay, writes are refused, and a read-only notice links to the plan page (`SubscriptionNotice.tsx`) (D: 2026-11-15).
- Not a member and pending access each have their own screen (`NotTenantMember.tsx`, `PendingAccess.tsx`). Offline shows a banner (`use-online.ts`).
- Pick copy by API error code. Never show server text (D: 2026-11-15).
- Codes handled: `module_not_enabled`, `module_not_in_plan` (copy: «این ماژول در طرح سازمان نیست. برای افزودنش درخواست ارتقا بدهید.»; the plan page's module list shows it), `plan_limit_reached`, `forbidden`, `subscription_suspended`, `subscription_expired`, `org_not_provisioned`.

## 7. Copy and locale

- `fa` is the default locale. `en` is a full translation with the same keys (`i18n.test.ts`).
- No "beta" label in any language (D: 2026-11-15) (`shell-landmarks.test.ts`).
- Every user-visible string lives in the catalogs in `apps/web/src/lib/i18n.tsx`. Hard-coded Persian outside them is a bug (`no-hardcoded-persian.test.ts`).
- Persian digits on `fa` pages, via `DataValue`, `localizeDigits` and `formatNumber`.
- Latin digits in API payloads and in state.
- Dates use the Persian calendar and `Asia/Tehran` through `formatDateTime` (D: 2026-11-15).
- Pick dates with the kit `WheelDatePicker`; use `OptionalWheelDatePicker` when the date can be cleared (D: 2026-11-20).
- Write «فلک» in Persian copy, never "Falak".
- Use the `persian-ui` skill for Persian microcopy.

## 8. Tokens, kit and brand

- Kit first: a UI gap is fixed in `@manovaspace/ui`, released, then adopted. No product-local copy of something general (D: 2026-11-15).
- Import UI only from `@manovaspace/ui`. Icons only through `components/Icon.tsx`; never `lucide-react` or `react-icons`.
- Before UI work, read `node_modules/@manovaspace/ui/dist/agents/index.md`.
- Semantic Tailwind tokens only (`bg-card`, `border-border`, `text-foreground`, `text-muted-foreground`, `bg-surface-sunken`, `bg-primary`). No hex, no raw palette classes (`no-raw-palette.test.ts`).
- No inline `style` except for computed widths.
- Vazirmatn is the only font. Every `--font-*` role resolves to it. `font-mono` only for machine-readable ASCII.
- Tenant brand does four jobs only: tenant mark, current navigation item, the one primary action, and progress or usage fills.
- `--brand-soft` and `--brand-dark` derive from `--primary`, never from the tenant `--accent` (D: 2026-11-20).
- Adjust wizard: a surplus uses the primary colour, a shortage uses destructive (D: 2026-11-15).
- State colours (critical, warning, info, success) only where they carry meaning.
- No gradients, no illustration, no decorative colour blocks.
- Motion is 150–250 ms and only for state changes. Respect `prefers-reduced-motion` (`reduced-motion.test.ts`).
- Meet WCAG 2.2 AA.

## 9. Verification

- Before calling UI work done: 390, 768 and 1440 px; light theme; RTL (`fa`) and LTR (`en`); keyboard-only pass; axe clean; no horizontal scroll at 390 px (D: 2026-11-09).
- Run `bun run test`, which includes the guard tests named above, and `bun run check:ui`.
- Attach the `bun run ui:gallery` contact sheet for every changed route.
- Note: `bun run check:ui` and `bun run ui:gallery` are added by a parallel pull request and may not exist yet.

## Open questions

Open questions are listed in [decisions.md](decisions.md#open-questions-for-the-owner). Answer them there, then update this file.
