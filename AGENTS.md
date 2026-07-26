# fryto-ops

Fryto Ops — phone-first inventory ledger (localStorage MVP). White field, anabi red mark, charcoal type.

## Commands

```bash
pnpm install
pnpm dev      # http://localhost:16001
pnpm build
pnpm start
pnpm typecheck
pnpm lint
pnpm format
pnpm selfcheck
pnpm clean
```

Dev server runs on **port 16001**.

## Stack

- Next.js 16 (App Router)
- English only — no `next-intl` in MVP
- `@manovaspace/tokens`, `@manovaspace/ui`
- Biome, Tailwind 4, TypeScript
- pnpm 11 · Node ≥24

## Brand tokens

| Role | Hex | Name |
| --- | --- | --- |
| Field | `#FFFFFF` | White (`--fryto-white`) |
| Brand | `#B82132` | Anabi (`--fryto-anabi`) |
| Structure | `#1A1A1A` | Charcoal (`--fryto-charcoal`) |
| Material | `#9AA1A8` | Steel (`--fryto-steel`) |

## Access (demo only)

PIN gate is **local demo gate only — not real security**.

| Role | PIN |
| --- | --- |
| Manager | `1111` |
| Staff | `2222` |

Staff cannot mutate catalog or locations.

## Docs

| Topic | Path |
| --- | --- |
| Ops overview | `handbook/docs/clients/fryto/products/ops/overview.md` |
| Ops MVP local design | `handbook/docs/clients/fryto/products/ops/design-mvp-local.md` |
| Ops PRD | `handbook/docs/clients/fryto/prd/ops-v1-mvp.md` |
| Client overview | `handbook/docs/clients/fryto/overview.md` |
| Ports | `handbook/docs/clients/fryto/ports.md` |

## Structure

| Path | Role |
| --- | --- |
| `src/app/page.tsx` | Role-aware home |
| `src/app/catalog/` | Item catalog CRUD (manager) |
| `src/app/locations/` | Location tree CRUD (manager) |
| `src/app/movements/*` | Receive / transfer / waste / adjust / issue |
| `src/app/balances/` | Derived balances |
| `src/app/audit/` | Movement audit filters |
| `src/app/data/` | Export / import / reset (manager) |
| `src/domain/` | Enums, types, balances, applyMovement, session |
| `src/storage/` | localStorage repo, seed, backup |
| `src/components/` | Ops provider, auth PIN, forms |
| `src/styles/fryto-ops.css` | Brand CSS variables |

## Do / don't

- Import UI from `@manovaspace/ui` when buttons/inputs fit; else accessible HTML + brand vars
- Keep phone-first; max content width ~`max-w-lg`
- Anabi red for brand signals; charcoal for body type; steel for secondary/hairlines
- No API routes; persist via localStorage only
- English only
- GitHub: `https://github.com/manovaspace/fryto-ops` (private)
