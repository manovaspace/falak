# Personas and roles

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file says who uses Falak, which system role each person usually gets, and what that role may and may not do. The full permission list per role is the matrix at the end of [permissions-visibility.md](permissions-visibility.md). If this file and the matrix disagree, the matrix (generated from code) wins.

## Who uses Falak

Falak has four groups of users inside a tenant and one group outside it. The groups come from `PRODUCT.md` (owner answer, 2026-11-09). Each group is listed with the roles that fit it.

| Persona | Who they are | Typical role | Device | Main jobs |
| --- | --- | --- | --- | --- |
| Shift staff | Kitchen, warehouse and floor staff. | Staff | Phone, often one-handed. | Record stock movements in seconds: receive, transfer, consume, waste, count. |
| Supervisor | Shift lead who checks the floor. | Supervisor | Phone or tablet. | Adjust stock, see all movements, see balances. No money. |
| Cashier | Person who takes cash and records sales and money at the till. | Cashier | Tablet or phone. | Record own money entries within a limit. Close the day for the site. |
| Site manager | Runs one site. | Site manager | Tablet or desktop. | Manage money entries, payments and cheques at their site. Manage staff and roles for their site. |
| Accountant | Keeps the books. | Accountant | Desktop. | Export, reconcile, close the books through reports and history. |
| Admin | Runs the tenant day to day. | Admin | Desktop. | Manage members, roles, catalog, sites, sales channels, payroll and finance. |
| Owner | Owns the business. | Owner | Any. | Everything an admin does, plus assign admin roles and turn modules on or off. |
| Developer (Manova) | Manova engineer or support. | Developer | Desktop. | Platform administration, system settings. Not a tenant user. |
| Staff console user | Manova staff who provision tenants. | Not a tenant role. | Desktop. | Provision tenants and plans. Uses a separate console, with its own sign-in. |

Notes.

- The console is a separate app (`apps/console`) and has no tenant role editor (`PRODUCT.md`, "Operating Context"). Its code is in `apps/api/internal/modules/staff`.
- A person can have more than one role. Permissions add up.

## Product roles

There are eight system roles. Each tenant gets all eight. `SyncSystemRoles` writes them into every organization (`apps/api/internal/modules/identity/role_sync.go:16-40`). They are defined in `systemRoleDefs` (`apps/api/internal/modules/identity/permissions.go:528`).

| Role | Holders | What it may do | What it may not do |
| --- | --- | --- | --- |
| Developer | Manova only | Everything the owner can do, plus `system.manage` and `movements.read.own`. Template width is an open question. | Tenants cannot assign, revoke, rename or clone the developer role; only Manova staff assign it (`cmd/assign-role`). The tenant role editor and role lists omit it. |
| Owner | Tenant owner | Everything the admin can do, plus `users.admins.manage` (assign owner and admin roles) and `settings.modules.manage` (turn modules on or off). | Not `system.manage`. Not the developer role. |
| Admin | Tenant admin | Members, roles (not owner, admin or developer), catalog, sites, sales channels, finance, people, assets, imports, reports, branding, periods. | Assign owner, admin or developer roles. Turn modules on or off. |
| Site manager | One or more sites | Finance entries, payments, cheques, accounts, reconciliations and transfers at their sites. Inventory adjust and movements. Day close finalize and reopen. Assets dispose and counts. Invite and suspend members at their sites. | Money account and category setup, periods close and reopen, tip payouts, people payroll, sales channel settings. |
| Accountant | Books holder | Finance entries (read, export, void), payments, accounts, reconciliations, categories, cheques, history and restore, reports, rate overrides. Assets (read). Day close (read). | Members, roles, inventory writes, day close writes. No `parties.read` in the matrix, which differs from the 2026-12-01 owner answer (see [known-gaps.md](known-gaps.md)). |
| Cashier | Till staff | Own money entries only (`finance.entries.read.own`, `finance.entries.write.own`, amount limit). Day close read, write and finalize at the site. Sites read. | Any other person's entries. Void. Transfers. Standalone payments. Cost data. Anything outside the site. No `parties.read` in the matrix, which differs from the 2026-12-01 owner answer (see [known-gaps.md](known-gaps.md)). |
| Supervisor | Shift lead | Inventory catalog read, balances, adjust, receive, write, all movements. Assets read, history and move. Discrepancies read. | Money. Members. Roles. |
| Staff | Floor and warehouse staff | Inventory catalog read, receive, write, own movements. | Balances, adjustments, money, assets, members. |

Sources for each row are the Y columns of the matrix in [permissions-visibility.md](permissions-visibility.md).

## Member tiers

Member tiers are separate from product roles. Tiers decide who manages membership (`apps/api/internal/modules/identity/members.go:30-32`).

| Tier | Meaning |
| --- | --- |
| owner | Can manage owners, admins and members. |
| admin | Can manage admins and members. |
| member | Can hold product roles. Cannot manage membership. |

An invitation grants the member tier only. It cannot grant the owner, admin or developer role (`members.go:541-546`). A person who needs one of those roles is given it by an owner or admin after they join.

## Access before sign-in

- Sign-in goes through Orbit Auth. A signed-in person with no Falak role sees only the pending-access screen. This is stated in the Falak `AGENTS.md` (Access section). The code path was not re-checked for this file.
- The first admin of the first tenant is set with a command (`apps/api/cmd/assign-role`). The `AGENTS.md` describes it. Not re-checked here.

## What each persona must not see

| Persona | Must not see | Why | Source |
| --- | --- | --- | --- |
| Shift staff | Stock cost, balances across sites, money. | Not in their roles. | Matrix; `inventory.cost.read` is not held. |
| Cashier | Another cashier's entries, cost, anything outside their site. | Own-only and site scope. | `apps/api/internal/modules/expenses/site_scope.go:221-232` |
| Any user without `people.payroll.read` | Payroll rows and payslip detail. | Payroll is org-scoped and sensitive. | `apps/api/internal/modules/expenses/mask.go:12-15`; `apps/api/internal/modules/people/payslip_handler.go:369` |
| Any user without `parties.sensitive.read` | Sensitive party fields. | Masking. | `apps/api/internal/modules/parties/mask.go:14` |

## Open questions about personas

These are listed in [open-decisions.md](open-decisions.md). In short:

- Whether the developer role should appear in the tenant role editor (role template width).
- Whether the eight role names and defaults are final. The IAM design (`docs/design/2026-11-27-iam-design.md`) and the code differ on some role contents. See the disagreements in [known-gaps.md](known-gaps.md).
