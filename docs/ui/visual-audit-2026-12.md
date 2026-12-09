---
title: Visual and compatibility audit (2026-12)
description: Code and responsive compatibility audit of apps/web across 390/768/1440 px, iOS Safari, Android Chrome, and RTL (#877).
---

# Visual and compatibility audit (2026-12-09)

Audit of `apps/web/src` across mobile (390 px), tablet (768 px), desktop (1440 px), cross-browser behaviour (iOS Safari, Android Chrome, Firefox), and RTL/Persian layout.

## Fixed in this PR

| Severity | Area | Finding & fix | File |
| --- | --- | --- | --- |
| High | Viewport & virtual keyboard | Added `viewportFit: "cover"` and `interactiveWidget: "resizes-content"` to `viewport` so `env(safe-area-inset-*)` works on iOS Safari and Android Chrome resizes `dvh` under the keyboard. | `apps/web/src/app/layout.tsx` |
| High | Sheet & Dialog scroll/keyboard | Added `max-h-dvh` on `full` sheet, `max-h-dvh`/`max-h-[85dvh]` flex column + `min-h-0 flex-1 overflow-y-auto overscroll-contain` on `drawer` and `DialogContent`. | `apps/web/src/components/Sheet.tsx` |
| High | RTL back arrow | Replaced `IconButton icon="back"` with `BackButton` (`rtl:-scale-x-100`) on `full` sheet header. | `apps/web/src/components/Sheet.tsx` |
| High | Sticky header overlap (1440 px) | Offset desktop `ModuleNavbar` below `ShellHeader` (`top-[4.5625rem]`) and updated `--entity-browser-sticky-top` to `7.3125rem` when `ModuleNavbar` is present. | `apps/web/src/shell/AppShell.tsx`, `apps/web/src/shell/ModuleNavbar.tsx` |
| High | Tablet table squeeze (768 px) | Switched `StaffPage` from `EntityDataTable` (`md` breakpoint) to `AdaptiveEntityTable` (`lg` breakpoint) so 768 px keeps `RowList` cards. | `apps/web/src/features/people/StaffPage.tsx` |
| Medium | iOS Safari `100vh` jump | Replaced `min-h-screen` and `min-height: 100vh` with `min-h-dvh` / `100dvh`. | `apps/web/src/shell/AppShell.tsx`, `apps/web/src/app/globals.css` |
| Medium | RTL negative amounts | Added `dir="ltr"` and `inline-block` on `PriceValue` so negative signs never reorder in RTL. | `apps/web/src/components/PriceValue.tsx` |
| Medium | Touch target on filter chips | Added `::before` 44 px hit-area expansion below `lg` on `[data-slot="entity-filter-meta-row"] [data-slot="badge"] > button`. | `apps/web/src/app/globals.css` |
| Low | Duplicate CSS rule | Removed duplicate `[role="radiogroup"]:has(> button[role="radio"])` block. | `apps/web/src/app/globals.css` |

## Remaining follow-ups (tracked separately)

- **#1201:** Searchable picker sheet resizing/hiding results under mobile keyboard (expense category).
- **#878 / #879:** Drain `scripts/check-ui.allow.mjs` (`kit-look-override: 311`) once `@manovaspace/tokens` (`manovaspace/design-system#186`) is released.
- **`PayrollPage` month input (`apps/web/src/features/people/PayrollPage.tsx:95`):** `<Input type="month" />` lacks native picker UI in Firefox and uses Gregorian in iOS Safari; replace with Jalali/Gregorian period `Select` when Payroll is updated.
- **Minor list/select alignment:** `LocationDetailPage.tsx` still uses `ListToolbar` directly; `ScopePicker.tsx`, `CatalogLocationFields.tsx`, `CatalogReasonFields.tsx` use `SelectTrigger` without `size="touch"`.
