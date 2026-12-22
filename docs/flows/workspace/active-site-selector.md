---
id: workspace/active-site-selector
module: workspace
personas: [owner, admin, site_manager, accountant, cashier, developer]
devices: [phone, tablet, desktop]
routes: [/]
permissions: [structure.sites.read]
entitlement: null
status: current
---

# Active site selector (مرکز فعال)

## Job

Let multi-branch users pick an active «مرکز» once in the app shell so new finance transactions default to that branch without hiding «کل کسب‌وکار» or other branches.

## Entry points

- **Desktop (`lg` and up):** `ActiveSiteSwitcher` in `ShellHeader` next to the workspace switcher.
- **Phone and tablet (`< lg`):** `ActiveSiteSwitcher` at the top of `AppDrawer` (opened via the hamburger menu).

## Behaviour

1. If the user lacks `structure.sites.read`, the organization has at most one active site, or the user's capability grants cover at most one active site, the selector is hidden.
2. On first use, the active site defaults to «کل کسب‌وکار» (`""`).
3. Selecting a site (or «کل کسب‌وکار») persists the choice in browser `localStorage` under `falak-active-site:${orgId}:${subject}`.
4. Opening «ثبت تراکنش جدید» (`TransactionWizard`) defaults `siteId` to the active site only when:
   - no draft is being restored (draft restore preserves the draft's saved `siteId`),
   - the selected entry type/category does not hide `site` (transfers and hidden-site categories clear `siteId` to `""`), and
   - the user holds `finance.entries.write` or `finance.entries.write.own` for that site.
5. The user can override «مرکز» in `TransactionWizard` to another site or «کل کسب‌وکار». When the chosen site differs from the active site, `TransactionSiteField` shows an inline warning (`role="status"`): «ثبت برای {chosen}، در حالی که مرکز فعال شما {active} است.».

## Out of scope

- Pre-filtering lists and reports.
- Overwriting `siteId` in «ویرایش» (`TransactionEditView`).
- Auto-filling non-finance modules (inventory, sales day close, assets, people).
