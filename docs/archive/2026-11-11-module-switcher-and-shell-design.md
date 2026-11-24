> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Design Specification: Module-Centric Navigation & Module Switcher Architecture
> Status (2026-11-14): implemented. Kept for history; the current rules are docs/ui/rules.md.

**Date:** 2026-11-11  
**Status:** In Review  
**Target:** `clients/manova/falak` (`@falak/web`)  
**Decisions Reference:** ADR-061 (Falak platform administration), ADR-040 (Agent configuration)

---

## 1. Problem Statement & Motivation

1. **Information Clutter & Lack of Module Immersion:**
   Previously, navigating into any module (e.g. Stocks `/inventory`) kept the global desktop sidebar `NavRail` and mobile bottom dock `MainNav` visible, displaying all other platform modules (Finance, People, Org) alongside the current module's sub-navigation. This created competing visual hierarchies and wasted up to 248px of horizontal screen width on desktop.

2. **Mobile Screen Space Exhaustion:**
   On mobile devices, users encountered three overlapping layers:
   - A fixed top header (`MobileTopBar`)
   - A horizontal section scroll bar (`ModuleNavbar` / `ModuleSectionTabs`)
   - A floating bottom dock (`MainNav`)
   This compressed the usable vertical viewport for forms and data tables down to less than 60% of the screen.

3. **Requirement:**
   - **Dedicated Module Navbars:** Each module (Stocks, Finance, People, Organization) must completely own its navigation surface. When inside Stocks, only Stocks sections (`عملیات و داشبورد`, `موجودی انبار`, `سوابق تراکنش‌ها`, `کاتالوگ پایه‌ها`, `گزارشات`) are displayed.
   - **Independent Module Switching:** Switching between modules must not rely on a persistent multi-module sidebar or bottom dock. Switching is handled via an explicit **Module Switcher** popover in the top header, supported on mobile by a quick-access drawer (hamburger menu).

---

## 2. Architecture & Component Hierarchy

### 2.1 Navigation Model

```
┌────────────────────────────────────────────────────────────────────────┐
│ Workspace Home (Entrance `/`):                                         │
│ Clean launcher grid of module cards (no sidebar rail, no bottom dock)  │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ Click Module Card
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Inside Module (`/inventory`, `/finance`, `/people`, `/org`):           │
│                                                                        │
│ 1. Header: Tenant Brand + [ 📦 انبارداری ▾ ] Module Switcher           │
│ 2. Module Navbar: Only current module's 5 sections (Full Width)        │
│ 3. Page Content: 100% viewport width (No 248px sidebar, no dock)       │
└────────────────────────────────────────────────────────────────────────┘
```

### 2.2 Component Breakdown

1. **`ModuleSwitcher.tsx` (New Component):**
   - Renders a trigger button showing current module icon, label, and chevron: `[ 📦 انبارداری ▾ ]`.
   - On click, opens an accessible Radix / `@manovaspace/ui` Popover (desktop) or compact Sheet (mobile) displaying:
     - 🏠 **میز کار** (`/` - Workspace Home)
     - Divider
     - List of enabled modules:
       - 📦 **انبارداری** (`/inventory` - tagged active)
       - 💳 **مالی** (`/finance`)
       - 👥 **پرسنل** (`/people`)
       - ⚙️ **سازمان** (`/org`)
     - Keyboard accessible (`Esc` to close, arrow keys to navigate, `Enter` to select).

2. **`ModuleNavbar.tsx` (Refined Component):**
   - Sticky top bar positioned directly below the main header.
   - Renders **strictly** the active module's sections defined in its `ModuleManifest`.
   - Desktop: Clean horizontal tab row with active indicators.
   - Mobile: Clean touch targets ($\ge 44\text{ px}$) without intrusive scrollbars.
   - Actions slot for quick module operations (e.g., `ثبت عملیات جدید +` in stocks).

3. **`AppShell.tsx` (Layout Orchestrator):**
   - **Desktop (`≥ lg`):**
     - When on `/`: renders `EntranceHeader` + module launcher cards. Zero `NavRail`.
     - When inside a module: renders `AppShellHeader` featuring `ModuleSwitcher`, quick actions, org switcher, notifications bell, and profile. Zero global `NavRail`. Full-width `main` content area.
   - **Mobile (`< lg`):**
     - Top bar has `[ ☰ ]` hamburger on the start side, current module title/picker in the center, and bell/profile on the end side.
     - **Removes `MainNav` bottom dock** when inside modules, reclaiming screen height for operations.
     - Hamburger opens `AppDrawer` / `MenuSheet` for full global destinations, org settings, version info, and logout.

