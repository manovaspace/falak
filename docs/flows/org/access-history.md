---
id: org/access-history
module: org
personas: [owner, admin]
devices: [desktop, tablet]
routes: [/org/audit]
permissions: [iam.audit.read]
entitlement: none
status: current
---

# Access history (رویدادهای دسترسی)

## Job
See who changed roles, grants and modules in my organization, and when.

## Entry points
- Shell navigation to `/org/audit`.

## Steps
1. Open `/org/audit`. Without `iam.audit.read` the page shows «به این بخش دسترسی ندارید» (you do not have access to this section).
2. Read the list of events, newest first (inferred).
3. Tap the filter button and choose an action in the filter sheet. The chosen action shows as one removable chip. Actions: role created, updated, deleted; assignment granted, revoked, replaced; assignments removed; subject first seen; module enabled or disabled; organization provisioned.
4. Search by subject to narrow to one person.

## States
- **No permission:** `NotAllowed` («به این بخش دسترسی ندارید»).
- **Empty:** no events match the filter (inferred: copy not extracted).
- **Error:** the audit list did not load (inferred: standard error state).

## Rules
- Permission: `iam.audit.read`. API: `GET /api/v1/iam/audit`.
- Logged actions (`AUDIT_ACTIONS` in `features/org/model/iam.ts`): `role.created`, `role.updated`, `role.deleted`, `assignment.granted`, `assignment.revoked`, `assignment.replaced`, `subject.first_seen`, `module.enabled`, `module.disabled`, `org.provisioned`, `assignments.removed`.
- Member lifecycle events (invite, tier change, suspend, reactivate, remove) are not in the action list. They are not shown here.
- Owner and admin hold `iam.audit.read` (`apps/api/internal/modules/identity/permissions.go`).
- The page title is «رویدادهای دسترسی» (access events).
- Filters are in the filter sheet with an active chip for the action. There is no pill row (manovaspace/falak#411) (D: 2026-11-24).
- An actor or a subject shows as the first non-empty of name, phone (in the reader's digits) and email, read from the member list. An actor who is no longer a member shows «عضو بدون نام» (Unnamed member). The subject id is never shown (D: 2026-11-24, manovaspace/falak#417).

## Acceptance
- Given I am a member without `iam.audit.read`, when I open `/org/audit`, then «به این بخش دسترسی ندارید» shows.
- Given I am an admin, when I open `/org/audit`, then the list loads with the filter button and the subject search.
- Given I choose the action `role.created` in the filter sheet and apply it, when the list updates, then only role-created events remain and one chip shows.
- Given I search a subject name, when the list updates, then only that subject's events remain.
- Given I suspend a member, when I look at the list, then no suspend event appears (see Open questions).

## Screens
- `/org/audit` at 390, 768, 1440
- `/org/audit` with filter applied at 390, 1440
- Storybook: `none yet`

## Open questions
- `docs/accounts-and-access.md` says member lifecycle changes are audited. The action list does not include them. Decide: add them to the audit list, or change the docs to say they are console-only.
- Confirm the API returns only the actions in `AUDIT_ACTIONS`.
- Confirm the default sort order and page size.
