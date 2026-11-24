> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Module Navigation & Stocks Redesign Implementation Plan
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Remove the navbar from the home/entrance page (`/`), implement dedicated module navbars for each module (starting with Stocks), and eliminate the confusing tabs and duplication between Items, Locations, and Catalog.

**Architecture:** 
1. Make the workspace root (`/`) render a clean entrance layout without `NavRail`, `MobileTopBar`, or `MainNav` bottom dock.
2. Introduce a dedicated `ModuleNavbar` component for all active modules, replacing `ModuleSectionTabs`, featuring a back-to-workspace trigger, module identity, and module-specific nav links.
3. Clean up the Stocks information architecture: remove inner `<Tabs>` in `InventoryToolbar.tsx`, remove "locations" as a duplicate top-level section in `inventory/manifest.ts`, and replace `<SegmentedControl>` tabs in `CatalogLayout.tsx` with a clear master-data sub-navigation.

**Tech Stack:** Next.js 16 App Router, React 19, `@manovaspace/ui`, `@manovaspace/tokens`, Tailwind CSS 4, Bun test runner, Playwright.

## Global Constraints
- Zero raw hex colors or inline style overrides; use semantic tokens from `@manovaspace/tokens` and `@manovaspace/ui`.
- Support Persian RTL and English LTR seamlessly; use localized numbers for Persian locale (`fa`).
- Respect safe-area insets (`env(safe-area-inset-top)`, `env(safe-area-inset-bottom)`) and minimum 44px touch targets.
- All 841 existing unit tests must remain passing.

---

### Task 1: Consolidate Inventory Manifest & Clean Up Section Navigation

**Files:**
- Modify: `clients/manova/falak/apps/web/src/modules/inventory/manifest.ts`
- Modify: `clients/manova/falak/apps/web/src/modules/manifests.test.ts`

**Interfaces:**
- `inventory: ModuleManifest`: Consolidate `sections` to:
  1. `overview` (`/inventory`, `t("overview")`)
  2. `items` (`/inventory/items`, `t("items")`, permission: `inventory.balance.read`)
  3. `history` (`/inventory/history`, `t("history")`)
  4. `catalog` (`/inventory/catalog/items`, scope: `/inventory/catalog`, `t("catalog")`, permission: `inventory.catalog.manage`)
  5. `reports` (`/inventory/reports`, `t("reports")`, permission: `reports.read`)

- [ ] **Step 1: Write failing/updated test for the 5-item inventory manifest**
Update `apps/web/src/modules/manifests.test.ts` to assert that inventory sections contain exactly 5 sections: `overview`, `items`, `history`, `catalog`, and `reports`.

- [ ] **Step 2: Run test to verify it catches the 6th section (locations)**
Run: `bun --cwd clients/manova/falak test apps/web/src/modules/manifests.test.ts`
Expected: FAIL because `locations` was previously in `inventory.sections`.

- [ ] **Step 3: Update `inventory/manifest.ts`**
Remove `locations` from `inventory.sections` while keeping `/inventory/locations` route accessible as a sub-view.

- [ ] **Step 4: Run test to verify it passes**
Run: `bun --cwd clients/manova/falak test apps/web/src/modules/manifests.test.ts`
Expected: PASS.

- [ ] **Step 5: Commit**
```bash
git -C clients/manova/falak add apps/web/src/modules/inventory/manifest.ts apps/web/src/modules/manifests.test.ts
git -C clients/manova/falak commit -m "refactor(web): consolidate inventory manifest sections to 5 core items"
```

---

### Task 2: Remove Navbars on Home Page (Entrance `/`)

**Files:**
- Modify: `clients/manova/falak/apps/web/src/components/AppShell.tsx`
- Modify: `clients/manova/falak/apps/web/src/components/MainNav.tsx`
- Modify: `clients/manova/falak/apps/web/src/app/landmarks.test.ts`
- Modify: `clients/manova/falak/apps/web/src/components/AppShell.test.ts`

**Interfaces:**
- When `path === "/"` (onWorkspace):
  - `NavRail` must not render.
  - `MainNav` (dock) must not render.
  - `MobileTopBar` must not render standard navigation links.
  - Render a clean entrance header containing tenant logo, title, org switcher, theme switcher, and profile/logout.

- [ ] **Step 1: Update `AppShell.test.ts` and `landmarks.test.ts`**
Add assertions that on `/`, the navigation rail landmark and bottom dock are absent.

- [ ] **Step 2: Run tests to verify failure**
Run: `bun --cwd clients/manova/falak test apps/web/src/components/AppShell.test.ts`

- [ ] **Step 3: Update `AppShell.tsx` and `MainNav.tsx`**
Condition the rendering of `NavRail`, `MobileTopBar`, and `MainNav` so they only render when `!onWorkspace`. On `onWorkspace`, render the clean `EntranceHeader`.

- [ ] **Step 4: Run tests to verify pass**
Run: `bun --cwd clients/manova/falak test apps/web/src/components/AppShell.test.ts apps/web/src/app/landmarks.test.ts`
Expected: PASS.

