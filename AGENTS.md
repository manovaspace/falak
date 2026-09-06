# fryto-ops

Fryto Ops — phone-first inventory ledger (localStorage MVP). Bun monorepo: `apps/web` + `packages/core` + `packages/people`, following Orbit frontend product conventions.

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

- Import UI from `@manovaspace/ui` when it fits; else accessible HTML + brand vars
- **Pilot conventions** (inventory sheet + balances readout):
  - **Sheet** — bottom `SheetContent` for phone-first movement logging (`stock-movement-sheet.tsx`); control via `open` / `onOpenChange`
  - **Forms** — `Button`, `Input`, `Label`, `Select` (+ `SelectTrigger` / `SelectContent` / `SelectItem`), `Textarea`; no react-hook-form in MVP
  - **ConfirmDialog** — destructive confirms (e.g. catalog deactivate) with translated `title`, `description`, `confirmLabel`, `cancelLabel`, `variant="destructive"`
  - **toast** — `toast({ title, variant: "success" | "destructive" })` for save/reset/import outcomes; `Toaster` in `persistent-providers.tsx`
  - **DataValue** — locale-aware numeric readouts via `localeToBcp47(locale)` from `@/lib/locale-tag` (balances qty, sheet qty preview)
- Import domain/storage from `@fryto/ops-core` — not duplicated under the app
- Keep phone-first; max content width ~`max-w-lg`
- No API routes; persist via localStorage only
- Prefer npm semver for `@manovaspace/*` outside the Manova workspace `link:` co-dev path
- Do not mix payroll/KPI entities into `@fryto/ops-core`; People is a sibling module (see Ops People PRD)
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
