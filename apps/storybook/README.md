# Falak Storybook

Web UI component, page and flow catalogue for Falak (ADR-078 phase 3).

## Run

Run from the repository root:

- `bun run storybook` serves Storybook on port `10112` (`storybook dev -p 10112 --no-open`).
- `bun run build-storybook` writes a static build to `apps/storybook/storybook-static/`.
- `STORYBOOK_BASE` sets the Vite `base` path for a static deploy (default `/`), read in `.storybook/main.ts`.

## Stories

- `src/stories/theme/`: design tokens.
- `src/stories/components/`: shared components.
- `src/stories/pages/`: full page compositions.
- `src/stories/flows/`: multi-step user flows.

## UI gallery

- `bun run ui:gallery -- --storybook` captures the built `apps/storybook/storybook-static` output (no live API). Run `bun run build-storybook` first.
