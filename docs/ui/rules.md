---
word_budget: 600
---

# Falak UI Rules

Product-specific UI deltas for Falak. Generic kit, RTL, form, overlay, and escalation rules live in `handbook/docs/orbit/guides/ui-rules.md`; live tokens, component props, and interactive flows live in Falak Storybook (`apps/storybook`) and `ui.manova.space`.

## Shell, routes, and layout

- **Keep the agreed route map.** `/` launcher; `/discrepancies` (cross-module workspace inbox); `/inventory` (plus `/items`, `/locations`, `/history`, `/catalog`, `/reports`); `/finance` (plus `/transactions`, `/categories`, `/accounts`, `/accounts/[id]`, `/providers`, `/cheques`); `/sales` (plus `/day-closes`; tips open in a sheet there, `/finance/tips` redirects in `next.config.ts`); `/assets` (plus `/counts`); `/people` (plus `/staff`, `/payroll`, `/kpi`, `/work-logs`); `/org` (overview) plus `/org/{members,roles,access-review,audit,brand,plan,data,mcp}`; `/me`; public `/login`, `/invite`, `/privacy`. Migrated record details use Parallel + Intercepting Routes (`/[id]` with `@sheet` overlay on soft click and standalone detail on cold load, piloted on `/finance/accounts/[id]` per decision #1441; non-migrated sheets sync their ID in query params via `useSheetUrlParam`). Moved routes redirect in `next.config.ts`. Why: Stable URLs keep bookmarks, links and redirects predictable. Enforced by: `legacy-routes.test.ts` | judgment.
- **Page title lives in shell header only.** Pages register via `useShellTitle` and never draw a duplicate page `h1`. Why: One h1 keeps the page outline clear for assistive tech. Enforced by: `shell-landmarks.test.ts` | judgment.
- **Keep page width and list shapes uniform.** Content uses `max-w-7xl` (lists `max-w-6xl`). Lists render `AppListPage` + `AdaptiveEntityTable` (cards below `lg`, table from `lg`), omit `FilterPillBar`, and place counts inside the search placeholder instead of a subtitle line. Why: Uniform widths and list shapes make modules scan alike. Enforced by: `AppListPage.test.ts` | judgment.
- **MCP governance is its own route.** MCP write settings, connected assistants, and the audit log live at `/org/mcp`; `/org/members` keeps the access request queue. Why: One route per concern matches the Finance module. Enforced by: `navigation.test.ts` | judgment.
- **List rows have no chevron arrow.** A clickable row is one whole-row press target (`Row` with `onPress` or `asChild`). Interactive rows use the same `min-h-11 py-1.5` density and control their own block padding. Clickable desktop table rows use `TableRow interactive` + `TableRowAction`. Why: One row shape and no trailing arrow keep every list predictable and avoid a dead affordance on mobile. Enforced by: `row-convention.test.ts` | judgment.
- **A list page has one list.** Secondary sections sit below `AppListPage` in a sibling wrapper aligned to the list content edge (`mx-auto max-w-6xl`) and share the list gutter, or they get their own route; never put a `Card` inside the `EntityBrowser` body. Why: One gutter and no clipped shadows keep every section aligned. Enforced by: judgment.
- **Use one `full` `Sheet` for record CRUD.** Detail, edit, history, and revision switch inside one `Sheet` that resets to detail on close; wizard titles match their trigger button label; never use toasts. Why: One Sheet keeps users in context during record changes. Enforced by: `no-toasts.test.ts` | judgment.
- **Show version updates in an `AlertDialog` and put cancel first in confirm dialogs.** New-version notices use `AlertDialog` (never an inline banner or bottom-bar overlay), and confirm/alert dialog footers place cancel before the action, matching sheet footers. Why: Intentional product choice so users reload before stale-client mismatches and find actions predictably. Enforced by: `app-version-toast.spec.ts` | judgment.

## List URLs

- **Encode list filters as readable slugs.** Query params use words (`?category=ingredients`), omit default `sort=newest`, and drop unknown category slugs on load; user-created `account` and `provider` filters use ids. Why: Readable slugs make filtered lists shareable and bookmarkable. Enforced by: test | judgment.

## States, locale, and microcopy

- **Map server error codes cleanly.** Translate `module_not_enabled`, `module_not_in_plan`, `plan_limit_reached`, `forbidden`, `subscription_suspended`, `subscription_expired`, and `org_not_provisioned` via `InlineLoadError` or `SubscriptionNotice`; never show raw server error text. Why: Raw server text can leak internal details and confuse users. Enforced by: judgment.
- **Disable fixed choices, hide unpermitted features.** Keep fixed, domain-core choice sets (such as the 3 transaction types in `TransactionWizardTypeStep`) visible with disallowed options muted/disabled and a brief reason; hide optional features, modules, or sensitive fields the user lacks permission or entitlement for. Why: Fixed choice sets stay spatially predictable while unpermitted features stay out of sight. Enforced by: test | judgment.
- **Centralize copy in `apps/web/src/lib/i18n.tsx`.** Default to `fa` with full `en` key parity, write «فلک» in Persian (never "Falak"), use playful Mazandarani lines for `fa` empty/error notices (plain English), and forbid "beta" badges. Why: One copy file keeps translations complete and Persian-first. Enforced by: `i18n.test.ts` | `no-hardcoded-persian.test.ts` | `shell-landmarks.test.ts`.
- **Format numerals and dates for Iran.** Render Persian digits via `DataValue` / `localizeDigits` / `formatNumber` (send Latin digits to APIs); use Jalali `Asia/Tehran` dates via `formatDateTime` and `WheelDatePicker` / `OptionalWheelDatePicker`. Why: Iranian users expect Persian digits and Tehran calendar dates. Enforced by: test | judgment.

## Brand, font, and verification

- **Load Vazirmatn only and guard monospace.** Vazirmatn is the sole webfont; `font-mono` is permitted only on `code`, `kbd`, `pre`, and `samp`. Why: One webfont keeps Persian rendering consistent; code stays monospace. Enforced by: `theme.test.ts` | `check:ui (font-mono)`.
- **Restrict tenant brand color to four jobs.** Tenant brand styles the mark, active nav item, primary action, and progress fills; `--brand-soft` and `--brand-dark` derive from `--primary` (never `--accent`). Adjust surplus uses primary, shortage uses destructive. Why: Limiting brand color keeps surplus and shortage signals clear. Enforced by: test | judgment.
- **Pass product UI gates before delivery.** Run `bun run test`, `bun run check:ui` (temporary exemptions tracked in `scripts/check-ui.allow.mjs`), and `bun run ui:gallery -- --storybook` across `390`, `768`, and `1440` with zero new failures. Why: Visual gates catch layout regressions before users see them. Enforced by: `check:ui` | `ui:gallery` | test.
