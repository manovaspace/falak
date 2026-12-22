---
id: finance/home
module: finance
personas: [owner, admin, developer]
devices: [phone, tablet, desktop]
routes: [/finance]
permissions: [finance.entries.read, finance.entries.read.own, finance.accounts.read, finance.categories.manage, parties.read]
entitlement: finance
status: current
---

# Finance home (مالی)

## Job
See what finance offers my account and open the part I need.

## Entry points
- Finance item in the shell navigation. It appears when the account can open at least one finance section and the `finance` entitlement is on (`apps/web/src/lib/access.ts`, `navigationFor`).
- Direct URL `/finance`.

## Steps
1. `/finance` renders the finance manifest as a tile grid (`apps/web/src/app/(ops)/finance/page.tsx`).
2. The grid shows one tile per visible section, in manifest order. The `overview` section is never a tile.
3. Tiles, with their Persian labels:
   - «خریدها» (Transactions) → `/finance/transactions`. Needs `finance.entries.read` (or `finance.entries.read.own`).
   - «حساب‌ها» (Accounts) → `/finance/accounts`. Needs `finance.accounts.read`.
   - «تامین‌کننده‌ها» (Providers) → `/finance/providers`. Needs `parties.read` (or `finance.entries.read`).
   - «دسته‌بندی‌های مالی» (Transaction Categories) → `/finance/categories`. Needs `finance.categories.manage`.
4. Tap a tile to open its route.

## States
- **Loading:** the shell gate shows its own loading state before the grid mounts (`apps/web/src/lib/route-gate.ts`).
- **No permission:** the account has no finance permission (`finance.entries.read`, `finance.entries.read.own`, `finance.accounts.read`, `finance.categories.manage`, `parties.read`). The shell shows «به این بخش دسترسی ندارید» (You do not have access to this section) and «بازگشت به خانه» (Return home).
- **Module off:** the organization has no `finance` entitlement. The shell shows «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organization) with «(مالی)» appended. Next step: switch organization, or ask an admin.
- **Empty:** an account with no finance permission gets no tiles. Its route is then forbidden instead (inferred from `visibleSections`).

## Rules
- A tile shows only when the account holds its permission (`visibleSections`, `apps/web/src/lib/access.ts`).
- The grid uses 3 columns below 640 px, 4 from `sm`, 5 from `lg`, 6 from `xl` (`apps/web/src/components/ModuleHomeGrid.tsx`).
- Module availability is checked before permissions (`shellGate` order in `route-gate.ts`).
- Staff and supervisor roles hold no `finance.*` permission (`apps/api/internal/modules/identity/permissions.go`, system role definitions); cashier holds `finance.entries.read.own` and `finance.entries.write.own`.
- Finance keeps the tile grid with its four sections, and gets one «needs attention» strip under the tiles (manovaspace/falak#413) (D: 2026-11-24). The strip has one row, «خریدهای پرداخت‌نشده» (unpaid transactions), with the server count of unpaid transactions. It opens `/finance/transactions?status=unpaid`. The row needs `finance.entries.read`, is hidden at 0, and the strip is hidden when no row is shown (`app/(ops)/finance/page.tsx`, `lib/attention.ts`).

## Acceptance
- Given an owner with all finance permissions and the finance module on, when they open `/finance` at 390, then four tiles show in this order: «خریدها», «حساب‌ها», «تامین‌کننده‌ها», «دسته‌بندی‌های مالی».
- Given the same owner, when they open `/finance` at 390, 768 and 1440, then the grid has 3, 4 and 6 columns.
- Given an account with `finance.entries.read` only, when it opens `/finance` at 768, then the categories tile is absent and the other three tiles show.
- Given a staff account, when it opens `/finance` at 1440, then the screen shows «به این بخش دسترسی ندارید».
- Given an owner with unpaid transactions, when they open `/finance` at 390, then a «needs attention» row «خریدهای پرداخت‌نشده» shows the count in Persian digits and opens `/finance/transactions?status=unpaid`.
- Given the finance module is off for the organization, when a user opens `/finance` at 390, then the screen shows «این بخش برای سازمان شما فعال نیست» and «(مالی)».

## Screens
- `/finance` at 390, 768, 1440 (owner; read-only account; module off; no permission)
- Storybook: `pages-finance--home`, `components-attentionstrip--finance-unpaid`

## Open questions

None.
