# Fryto Ops Navigation Bar Refactor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Refactor the Fryto Ops bottom navigation bar to 5 items in strict left-to-right order (Home, Balance, Operation, Adjust, History), normalize the Operation button styling to a flat item, wire the Adjust action to the adjustment wizard, and rename Activity to History.

**Architecture:** Update `MainNav.tsx` to render 5 items in exact physical LTR order using standard `NavTab` / `main-nav__item` elements. Remove elevated FAB styling in `globals.css` in favor of a 5-column grid layout with normalized item styling. Connect Adjust directly to `AdjustWizard` via `page.tsx`, and add translation keys in `i18n.tsx`.

**Tech Stack:** Next.js 16 (App Router), React 19, TypeScript, Bun test runner, Biome linter.

## Global Constraints

- Strict English for all code comments, PR messages, and documentation; Persian strictly reserved for user-facing UI translation strings.
- Direction of `.main-nav` remains `direction: ltr` so the physical left-to-right ordering is maintained consistently.
- Zero direct push to `main` (ADR-026 Tier 1 client repository policy). Work on branch `refactor/navbar-layout`.
- Conventional commit messages (`refactor:`, `feat:`, `docs:`).

---

### Task 1: Add i18n Translation Keys for History, Adjust, and Balance

**Files:**
- Create: `apps/web/src/lib/i18n.test.ts`
- Modify: `apps/web/src/lib/i18n.tsx:25-35`, `apps/web/src/lib/i18n.tsx:195-205`

**Interfaces:**
- Consumes: `useI18n()`, `Locale` from `apps/web/src/lib/i18n.tsx`
- Produces: `history`, `adjustNav`, and `balance` translation keys for `fa` and `en`

- [ ] **Step 1: Write the failing unit test**

Create `apps/web/src/lib/i18n.test.ts`:
```typescript
import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "./i18n";

describe("i18n navigation keys", () => {
  it("provides correct Persian navigation labels", () => {
    assert.equal(messages.fa.home, "خانه");
    assert.equal(messages.fa.balance, "موجودی");
    assert.equal(messages.fa.operations, "عملیات");
    assert.equal(messages.fa.adjustNav, "اصلاح");
    assert.equal(messages.fa.history, "تاریخچه");
  });

  it("provides correct English navigation labels", () => {
    assert.equal(messages.en.home, "Home");
    assert.equal(messages.en.balance, "Balance");
    assert.equal(messages.en.operations, "Operations");
    assert.equal(messages.en.adjustNav, "Adjust");
    assert.equal(messages.en.history, "History");
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bun test clients/fryto/ops/apps/web/src/lib/i18n.test.ts`
Expected: FAIL (missing `adjustNav`, `history`, or export `messages`).

- [ ] **Step 3: Export messages and add translation keys in `i18n.tsx`**

In `apps/web/src/lib/i18n.tsx`:
Export `messages` (for testability) and add:
- In `messages.fa`:
  ```typescript
  history: "تاریخچه",
  adjustNav: "اصلاح",
  balance: "موجودی",
  ```
- In `messages.en`:
  ```typescript
  history: "History",
  adjustNav: "Adjust",
  balance: "Balance",
  ```

- [ ] **Step 4: Run test to verify it passes**

Run: `bun test clients/fryto/ops/apps/web/src/lib/i18n.test.ts`
Expected: PASS.

- [ ] **Step 5: Run linter and typecheck**

Run: `bun --cwd=clients/fryto/ops/apps/web run typecheck && bun --cwd=clients/fryto/ops/apps/web run lint`
Expected: 0 errors.

- [ ] **Step 6: Commit**

```bash
git -C clients/fryto/ops add apps/web/src/lib/i18n.tsx apps/web/src/lib/i18n.test.ts
git -C clients/fryto/ops commit -m "feat(web): add navbar i18n keys for history, adjust, and balance"
```

---

### Task 2: Refactor MainNav Component Structure and Ordering

**Files:**
- Modify: `apps/web/src/components/MainNav.tsx:1-81`
- Create: `apps/web/src/components/MainNav.test.ts`

**Interfaces:**
- Consumes: `history`, `adjustNav`, `balance`, `home`, `operations` from `i18n.tsx`
- Produces: `MainNav` accepting `onOpenAdjust: () => void` and rendering 5 items LTR

- [ ] **Step 1: Write the test verifying navigation configuration and order**

Create `apps/web/src/components/MainNav.test.ts`:
```typescript
import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { NAV_ITEMS, type NavItemKey } from "./MainNav";

describe("MainNav item ordering", () => {
  it("defines exactly 5 navigation items in strict LTR order", () => {
    const expectedKeys: NavItemKey[] = [
      "home",
      "balance",
      "operations",
      "adjust",
      "history",
    ];
    assert.deepEqual(
      NAV_ITEMS.map((item) => item.key),
      expectedKeys,
    );
  });

  it("assigns appropriate icons to all 5 navigation items", () => {
    const iconMap = Object.fromEntries(
      NAV_ITEMS.map((item) => [item.key, item.icon]),
    );
    assert.equal(iconMap.home, "home");
    assert.equal(iconMap.balance, "box");
    assert.equal(iconMap.operations, "plus");
    assert.equal(iconMap.adjust, "adjust");
    assert.equal(iconMap.history, "history");
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bun test clients/fryto/ops/apps/web/src/components/MainNav.test.ts`
Expected: FAIL (missing `NAV_ITEMS` / `NavItemKey`).

