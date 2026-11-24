> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Implementation Plan: Module-Centric Navigation & Module Switcher
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Provide each module (Stocks, Finance, People, Org) with its own dedicated navbar, remove multi-module sidebar clutter, and implement an intuitive Module Switcher dropdown on desktop with a sliding mobile drawer (hamburger menu) on phone.

**Architecture:**
1. **Module Switcher (`ModuleSwitcher.tsx`):** Compact header dropdown/popover showing the active module with icon and chevron (`[ 📦 انبارداری ▾ ]`). Opens an accessible list of all enabled modules + Workspace Home (`/`).
2. **Mobile Drawer (`AppDrawer.tsx`):** Sliding Sheet drawer opened by hamburger `[ ☰ ]` on mobile, containing Workspace Home, Module list, Org settings, system version, and logout.
3. **App Shell Refactor (`AppShell.tsx`):**
   - On `/` (Workspace): Clean launcher view without sidebar rail or bottom dock.
   - Inside modules: Replace the 248px multi-module `NavRail` and mobile `MainNav` bottom dock with the header `ModuleSwitcher` and clean full-width `ModuleNavbar`.
4. **Module Navbar Polish (`ModuleNavbar.tsx`):** Full-width, high-contrast, touch-accessible horizontal tabs for the active module's sections.

**Tech Stack:** Next.js 16 App Router, React 19, `@manovaspace/ui`, `@manovaspace/tokens`, Tailwind CSS 4, Bun test runner.

---

### Task 1: Create `ModuleSwitcher.tsx` Component & Test

**Files:**
- Create: `clients/manova/falak/apps/web/src/components/ModuleSwitcher.tsx`
- Create: `clients/manova/falak/apps/web/src/components/ModuleSwitcher.test.ts`

- [x] **Step 1: Write unit tests for `ModuleSwitcher`**
  Assert that:
  - Renders current module's icon and label with chevron.
  - Opens accessible popover on trigger click.
  - Lists Workspace Home link (`/`) and all enabled modules.
  - Highlights active module with `aria-current="true"` or active styles.
  - Supports keyboard interaction (`Esc` closes, `Tab` traverses).

- [x] **Step 2: Run test to verify failure**
  Run: `bun --cwd clients/manova/falak test apps/web/src/components/ModuleSwitcher.test.ts`

- [x] **Step 3: Implement `ModuleSwitcher.tsx`**
  Build component using `@manovaspace/ui` popover primitives or accessible Radix popover, localized labels via `useI18n()`, and semantic design tokens.

- [x] **Step 4: Run test to verify pass**
  Run: `bun --cwd clients/manova/falak test apps/web/src/components/ModuleSwitcher.test.ts`
  Expected: PASS.

- [x] **Step 5: Commit**
  ```bash
  git -C clients/manova/falak add apps/web/src/components/ModuleSwitcher.tsx apps/web/src/components/ModuleSwitcher.test.ts
  git -C clients/manova/falak commit -m "feat(web): add ModuleSwitcher header component and tests"
  ```

---

### Task 2: Create `AppDrawer.tsx` (Mobile Hamburger Drawer) & Test

**Files:**
- Create: `clients/manova/falak/apps/web/src/components/AppDrawer.tsx`
- Create: `clients/manova/falak/apps/web/src/components/AppDrawer.test.ts`

- [x] **Step 1: Write unit tests for `AppDrawer`**
  Assert that:
  - Renders accessible Sheet with tenant branding header and close button.
  - Renders Workspace Home link.
  - Lists all enabled modules grouped cleanly.
  - Lists Organization settings links when user has access.
  - Displays `SystemVersion` and logout action in footer.

- [x] **Step 2: Run test to verify failure**
  Run: `bun --cwd clients/manova/falak test apps/web/src/components/AppDrawer.test.ts`

- [x] **Step 3: Implement `AppDrawer.tsx`**
  Build on `@manovaspace/ui` Sheet component with RTL support and accessible names.

- [x] **Step 4: Run test to verify pass**
  Run: `bun --cwd clients/manova/falak test apps/web/src/components/AppDrawer.test.ts`
  Expected: PASS.

- [x] **Step 5: Commit**
  ```bash
  git -C clients/manova/falak add apps/web/src/components/AppDrawer.tsx apps/web/src/components/AppDrawer.test.ts
  git -C clients/manova/falak commit -m "feat(web): add AppDrawer mobile drawer component and tests"
  ```

---

### Task 3: Refactor `AppShell.tsx` to Integrate Module Switcher & Reclaim Screen Width

**Files:**
- Modify: `clients/manova/falak/apps/web/src/components/AppShell.tsx`

- [x] **Step 1: Update AppShell Desktop & Mobile Structure**
  - Integrate `ModuleSwitcher` into desktop `ShellHeader` and mobile `MobileTopBar`.
  - Add hamburger trigger `[ ☰ ]` on mobile top bar opening `AppDrawer`.
  - Inside modules (`!onWorkspace`), do NOT render the 248px multi-module `NavRail`. Let the module content and `ModuleNavbar` expand to full width.
  - Inside modules, do NOT render the mobile bottom dock `MainNav`.

- [x] **Step 2: Update `shell-landmarks.test.ts` and `AppShell.test.ts`**
  Update navigation landmark assertions to reflect the module-centric shell and presence of `ModuleSwitcher`.

- [x] **Step 3: Run tests to verify pass**
  Run: `bun --cwd clients/manova/falak test apps/web/src/components/AppShell.test.ts apps/web/src/components/shell-landmarks.test.ts`

- [x] **Step 4: Commit**
  ```bash
  git -C clients/manova/falak add apps/web/src/components/AppShell.tsx apps/web/src/components/shell-landmarks.test.ts apps/web/src/components/AppShell.test.ts
  git -C clients/manova/falak commit -m "refactor(web): switch AppShell to module-centric layout with ModuleSwitcher and AppDrawer"
  ```

---

### Task 4: Polish `ModuleNavbar.tsx` for Full-Width Display

**Files:**
- Modify: `clients/manova/falak/apps/web/src/components/ModuleNavbar.tsx`

- [x] **Step 1: Polish styling of `ModuleNavbar.tsx`**
  - Ensure full width alignment with content container (`max-w-7xl` or fluid depending on viewport).
  - Clean touch targets ($\ge 44\text{ px}$) and accessible focus states.
  - Subtle bottom border and sticky backdrop blur.

- [x] **Step 2: Run all web tests**
  Run: `bun --cwd clients/manova/falak test apps/web/src`
  Expected: All 894+ tests pass.

- [x] **Step 3: Commit**
  ```bash
  git -C clients/manova/falak add apps/web/src/components/ModuleNavbar.tsx
  git -C clients/manova/falak commit -m "feat(web): polish ModuleNavbar styling and responsive touch targets"
  ```

---

### Task 5: Full Verification & Integration Check

- [x] **Step 1: Run complete unit and lint suite**
  Run: `bun --cwd clients/manova/falak run typecheck`
  Run: `bun --cwd clients/manova/falak test apps/web/src`

- [x] **Step 2: Visual check on Desktop & Mobile**
  Verify `/` (Workspace entrance) and `/inventory` (Stocks module) at 390px and 1440px.
