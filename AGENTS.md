# fryto-ops

Fryto Ops — adaptive restaurant inventory ledger (localStorage MVP). Follows Goldstein/Abshodeh (`~/Dev/abshodeh`) UI/UX conventions and `@manovaspace/ui` design system. Bun monorepo: `apps/web` + `packages/core` + `packages/people`, following Orbit frontend product conventions.

## Commands

```bash
bun install
bun run dev         # http://localhost:16001 (@fryto/ops-web)
bun run build
bun run start
bun run typecheck
bun run lint
bun run format
bun run selfcheck   # @fryto/ops-core + @fryto/ops-people asserts
bun run clean
```

Dev server runs on **port 16001**.

## Stack

- Next.js 16 App Router (`apps/web`) — `en`/`fa` via Settings (localStorage); no `next-intl`
- `@fryto/ops-core` — inventory domain + localStorage (workspace package)
- `@fryto/ops-people` — payroll / KPI domain + localStorage (manager-only UI)
- `@manovaspace/tokens` / `@manovaspace/ui` via **`link:`** to Manova design-system (switch to `^` for CI/production)
- Biome, Tailwind 4, TypeScript, Bun 1.4 · Node ≥24
- `predev` / `prebuild` run manovaspace `ensure-build.mjs` (like jtash / orbit template)

## Brand tokens

| Role | Hex | Name |
| --- | --- | --- |
| Field | `#FFFFFF` | White (`--fryto-white`) |
| Brand | `#B82132` | Anabi (`--fryto-anabi`) |
| Structure | `#1A1A1A` | Charcoal (`--fryto-charcoal`) |
| Material | `#9AA1A8` | Steel (`--fryto-steel`) |

## Access (demo only)

Persona picker on login is **local demo gate only — not real security**.

| Role | How |
| --- | --- |
| Manager | Choose **Alireza Jafartash (Manager)** |
| Staff | Choose any other named persona |

### Seed profiles (Data page, manager)

| Profile | Trigger |
| --- | --- |
| Demo story | First empty load; **Reset to demo story** |
| QA matrix | **Reset to QA matrix** (story playlist + coverage extras) |

Shared catalog for both; only the movement playlist differs (`meta.seedProfile`).

Demo host: [`fryto-ops.demo.manova.space`](https://fryto-ops.demo.manova.space) — Caddy HTTP Basic Auth at the edge. See handbook `clients/fryto/domains.md` and `clients/fryto/services.md`.

## Docs

| Topic | Path |
| --- | --- |
| Ops overview | `handbook/docs/clients/fryto/products/ops/overview.md` |
| Ops MVP local design | `handbook/docs/clients/fryto/products/ops/design-mvp-local.md` |
| Ops PRD (Inventory) | `handbook/docs/clients/fryto/prd/ops-v1-mvp.md` |
| Ops People PRD (Payroll & KPI) | `handbook/docs/clients/fryto/prd/ops-people-v1.md` |
| Ports | `handbook/docs/clients/fryto/ports.md` |
| Orbit frontend setup | `handbook/docs/orbit/guides/orbit-frontend-setup.md` |

## Structure

```
fryto-ops/
├── apps/web/           # @fryto/ops-web — Next.js UI (port 16001)
│   └── src/app|components|styles
├── packages/core/      # @fryto/ops-core — enums, movements, balances, storage
├── packages/people/    # @fryto/ops-people — employees, payroll math, KPI evaluations
├── Dockerfile          # image (npm @manovaspace/*; no link:)
└── docker-compose.yml  # host 16001 → container 3000
```

## Do / don't

- **UI System & Design Tokens (Abshodeh / Goldstein standard)**:
  - Always import UI from `@manovaspace/ui` and tokens from `@manovaspace/tokens`.
  - **Zero Raw Inline Styles**: Never use ad-hoc `style={{ color: "var(--fryto-*)" }}` or `style={{ borderColor: ... }}`. Always use standard Tailwind semantic tokens: `bg-card`, `border-border`, `text-foreground`, `text-muted-foreground`, `bg-surface-sunken`, `bg-primary`.
  - **Adaptive Shell (Desktop + Mobile)**: Never constrain desktop to a narrow phone mock-up (`max-w-lg`). On desktop (`md:`), provide a wide fluid layout (`max-w-7xl`) with `@manovaspace/ui` `NavRail` / `ShellHeader`; on mobile/tablets, use greasy-thumb bottom navigation and the 4-Action Wizard.
  - **Entity Browser Standard**: All directories, balance tables, movement audit logs, and catalog screens MUST follow the `EntityBrowser` pattern (`@manovaspace/ui`): search toolbar, filter chips, responsive data table, and empty states.
  - **Persian/Bilingual Conventions**: All user-visible numerals on `fa` pages MUST render in Persian numerals (`۰-۹`) using `<DataValue>`, `DecimalInput`, and `formatLocaleNumber`, with clean Latin numbers (`0-9`) in API and state.
  - **Storage Compatibility**: Cold-chain storage requirements (`icebox` ❄️, `fridge` 🧊, `ambient` 📦) must be verified when assigning items to storage capabilities.
- Import domain/storage from `@fryto/ops-core` — not duplicated under the app.
- No API routes; persist via localStorage only.
- Prefer npm semver for `@manovaspace/*` outside the Manova workspace `link:` co-dev path.
- Do not mix payroll/KPI entities into `@fryto/ops-core`; People is a sibling module (see Ops People PRD).
- GitHub: `https://github.com/manovaspace/fryto-ops` (private)

## Verification (UI pilot)

```bash
bun install
bun run selfcheck          # @fryto/ops-core asserts
bun --filter @fryto/ops-web selfcheck   # locale-tag + format-toman
bun run typecheck
bun run lint
bun run build
```
