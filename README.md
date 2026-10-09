# Fryto Ops

Internal inventory MVP for Fryto — Next.js + localStorage.

## Monorepo

| Package | Role |
| --- | --- |
| `@fryto/ops-web` | Next.js App Router UI (`apps/web`) |
| `@fryto/ops-core` | Domain ledger + localStorage (`packages/core`) |
| `@fryto/ops-people` | Employee, payroll, KPI domain + separate localStorage (`packages/people`) |

Aligned with [Orbit frontend setup](https://handbook.dev.manova.space/guides/orbit-frontend-setup): bun run workspace, `@manovaspace/ui` + tokens, webpack for local `file:` packages.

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
