# Fryto Ops — engineering & product review (2026-10-27)

Scope: `apps/web`, `apps/api`, `packages/*`, shared `@manovaspace/*` and `orbit-auth` as consumed here.
Method: code read, all local gates, git history, and a Playwright walkthrough of every route (admin + staff, `fa` + `en`, 1440px + 390px).

Gates today: core selfcheck ✅ · `bun test` 146/146 ✅ · typecheck ✅ · Biome ✅ · Go vet/test ✅ · build ✅.
Green gates hide the main problem: nothing exercises the web app against the API.

---

## P0 — the web app is not connected to the product backend

**What happened.** PR #36 (`61d7016`, "Next.js/NestJS migration", 2026-10-21) deleted ~25k lines. That included the real `AuthProvider` (Orbit OTP/password, in-memory access token, HttpOnly refresh cookie, `/auth/session`). It was replaced by a Figma-Make prototype backed by `localStorage`. Every PR since (#37–#45 plus local commits) builds on that prototype.

**Current state** (`apps/web/src/lib/store.ts`, `app/(ops)/layout.tsx`, `components/LoginPage.tsx`):

| Area | Docs (AGENTS.md) say | Code does |
| --- | --- | --- |
| Sign-in | Orbit Auth, phone OTP | Hard-coded users with phone + PIN `1111`. Quick-login buttons for every role, also enabled by `?quick_login=1` on any host. |
| Session | access token in memory, refresh in HttpOnly cookie | `localStorage["fryto-session"] = "u1"`. Anyone can become admin from devtools. |
| Authorization | server-evaluated permissions | `user.role === "staff"` checks in React. There are no route guards: staff can open `/catalog` (with **Add item**) and `/team` by URL. |
| Inventory/catalog/receipts | PostgreSQL via Go API | `localStorage["fryto-store-v1"]` seeded with demo data. Receipt images are generated SVGs. |
| API writes | — | `opsApi.recordMovementBatch(...).catch(() => {})`: fire-and-forget with errors swallowed. They could never succeed anyway: ids are `"i1"`/`"l3"`, not UUIDs. Waste reasons are `w1`, but the API expects `spoiled`/`damaged`/…. Multi-item transfer/consume/waste is rejected by the API (one entry only). There's no token. |
| Roles | admin / manager / staff | Frontend and API: developer / admin / supervisor / staff (migration `00009_four_roles`). Docs are stale. |

**Product contract conflicts** between the UI and the API:
- Insufficient stock: the UI offers **Continue anyway**, which flags it and allows negative stock. The API returns 409 and never allows it.
- Reasons: the UI lets admins CRUD reasons for waste/consume/adjust. The API only accepts a hard-coded waste-code list and rejects `reason_code` on consume/adjust, so the `reasons` table is unusable for movements.
- Team page: the UI edits a local user list (role, phone, active). The API models Orbit subjects with role assignments plus a *pending access* state, and the UI has no pending screen.

## P1 — backend

1. **RBAC leak:** `GET /dashboard-summary` is gated by `inventory.catalog.read`, which staff have. It returns `recent_movements` for all users and stock-severity counts. Staff only hold `movements.read.own` and no `inventory.balance.read`. Gate it, or scope it per permission. (`internal/modules/inventory/handler.go:54`, `:232`)
2. **Dev JWKS fallback** (`config.go`, commit `ea7a6fa`). If JWKS fetch fails and `DEPLOYMENT_ENVIRONMENT` is empty or dev, the server boots with a throwaway key whose private half is discarded, so every request is a silent 401. It also ships `httptest` in the production binary, and "unset env ⇒ dev" is the wrong default. Fail fast instead, or require an explicit `ORBIT_AUTH_DEV_JWKS=1`.
3. Startup errors drop their cause (`errors.New("database initialization failed")`). Log the wrapped error after redacting the DSN; operators can't diagnose boot failures today.
4. `validateActiveLocation` returns a bare `ErrConflict` for inactive locations, so the client gets no message.
5. Waste reason codes are duplicated in Go (`validateBatch`) instead of read from the `reasons` table.
6. Integration tests skip without `FRYTO_TEST_DATABASE_URL`, and neither CI workflow runs Go at all. The `(cached) ok` results are mostly skips.
7. `apps/api/dist/*.js` and `tsconfig.tsbuildinfo` are NestJS leftovers inside a Go service.

## P1 — shared libraries

- **orbit-auth `token`:** tokens have no `aud` claim, so a token minted for any Orbit product verifies here. Role assignment limits the blast radius, but audience binding is the standard control. `RemoteVerifier.refreshLocked` also does the HTTP JWKS fetch while holding the mutex and without a context, so one slow fetch stalls every authenticated request.
- **@manovaspace/ui:** pulls in both `lucide-react` and `react-icons`, `framer-motion`, and a date-picker library as hard deps. That's heavy for a design-system package. Fryto pins `^0.4.0` (0.x caret means 0.4.x only), while 0.5.0 is current.
- **Local install drift:** `bun.lock` says `@manovaspace/ui@0.4.0`, but `node_modules` has 0.3.0 (a stale `file:` link to the workspace). Local builds don't match CI. Run `bun install --frozen-lockfile`.
- **@manovaspace/versioning** is vendored in `packages/versioning`, byte-identical to `manovaspace/ts/packages/versioning`, and not on npm. That's two sources of truth. Publish it and consume it from npm.