---

## 3. Screen Layout Specifications

### 3.1 Desktop Layout (`≥ lg`)

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│  [Logo] نام مجموعه  |  [ 📦 انبارداری ▾ ]                    [ثبت عملیات +]  🔔  [کاربر] │
├────────────────────────────────────────────────────────────────────────────────────────┤
│  داشبورد و عملیات    موجودی انبار    سوابق تراکنش‌ها    کاتالوگ پایه‌ها    گزارشات         │
├────────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                        │
│  محتوای ماژول انبارداری (عرض کامل صفحه برای جداول، فیلترها و فرم‌های ثبت)              │
│                                                                                        │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

### 3.2 Mobile Layout (`< lg`)

```
┌─────────────────────────────────────────┐
│  [ ☰ ]     📦 انبارداری ▾      🔔 [کاربر] │  ← Mobile Top Bar
├─────────────────────────────────────────┤
│  داشبورد  |  موجودی  |  سوابق  |  کاتالوگ │  ← Touch-friendly Module Navbar
├─────────────────────────────────────────┤
│                                         │
│  محتوای عملیاتی بدون نوار پایین مزاحم   │
│                                         │
└─────────────────────────────────────────┘
```

### 3.3 Mobile Drawer (`MenuSheet` on Hamburger tap)

```
┌─────────────────────────────────────────┐
│  [Logo] نام سازمان            [× بستن]  │
├─────────────────────────────────────────┤
│  میز کار (Workspace Home)               │
├─────────────────────────────────────────┤
│  ماژول‌ها                                │
│  • 📦 انبارداری (فعال)                  │
│  • 💳 امور مالی                         │
│  • 👥 پرسنل                             │
├─────────────────────────────────────────┤
│  سازمان و مدیریت                         │
│  • 👥 اعضا و دسترسی‌ها                   │
│  • ⚙️ تنظیمات و برندینگ                 │
├─────────────────────────────────────────┤
│  نسخه سیستم ۰.۱۶.۰       [خروج از حساب] │
└─────────────────────────────────────────┘
```

---

## 4. File Changes & Interfaces

| File | Action | Purpose |
| --- | --- | --- |
| `apps/web/src/components/ModuleSwitcher.tsx` | **Create** | Dropdown/popover module picker with module icons, titles, and active indicator. |
| `apps/web/src/components/AppDrawer.tsx` | **Create** | Accessible mobile drawer opened via hamburger for global navigation, org settings, and logout. |
| `apps/web/src/components/AppShell.tsx` | **Modify** | Integrate `ModuleSwitcher` in header, remove global `NavRail` and `MainNav` dock inside modules, wire mobile hamburger drawer. |
| `apps/web/src/components/ModuleNavbar.tsx` | **Modify** | Polish horizontal tab styling, full-width container, clean touch targets. |
| `apps/web/src/components/shell-landmarks.test.ts` | **Modify** | Update navigation landmark tests to verify module-scoped nav and module switcher accessibility. |

---

## 5. Non-Negotiables & Design System Compliance

1. **Design Tokens Only:** Zero raw hex values; use `@manovaspace/tokens` and `@manovaspace/ui` variables (`bg-card`, `border-border`, `text-foreground`, `bg-primary/10`).
2. **Touch Targets:** Minimum 44×44 px touch targets for all interactive controls on mobile.
3. **Bilingual & RTL:** Seamless support for Persian (`fa`, RTL) and English (`en`, LTR).
4. **Accessibility:** Focus trap inside `ModuleSwitcher` popover and `AppDrawer` sheet; full keyboard navigation support (`Esc`, arrows, `Tab`).
5. **No Test Regressions:** All unit tests must pass (`bun test apps/web/src`).

---

## 6. Spec Self-Review Checklist

- [x] **Placeholder scan:** No TBD, TODO, or vague statements.
- [x] **Scope check:** Strictly covers module switcher, module navbar isolation, and mobile drawer.
- [x] **Consistency:** Aligns with approved UX recommendation and Falak module architecture.
- [x] **Ambiguity eliminated:** Exactly defines how desktop and mobile shells render on `/` vs inside modules.