- [ ] **Step 5: Commit**
```bash
git -C clients/manova/falak add apps/web/src/components/AppShell.tsx apps/web/src/components/MainNav.tsx apps/web/src/components/AppShell.test.ts apps/web/src/app/landmarks.test.ts
git -C clients/manova/falak commit -m "feat(web): remove navbars from home page entrance"
```

---

### Task 3: Build Module-Specific Navbar Component & Replace Horizontal Scroll Tabs

**Files:**
- Create: `clients/manova/falak/apps/web/src/components/ModuleNavbar.tsx`
- Modify: `clients/manova/falak/apps/web/src/components/AppShell.tsx`
- Remove / Replace: `clients/manova/falak/apps/web/src/components/ModuleSectionTabs.tsx`

**Interfaces:**
```tsx
export type ModuleNavbarProps = {
  module: ModuleManifest;
  sections: readonly ModuleSection[];
  activeSectionKey: string | null;
  tenantName: string;
  onAction?: (action: OperationAction) => void;
  bellButton?: ReactNode;
  userCard?: ReactNode;
};
```

- [ ] **Step 1: Create `ModuleNavbar.tsx`**
Implement the module navbar with:
1. Breadcrumb/back button: `← میز کار` linking to `/`.
2. Module Badge/Identity: Module Icon + Module Title (e.g. `📦 انبارداری`).
3. Section links row: Horizontal styled links with active indicator (replaces the old `ModuleSectionTabs` scroll pill strip).
4. Actions area: CTA button ("ثبت عملیات جدید" for inventory), alerts bell, profile button.

- [ ] **Step 2: Wire `ModuleNavbar` into `AppShell.tsx`**
Replace the old `ModuleSectionTabs` and integrate `ModuleNavbar` for module views.

- [ ] **Step 3: Run full web test suite**
Run: `bun --cwd clients/manova/falak test`
Expected: PASS.

- [ ] **Step 4: Commit**
```bash
git -C clients/manova/falak add apps/web/src/components/ModuleNavbar.tsx apps/web/src/components/AppShell.tsx
git -C clients/manova/falak commit -m "feat(web): implement module-specific navbar with return to workspace"
```

---

### Task 4: Clean Up Items / Locations & Catalog Tabs

**Files:**
- Modify: `clients/manova/falak/apps/web/src/components/inventory/InventoryToolbar.tsx`
- Modify: `clients/manova/falak/apps/web/src/components/InventoryPage.tsx`
- Modify: `clients/manova/falak/apps/web/src/app/(ops)/inventory/catalog/layout.tsx`

**Interfaces:**
- `InventoryToolbar`: Remove the inner `<Tabs>` and `<TabsList>` switching between "items" and "locations".
- `CatalogLayout`: Replace `<SegmentedControl>` tabs with a styled master data sub-navigation header for `items`, `locations`, `categories`, and `reasons`.

- [ ] **Step 1: Remove duplicate `<Tabs>` in `InventoryToolbar.tsx`**
Remove the `<Tabs value={tab} onValueChange={onTabChange}>...` block from `InventoryToolbar.tsx`. If stock is visible, provide a compact view toggle in the filter bar ("نمایش به تفکیک کالا | به تفکیک انبار") that smoothly routes between `/inventory/items` and `/inventory/locations`.

- [ ] **Step 2: Restructure `CatalogLayout.tsx`**
Replace the floating `<SegmentedControl>` with a clean secondary subnav titled "تعاریف پایه کاتالوگ" with links for:
- کالاها (`/inventory/catalog/items`)
- انبارها (`/inventory/catalog/locations`)
- دسته‌بندی‌ها (`/inventory/catalog/categories`)
- دلایل (`/inventory/catalog/reasons`)

- [ ] **Step 3: Run tests to verify**
Run: `bun --cwd clients/manova/falak test`
Expected: PASS.

- [ ] **Step 4: Commit**
```bash
git -C clients/manova/falak add apps/web/src/components/inventory/InventoryToolbar.tsx apps/web/src/components/InventoryPage.tsx apps/web/src/app/\(ops\)/inventory/catalog/layout.tsx
git -C clients/manova/falak commit -m "refactor(web): remove redundant tabs from stock items and catalog"
```

---

### Task 5: Visual Verification with Playwright

**Files:**
- Create scratch Playwright verification script: `scripts/verify-ui.mjs`

- [ ] **Step 1: Start Next.js dev server and launch Playwright headless capture**
Take full-page screenshots of:
1. Home / Entrance page (`/`) — verify no navbar, clean cards.
2. Stocks Dashboard (`/inventory`) — verify module navbar with back to workspace.
3. Stock Items (`/inventory/items`) — verify no duplicate inner tabs.
4. Catalog (`/inventory/catalog/items`) — verify clean master-data subnav.

- [ ] **Step 2: Check captured screenshots and verify visual quality floor**
Verify layout, contrast, spacing, typography, and absence of visual bugs.

- [ ] **Step 3: Clean up verification script and commit final verification**
```bash
git -C clients/manova/falak status
```
