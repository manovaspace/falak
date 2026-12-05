---
title: IAM design — members, roles, scopes, capabilities
status: accepted
date: 2026-11-27
owner_review: accepted 2026-11-28
scope: falak (identity module), orbit-auth (dependencies)
related: 2026-11-26-money-domain-model.md, 2026-11-27-assets-module.md, ADR-059, ADR-061, ADR-074
---

# IAM design

Status: **accepted 2026-11-28**. This document defines who can do what in Falak and how a manager controls
it. It builds on what exists in `apps/api/internal/modules/identity` and
`orbit/orbit-auth/authorization`; most of the model is already there, and this design closes the
gaps the money domain model needs (sites, finance, sales, assets, cheques, integrations).

## 1. What exists today

Verified in code on 2026-11-27.

| Area | Today | Where |
| --- | --- | --- |
| Permissions | 25 keys declared in code, discoverable at `GET /api/v1/iam/permissions`; unknown keys refused | `identity/permissions.go`, `iam_handler.go` |
| Roles | 5 system roles seeded from code (developer, owner, admin, supervisor, staff); custom roles via `POST/PATCH/DELETE /api/v1/iam/roles`; web editor at `/org/roles` | `permissions.go`, `iam_handler.go`, `RolesPage.tsx` |
| Assignments | `(org, subject, role, scope)`; scope is org-wide or one `location`; one scope per assignment | `identity.role_assignments`, `auth_handler.go` `assignmentScope` |
| Check | default deny, grant-only; `Check`, `AllowedScopes`, `CanGrant` | `orbit-auth/authorization/rbac.go` |
| Escalation guard | grant only what you hold on the same scope; `iam.*`/`users.*` need `users.admins.manage` | `iam_handler.go` `requireCanGrant`, `requirePrivilegedGrant` |
| Last owner/admin | refused under a per-org advisory lock | `owner_guard.go` |
| Audit | append-only `identity.iam_audit` with before/after, readable at `GET /api/v1/iam/audit` | `platform/iamaudit` |
| Entitlement | module check before permission (`403 module_not_enabled`) | `entitlements/middleware.go` |
| Orbit Auth | accounts, memberships, tiers owner/admin/member, invitations, API tokens (`CreateApiToken`, `ValidateApiToken`), `RevokeAllSessions`; **no second factor, no session list** | `orbit-auth/api/auth/v1` |

Gaps: no site scope; scope enforced only in inventory; no groups; no expiry on grants; no field
visibility contract for the web; coarse money permissions (`expenses.*`); two write paths for roles
(legacy `/api/v1/admin/users/...` and `/api/v1/iam/assignments`); no service accounts; no tenant
consent for staff support access; no second factor.

## 2. Concepts

| Concept | Definition | Owner |
| --- | --- | --- |
| **Account** | A login: mobile, email, username, password or Google. One per human, global. | Orbit Auth |
| **Organization** | The tenant. Selected by the token's `org` claim. | Orbit Auth |
| **Member** | An account inside one organization, with a tier (owner, admin, member) and a state (active, suspended, removed). | Orbit Auth (tier, state), Falak (state mirror) |
| **Party** | Someone the business deals with, in Falak's directory; may link to an account (money design §10). | Falak |
| **Permission** | One action on one resource, declared in code: `<module>.<resource>.<action>`. | Falak code |
| **Role** | A named set of permissions. System roles come from code; custom roles are tenant data. | Falak |
| **Team** | A named set of members, used to grant roles to many people at once. | Falak |
| **Scope** | Where a grant applies: organization, site, location. | Falak |
| **Assignment** | `(subject, role, scope, expires_at?)`, where subject is a member or a team. | Falak |
| **Service account** | A non-human member used by an integration, authenticated by an API token. | Falak (member), Orbit Auth (token) |

ADR-059 plans to move roles and assignments into an IAM bounded context inside Orbit Auth. This
design keeps the same tables, check API (`orbit-auth/authorization`) and HTTP contract, so that move
is a storage relocation, not a product change. Permission catalogs stay in each product's code.

**Tier vs role.** The Orbit Auth tier (owner, admin, member) decides who administers membership. The
Falak role decides what a member can do in modules. Tier `owner` always holds the Falak `owner`
role; tier `admin` always holds `admin`; tier `member` holds whatever roles were assigned.

## 3. Permission catalog

### 3.1 Naming and metadata

