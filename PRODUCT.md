# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Two groups use Falak equally, and the product serves both without making either feel secondary (owner, 2026-11-09):

- **Shift staff** — kitchen, warehouse and floor staff of a tenant business (Fryto, a restaurant group, is tenant #1). They record stock movements during a shift on a phone, often one-handed and in a hurry: receive goods, transfer between locations, record consumption and waste, adjust to a physical count. Success is "done in seconds, correct, and I can get back to work".
- **Managers and owners** — the same business's managers and owners on tablets and desktops. They review stock and alerts, enter and pay expenses, run payroll and KPI records, look at reports, and manage members, roles, branding, modules and the plan.

A third, internal audience uses the **staff console**: Manova staff who provision tenants, assign plans, approve upgrade requests and help tenants. They work on desktops.

## Product Purpose

Falak (فلک) is Manova's multi-tenant operations SaaS: one workspace for a business, with subscribable modules inside it. Falak has six modules today:

- **Inventory** (انبار): Stock, receiving, transfers and counts.
- **Finance** (مالی): Expenses, payments and expense categories.
- **People** (پرسنل): Payroll, KPIs and staff records.
- **Sales** (فروش): Day close, sales channels and payment methods.
- **Assets** (اموال و تجهیزات): Asset classes, tagged assets, moves, status and history.
- **Imports** (درون‌ریزی): Import batches, line review and posting.

More modules will follow (HR, logistics, processes, tasks). Success: a tenant runs its daily operations in Falak without spreadsheets, staff entry is fast enough to happen in the moment, and a business can grow by turning on modules within its plan.

## Positioning

One calm workspace for the business, with modules as tools inside it, added as the business grows (owner, 2026-11-09). Falak itself stays neutral; each tenant enters on its own host (`<slug>.falak.<env>`) and sees its own brand.

## Operating Context

- Tenants enter on their own host; the host selects and brands, the access token's organization authorizes.
- Sign-in is a mobile number, username or email and a password, or Google, through Orbit Auth; owners, admins and members are invited by phone (shareable link) or email (ADR-061).
- Access is layered: module entitlement (plan) before permission (role). Organization tiers owner/admin/member manage membership; product roles grant module permissions, optionally scoped to a location.
- Owners turn modules on or off within their plan; outside the plan they request an upgrade, which staff resolve in the console.
- Plans carry limits on seats, active items, expenses per month and storage.
- Staff use the console (`console.falak.<env>`) with their Keycloak staff identity; every staff write needs a reason and is audited. The console has no role editor.

## Capabilities and Constraints

- Web app: Next.js 16 App Router. It uses the current published major of `@manovaspace/ui` and `@manovaspace/tokens`. The version ranges are in `apps/web/package.json`; on 2026-12-07 they are `@manovaspace/tokens` `^2.0.0` and `@manovaspace/ui` `^1.21.0`. Tenant palette applied as token variables.
- UI rules (device priority, layout, lists, sheets, states, copy, tokens, verification): [docs/ui/rules.md](docs/ui/rules.md). Owner decisions: [docs/ui/decisions.md](docs/ui/decisions.md).
- Inventory and finance are bounded modules (ADR-052); optional fields are tenant configuration (ADR-053).
- Errors are distinct: `module_not_enabled`, `module_not_in_plan`, `plan_limit_reached`, `forbidden`, `org_not_provisioned`.
- No browser test suite (factory decision); visual verification is screenshots at 390, 768 and 1440 px (the `bun run ui:gallery` contact sheet).

## Brand Commitments

- Falak is the product name; tenant brand sits on top: each tenant's display name, logo, icon and palette brand its own host. Fryto: primary `#B82132`, accent `#8D1523`. Falak's own default theme is the neutral token palette.
- The console never carries tenant branding.

## Evidence on Hand

- Real demo tenant data on `fryto.falak.demo.manova.space` (items with logos, locations, movements, expenses).
- Item logo set served from `/api/v1/item-logos/<slug>`.
- No testimonials, customer logos, pricing or plan prices exist; do not invent them.

## Product Principles

1. **Seconds for staff, clarity for managers.** Entry flows are short and thumb-first; overview screens answer "what needs my attention" before anything else.
2. **One workspace, modules inside.** The business is the home; modules are tools in it, never separate apps with separate habits.
3. **Show what is possible next.** Every empty, locked or limited state says why and offers the next step (turn on, request, invite, add).
4. **Access is never a dead end.** A missing module, permission or plan limit is explained in plain words with who can fix it.
5. **The tenant's brand, Falak's calm.** Tenant identity is visible; the structure around it stays quiet and consistent.

## Accessibility & Inclusion

- WCAG 2.2 AA: contrast, keyboard-only use, visible focus, accessible names, axe clean.
- Respect reduced motion.
- Persian numerals and RTL are first-class, not a translation layer.
