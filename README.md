# Fryto Ops

Internal inventory operations MVP and management system for Fryto — phone-first Next.js UI + TypeScript domain core + optional Go Fiber backend.

## Repository Layout

| Directory | Package / Module | Description |
| --- | --- | --- |
| `apps/web` | `@fryto/ops-web` | Next.js 16 App Router UI (port 16001) |
| `apps/api` | `github.com/manovaspace/fryto-ops/apps/api` | Go Fiber REST API with PostgreSQL/ltree + in-memory store (port 16000) |
| `packages/core` | `@fryto/ops-core` | Inventory domain ledger, models, seed datasets, and sync engine |
| `scripts` | — | Asset pipeline & utility scripts (`process-item-images.py`) |

## Prerequisites

- **Node.js**: `>= 24`
- **pnpm**: `11.x` (managed via Corepack: `corepack enable && corepack prepare pnpm@11.10.0 --activate`)
- **Go**: `>= 1.25` (optional, for `apps/api`)

## Quick Start (Standalone Clone)

```bash
# 1. Clone repository
git clone git@github.com:manovaspace/fryto-ops.git
cd fryto-ops

# 2. Install dependencies
pnpm install

# 3. Start development server
pnpm dev
```

Open [http://localhost:16001](http://localhost:16001) in your browser.

## Demo Login & Roles

The login screen provides a local persona gate for testing without external auth dependencies:

| Persona | Role | Capabilities |
| --- | --- | --- |
| **Alireza Jafartash** | Manager | Full access: all movement operations, stock balances, audit timelines, catalog management, and data resets |
| **Sara**, **Reza**, **Hossein**, **Leila**, **Amir**, **Maryam**, **Neda**, **Pouya** | Staff | Operational access: receive, transfer, waste, adjust, stock counts |

### Demo Data & Seed Profiles

From the **Settings → Data** screen (Manager persona):
- **Reset to Demo Story**: Loads default catalog items and realistic daily operational stock movements.
- **Reset to QA Matrix**: Loads comprehensive edge-case playlists and stress-test data.

## Go API Server (Optional Backend)

The web client operates fully offline/standalone using `@fryto/ops-core` and localStorage, but can also sync with the Go Fiber backend:

```bash
cd apps/api

# Run API server (uses in-memory store if DATABASE_URL is not set)
go run ./cmd/server/main.go
# Listening on http://localhost:16000

# Seed database (when connected to PostgreSQL)
go run ./cmd/seed/main.go
```

## Validation & Quality Checks

Run these commands before submitting changes:

```bash
# TypeScript check across all packages
pnpm typecheck

# Code formatting & linting (Biome)
pnpm lint
pnpm format

# Domain logic & utility self-checks
pnpm selfcheck

# Production build verification
pnpm build

# Go API checks (when working on apps/api)
cd apps/api
go test ./...
go vet ./...
gofmt -l .
```

## Docker & Deployment

A standalone production `Dockerfile` is provided for containerized deployment (e.g., Coolify):

```bash
docker build -t fryto-ops .
docker run -p 16001:3000 fryto-ops
```

