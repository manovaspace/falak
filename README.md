# Fryto Ops

Internal inventory MVP for Fryto — Next.js + localStorage.

## Monorepo

| Package | Role |
| --- | --- |
| `@fryto/ops-web` | Next.js App Router UI (`apps/web`) |
| `@fryto/ops-core` | Domain ledger + localStorage (`packages/core`) |

Aligned with [Orbit frontend setup](https://handbook.dev.manova.space/guides/orbit-frontend-setup): bun run workspace, `@manovaspace/ui` + tokens, webpack for `link:` packages.

## Quick start (Manova workspace)

```bash
cd ~/Dev/Manova/clients/fryto/ops
bun install
bun run dev   # http://localhost:16001
```

### Demo login

Pick a **persona** from the dropdown (no PIN). Manager = Alireza Jafartash; other names are Staff.

Demo path: continue → receive → transfer → waste → balances / audit. Manager: **People** + **Data**.

## Container deployment

The isolated Docker build installs `@orbit/versioning` from Manova's private registry. Set `NPM_TOKEN` in the deployment environment before running `docker compose build` or `docker compose up --build`; Compose passes it to BuildKit as a build secret, so it is not stored in the image or build arguments.
