# Design-system consolidation — 2026-10-29

Follows `docs/reviews/2026-10-29-tokens-and-brand.md`. Three items, five PRs, smallest blast radius first.

## Global constraints

- No new local primitive; every touched screen moves its primitives to `@manovaspace/ui`.
- No hex literals outside `public/theme.json` and `globals.css` token declarations.
- Every PR: `bun run typecheck`, `bun run lint`, `bun test apps/web/src`, `bun run build`; receipt/movement wizards driven in the browser before merge.
- Tier 1 policy: topic branch, PR, merge via `o pr`.

## Task 1 — Receipt wizard onto `ProgressiveDialog`

Replace `WizardShell`/`WizardSection`/`WizardFooter` in `ReceiptWizard` with `ProgressiveDialog` + `StepSection`; render success with `SuccessContent` inside the dialog. Delete `WizardShell`, `StepProgress`, `WizardSection`, `WizardFooter`, `SuccessPage`, and their CSS (`.wizard-*`, `.step-progress*`, `.success-page*`), keeping `.page-back`.

**Acceptance:** receipt flow works end to end; `ReceiptWizard.test.ts` pins the composition; `WizardComponents.tsx` exports no shell; `globals.css` loses the wizard block.

## Task 2 — One source of truth for colour

Rewrite `apps/web/public/theme.json` to the shipped palette (paper/ink/steel, Anabi action scale, pale-rose accent) with `deriveSemanticDark` supplying dark. Resolve it on the server with `resolveInitialTokens`, render `OrbitTokensHead` in `<head>`, mount `TokenProvider initialTokens`. Delete the `:root`/`.dark` semantic blocks from `globals.css` and rename `--ink/--paper/--surface/--line/--brand` usages to the token names.

**Acceptance:** no flash on first paint; editing `theme.json` changes the app without touching CSS; `globals.css` declares no semantic colour; dark (`.dark`) inverts correctly.

## Task 3 — Leaf primitives

Swap local `Badge`, `EmptyState`, `SearchField` for `@manovaspace/ui` equivalents (`Badge`, `EmptyState`, `EntitySearchField`) on Catalog, Inventory, Receipts, Activity, Team; delete the local exports when unused.

## Task 4 — Form fields

`TextField`/`SelectField`/`IconButton` from `components/ui.tsx` → `Label` + `Input`/`Select`/`FieldFeedback` and DS `Button size="icon"`; delete the local exports when unused.

## Task 5 — DatePicker and Sheet

`DatePicker.tsx` → `DateTimePicker`; `Sheet.tsx` wrapper → DS `Sheet`. Delete the local files and their CSS.

## Deferred

- `Icon` (26 files) → `@manovaspace/ui` icons. Highest risk, lowest urgency; map names per screen when that screen is touched.
- The remaining bespoke CSS rules migrate with the screens that use them.