- [ ] **Step 3: Update `MainNav.tsx`**

1. Define `NAV_ITEMS` array with `key`, `icon`, `labelKey`.
2. Add `onOpenAdjust: () => void` to `MainNavProps`.
3. Render items in order:
   - `home`: calls `onNavigate("home")`, active if `activeTab === "home"`
   - `balance`: calls `onNavigate("inventory")`, active if `activeTab === "inventory"`
   - `operations`: calls `onOpenOperations()`, active / expanded if `operationsOpen`
   - `adjust`: calls `onOpenAdjust()`, active `false`
   - `history`: calls `onNavigate("activity")`, active if `activeTab === "activity"`
4. Make Operation a flat `main-nav__item`:
   ```tsx
   <button
     type="button"
     className={
       operationsOpen ? "main-nav__item is-active" : "main-nav__item"
     }
     aria-haspopup="dialog"
     aria-expanded={operationsOpen}
     onClick={onOpenOperations}
   >
     <Icon name="plus" />
     <span>{t("operations")}</span>
   </button>
   ```

- [ ] **Step 4: Run test to verify it passes**

Run: `bun test clients/fryto/ops/apps/web/src/components/MainNav.test.ts`
Expected: PASS.

- [ ] **Step 5: Run linter and typecheck**

Run: `bun --cwd=clients/fryto/ops/apps/web run typecheck && bun --cwd=clients/fryto/ops/apps/web run lint`
Expected: Note that `page.tsx` may require `onOpenAdjust` prop; verify typecheck.

- [ ] **Step 6: Commit**

```bash
git -C clients/fryto/ops add apps/web/src/components/MainNav.tsx apps/web/src/components/MainNav.test.ts
git -C clients/fryto/ops commit -m "refactor(web): reorder MainNav to 5 items LTR and normalize Operation button"
```

---

### Task 3: Refactor Navbar CSS for 5 Columns and Normalized Operation Styling

**Files:**
- Modify: `apps/web/src/app/globals.css:723-801`, `apps/web/src/app/globals.css:2510-2537`

**Interfaces:**
- Consumes: DOM classes `.main-nav`, `.main-nav__item`, `.main-nav__item.is-active`
- Produces: 5-column grid layout with flat, non-protruding navigation elements

- [ ] **Step 1: Update desktop `.main-nav` styles in `globals.css`**

In `apps/web/src/app/globals.css`:
- Update `grid-template-columns: repeat(5, minmax(0, 1fr));`
- Update width: `width: min(calc(100% - 2rem), 27.5rem);`
- Remove `.main-nav__item--primary` and `.main-nav__fab` rules or simplify `.main-nav__item--primary` so it behaves as a standard `main-nav__item`.

- [ ] **Step 2: Update mobile media query (`max-width: 560px`) in `globals.css`**

In `apps/web/src/app/globals.css`:
- Remove `.main-nav__item--primary` padding hacks and `.main-nav__fab` top positioning.
- Ensure all 5 `.main-nav__item` elements receive consistent `font-size: 0.62rem` and `padding: 0.25rem 0.2rem`.

- [ ] **Step 3: Run Biome linter check on CSS**

Run: `bun --cwd=clients/fryto/ops/apps/web run lint`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git -C clients/fryto/ops add apps/web/src/app/globals.css
git -C clients/fryto/ops commit -m "style(web): adapt navbar CSS for 5-column grid and normalized items"
```

---

### Task 4: Wire Adjust Trigger and History Labels in AppShell & Pages

**Files:**
- Modify: `apps/web/src/app/page.tsx:470-490`, `apps/web/src/app/page.tsx:1090-1100`
- Modify: `apps/web/src/components/MenuSheet.tsx:60-75`

**Interfaces:**
- Consumes: `onOpenAdjust` on `MainNav`, `history` key from `i18n`
- Produces: End-to-end working navigation with Adjust triggering `AdjustWizard`

- [ ] **Step 1: Wire `onOpenAdjust` in `page.tsx`**

In `apps/web/src/app/page.tsx` within `AppShell`:
```tsx
<MainNav
  activeTab={mainTab}
  operationsOpen={operationsOpen}
  onNavigate={setPage}
  onOpenOperations={() => setOperationsOpen(true)}
  onOpenAdjust={() => onAction("adjust")}
/>
```

- [ ] **Step 2: Update MenuSheet and ActivityPage headers to use History title**

In `apps/web/src/components/MenuSheet.tsx`:
Change `{ target: "activity", icon: "history", label: t("activity") }` to `t("history")`.

In `apps/web/src/app/page.tsx` around line 1094:
Change `title={t("activity")}` to `title={t("history")}` in `ActivityPage`.

- [ ] **Step 3: Run full verification suite**

Run:
1. `bun test clients/fryto/ops`
2. `bun --cwd=clients/fryto/ops/apps/web run typecheck`
3. `bun --cwd=clients/fryto/ops/apps/web run lint`
4. `bun --cwd=clients/fryto/ops/apps/web run build`
Expected: All tests pass, typecheck clean, lint clean, Next.js build succeeds.

- [ ] **Step 4: Commit**

```bash
git -C clients/fryto/ops add apps/web/src/app/page.tsx apps/web/src/components/MenuSheet.tsx
git -C clients/fryto/ops commit -m "feat(web): wire navbar adjust trigger and update history labels"
```
