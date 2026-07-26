# Fryto Ops

Internal inventory MVP for Fryto — Next.js + localStorage.

## Monorepo

| Package | Role |
| --- | --- |
| `@fryto/ops-web` | Next.js App Router UI (`apps/web`) |
| `@fryto/ops-core` | Domain ledger + localStorage (`packages/core`) |

Aligned with [Orbit frontend setup](https://handbook.dev.manova.space/guides/orbit-frontend-setup): pnpm workspace, `@manovaspace/ui` + tokens, webpack for `link:` packages.

## Quick start (Manova workspace)

```bash
cd ~/Dev/Manova/clients/fryto/ops
pnpm install
pnpm dev   # http://localhost:16001
```

### Demo PINs

| Role | PIN |
| --- | --- |
| Manager | `1111` |
| Staff | `2222` |

Demo path: unlock → receive → transfer → waste → balances / audit. Manager: **Data** for export/import/reset.
