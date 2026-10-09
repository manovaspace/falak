# Fryto Ops

Internal inventory MVP for Fryto — Next.js + localStorage.

## Monorepo

| Package | Role |
| --- | --- |
| `@fryto/ops-web` | Next.js App Router UI (`apps/web`) |
| `@fryto/ops-core` | Domain ledger + localStorage (`packages/core`) |
| `@fryto/ops-people` | Employee, payroll, KPI domain + separate localStorage (`packages/people`) |

Aligned with [Orbit frontend setup](https://handbook.dev.manova.space/guides/orbit-frontend-setup): Bun workspaces, `@manovaspace/ui` + tokens, and webpack for workspace packages.

## Quick start (Manova workspace)

```bash
cd ~/Dev/Manova/clients/fryto/ops
bun install
bun run dev   # http://localhost:16001
```

### Demo login

Pick a **persona** from the dropdown (no PIN). Manager = Alireza Jafartash; other names are Staff.

Demo path: continue → receive → transfer → waste → balances / audit. Manager: **People** + **Data**.

People is a manager-only demo module for employee profiles, period KPI scoring, and pay calculation. Its default Ahmad Salari fixture follows the locked PRD example. Data stays in this browser's localStorage; the persona picker is a demo gate, not payroll security.

## Environments

The first hosted environment is **dev** on Manova's shared VPS. The existing
`fryto-ops.demo.manova.space` route points through shared Caddy to this app's
Compose port `16001`; the hostname is an existing endpoint, not a separate
server. Its eventual role as the dev URL or a demo alias must be clear before
changing Caddy routing. Staging and Fryto production are not provisioned yet. See
[`DEPLOYMENT.md`](DEPLOYMENT.md) for the environment and routing contract.
