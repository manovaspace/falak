---
id: org/roles
module: org
personas: [owner, admin, developer]
devices: [desktop, tablet]
routes: [/org/roles, /org/members]
permissions: [iam.roles.read, iam.roles.manage, iam.assignments.manage, users.admins.manage]
entitlement: none
status: current
---

# Roles and access (نقش‌ها و دسترسی)

## Job
See the Falak roles and permissions, make custom roles, and give or take roles from members.

## Entry points
- Shell navigation to `/org/roles`.
- «roles» row action on a member, which opens the account access sheet (`/org/members`).

## Steps
1. Open `/org/roles`. The list shows the eight tenant system role templates (read-only: owner, admin, site manager, accountant, cashier, supervisor, staff, mcp_user) and custom roles. `developer` is Manova-only and hidden from the tenant editor.
2. Tap the view action on any system role (or any role when read-only) to inspect its granted permissions grouped by module. Open or clone any visible role using «کپی نقش» (Clone) to create an editable custom role pre-populated with its permissions; if permissions are changed during clone, the editor creates the custom role directly with the edited set.
3. To make a custom role from scratch, tap the create action. Enter a name and a key. The key must match `^[a-z][a-z0-9_.-]*$`. Choose permissions from the grouped list. When any included or affected permission is `high` or `critical` risk, enter an audit reason (`reason`, max 500 chars); otherwise the API answers `400 reason_required`.
4. Save. Editing an existing custom role keeps its key; the key is editable only on create or clone.
5. To delete a custom role, confirm «حذف نقش» (delete role). If the role is still assigned (`role_in_use`), the sheet offers «انتقال دارندگان به نقش» (move holders to another role) so holders are atomically reassigned and the role is deleted in one step. High or critical permissions also require an audit reason (`?reason=`).
6. To grant a role to a member, open the member's «roles» sheet on `/org/members`. Pick a role and a scope: the whole organization, one site (shown when the organization has more than one site), or one location. Revoke removes a grant.
7. A member with an admin role cannot be changed by someone without `users.admins.manage`. A developer role cannot be changed from the tenant at all. The locked row says «فقط کارکنان Manova نقش توسعه‌دهنده را تعیین یا حذف می‌کنند؛ مالکان نقش‌های مالک و مدیر را تعیین می‌کنند.» (only Manova staff assign or remove the developer role; owners assign owner and admin roles).

## States
- **No permission:** without `iam.roles.read` the page shows `NotAllowed` («به این بخش دسترسی ندارید»).
- **Read-only:** with `iam.roles.read` but without `iam.roles.manage`, the list shows with read-only permission viewing and no create, clone, edit or delete actions.
- **Empty:** no custom roles yet; system roles still show (inferred).
- **Delete refused / move holders:** a role still granted to someone refuses direct delete (`409 role_in_use`) and offers moving holders via `DELETE /api/v1/iam/roles/{key}?move_to={target}` (`iamRoleInUseMoveHint`). The error is `iamErrorInvalidRole` for a bad name or key («نام یا کلید نقش درست نیست.»).
- **Locked grant:** admin and owner grants are read-only for a caller without `users.admins.manage`; their revoke action is disabled. Developer grants are read-only for every tenant caller.

## Rules
- System roles are read-only templates: `developer` (Manova-only), `owner`, `admin`, `site_manager`, `accountant`, `cashier`, `supervisor`, `staff`, `mcp_user`.
- Custom role keys follow `^[a-z][a-z0-9_.-]*$`. Permission keys are `<module>.<resource>.<action>`, except the closed list of whole-module keys in [IAM design §3.1](../../design/2026-11-27-iam-design.md#31-naming-and-metadata) (`<module>.<action>`).
- Role API: `GET /api/v1/iam/roles`, `POST /api/v1/iam/roles`, `POST /api/v1/iam/roles/{key}/clone`, `PATCH|DELETE /api/v1/iam/roles/{key}` (with optional `?move_to=` on `DELETE`). Permission list: `GET /api/v1/iam/permissions`.
- Grant API: `GET /api/v1/iam/assignments`, `POST /api/v1/iam/assignments`, `DELETE /api/v1/iam/assignments/{id}`. Grants need `iam.assignments.manage`.
- Permission keys checked by the API, per route: read roles `iam.roles.read`; write roles `iam.roles.manage`; grants `iam.assignments.manage`; audit `iam.audit.read`.
- Owner holds the admin set plus `users.admins.manage` and `settings.modules.manage`. Admin holds `iam.assignments.manage`, `iam.roles.read`, `iam.roles.manage`, `iam.assignments.manage`, `iam.audit.read`, `settings.branding.manage`, but not `users.admins.manage` or `settings.modules.manage` (`apps/api/internal/modules/identity/permissions.go`).
- Organization tier (owner, admin, member) is separate from these Falak roles. Tiers never appear in the token; Falak roles do.
- The role picker shows every tenant Falak role with translated system labels. The `developer` role is hidden from tenant callers.
- The `iamRolesHint` copy: «نقش‌های سیستمی خواندنی‌اند؛ نقش سفارشی بسازید و دسترسی‌هایش را خودتان انتخاب کنید.» (system roles are read-only; build a custom role and choose its access yourself).
- The organization tier is labelled «سطح دسترسی سازمان» (Organization access level) and is shown apart from product roles on the members page; this page carries a note saying so. Tiers and roles stay separate; a merge is revisited only if the confusion survives the rename (manovaspace/falak#415) (D: 2026-11-24).

## Acceptance
- Given I am an admin without `iam.roles.manage`, when I open `/org/roles`, then I see the roles with no create, edit or delete actions.
- Given I create a role with key `Stock Keeper`, when I save, then the key error shows and no role is created.
- Given I create a role with key `stock_keeper` and one permission, when I save, then it appears in the list.
- Given a role is granted to a member, when I try to delete it, then the delete is refused and the grant must be removed first.
- Given I am an admin, when I open a developer's roles sheet, then the admin or developer grant is read-only.
- Given I open `/org/roles` without `iam.roles.read`, when the page loads, then «به این بخش دسترسی ندارید» shows.

## Screens
- `/org/roles` list at 390, 768, 1440
- Role editor at 390, 768, 1440
- Account access sheet on `/org/members` at 390, 1440
- Storybook: `pages-organdpeople--roles`

## Open questions
- Settled 2026-12-07 (#1103): owners hold `users.admins.manage` and assign owner and admin roles; admins do not. Only Manova staff assign the developer role. The `accountRoleForbidden` copy says so.
- Confirm whether the session `roles` list includes custom role keys (see `auth/sign-in.md`).
- Confirm the empty state for custom roles.