## P2 — frontend code quality & conventions

- **Two styling systems.** `globals.css` is 2,872 lines, with 406 bespoke class rules, 76 hex literals and `!important` overrides, layered over Tailwind and `@manovaspace/ui`. Local `Button`, `TextField`, `Dialog`, `Sheet`, `Icon` and `DatePicker` shadow the design-system equivalents. This breaks non-negotiables 1–2 in spirit, even though Biome is clean.
- **Brand drift.** `--primary: #176b45` (green) and `themeColor: #176b45`, but the Fryto brand is Anabi `#B82132`. The login hero, nav pill and all CTAs are green.
- **God files.** `store.ts` (1,077 lines: types + seed data + SVG generator + persistence + domain rules), `ReceiptWizard.tsx` (823), `InventoryPage.tsx` (788) and `i18n.tsx` (673, a hand-rolled catalogue).
- **Domain duplicated in the app.** Balance math, stock status and delete rules live in `store.ts` instead of `@fryto/ops-core`, which already has `balanceKey`, alerts and movements. AGENTS.md says "not duplicated under the app".
- `viewport.maximumScale: 1` blocks pinch-zoom (WCAG 1.4.4).
- The Team page doesn't use `EntityBrowser` (non-negotiable 5): no search, filters or empty state.
- DoD lists `bun --filter @fryto/ops-web selfcheck`, but that script doesn't exist.
- `docs/FRONTEND_ARCHITECTURE.md` describes "graceful local-storage fallback", which AGENTS.md forbids.
- Repo hygiene: tracked junk at the root (`auth.txt`, `f.txt`, `file.txt`, `file1.txt`, `infra.txt`, `task_file.ts`, `tracked.ts`), a stray `.vercel/`, and 10 stale remote branches.

## P2 — product / UX walkthrough

| # | Page | Issue |
| --- | --- | --- |
| 1 | All | The version badge renders Persian digits (`نسخه ۰.۱.۰`) in English mode. |
| 2 | History | The date-range separator shows Persian `تا` in English. The **Items** filter is misaligned (different component/height from its siblings). Fonts are mixed (monospace dates and movement column). The **Status** column is always empty. |
| 3 | Home | The same action has different names: card **ورود کالا** vs history **دریافت**; **Balance** in the nav vs `/inventory` in the URL vs "Inventory" in the docs. Home doesn't show low/out-of-stock even though it's the first thing a shift lead needs; it only shows in the bell. |
| 4 | Reports | **Adjust** is missing from the cards, chart and legend (4 of 5 movement types). There are only count metrics; nothing on quantities, waste value or food cost, which the PRD targets. Numeral fonts are mixed. |
| 5 | Receipts | **Toman** appears twice on each KPI card (label + suffix). In LTR, RTL titles overflow into the Category column. Thumbnails are illegible. The seed shows a 1403 (2024) Jalali date in the image vs 2026 in the row. |
| 6 | Team | The admin can see and edit the **System Developer** account. There's no invite/add-user flow and no pending-access queue. |
| 7 | Catalog (staff) | It's reachable by URL, with a working **Add item**. |
| 8 | Movement wizard | **Continue anyway** on insufficient stock writes negative balances (conflicts with the API). The success screen shows even though persistence failed. |
| 9 | Mobile | The fixed bottom tab bar overlaps the last list rows on Home/History (needs safe-area bottom padding). |
| 10 | Root layout | `<html lang="fa" dir="rtl">` is server-rendered for every user, and English users get an RTL flash until hydration. |

---

## Recommended sequencing

1. **Restore the vertical slice.** Orbit Auth session plus a typed API data layer (TanStack Query or equivalent) replace `localStorage` for identity, catalog, balances, movements and receipts. Add a server-backed pending-access screen and route guards driven by `/auth/session` permissions.
2. **Align contracts.** Reason codes come from the `reasons` table. Drop "continue anyway" or make it an explicit server feature. Decide whether multi-item transfer/waste/consume is supported. Regenerate the OpenAPI client and add contract tests.
3. **Backend hardening.** Dashboard RBAC, JWKS fail-fast, error causes, Go + Postgres in CI.
4. **Design-system convergence.** Re-brand to Anabi tokens, retire the bespoke CSS and local primitives in favour of `@manovaspace/ui`, put Team on EntityBrowser, and fix the UX table above.
5. **Library fixes upstream.** orbit-auth `aud` plus a non-blocking JWKS refresh; slim the `@manovaspace/ui` deps; publish `@manovaspace/versioning`.
6. **Docs.** AGENTS.md roles, FRONTEND_ARCHITECTURE, DoD scripts.
