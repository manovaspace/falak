# Menu Sheet Accessibility Refactor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the hand-rolled `Sheet` + `MenuSheet` bespoke implementation in `fryto-ops` with the production-grade `NavMobileSheet` from the already-installed `@manovaspace/ui@^0.4.0`, fixing two HIGH accessibility/motion violations and three MEDIUM/LOW design-system deviations identified in the interface review.

**Architecture:**
Replace `apps/web/src/components/Sheet.tsx` (custom `createPortal` + hand-rolled focus trap) and `apps/web/src/components/MenuSheet.tsx` (raw CSS class list) with `NavMobileSheet` from `@manovaspace/ui` — which is already installed (`^0.4.0`) and ships with `NavMobileSheetProps { id?, open, onOpenChange, title?, description?, children, footer?, userCard?, className? }`. The hamburger button in `page.tsx` will be updated to the `open` / `onOpenChange` props pattern; the bespoke `Sheet.tsx` and its CSS blocks in `globals.css` are **not** deleted in this plan because `AlertsSheet` and `OperationsSheet` still depend on them (follow-up plan).

**Tech Stack:** Next.js 16 (App Router), React 19, Tailwind CSS v4, `@manovaspace/ui@^0.4.0` (already in `bun.lock`), Biome, TypeScript 6, Bun 1.4.

## Global Constraints

- Working branch: `feat/fryto-ops-next-nest-migration` (current HEAD). All commits go here; no push to remote.
- Zero `cd` rule: use `bun run --cwd clients/fryto/ops` or `bun --filter @fryto/ops-web`.
- All code must pass `bun --filter @fryto/ops-web typecheck` (zero TS errors) and `biome check .` (zero Biome errors).
- Do NOT change visual appearance. The Fryto brand colors, fonts, and item layout must look identical post-migration.
- Do NOT delete `apps/web/src/components/Sheet.tsx` or its CSS in `globals.css` — `AlertsSheet` and `OperationsSheet` still depend on them.
- Persian locale is primary (`lang="fa" dir="rtl"`). The physical-edge RTL fix in `@manovaspace/ui` is already correct for this locale.
- Reuse existing i18n keys: `t("menu")` for the sheet title; `t("close")` is used internally by `@manovaspace/ui`.

---

### Task 1: Add `prefers-reduced-motion` guard to existing Sheet animations

**Why first:** HIGH escalation trigger patchable in two lines without touching any component. Independently testable and mergeable on its own.

**Files:**
- Modify: `apps/web/src/app/globals.css` (after line ~853, the `@keyframes drawer-in` closing brace)

**Interfaces:**
- Consumes: Existing `.sheet` and `.sheet.sheet--drawer` CSS rules
- Produces: `animation: none` when the OS has reduced-motion enabled

- [ ] **Step 1: Append the reduced-motion media block**

  Open `apps/web/src/app/globals.css`. After the closing `}` of `@keyframes drawer-in` (around line 853), add:

  ```css
  @media (prefers-reduced-motion: reduce) {
    .sheet,
    .sheet.sheet--drawer {
      animation: none;
    }
  }
  ```

- [ ] **Step 2: Manual verification**

  In Chrome DevTools → Rendering → Emulate CSS media feature `prefers-reduced-motion: reduce`. Open and close the menu sheet. Confirm no animation plays. Revert the DevTools emulation.

- [ ] **Step 3: Run type-check and lint**

  ```bash
  bun --filter @fryto/ops-web typecheck
  bun run --cwd clients/fryto/ops lint
  ```
  Expected: zero errors.

- [ ] **Step 4: Commit**

  ```bash
  git -C clients/fryto/ops add apps/web/src/app/globals.css
  git -C clients/fryto/ops commit -m "fix(a11y): respect prefers-reduced-motion in sheet animations"
  ```

---

### Task 2: Wire `@manovaspace/ui` styles into the Next.js layout

**Why second:** `NavMobileSheet` needs the Radix overlay and `tw-animate-css` data-state animation utilities. Currently `layout.tsx` only imports `globals.css`, which has no `@manovaspace/ui` stylesheet.

