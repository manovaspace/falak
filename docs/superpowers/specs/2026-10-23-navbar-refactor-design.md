# Fryto Ops Navigation Bar Refactor

**Status:** Approved  
**Date:** 2026-10-23  
**Scope:** Refactor bottom navigation bar layout to 5 items in strict left-to-right order (Home, Balance, Operation, Adjust, History), normalize the Operation button styling to a flat item, add direct Adjust action trigger, and rename Activity to History.

## Background and Intent

Fryto Ops provides inventory management for food service operations. The primary navigation in the web app is a fixed bottom navigation bar (`MainNav.tsx`). Previously, the bar had four items: Activity, Inventory, Operation (with a floating elevated action button protruding above the bar), and Home.

The refactor addresses three primary usability needs:
1. **Visual Ordering:** Establish an explicit Left-to-Right layout in Farsi and English: Home, Balance, Operation, Adjust, History.
2. **Normalized Action Styling:** Remove the protruding circular Floating Action Button (FAB) on Operation and style it as a normal navigation item consistent with the other tabs.
3. **Primary Adjust Action:** Elevate stock adjustment ("Adjust") into the main navigation bar for one-tap access to the physical count correction wizard (`AdjustWizard`).
4. **Naming Consistency:** Rename "Activity" ("گردش‌ها") to "History" ("تاریخچه" in Farsi / "History" in English), and present "Inventory" as "Balance" ("موجودی" in Farsi / "Balance" in English) with a concise "Adjust" ("اصلاح" in Farsi / "Adjust" in English) label for the 5-item bar.

## Component & Architecture Specification

### 1. MainNav Component (`apps/web/src/components/MainNav.tsx`)

`MainNav` will render five items strictly ordered from left to right:
1. **Home:** Navigates to `home` page. Icon: `home`. Label: `t("home")`.
2. **Balance:** Navigates to `inventory` page. Icon: `box`. Label: `t("balance")`.
3. **Operation:** Toggles `OperationsSheet`. Icon: `plus`. Label: `t("operations")`. Styled as standard `main-nav__item`, highlighting with `is-active` when the sheet is open (`operationsOpen === true`).
4. **Adjust:** Triggers physical count wizard (`onOpenAdjust`). Icon: `adjust`. Label: `t("adjustNav")`.
5. **History:** Navigates to `activity` page. Icon: `history`. Label: `t("history")`.

Props update:
```typescript
export type MainTab = "home" | "inventory" | "activity";

type MainNavProps = {
  activeTab: MainTab | null;
  operationsOpen: boolean;
  onNavigate: (tab: MainTab) => void;
  onOpenOperations: () => void;
  onOpenAdjust: () => void;
};
```

### 2. Styling & Layout (`apps/web/src/app/globals.css`)

- **Grid columns:** Update `.main-nav` to `grid-template-columns: repeat(5, minmax(0, 1fr));`.
- **Desktop sizing:** Increase max width from `25rem` to `27.5rem` (`width: min(calc(100% - 2rem), 27.5rem);`) to provide balanced touch targets for 5 items.
- **Normalization:** Remove `.main-nav__fab` circular styles and elevated positioning. The Operation button uses standard `.main-nav__item` flexbox structure (icon + text).
- **Mobile responsiveness:** Ensure `max-width: 560px` rules accommodate 5 items comfortably with `font-size: 0.62rem` and 0.2rem padding without text truncation.

### 3. Internationalization (`apps/web/src/lib/i18n.tsx`)

Add and update translation strings across Farsi and English:
- `history`: Farsi `"تاریخچه"`, English `"History"`
- `adjustNav`: Farsi `"اصلاح"`, English `"Adjust"`
- `balance`: Farsi `"موجودی"`, English `"Balance"`
- Existing `adjust` (`"اصلاح موجودی"`) and `activity` (`"گردش‌ها"`) remain available for detailed headings or transaction context where appropriate.

### 4. Integration (`apps/web/src/app/page.tsx`)

- Pass `onOpenAdjust={() => setActiveAction("adjust")}` to `MainNav`.
- Update `MenuSheet` and page headers where appropriate to reference the renamed History label.

## Verification Plan

- `bun --cwd=clients/fryto/ops/apps/web run typecheck`: Strict TypeScript compilation without errors.
- `bun --cwd=clients/fryto/ops/apps/web run lint`: Biome linter check without errors or style warnings.
- `bun test clients/fryto/ops`: Ensure all existing tests pass.
- Manual inspection of responsive layout on desktop and mobile viewports.
