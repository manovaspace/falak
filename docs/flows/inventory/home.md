---
id: inventory/home
module: inventory
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/inventory]
permissions: [inventory.balance.read, inventory.catalog.manage, reports.read]
entitlement: inventory
status: current
---

# Inventory home (انبار)

## Job
When I open inventory, I see the stock actions I can take now and the sections I can open.

## Entry points
- Module tile «انبار» (Inventory) in the app navigation; opens `/inventory` (`apps/web/src/app/(ops)/inventory/page.tsx`).
- Bell icon in the app shell opens the stock alerts sheet from any page when stock balances are visible (`apps/web/src/shell/AppShell.tsx`, ~lines 101–154, 379–390). It is not on this page.
- URL `/inventory?action=<op>` mounts a movement wizard on any ops page (see the five movement specs).

## Steps
1. The page renders `HomePage` (`apps/web/src/features/inventory/HomePage.tsx`).
2. Quick operations row. Tiles come from `operationsForRole` (`apps/web/src/lib/operations.ts`):
   - Staff: «ورود کالا» (Stock in), «انتقال» (Transfer), «ثبت مصرف» (Record use), «ثبت ضایعات» (Record waste).
   - Other roles (supervisor, admin, owner, developer) get the same four, plus «اصلاح موجودی» (Adjust stock) in a separate strip.
   - Each operation shows only when its module is enabled (`inventory`, `finance`).
3. Adjust strip «اصلاح موجودی» (Adjust stock) renders only when role is not `staff`.
4. Module grid (`apps/web/src/components/ModuleHomeGrid.tsx`) reads the `inventory` manifest (`apps/web/src/modules/inventory/manifest.ts`). It drops the `overview` section and any section the user cannot open. It renders one Link tile per remaining section.
5. Tiles, in manifest order: «کالاها» (Items, needs `inventory.balance.read`), «مکان‌ها» (Locations, needs `inventory.balance.read`), «تاریخچه» (History, no permission key), «کاتالوگ» (Catalog, needs `inventory.catalog.manage`), «گزارش‌ها» (Reports, needs `reports.read`).
6. Tapping an operation tile opens the wizard for that action. Tapping a section tile navigates to its route.

## States
- **Loading:** the grid and quick row render from the session and manifest, so no spinner is shown for tiles (inferred). Stock-dependent data loads on the destination page.
- **Empty:** no separate empty copy on this page. A user with only the history tile sees only that tile and the quick operations (inferred for staff, from manifest and route rules).
- **Error:** no page-level error copy on this page. Route data errors show on the destination page.
- **No permission:** a section the user cannot open is hidden from the grid. Direct URL to a restricted section shows «به این بخش دسترسی ندارید» (You do not have access to this section) with «بازگشت به خانه» (Back to home) (`apps/web/src/components/NotAllowed.tsx`).
- **Module off:** `inventory` disabled for the organisation shows «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation) instead of the page (`apps/web/src/shell/OpsFrame.tsx`).
- **Read-only subscription:** banner from `SubscriptionNotice` (suspended or expired). Quick operations stay visible; a submit fails with the subscription copy (see the movement specs).

## Rules
- Route access uses the longest matching manifest path. Permission keys come from the section, not from the tile label (`apps/web/src/lib/access.ts`).
- Quick operations are gated by role and module, not by a permission key on the tile (`apps/web/src/lib/operations.ts`).
- The bell (alerts) shows only when the user has `inventory.balance.read` and the org has `inventory` (`apps/web/src/lib/store.ts`, `balancesVisible`).
- Alerts sheet groups: «اقلام تمام‌شده» (Out of stock) first, then «اقلام کم‌موجود» (Low stock). Header opens `/inventory/items?filter=<value>`. Empty state, when the bell sheet has no notifications and no stock alerts: «اعلانی نیست» (No notifications). The groups render in the bell sheet (`apps/web/src/shell/StockAlertsSection.tsx`, `apps/web/src/shell/NotificationsSheet.tsx`).
- The alert count is low plus out, from `useStockAlerts` (`apps/web/src/features/inventory/api/lookups.ts`).
- Module tiles use Persian labels from `apps/web/src/lib/i18n.tsx`; English is used only when the locale is `en`.
- The tile grid keeps its tiles and gets one «needs attention» strip under them (manovaspace/falak#413) (D: 2026-11-24). The strip (`components/AttentionStrip.tsx`, built by `app/(ops)/inventory/page.tsx`) has two rows: «اقلام تمام‌شده» (out of stock) opens `/inventory/items?filter=out` and «اقلام کم‌موجود» (low stock) opens `/inventory/items?filter=low`. Each row shows its count from `useStockAlerts`, in Persian digits on `fa`. A row with count 0 is hidden, and the whole strip is hidden when both are 0 or the account lacks `inventory.balance.read`. Not yet: no single row for "below minimum" (low and out together); the list has no combined filter.
- This supersedes the 2026-11-15 summary-page target.

## Acceptance
- Given a staff user with the inventory module on, when they open `/inventory` at 390, then the page shows the four quick operations «ورود کالا», «انتقال», «ثبت مصرف», «ثبت ضایعات» and no «اصلاح موجودی» strip.
- Given a manager with `inventory.balance.read` and `inventory.catalog.manage`, when they open `/inventory` at 768, then the grid shows tiles «کالاها», «مکان‌ها», «تاریخچه», «کاتالوگ» and «گزارش‌ها» in that order, and no «نمای کلی» tile.
- Given a staff user, when they open `/inventory` at 1440, then no «کاتالوگ» tile is shown.
- Given a user without `inventory.balance.read`, when they tap the bell, then no bell is shown in the app shell and no alerts sheet opens.
- Given stock alerts exist and the account can read balances, when `/inventory` opens at 390, then a «needs attention» strip sits under the tiles with one row per non-zero count, and no strip shows when both counts are 0.
- Given stock alerts exist, when the user taps the bell at 390, then the sheet lists «اقلام تمام‌شده» before «اقلام کم‌موجود», and tapping the header opens `/inventory/items?filter=...`.
- Given the inventory module is off, when the user opens `/inventory` at 1440, then «این بخش برای سازمان شما فعال نیست» is shown and no quick operations are shown.

## Screens
- `/inventory` at 390, 768, 1440
- `/inventory` as staff at 390
- `/inventory` with alerts sheet open at 390
- Storybook: `pages-inventory--home`, `components-attentionstrip--inventory-alerts`

## Open questions
- Alerts are reached only from the bell, not from this page. Confirm this is intended.
- Quick operations have no permission key of their own. Confirm whether a user with the role but without `inventory.write` should see them (inferred: they see them and the API refuses the write).
