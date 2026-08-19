# fryto-ops

Fryto Ops — phone-first inventory ledger and management system. pnpm monorepo: `apps/web` + `apps/api` + `packages/core`, following Orbit frontend product conventions.

## Commands

```bash
pnpm install
pnpm dev         # http://localhost:16001 (@fryto/ops-web)
pnpm build
pnpm start
pnpm typecheck   # TypeScript check across all packages
pnpm lint        # Biome lint check
pnpm format      # Biome format write
pnpm selfcheck   # All core domain & web utility self-checks
pnpm clean

# Go API server (optional backend)
cd apps/api
go run ./cmd/server/main.go   # http://localhost:16000
go test ./...
go vet ./...
```

Dev server runs on **port 16001** (web) and **port 16000** (Go API).

## Stack

- Next.js 16 App Router (`apps/web`) — `en`/`fa` via Settings (localStorage); custom i18n
- `@fryto/ops-core` — inventory domain models, movement ledger, seed data, and sync engine
- `apps/api` — Go Fiber v2 REST API with PostgreSQL/ltree and in-memory store
- `@manovaspace/tokens` (0.1.2) / `@manovaspace/ui` (0.2.2) via npm semver
- Biome, Tailwind 4, TypeScript, pnpm 11 · Node ≥24, Go ≥1.25

## Brand tokens

| Role | Hex | Name |
| --- | --- | --- |
| Field | `#FFFFFF` | White (`--fryto-white`) |
| Brand | `#B82132` | Anabi (`--fryto-anabi`) |
| Structure | `#1A1A1A` | Charcoal (`--fryto-charcoal`) |
| Material | `#9AA1A8` | Steel (`--fryto-steel`) |

## Access (demo only)

Persona picker on login is **local demo gate only — not real security**.

| Role | Personas | Capabilities |
| --- | --- | --- |
| Manager | **Alireza Jafartash** | Full inventory operations, catalog management, audit logs, and data resets |
| Staff | **Sara**, **Reza**, **Hossein**, **Leila**, **Amir**, **Maryam**, **Neda**, **Pouya** | Receive, transfer, waste, adjust, and stock count flows |

### Seed profiles (Data page, manager)

| Profile | Trigger |
| --- | --- |
| Demo story | First empty load; **Reset to demo story** |
| QA matrix | **Reset to QA matrix** (story playlist + coverage extras) |

Shared catalog for both; only the movement playlist differs (`meta.seedProfile`).

Demo host: [`fryto-ops.demo.manova.space`](https://fryto-ops.demo.manova.space) — Caddy HTTP Basic Auth at the edge.

## Structure

```
fryto-ops/
├── apps/web/           # @fryto/ops-web — Next.js UI (port 16001)
│   └── src/app|components|i18n|lib|styles|utils
├── apps/api/           # Go Fiber REST API & database seed CLI (port 16000)
│   ├── cmd/server|seed
│   └── internal/handlers|middleware|models|store
├── packages/core/      # @fryto/ops-core — enums, movements, balances, storage, sync
├── scripts/            # Image asset pipeline & automation tools
├── Dockerfile          # Standalone production container
└── docker-compose.yml  # host 16001 → container 3000
```

## Do / don't

- Import UI from `@manovaspace/ui` when it fits; else accessible HTML + brand tokens
- Import domain models and storage logic from `@fryto/ops-core` — do not duplicate under `apps/web`
- Keep phone-first responsive layout; max content width ~`max-w-lg`
- Support offline-first operation via localStorage and local domain logic
- Use published npm semver for `@manovaspace/*` dependencies
- GitHub: `https://github.com/manovaspace/fryto-ops` (private)