**Files:**
- Modify: `apps/web/src/app/globals.css` (top of file — add one `@import` line)

**Interfaces:**
- Consumes: `@manovaspace/ui/styles.css` (in installed `node_modules/.bun/@manovaspace+ui@0.4.0+.../dist/styles.css`)
- Produces: Tailwind token aliases (`--color-border`, `--color-background`, `--color-ring`, `--color-muted-foreground`) and `tw-animate-css` `data-[state=*]` utilities available globally

> **Note on token cascade:** `@manovaspace/ui` tokens are declared in `:root`. The Fryto-specific vars (`--surface`, `--ink`, `--brand`, etc.) are declared later in the same `:root` block so they win via source order. Visual appearance is unchanged.

- [ ] **Step 1: Add the import at the top of `globals.css`**

  Line 1–3 of `apps/web/src/app/globals.css` should become:

  ```css
  @import url("https://fonts.googleapis.com/css2?family=Vazirmatn:wght@400;500;600;700;800&display=swap");
  @import "@manovaspace/ui/styles.css";
  @import "tailwindcss";
  ```

- [ ] **Step 2: Verify the build compiles**

  ```bash
  bun --filter @fryto/ops-web build
  ```
  Expected: exits 0. If PostCSS can't resolve `@manovaspace/ui/styles.css`, change to the node-resolved path relative to the CSS file, or configure `postcss.config.mjs` with the resolved module path.

- [ ] **Step 3: Visual regression check (manual)**

  ```bash
  bun --filter @fryto/ops-web dev
  ```
  Open `http://localhost:16001`. Confirm brand green (`#176b45`), Vazirmatn font, and layout match the pre-task baseline. If a color appears overridden, move the `@import "@manovaspace/ui/styles.css"` to before the Google Fonts `@import` line to give the Fryto `:root` higher cascade priority.

- [ ] **Step 4: Commit**

  ```bash
  git -C clients/fryto/ops add apps/web/src/app/globals.css
  git -C clients/fryto/ops commit -m "feat(web): import @manovaspace/ui styles for Radix sheet primitives"
  ```

---

### Task 3: Replace `MenuSheet` with `NavMobileSheet` from `@manovaspace/ui`

**Why third:** Main fix — swaps the broken focus trap and one-way animation for the Radix-backed production sheet.

**Files:**
- Modify: `apps/web/src/components/MenuSheet.tsx` (full rewrite of component body, no new file)
- Modify: `apps/web/src/app/page.tsx` (update single `<MenuSheet>` call site ~line 504)

**Interfaces:**
- Consumes:
  - `NavMobileSheet` from `"@manovaspace/ui"` — props: `{ id?, open: boolean, onOpenChange: (open: boolean) => void, title?: ReactNode, description?: ReactNode, children: ReactNode, footer?: ReactNode, userCard?: ReactNode, className?: string }`
  - `useI18n()` → `{ t, locale }` (unchanged)
  - `User` type from `"../lib/store"` (unchanged)
  - `Icon`, `type IconName` from `"./Icon"` (unchanged)
- Produces:
  - `MenuSheet({ open, onOpenChange, user, onSelect })` — `open`/`onOpenChange` replace the former `onClose`; `onSelect` callback unchanged

