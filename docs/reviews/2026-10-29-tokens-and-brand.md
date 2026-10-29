# Design system and token review — 2026-10-29

**Scope:** `@manovaspace/ui` 0.9.0, `@manovaspace/tokens` 0.1.3, and how `apps/web` uses them.
**Verdict:** the shared system is sound; the product's use of it is not. The app declares its own palette, ignores the token package and the existing `theme.json`, and reused a green as "brand" that is not the Fryto brand.

Follows the 2026-10-27 review, which raised brand drift as one item among many. This one covers the token layer only.

## What was wrong

### 1. Three sources of truth for colour (High)

| Source | Says the action colour is |
| --- | --- |
| `apps/web/public/theme.json` | Anabi `#b82132` (`color.action.500`, referenced by `semantic.light.primary`) |
| `apps/web/src/app/globals.css` `:root` | Green `#176b45` |
| `@manovaspace/tokens` default | Blue `#2563eb` |

`theme.json` is the only one that is right, and nothing reads it. `ThemeProvider`/`TokenProvider` from `@manovaspace/ui` (`remoteUrl`/`overridePath`) is never mounted, and `@manovaspace/tokens` is a dependency the CSS never imports. So the brand is declared, shipped as a static asset, and ignored.

The green also leaked into values that are not tokens at all: `rgb(23 107 69 / 22%)` in focus outlines, button shadows and selected-card rings, and `themeColor: "#176b45"` in the root layout.

### 2. Semantic status tokens exist and are bypassed (Medium)

`@manovaspace/tokens` defines `status-success`, `status-warning`, `status-danger`, and `@manovaspace/ui` exposes them as `bg-status-success` / `text-status-success`. The app instead hardcoded Tailwind's palette in five components (`emerald-500`, `emerald-600`, `emerald-700`, `emerald-950`, plus `dark:` variants), so those states cannot follow a theme and drift from the status tokens.

### 3. A tone with no class (Medium)

`operations.ts` gave the receipt action `tone: "emerald"`, and `chart-tone--emerald` / `action-card--emerald` were never defined. Receipt rows rendered an icon chip with no colour or background. The same map is the only place the operation palette is described, so the missing class was invisible in code review.

### 4. Dark mode is half-declared (Low, currently unreachable)

`globals.css` has a `.dark` block that sets `--primary`, `--ring` and the sidebar roles but not `--background`, `--card`, `--foreground`, `--border` or `--muted`; `:root` wins for those, so adding `.dark` produced no visual change at all (verified in the browser). Components still carry `dark:` utilities for a mode the app never enters. There is no theme switch.

### 5. Palette roles, not brand

`--brand` aliased `--primary`, and `--brand-soft`/`--brand-dark` aliased `--accent`/`--accent-foreground`, so "brand" was a synonym for a green the brand does not use, and every hued shadow was hand-tuned around it.

## What this change does

- `--primary`, `--primary-hover`, `--ring`, the sidebar brand roles and `themeColor` are Anabi `#b82132` (hover `#971b29`).
- Neutrals move off the green cast onto the documented structure/material values: ink `#1a1a1a`, paper `#f7f6f4`, borders `#e5e3df`, quiet text `#6b6f72`, steel `#9aa1a8`.
- `--accent`/`--brand-soft` become the brand's own pale field (`#fbeaec` / `#8d1523`), so chips, active nav and selected rows read as brand rather than a second green.
- Hued shadows, focus rings and the selected-card ring derive from `var(--brand)` via `color-mix`, so the next brand change touches one value.
- `--destructive` moves to a deeper red (`#9b1c1c`) so it stays distinguishable from the brand, and the wizard success check now uses `status-success` — a brand-red tick would read as a failure.
- Operation tones: `green` → `brand`, the undefined `emerald` → `brand`, with `.action-card--brand` / `.chart-tone--brand` added and the old `--green` classes kept as aliases. `gold`/`slate` inks became tokens (`--gold-ink`, `--slate-ink`).
- Status colours use `status-success` tokens instead of `emerald-*` utilities, and their `dark:` variants are gone (the token flips itself).
- The `.dark` block now mirrors every light role, so the app inverts as a whole if a theme switch is added. No switch is added here.

Contrast after the change (WCAG 2.2): white on Anabi 6.36:1, Anabi on paper 5.89:1, body ink on paper 16.1:1, quiet text on paper 4.69:1, danger 8.15:1, accent text 7.99:1, gold ink 5.18:1. All pass AA for normal text.

## Resolved after this review

- **Token layer wired.** `layout.tsx` resolves `public/theme.json` on the server, emits the runtime token style in `<body>` (so the first paint is branded) and mounts `TokenProvider` for client reloads. The hand-written `:root`/`.dark` semantic blocks are gone; `globals.css` keeps aliases and product-only tones.
- **Two wizard shells.** The receipt wizard moved to `ProgressiveDialog`; `WizardShell`, `StepProgress`, `WizardSection`, `WizardFooter` and `SuccessPage` are deleted.

## What is still open

1. **Red brand vs danger.** Both are red. Keep icon + label on destructive actions and never signal danger by colour alone.
2. **`globals.css` is a second design system** (local `Badge`, `TextField`, `Dropdown`, `DatePicker`, `Icon` shadowing `@manovaspace/ui`, plus hundreds of bespoke rules). The leaf primitives are being replaced screen by screen.
