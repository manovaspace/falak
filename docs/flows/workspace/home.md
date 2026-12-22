---
id: workspace/home
module: workspace
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/, /inventory, /falak-home]
permissions: []
entitlement: none
status: current
---

# Workspace home (خانه فضای کاری)

## Job
See the modules I can use in my organization and open one.

## Entry points
- `/` after sign-in, on the tenant host: the module launcher (`AllModulesPage`).
- Bare product host `/`: rewritten to `/falak-home`, the workspace opener. It is not the launcher.
- Shell header logo or back-to-home action from any section.
- `/inventory` renders a separate `HomePage`. It is not the launcher and is reached by its own URL only.

## Steps
1. Open `/`. The page title is «همه ماژول‌ها» (all modules) with the count «{n} ماژول فعال» (n active modules).
2. The grid shows one tile per enabled, visible module, then the organization tile (`buildLauncherTiles`).
3. Type in the search «جستجوی ماژول‌ها» (search modules) to filter tiles.
4. Tap a tile. It opens the first section I am allowed to see in that module (`visibleSections`).
5. The shell header shows the active organization. Switch it with the workspace switcher (see `me/profile.md`).
6. The shell header bell opens the alerts sheet only when I can read balances (`inventory.balance.read` and the inventory module is on). The sheet shows «هشدار» (alerts), «اقلام تمام‌شده» (out-of-stock items), «اقلام کم‌موجود» (low-stock items) and «همه‌چیز مرتبه؛ هشداری نیست.» (all good; no alerts).

## States
- **Empty:** no enabled module I can see. The grid shows «هنوز ماژولی فعال نشده است» (no module is active yet) (inferred: exact placement not verified).
- **Module off:** a direct URL to a module the organization has not enabled shows the module-unavailable screen: «این بخش برای سازمان شما فعال نیست» (this section is not active for your organization), the hint, the module name and «تغییر سازمان» (switch organization).
- **No permission:** a direct URL to a section I cannot read shows «به این بخش دسترسی ندارید» (you do not have access to this section) and «بازگشت به خانه» (back to home).
- **Read-only subscription:** a notice «حساب شما فقط‌خواندنی است» (your account is read-only) appears in the shell when the plan is suspended or expired.
- **Org not provisioned, suspended or membership suspended:** the gate screens described in `auth/sign-in.md` replace the launcher.

## Rules
- Tiles show only enabled and visible modules. Off or not-in-plan modules are hidden, not greyed out (D: 2026-11-24). Module states, switches and upgrade requests live on `/org/plan`.
- Tile target is the first visible section. No tile opens a section I cannot read.
- Module entitlement: inventory, finance, people. The organization tile has no entitlement.
- Section permissions (from the module manifests):
  - inventory overview: none.
  - inventory items and locations: `inventory.balance.read`.
  - inventory catalog: `inventory.catalog.manage`.
  - inventory reports: `reports.read`.
  - finance transactions: `expenses.read`; finance categories: `expenses.categories.manage`.
  - people sections: `people.manage`.
  - organization sections: members `users.staff.manage`, roles `iam.roles.read`, audit `iam.audit.read`, brand `settings.branding.manage`, plan none.
- Falak roles decide the sections; organization tiers (owner, admin, member) decide member management only (see `org/members-and-invite.md`).
- The launcher reads the same access rules as the navigation.
- Not yet (manovaspace/falak#413): the launcher has no «needs attention» strip. Module homes have one (`/finance`, `/inventory`, `/people`); whether the launcher gets one is an open question. A section hidden here is also blocked by the API.

## Acceptance
- Given I have two enabled modules I can read, when I open `/`, then I see exactly those two tiles plus the organization tile and «{n} ماژول فعال» with n=2.
- Given a module is disabled for the organization, when I open `/`, then its tile is absent.
- Given I type part of a module name in «جستجوی ماژول‌ها», when the grid updates, then only matching tiles remain.
- Given I tap a tile, when it opens, then I land on the first section I am allowed to see in that module.
- Given I open a disabled module's URL directly, when the page loads, then «این بخش برای سازمان شما فعال نیست» shows with «تغییر سازمان».
- Given I lack `inventory.balance.read`, when I look at the header, then no bell shows.

## Screens
- `/` (launcher) at 390, 768, 1440
- `/` on the bare host (opener) at 390, 1440
- Module-unavailable state at 390, 1440
- Alerts sheet from the header bell at 390, 1440
- Storybook: `pages-workspace-launcher--default`, `pages-workspace-launcher--fryto`

## Open questions
- The empty-grid copy placement is inferred; confirm where «هنوز ماژولی فعال نشده است» appears.
- `/inventory` `HomePage` is not the launcher. Decide whether it stays as a module page or is removed.