- [ ] **Step 1: Rewrite `MenuSheet.tsx`**

  Replace the entire file contents with:

  ```tsx
  "use client";

  import { NavMobileSheet } from "@manovaspace/ui";
  import { useI18n } from "../lib/i18n";
  import type { User } from "../lib/store";
  import Icon, { type IconName } from "./Icon";

  export type MenuTarget =
    | "profile"
    | "catalog"
    | "team"
    | "settings"
    | "home"
    | "operations"
    | "inventory"
    | "activity"
    | "adjust";

  type MenuSheetProps = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    user: User;
    onSelect: (target: MenuTarget) => void;
  };

  export default function MenuSheet({
    open,
    onOpenChange,
    user,
    onSelect,
  }: MenuSheetProps) {
    const { locale, t } = useI18n();
    const isAdmin = user.role === "admin";

    const entries: {
      target: MenuTarget;
      icon: IconName;
      label: string;
      hint?: string;
    }[] = [
      {
        target: "profile",
        icon: "user",
        label: t("profile"),
        hint: user.name[locale],
      },
      ...(isAdmin
        ? [
            {
              target: "catalog" as const,
              icon: "list" as const,
              label: t("catalog"),
            },
          ]
        : []),
      ...(isAdmin
        ? [{ target: "team" as const, icon: "users" as const, label: t("team") }]
        : []),
      { target: "settings", icon: "settings", label: t("settings") },
      { target: "home", icon: "home", label: t("home") },
      { target: "operations", icon: "plus", label: t("operations") },
      { target: "inventory", icon: "box", label: t("inventory") },
      { target: "activity", icon: "history", label: t("activity") },
      ...(isAdmin
        ? [
            {
              target: "adjust" as const,
              icon: "adjust" as const,
              label: t("adjust"),
            },
          ]
        : []),
    ];

    return (
      <NavMobileSheet
        open={open}
        onOpenChange={onOpenChange}
        title={t("menu")}
        className="bg-[var(--surface)] text-[var(--ink)]"
      >
        <nav className="sheet-list" aria-label={t("menu")}>
          {entries.map((entry) => (
            <button
              key={entry.target}
              type="button"
              className="sheet-option"
              onClick={() => {
                onOpenChange(false);
                onSelect(entry.target);
              }}
            >
              <span className="sheet-option__icon sheet-option__icon--neutral">
                <Icon name={entry.icon} />
              </span>
              <span className="sheet-option__copy">
                <strong>{entry.label}</strong>
                {entry.hint && <small>{entry.hint}</small>}
              </span>
            </button>
          ))}
        </nav>
      </NavMobileSheet>
    );
  }
  ```

  > `className="bg-[var(--surface)] text-[var(--ink)]"` on `NavMobileSheet` bridges the Fryto token names to the `bg-background` default from `@manovaspace/ui` without altering any global token.

- [ ] **Step 2: Update the call site in `page.tsx`**

  Find the `{menuOpen && (<MenuSheet .../>)}` block around line 504–515 and replace it:

  **Before:**
  ```tsx
  {menuOpen && (
    <MenuSheet
      user={user}
      onSelect={(target) => {
        setMenuOpen(false);
        if (target === "operations") setOperationsOpen(true);
        else if (target === "adjust") onAction("adjust");
        else setPage(target);
      }}
      onClose={closeMenu}
    />
  )}
  ```

  **After:**
  ```tsx
  <MenuSheet
    open={menuOpen}
    onOpenChange={setMenuOpen}
    user={user}
    onSelect={(target) => {
      if (target === "operations") setOperationsOpen(true);
      else if (target === "adjust") onAction("adjust");
      else setPage(target);
    }}
  />
  ```

  > The conditional `{menuOpen && ...}` is removed because Radix Dialog manages its own mount/unmount, enabling the exit animation before the component disappears.

- [ ] **Step 3: Run type-check**

  ```bash
  bun --filter @fryto/ops-web typecheck
  ```
  Expected: zero errors. If `onClose` is still referenced somewhere: `grep -n "onClose" apps/web/src/app/page.tsx`.

- [ ] **Step 4: Run Biome linter**

  ```bash
  bun run --cwd clients/fryto/ops lint
  ```
  Expected: zero errors.

- [ ] **Step 5: Manual smoke test**

  ```bash
  bun --filter @fryto/ops-web dev
  ```
  1. Open `http://localhost:16001`. Click the hamburger (☰) button.
  2. Confirm the menu slides in from the right.
  3. Click an item (e.g. Inventory). Confirm the sheet slides *out* before navigation (exit animation present).
  4. Re-open. Press `Escape`. Sheet closes; focus returns to the hamburger button.
  5. Re-open. Tab through every item and the close button. Confirm Tab stays inside the sheet (wraps at end back to first item — no focus escaping to the page behind).
  6. Shift-Tab goes backwards through the same items.
  7. With DevTools `prefers-reduced-motion: reduce` emulation on: open/close; confirm no animation plays.

