> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Design Specification: Module Navigation, Entrance Cleanup & Stocks IA
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

**Date:** 2026-11-09  
**Status:** In Review  
**Target:** `clients/manova/falak` (`@falak/web`)

---

## 1. Problem Statement & Motivation

1. **Entrance Page (`/`):**
   Currently, navigating to the workspace root (`/`) displays the module launcher cards inside the heavy `AppShell` with the desktop `NavRail`, `ShellHeader`, mobile top bar, and mobile dock. The user requested:
   *"In home page (entrance), There should be no navbar. Remove it. Row cards are fine."*
   The home page should be a focused, distraction-free launcher.

2. **Module Section Tabs & Navigation Shell:**
   Currently, all modules share a unified sidebar rail on desktop, and on mobile they use `ModuleSectionTabs` — an `overflow-x-auto` horizontal scrolling pill strip that feels clunky and hard to scan. The user requested:
   *"In stocks, I don't like the scroll area section, i prefer the old design: we have menu and nav bar. Each module (stocks, finance, people, ...) Should have their own navbar. Empty if not decided. But for the stocks recommend a nav bar and let's dive into it."*

3. **Inconsistency between Locations, Items, and Catalog:**
   * In `inventory/manifest.ts`, `overview`, `items`, `locations`, `history`, `catalog`, and `reports` are listed as flat top-level sections.
   * On `/inventory/items`, `InventoryToolbar` embeds an inner Radix `<Tabs>` control switching between "Items" and "Locations".
   * On `/inventory/catalog`, `CatalogLayout` embeds a `<SegmentedControl>` tab bar switching between "Items", "Locations", "Categories", and "Reasons".
   * This creates extreme cognitive friction: "Locations" and "Items" appear 3 times across different levels of the UI with overlapping meanings.

---

## 2. Proposed Architecture & Component Design

### 2.1 Entrance Page (`/`)
* **Behavior:** When visiting `/`, render a dedicated `EntranceShell` (or stripped `AppShell` variant) with:
  - **Header:** Tenant brand logo & display name, active Organization switcher (if multiple orgs), theme switcher, and user avatar menu with logout.
  - **Navigation:** NO `NavRail`, NO `ShellHeader` nav links, NO `MobileBottomTabBar` dock, and NO section scroll bars.
  - **Content:** The clean responsive grid of module row cards (`WorkspacePage.tsx`), allowing the user to select which module to work in.

### 2.2 Module-Specific Shell & Stocks Navbar
Each module now owns its navigation surface:

```
┌────────────────────────────────────────────────────────────────────────┐
│  [← بازگشت به میز کار]    📦 انبارداری (Stocks)        [ثبت عملیات +]  🔔 (3) [کاربر] │
├────────────────────────────────────────────────────────────────────────┤
│  داشبورد / عملیات  │  موجودی انبار  │  سوابق تراکنش‌ها  │  کاتالوگ پایه‌ها  │  گزارشات  │
└────────────────────────────────────────────────────────────────────────┘
```

* **Module Header:**
  - Back button (`← میز کار` / `Workspace`) returning to `/`.
  - Module Title + Icon (e.g. `📦 انبارداری` for inventory, `💳 مالی` for finance, `👥 پرسنل` for people).
  - Quick action CTA (e.g. "ثبت عملیات جدید" in stocks).
  - Notifications bell (with unread stock alerts badge) & profile menu.

* **Stocks Navbar Links (Clean 5-Item Navigation):**
  1. **عملیات و داشبورد (`/inventory`):**
     Daily metrics (ورود، انتقال، مصرف، ضایعات), quick action cards, and recent transactions.
  2. **موجودی انبار (`/inventory/items`):**
     Real-time stock quantities.
     - **Inner `<Tabs>` removed.**
     - Contains a clean view switch in toolbar: "به تفکیک کالا" (default) or "به تفکیک انبار" (links to `/inventory/locations`), without redundant tabs.
  3. **سوابق تراکنش‌ها (`/inventory/history`):**
     Full transaction audit log with filter by date, action type, location, and user.
  4. **کاتالوگ پایه‌ها (`/inventory/catalog`):**
     Master definition data (کالاها، انبارها، دسته‌ها، دلایل).
  5. **گزارشات و تراز (`/inventory/reports`):**
     Stock valuation, turnover, and balance reporting.

