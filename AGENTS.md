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
bun run selfcheck   # @fryto/ops-core domain, storage, and mocked API asserts
bun run clean
```

Dev server runs on **port 16001**.

## Stack

- Next.js 16 App Router (`apps/web`) — `en`/`fa` via Settings (localStorage); no `next-intl`
- `@fryto/ops-core` — inventory domain + localStorage (workspace package)
- `@fryto/ops-people` — payroll / KPI domain + localStorage (manager-only UI)
- `@manovaspace/tokens` / `@manovaspace/ui` via **`workspace:`** to Manova design-system (Docker swaps to published versions)
- Biome, Tailwind 4, TypeScript, Bun 1.4 · Node ≥24
- `predev` / `prebuild` run manovaspace `ensure-build.mjs` (like jtash / orbit template)

## Non-negotiables

1. **Zero raw inline styles or hex codes** — never use `style={{ color: ... }}` or hardcoded hex. Use Tailwind semantic tokens (`bg-card`, `border-border`, `text-foreground`).
2. **Import UI from `@manovaspace/ui` only** — never import raw primitives or third-party icons (`lucide-react`, `react-icons`) directly in apps.
3. **Bilingual Persian/English consistency** — all user-visible numerals on `fa` pages must render in Persian (`۰-۹`) via `<DataValue>`, `DecimalInput`, and `formatLocaleNumber`.
4. **Adaptive Shell (Desktop + Mobile)** — desktop must never be constrained to narrow mobile viewports (`max-w-lg`). Use `NavRail` / `ShellHeader` on desktop, thumb-navigation on mobile.
5. **Entity Browser standard** — all directories, tables, movement ledgers, catalog screens, and employee lists must use `EntityBrowser` with search, filter chips, and empty states.
6. **Pure localStorage persistence** — zero backend API routes in this MVP. LocalStorage state must handle schema versioning without crashing on existing data.

## Engineering gotchas

- **Local package prerequisite:** `workspace:` dependencies require `manovaspace/design-system` and `manovaspace/ts` to run `ensure-build.mjs` before dev/build.
- **Demo persona switcher:** The persona selector on the login view is a client-side mock for local demos; it does not provide cryptographic authentication.
- **Domain separation:** Never import `@fryto/ops-people` into `@fryto/ops-core`. Core manages inventory and cold-chain storage; People manages payroll and KPIs.
- **LocalStorage quota & serialization:** Movement audit logs serialize to JSON strings. Guard against storage quota exceptions and avoid circular object graphs.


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

## Deployment environments

- Fryto Ops initially has one hosted environment: **dev**, on Manova's shared VPS alongside demos and selected production services.
- The existing `fryto-ops.demo.manova.space` hostname routes through shared Caddy to host port `16001` and the product container's port `3000`; it is not a dedicated demo machine. Confirm whether it remains the dev URL or becomes a demo alias before changing routes.
- Shared Caddy configuration lives in `clients/manova/manova-infra/caddy/fryto-ops.caddy`; Caddy ownership and reloads stay in `manova-infra`.
- Staging and Fryto production are future environments. Do not add their routes, ports, or secrets until they are provisioned.
- When another environment is added, give it its own hostname, allocated host port, Compose project/configuration, and environment config; route it through shared Caddy to its matching upstream. Keep Caddy ownership in `manova-infra`.
- The current app stores inventory and People data in browser localStorage and uses a client-side persona gate. Do not treat this dev deployment as production payroll or multi-user storage.
- See [`DEPLOYMENT.md`](DEPLOYMENT.md).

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
├── Dockerfile          # image (npm @manovaspace/*; no workspace dependencies)
└── docker-compose.yml  # host 16001 → container 3000
```

## Session pre-flight

1. `rtk o port list` — confirm port 16001
2. `bun run selfcheck` — verify core domain, storage, and mocked API asserts pass before making edits
3. `rtk git log --oneline -6 origin/main` — inspect recent commits

## Definition of done

- [ ] `bun run selfcheck` exits 0 (core domain, storage, persona, and mocked API asserts)
- [ ] `bun --filter @fryto/ops-web selfcheck` exits 0 (locale, normalized search, and back-navigation asserts)
- [ ] `bun run typecheck` exits 0
- [ ] `bun run lint` exits 0
- [ ] `bun run build` exits 0
- [ ] Docs updated in `handbook/docs/clients/fryto/` if specs or UX changed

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
- Prefer npm semver for `@manovaspace/*` outside the Manova workspace `workspace:` co-dev path.
- Do not mix payroll/KPI entities into `@fryto/ops-core`; People is a sibling module (see Ops People PRD).
- GitHub: `https://github.com/manovaspace/fryto-ops` (private)

## Verification (UI pilot)

```bash
bun install
bun run selfcheck          # core domain, storage, persona, and mocked API asserts
bun --filter @fryto/ops-web selfcheck   # locale-tag + normalized search + back-navigation
bun run typecheck
bun run lint
bun run build
```
