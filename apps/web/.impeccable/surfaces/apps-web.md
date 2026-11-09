---
version: 1
slug: "apps-web"
primary_target: "apps/web"
related_targets: []
---

# Falak tenant web — surface brief

Scope: the authenticated tenant web on `<slug>.falak.<env>` (shell, workspace home, module spaces, organization settings, invite acceptance). Mode: **Operate**. Phone and tablet first (390, 768), desktop second (1440); RTL first; fa and en.

Audience and job: shift staff record stock movements in seconds; managers and owners review stock, money and people and run the organization (members, modules, plan, branding). Both equally (owner, 2026-11-09).

Chosen structure: **Workspace of modules** (owner, 2026-11-09; seed:cfb1b2eaf1f46b53, dealt card 3). Reference demo: https://claude.ai/artifact/KoLQRkUNCZJiNRtTGxBQPu (tab 3).

## Direction contract

THESIS: The business is the home. The first screen is the workspace: one card per module carrying its live key numbers and its two or three most-used actions, so a manager reads the state of the business and a staff member starts a record from the same screen. It refuses the category default of a module-agnostic dashboard of charts and the rejected inventory-only action grid.

OWN-WORLD: Neutral Falak tokens (`@manovaspace/tokens`: white cards on a near-white ground, hairline borders, 12–16 px radii, one sans — Vazirmatn) with the tenant's brand colour doing four jobs only: the tenant mark, the current navigation item, the primary action, and progress/usage fills. State colours (critical, warning, info, success) appear only where they carry meaning. Modules are identified by a fixed icon in a brand-tinted tile. Off modules are the same card drawn with a dashed border on the ground colour. No gradients, no illustration, no decorative colour blocks.

STORY: A visitor understands which modules their business has, what each one needs right now (a red number is a problem), and what they can do next; an owner sees what the plan allows and turns a module on in one tap; anything outside the plan offers "request upgrade".

FIRST VIEWPORT: Phone — 60 px top bar (tenant mark, tenant name with plan name under it, notifications, avatar), page title "فضای کار <tenant>" with "N modules on" line, then module cards stacked (inventory, finance, then off modules), each 3 key figures in a row and action chips; floating bottom dock (workspace, the enabled modules up to three, search, me) 64 px, inset 16 px, safe-area aware. Desktop — 248 px rail on the start side (tenant block, workspace, modules group, organization group, plan usage footer), 64 px page header, module cards in a three-column grid, then "needs attention" from every module as one list below.

FORM: Workspace of modules — third of my ranked list (1 role-adaptive record/review, 2 module dock + spaces, 3 today board …), dealt as card 3, locked by the owner. seed:cfb1b2eaf1f46b53

Signature move: the module card — live figures plus one-tap actions plus an honest state (on / off / not in plan / limit reached), identical in form on every width.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
