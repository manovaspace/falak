---
title: Needs-attention strip — M2 layout draft
flow_spec: docs/flows/workspace/needs-attention-strip.md
routes: [/, /finance, /inventory, /people, /sales]
status: approved 2026-12-08
---

# Needs-attention strip (`/`, `/finance`, `/inventory`, `/people`, `/sales`)

Layout draft for [docs/flows/workspace/needs-attention-strip.md](../../flows/workspace/needs-attention-strip.md), incorporating all owner answers in [docs/ui/decisions.md](../decisions.md#2026-12-02--m2-owner-answers) (2026-12-02).

## Component tree (existing pieces only)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu `IconButton`, tenant/module title, shell bell `Button` + `Badge`) and `ModuleNavbar` (on module homes with `>= 3` pinned sections)
  - `>= lg`: `ShellHeader` (workspace `/` or module home title, module launcher `Button`, `OrgWorkspaceSwitcher`, shell bell `Button` + `Badge`, `Popover` user menu) and `ModuleNavbar` (on module homes; absent on `/`)
  - `SubscriptionNotice` (conditional read-only alert)
- `ModuleHome` (`max-w-5xl` inside `max-w-7xl` `AppShell` main area)
  - Active modules count `<p>` line (on `/` only, above the strip or immediately above `ModuleGrid`)
  - `AttentionStrip` (rendered **above** `ModuleGrid` on `/` and **above** `ModuleHomeGrid` on module homes; returns `null` when zero rows qualify and no summary fetch errored)
    - Heading `<h2 id="attention-title">` (`needsAttention.title`)
    - `RowList` (`variant="inset"`) containing one `Row` (`asChild`, `chevron`) per visible attention kind with `count > 0`, ordered by urgency:
      - `Link` to `/discrepancies?status=open` (with `&module=<module>` on module homes; one combined row across sites)
      - `Link` to `/finance/accounts?staleDays=7` (accounts not reconciled after 7 days)
      - `Link` to `/sales/day-closes?status=open` (unclosed previous-day day closes)
      - Existing rows: unpaid transactions (`/finance/transactions?status=unpaid`), out-of-stock / low-stock (`/inventory/items?filter=out|low`), pending invitations (`/org/members`)
      - Each `Row` trailing slot renders a `Badge` (`variant="secondary"`) with localized `DataValue` / `localizeDigits(count)`
    - `InlineLoadError` (conditional `"couldn't load, retry"` compact banner with `common.retry` when any permitted summary request fails, without blocking `ModuleGrid` / `ModuleHomeGrid` below)
  - `ModuleGrid` (on `/`, via `AllModulesPage`) or `ModuleHomeGrid` (on `/finance`, `/inventory`, `/people`, `/sales`)

## Layout at 390, 768 and 1440 px

| Width | Shell & container | `AttentionStrip` placement & sizing | Grid below strip |
| --- | --- | --- | --- |
| `390 px` (phone) | `MobileTopBar`; bottom `ModuleNavbar` on module homes (`pb-28` clearance) | Full-width inset `RowList` (`min-h-11` touch rows) placed **above** the tile grid; hidden (`null`) when 0 rows | `ModuleGrid` 2 columns (`grid-cols-2`); `ModuleHomeGrid` 3 columns (`grid-cols-3`) |
| `768 px` (tablet) | `MobileTopBar`; bottom `ModuleNavbar` on module homes | Full-width inset `RowList` inside `ModuleHome` (`sm` container padding) **above** the tile grid | `ModuleGrid` 3–4 columns (`sm:grid-cols-3 md:grid-cols-4`); `ModuleHomeGrid` 4 columns (`sm:grid-cols-4`) |
| `1440 px` (desktop) | `ShellHeader` + `ModuleNavbar` on module homes (no `ModuleNavbar` on `/`) | Constrained `ModuleHome` (`max-w-5xl`) inset `RowList` **above** the tile grid | `ModuleGrid` 5 columns (`lg:grid-cols-5`); `ModuleHomeGrid` 5–6 columns (`lg:grid-cols-5 xl:grid-cols-6`) |

## Permission gates (`can(permission)`)

All queries and row builders are gated via declarative config using `can(permission)` and active organization entitlements (`modules.has(...)`). Server queries enforce `AllowedScopes` on `site_id`.

| Element | Gate | Behaviour when denied / disabled |
| --- | --- | --- |
| `AttentionStrip` container | At least one permitted row has `count > 0` or a permitted summary fetch failed | `hidden` (`null` — absent from DOM) when 0 rows qualify and no error |
| Open discrepancies `Row` (combined) | `can("discrepancies.read")` within `AllowedScopes` | `hidden` for `cashier` and `staff`; combined count only (site split lives inside `/discrepancies`) |
| Stale reconciliation accounts `Row` (7+ days) | `modules.has("finance")` && (`can("finance.accounts.read")` \|\| `can("finance.accounts.reconcile")`) | `hidden` for `cashier`, `supervisor`, `staff`, or when `finance` is off |
| Unclosed previous-day day closes `Row` | `modules.has("sales")` && `can("sales.day_close.read")` within `AllowedScopes` | `hidden` for `supervisor`, `staff`, or when `sales` is off; visible to `cashier` for assigned site |
| Unpaid transactions `Row` | `modules.has("finance")` && `can("finance.entries.read")` | `hidden` without permission or when `finance` is off |
| Out-of-stock / low-stock `Row`s | `modules.has("inventory")` && `can("inventory.balance.read")` | `hidden` without permission or when `inventory` is off |
| Pending invitations `Row` | `can("users.staff.manage")` \|\| `can("iam.assignments.manage")` | `hidden` without permission |
| `ModuleGrid` / `ModuleHomeGrid` tiles | Per-module entitlement + section `permission` | `hidden` when module off or permission missing; read-only subscription keeps links active |

## Empty, loading and error states

- **Loading:** While permitted summary requests are in flight, `AttentionStrip` renders `null` (or a compact `Skeleton` row reserved only when explicitly shown) so it never flashes an empty box before counts arrive.
- **Empty:** When all permitted counts equal `0` (or the user holds no attention permissions, e.g., `staff`), `AttentionStrip` returns `null` so `ModuleGrid` / `ModuleHomeGrid` starts at the top of `ModuleHome`.
- **Error:** If one or more permitted summary endpoints fail, `AttentionStrip` renders `InlineLoadError` (`needsAttention.loadError` / `"couldn't load, retry"` + `common.retry`) while any successfully loaded rows and `ModuleGrid` / `ModuleHomeGrid` below continue rendering normally.

## Future changes

1. **New attention row kind (e.g., bouncing cheques or pending asset counts):** Append one entry to the declarative `AttentionEntry` registry in `apps/web/src/lib/attention.ts` with its `can(permission)` gate, module entitlement, urgency rank, label key, and target `href`.
2. **Configurable stale-reconciliation day threshold:** Replace the hardcoded `7`-day constant in the finance attention builder and `/finance/accounts?staleDays=7` link with the tenant/org setting once exposed by the API.
3. **New module home:** Render `<AttentionStrip>` above `<ModuleHomeGrid>` inside the new module's `ModuleHome` route, passing its module-filtered entries.