- [ ] **Step 6: Commit**

  ```bash
  git -C clients/fryto/ops add apps/web/src/components/MenuSheet.tsx apps/web/src/app/page.tsx
  git -C clients/fryto/ops commit -m "refactor(web): replace bespoke Sheet+MenuSheet with NavMobileSheet from @manovaspace/ui

  - Fixes broken Tab focus trap (was buttons-only; Radix traps all focusable elements)
  - Adds bidirectional slide-in/slide-out animations via Radix data-state
  - Removes dependence on hardcoded direction:rtl CSS hacks; physical right-edge docking in @manovaspace/ui is RTL-safe
  - Reuses i18n t('menu') key for accessible sheet title"
  ```

---

### Task 4: Patch the hardcoded icon color token

**Why:** LOW finding from the review. One-line CSS change to stop bypassing the installed design token ramp.

**Files:**
- Modify: `apps/web/src/app/globals.css` (line ~901, `.sheet-option__icon--neutral`)

**Interfaces:**
- Consumes: `--muted-foreground` CSS variable (available after Task 2's `@manovaspace/ui/styles.css` import)
- Produces: `.sheet-option__icon--neutral` uses `var(--muted-foreground, #4a5750)` — fallback preserved, visually identical

- [ ] **Step 1: Replace the hardcoded color**

  Find this block (~line 901):
  ```css
  .sheet-option__icon--neutral {
    color: #4a5750;
    background: var(--slate-soft);
  }
  ```

  Change to:
  ```css
  .sheet-option__icon--neutral {
    color: var(--muted-foreground, #4a5750);
    background: var(--slate-soft);
  }
  ```

- [ ] **Step 2: Visual check**

  Open the menu sheet and confirm the icon tint is unchanged.

- [ ] **Step 3: Commit**

  ```bash
  git -C clients/fryto/ops add apps/web/src/app/globals.css
  git -C clients/fryto/ops commit -m "fix(tokens): bridge sheet-option icon color to muted-foreground design token"
  ```

---

### Task 5: Final verification pass

**Files:** (read-only — no edits)

- [ ] **Step 1: Confirm `Sheet.tsx` still exists unchanged**

  ```bash
  wc -l clients/fryto/ops/apps/web/src/components/Sheet.tsx
  ```
  Expected: `98` lines.

- [ ] **Step 2: Full monorepo type-check**

  ```bash
  bun run --cwd clients/fryto/ops typecheck
  ```
  Expected: zero errors across `@fryto/ops-web` and `@fryto/api`.

- [ ] **Step 3: Full monorepo lint**

  ```bash
  bun run --cwd clients/fryto/ops lint
  ```
  Expected: zero errors.

- [ ] **Step 4: Verify git log**

  ```bash
  git -C clients/fryto/ops log --oneline -5
  ```
  Expected (newest first):
  ```
  <hash> fix(tokens): bridge sheet-option icon color to muted-foreground design token
  <hash> refactor(web): replace bespoke Sheet+MenuSheet with NavMobileSheet from @manovaspace/ui
  <hash> feat(web): import @manovaspace/ui styles for Radix sheet primitives
  <hash> fix(a11y): respect prefers-reduced-motion in sheet animations
  <hash> chore(web): configure Vercel production deployment and standalone fallback
  ```

- [ ] **Step 5: Final keyboard-only accessibility walkthrough**

  Load `http://localhost:16001`. Tab to the hamburger button. Press Enter. Confirm:
  - Focus moves inside the sheet immediately (Radix auto-focuses first interactive element).
  - Tab cycles all menu items and the close button without escaping to the page.
  - Shift-Tab goes backwards.
  - Escape closes the sheet and returns focus to the hamburger button.

---

## Post-plan: follow-up for remaining sheets

`AlertsSheet` and `OperationsSheet` share the same `Sheet.tsx` primitive and have identical HIGH focus-trap issues. After this plan is merged, open:

> **"AlertsSheet + OperationsSheet migration to `@manovaspace/ui`"**

That plan can then safely delete `apps/web/src/components/Sheet.tsx` and purge the `.sheet`, `.sheet--drawer`, `.dialog-backdrop--drawer`, `drawer-in`, `dialog-in` CSS blocks from `globals.css` entirely.