* **Other Modules:**
  - **مالی (`/finance`):** Header with back to `/` and links (`مرور مالی`, `فاکتورها و رسیدها`) or empty stub if unconfigured.
  - **پرسنل (`/people`):** Header with back to `/` and links (`پرسنل و شیفت‌ها`, `حقوق و دستمزد`, `شاخص‌های عملکرد KPI`).
  - **سازمان (`/org`):** Header with back to `/` and links (`اعضا`, `نقش‌ها`, `برندینگ`, `پلن`, `لاگ سیستم`).

---

### 2.3 Resolving the Locations, Items, and Catalog Inconsistency

* **Root Cause Elimination:**
  1. Remove "Locations" (`/inventory/locations`) from the top-level Stocks navbar. It is now accessed either as a view mode in **موجودی انبار (Stock Balances)** or under **کاتالوگ (Catalog > انبارها)**.
  2. Remove the inner `<Tabs>` from [`InventoryToolbar.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/components/inventory/InventoryToolbar.tsx).
  3. Redesign [`CatalogLayout.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/app/(ops)/inventory/catalog/layout.tsx):
     - Replace the floating `<SegmentedControl>` tabs with a structured secondary master data subnav or side-strip (کالاها | انبارها | دسته‌بندی‌ها | دلایل ثبت).
     - Clearly label it as **تعاریف پایه کاتالوگ (Master Data Definitions)** to distinguish from **موجودی انبار (Stock Balances)**.

---

## 3. Implementation Plan & Affected Files

1. **Manifests (`apps/web/src/modules/`):**
   - Update [`inventory/manifest.ts`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/modules/inventory/manifest.ts):
     Consolidate sections to: `overview` (`/inventory`), `items` (`/inventory/items`), `history` (`/inventory/history`), `catalog` (`/inventory/catalog/items`), `reports` (`/inventory/reports`).
   - Retain `/inventory/locations` route as a supported sub-route of stock balances.

2. **Shell Components (`apps/web/src/components/`):**
   - Update [`AppShell.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/components/AppShell.tsx):
     - When on `/`, do not render `NavRail`, `MainNav`, or `ModuleSectionTabs`.
     - When inside a module, render the module-specific navbar with module branding, back to workspace, and the module's section navigation.
   - Update [`ModuleSectionTabs.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/components/ModuleSectionTabs.tsx) or replace with a dedicated `ModuleNavbar`.
   - Update [`MainNav.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/components/MainNav.tsx): Hide bottom dock on `/` (entrance).

3. **Inventory & Catalog Views:**
   - [`InventoryToolbar.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/components/inventory/InventoryToolbar.tsx): Remove `<Tabs>` and `<TabsList>` triggers.
   - [`CatalogLayout.tsx`](file:///home/opmc/Dev/Manova/clients/manova/falak/apps/web/src/app/(ops)/inventory/catalog/layout.tsx): Replace `<SegmentedControl>` with clean master-data sub-navigation.

4. **Tests & Verification:**
   - Update tests in `apps/web/src/app/landmarks.test.ts`, `apps/web/src/components/AppShell.test.ts`, and `apps/web/src/modules/manifests.test.ts`.
   - Run `bun test apps/web/src` to ensure 0 failures.
   - Verify visually using Playwright screenshot capture on desktop and mobile viewports.

---

## 4. Spec Self-Review Checklist

- [x] **Placeholder scan:** No TBD, TODO, or vague descriptions.
- [x] **Internal consistency:** Matches the domain requirements of Falak and `@manovaspace/ui` design system rules.
- [x] **Scope check:** Strictly covers entrance page navbar removal, module navbar creation, and catalog/items tab cleanup.
- [x] **Ambiguity check:** Clearly specifies the 5 items in the Stocks navbar and the exact separation of master data vs stock balance.