Key: `<module>.<resource>.<action>`, lower case, three segments; a fourth segment only for a record
filter (`.own`). The owner's brainstorm `module.feature.sub-feature.action` maps to this with the
sub-feature folded into the resource (`finance.payments.void`).

**Module-level exception.** A whole-module action has no resource to name, so its key has two
segments: `<module>.<action>`. The list is closed and is the only exception to the three-segment
rule:

- `assets.read`, `assets.write`
- `inventory.receive`
- `people.read`
- `parties.read`

A new two-segment key needs an IAM decision and an update to this list in the same pull request.
`system.manage` is a developer-only platform key outside every module and is not covered by this
exception.

Each permission is declared once in its module with:

| Field | Purpose |
| --- | --- |
| `key` | Stable identifier. |
| `module` | Entitlement key that gates it (`finance`, `inventory`, …). |
| `title_fa`, `title_en`, `description_fa`, `description_en` | Shown in the role editor and access review. |
| `risk` | `low`, `medium`, `high`, `critical`. High and above are flagged in the editor and audit. |
| `scopes` | Scope types it supports (`org`, `site`, `location`). A site-scoped grant of an org-only permission is refused. |
| `implies` | Permissions it includes (`finance.entries.write` implies `finance.entries.read`). Resolved at check time, one level, no cycles. |
| `requires_module` | Optional second module (receiving goods with a bill needs `inventory` and `finance`). |
| `sensitive_fields` | Field names it unmasks (§7). |
| `privileged` | Grants control over IAM; needs `users.admins.manage` to grant (today's rule). |

Discovery: `GET /api/v1/iam/permissions` returns the catalog with metadata, filtered to modules the
organization has enabled, grouped by module.

**Renames.** A renamed key keeps the old key as an alias for one release: stored grants are migrated
by a data migration in the same release; the API accepts both; the catalog lists only the new key.
`expenses.*` becomes `finance.*` this way.

### 3.2 Target catalog

`own` variants read or change only records the caller created. Everything else applies to all
records inside the granted scope.

| Module | Keys |
| --- | --- |
| **finance** | `finance.entries.read`, `finance.entries.read.own`, `finance.entries.write`, `finance.entries.write.own`, `finance.entries.void`, `finance.entries.export`, `finance.history.read`, `finance.history.restore`, `finance.payments.record`, `finance.payments.void`, `finance.transfers.record`, `finance.entries.post` (reserved for approval, money doc section 24), `finance.discrepancies.resolve`, `finance.rates.override`, `finance.imports.review`, `finance.cheques.read`, `finance.cheques.write`, `finance.cheques.settle`, `finance.cheques.cancel`, `finance.cheque_books.manage`, `finance.guarantees.manage`, `finance.accounts.read`, `finance.accounts.manage`, `finance.accounts.reconcile`, `finance.categories.manage`, `finance.periods.close`, `finance.periods.reopen`, `finance.reports.read`, `finance.ledger.read` |
| **sales** | `sales.close.read`, `sales.close.write`, `sales.close.reopen`, `sales.orders.read`, `sales.orders.write`, `sales.adjustments.write`, `sales.channels.manage`, `sales.tips.read`, `sales.tips.payout`, `sales.discrepancies.resolve` |
| **assets** | `assets.read`, `assets.write`, `assets.move`, `assets.dispose`, `assets.counts.manage`, `assets.cost.read`, `assets.classes.manage`, `assets.history.read` |
| **inventory** | `inventory.catalog.read`, `inventory.catalog.manage`, `inventory.balance.read`, `inventory.receive`, `inventory.transfer`, `inventory.waste`, `inventory.consume`, `inventory.adjust`, `inventory.movements.read`, `inventory.movements.read.own`, `inventory.cost.read`, `inventory.discrepancies.resolve` |
| **people** | `people.read`, `people.manage`, `people.payroll.read`, `people.payroll.write`, `people.payroll.approve`, `people.kpi.write` |
| **parties** (core) | `parties.read`, `parties.write`, `parties.merge`, `parties.sensitive.read`, `parties.payment_details.manage` |
| **structure** (core) | `structure.sites.read`, `structure.sites.manage` |
| **iam** (core) | `iam.members.read`, `iam.members.invite`, `iam.members.suspend`, `iam.members.remove`, `iam.roles.read`, `iam.roles.manage`, `iam.teams.manage`, `iam.assignments.manage`, `iam.audit.read`, `iam.review.read`, `iam.service_accounts.manage`, `iam.support_access.grant` |
| **settings** (core) | `settings.branding.manage`, `settings.modules.manage`, `settings.fields.manage`, `settings.integrations.manage`, `settings.plan.read` |

`users.staff.manage` and `users.admins.manage` stay as privileged keys; `users.staff.manage` becomes
an alias of `iam.members.invite` + `iam.assignments.manage`. `system.manage` stays developer-only.
`reports.read` splits into the module report keys.

**A new module** adds a `permissions.go` with its specs, registers it in the catalog at startup, and
adds its keys to the system role templates in the same pull request. A key referenced by a handler
but missing from the catalog fails a startup check (extends today's `ValidateRoles`).

## 4. Roles

### 4.1 Rules

- System roles are **templates** seeded from code; tenants cannot edit them, but can **clone** one
  into a custom role and edit the clone.
- Custom roles: name (fa/en), description, permissions. Editing a role is audited with before/after
  and takes effect on the next request of every holder.
- A role cannot be deleted while assigned (today's `role_in_use`); the editor offers "move holders to
  another role" in one step.
- No role inheritance, no deny rules, no wildcards (`*.read`). A wildcard would silently grant every
  future module's reads; templates give the same convenience safely.

### 4.2 Default roles for a restaurant

| Role (fa) | Key | Typical scope | Bundle |
| --- | --- | --- | --- |
| Owner (مالک) | `owner` | org | everything except `system.manage` |
| Admin (مدیر سیستم) | `admin` | org | owner minus `users.admins.manage`, `settings.modules.manage`, `iam.support_access.grant` |
| Site manager (مدیر مرکز) | `site_manager` | site | finance entries/payments/transfers/cheques/reconcile, sales close + reopen, inventory all except catalog manage, assets read/write/move, people read, parties read/write, members invite and assign within the site |
| Accountant (حسابدار) | `accountant` | org | finance read everything, entries write, payments, cheques, periods close, reports, ledger, export; no IAM, no settings |
| Cashier (صندوق‌دار) | `cashier` | site | sales close write, orders write, tips read, finance entries write.own (petty cash), entries read.own |
| Supervisor (سرپرست) | `supervisor` | site or location | inventory receive/transfer/waste/consume/adjust, movements read, inventory discrepancies resolve |
| Staff (کارمند) | `staff` | location | inventory receive/transfer/waste/consume, movements read.own |

`developer` stays a Manova-only role and is never offered in the tenant editor.

## 5. Teams

**Decision: yes, as a phase 3 feature.** The owner's brainstorm ("Group: Staff, Supervisor, Owner")
is covered today by roles; teams add value once a tenant has many members per site.

- `teams(id, org_id, name, description)`, `team_members(team_id, member_subject)`.
- An assignment's subject is either a member or a team. A member's effective grants are the union
  of their own and their teams' assignments.
- Team membership changes are audited like assignments, and are subject to delegation (§9): a site
  manager can add people only to teams whose grants they could give themselves.

## 6. Scopes

| Scope type | Covers | Example |
| --- | --- | --- |
| `org` | everything in the organization | owner, accountant |
| `site` | the site and every location inside it, and every money line, sale and engagement tagged with it | site manager of «شعبه سلمان» |
| `location` | one location (inventory only) | staff at «سردخانه» |

- **Containment**: `org ⊃ site ⊃ location`. A check on a location succeeds for a grant on its site.
  The location→site map is read through the structure port and cached per request.
- **Multiple scopes**: one assignment per scope; the editor lets a manager pick several sites at
  once and writes several assignments.
- **Resolution**: `Check(principal, permission, resource)` collects assignments whose role (after
  `implies`) contains the permission and whose scope contains the resource. Default deny.
- **Lists**: handlers call `AllowedScopes(permission, scopeType)` and filter queries: all, or a set of
  site ids. Records with no site (org overhead) are visible only to org-scoped grants.
- **Writes**: a write naming a site needs the permission on that site; moving a record between sites
  needs it on both.
- **Own records**: `.own` permissions add `recorded_by = caller` to the filter.
- **Enforcement everywhere**: today only inventory applies scope. Every module's store applies
  `AllowedScopes`; a contract test per module asserts a site-scoped caller cannot read or write
  another site.

## 7. Conditions, fields and records

**v1 conditions**

- `expires_at` on assignments (temporary cover for a shift manager). Expired grants stop applying at
  check time; a daily job marks them expired in the audit.
- **Amount limit** on money-moving permissions (`finance.entries.write`, `finance.payments.record`):
  an optional `max_amount` on the assignment. Above it, the API answers `403 amount_limit_exceeded`
  with the limit. Specs mark which permissions support it.

Not in v1: time-of-day rules, IP rules, deny rules.

**Field states.** The owner wants every page and field to follow each person's permissions (2026-11-28). A field shown to a member is in one of four states, all decided by the server:

| State | When |
| --- | --- |
| Hidden | The member lacks the permission that reveals the field (for example cost without `inventory.cost.read`). |
| Masked | A sensitive identifier shown partly (last four characters) without `parties.sensitive.read`. |
| Read-only | The member can read the record but not change it, or the field is locked by the record's state (posted, closed period) or by a field-group write permission they lack. |
| Editable | The member holds the write permission for the record and the field's group, inside their scope. |

Fields are grouped, and each group that needs separate control has its own permission (for example editing the amount or date of a posted entry). Owners configure who gets what by editing roles, not by an editor of individual fields: a per-field access editor would make every screen, export and report depend on tenant configuration, which ADR-053 rejects.

**Sensitive fields** are masked or omitted in serializers unless the caller holds the unmasking
permission (ADR-053 rule):

| Field | Unmasked by |
| --- | --- |
| Item cost, supplier price, purchase line prices | `inventory.cost.read` |
| Asset cost and book value | `assets.cost.read` |
| National code, card number, IBAN | `parties.sensitive.read` (else last 4) |
| Supplier identity on a receive | `inventory.receive` sees a supplier picker with names only; identifiers need `parties.sensitive.read`, prices need `inventory.cost.read` |
| Salary, payslip, payroll-sourced entry amounts and persons | `people.payroll.read` |

Masking applies to lists, details, history, exports and drill-down descriptions alike. Reports show
aggregates (total payroll) without per-person rows when the caller lacks the field permission.

## 8. Capabilities for the web

The web never decides authorization; it renders from what the server says, and the server enforces
every call regardless.

**Capability manifest**: `GET /api/v1/me/capabilities`, loaded at sign-in and on organization switch.

```json
{
  "org_id": "…", "version": "c-8f2a",
  "modules": ["finance", "inventory", "sales"],
  "permissions": {
    "finance.entries.write": { "scope": "sites", "sites": ["s-salman"], "max_amount": 50000000 },
    "inventory.receive":     { "scope": "org" }
  },
  "fields": { "inventory.items.cost": "hidden", "parties.national_code": "masked" }
}
```

**Per-record actions**: detail and list responses carry `allowed_actions` (`["edit","void","pay"]`)
computed by the server for that record (scope, ownership, period lock, status). Buttons come from
this list, never from the manifest alone.

**Page and form builder** in `apps/web`:

- Each page declares its required permission and module; navigation hides what the manifest lacks.
- Each form is a field schema (field, type, permission to write, sensitive flag, tenant field
  config from ADR-053). The builder renders a field as editable, read-only, masked or absent from
  the manifest, and drops absent fields from the payload.
- One component reads the manifest; pages do not check permission strings themselves.

**Freshness**: the manifest carries `version`; every API response carries the current version in a
header (`X-Capabilities-Version`). On mismatch the web refetches. Role, team, assignment and module
changes bump the version for affected members.

**Refusals are never a dead end** (PRODUCT.md). A `403` body names the reason
(`module_not_enabled`, `forbidden`, `amount_limit_exceeded`, `period_closed`, `scope`) and who can
fix it (`fixable_by: ["owner"]`); the web shows that sentence and, where allowed, a "request access"
action that notifies holders of `iam.assignments.manage`.

## 9. Managing members

| Action | Rule |
| --- | --- |
| **Invite** | By phone or email (existing flow), with roles, scopes, teams and an optional linked party set in advance; applied on acceptance. Needs `iam.members.invite` plus `CanGrant` for every preset grant. |
| **Change access** | Add or remove assignments; each change audited with a required reason for `high` and `critical` permissions. |
| **Suspend** | Member state `suspended`: every request answers `403 member_suspended` from the next call; sessions for this organization are refused at refresh. Reversible. |
| **Remove** | State `removed`; assignments revoked in the same transaction (ADR-059 rule); party, records and history stay. |
| **Offboarding checklist** | Shown before suspend or remove: petty cash held, open entries in draft, open cheques they issued or hold, assets in their custody, unresolved discrepancies. Removal is allowed with open items; each item gets a new owner or is listed in the audit. |
| **Last owner / admin** | Cannot be removed, suspended or demoted (today's guard), extended to suspension. |
| **Delegation** | A manager can invite, assign and suspend only within scopes where they hold `iam.members.*` and `iam.assignments.manage`, and only grant permissions they hold there (`CanGrant`). A site manager cannot touch org-scoped grants or other sites. |
| **Access review** | `iam.review.read`: "who can do X" (permission → members, with scope and source role or team) and "what can Y do" (member → effective permissions). Exportable. |

Every member row shows the linked party, tier, roles with scopes, teams, last sign-in and state.

## 10. Authentication policy and sessions

- Access tokens are short-lived and carry only `org`; membership state and roles are read per
  request, so suspension and role changes apply on the next call.
- **Sign out everywhere**: on removal or suspension Falak refuses refresh for that organization;
  the member's own "sign out of all devices" uses Orbit Auth `RevokeAllSessions`.
- **Second factor (dependency)**: Orbit Auth has no second factor today. Owner decision
  (2026-11-28): it is optional; an admin can require it for a member or a role, and the owner manages
  admins and their sign-in security. Falak stores the policy and enforces it once Orbit Auth exposes
  the factor in the token.
- **Session list (dependency)**: Orbit Auth has refresh token families but no list API; a member's
  session list and single-session revoke wait on it.

## 11. Service accounts and integrations

Integrations (POS import, the browser extension that reads existing finance web apps, accounting
export) never use a person's login.

- A **service account** is a Falak member of kind `service`, created by `iam.service_accounts.manage`,
  with a name, an owner (a human member) and roles with scopes like any member.
- It authenticates with an **Orbit Auth API token** (`CreateApiToken`, `ValidateApiToken`) bound to
  the organization. Verify before build that Orbit API tokens carry the organization; if not, that is
  an Orbit Auth change.
- Token rules: shown once; expiry required (max 1 year); rotation creates a new token before the old
  one is revoked; last-used time shown; rate limited per token.
- Service accounts cannot hold `privileged` permissions and cannot sign in to the web.
- Every write records the service account as actor and the integration name as source.

## 12. Manova staff support access

Staff work through the console (ADR-061) with a recorded reason. For reading tenant business data
(not only administration), add **tenant consent**:

- A holder of `iam.support_access.grant` (owner) opens a support window: read-only by default,
  time-boxed (max 72 hours), optionally write.
- Staff access outside a window is refused; every staff read and write inside it is audited and
  visible to the owner.

## 13. Audit

- **Recorded**: every access change (roles, teams, assignments, invitations, suspensions, removals,
  service accounts, support windows, module and plan changes), sign-in failures by identifier, and
  reads of `parties.sensitive.read` and `people.payroll.read` data in exports.
- **Shape** (today's `iam_audit`): actor, actor kind (member, service, staff, system), action,
  target, before, after, reason, time, request id.
- **Retention**: forever by default; export as CSV by `iam.audit.read`.

## 14. Entitlements and plan limits

Order of checks on every request: authenticated → member active → module enabled
(`module_not_enabled`) → permission and scope (`forbidden`) → condition (`amount_limit_exceeded`) →
plan limit on writes (`plan_limit_reached`). Seats count active human members only; service
accounts are a separate plan meter. A disabled module hides its permissions in the editor but keeps
existing grants, so turning the module back on restores access.

## 15. Delivery

| Phase | Delivers |
| --- | --- |
| 1 | Permission spec metadata and catalog endpoint; `finance.*` rename with aliases; site scope with containment; scope enforced in finance; retire legacy `/api/v1/admin/users/...`; default restaurant roles; role cloning |
| 2 | Capability manifest, `allowed_actions`, web page and form builder; structured 403 with `fixable_by`; access review; offboarding checklist; delegation for site managers |
| 3 | Teams; assignment `expires_at` and `max_amount`; service accounts with Orbit API tokens |
| 4 | Support access windows; second factor and session list (after Orbit Auth) |

## 16. Owner answers (2026-11-28)

All decisions accepted.

1. Site managers inviting staff: configurable through roles. The default `site_manager` role may invite and assign within its own site; an owner who wants otherwise assigns a clone of the role without it (system roles are read-only templates, section 4).
2. Second factor: optional; admins can require it per member or role; the owner manages admins and their sign-in security.
3. Cashier amount limit: default 10,000,000 toman, configurable per assignment.
