---
id: org/access-review
module: org
personas: [owner, admin, site_manager, developer]
devices: [phone, tablet, desktop]
routes: [/org/access-review]
permissions: [iam.review.read, iam.roles.read, iam.assignments.manage]
entitlement: none
status: "approved 2026-12-08"
---

# Access review (بررسی دسترسی‌ها)

> M3 flow spec and layout draft (#541, #455). Nothing here is owner-approved. Copy keys use the `accessReview.*` prefix and are added to `apps/web/src/lib/i18n.tsx` during implementation. Layout: [docs/ui/m3-layouts/access-review.md](../../ui/m3-layouts/access-review.md). Design and API source: [IAM design section 9](../../design/2026-11-27-iam-design.md#9-managing-members), `apps/api/internal/modules/identity/access_review.go`, `apps/api/openapi/openapi.yaml`.

## Job
Answer "who can do X?" (by permission) and "what can Y do?" (by member), inspect the source role, scope, expiry, and amount limit of each grant, and export the result as CSV.

## Entry points
- Org module navigation section «بررسی دسترسی‌ها» (`access-review` section in `apps/web/src/modules/org/manifest.ts`, permission `iam.review.read`).
- Direct link from `/org/roles` («چه کسانی این دسترسی را دارند؟») → `/org/access-review?mode=permission&permission=<key>`.
- Direct link from `/org/members` row action («بررسی دسترسی») → `/org/access-review?mode=member&subject=<subject>`.

## Steps
1. **Choose review mode.** A `SegmentedControl` switches between:
   - **بر اساس دسترسی (By permission):** "Who can do X?"
   - **بر اساس عضو (By member):** "What can Y do?"
2. **By permission (`mode=permission`).**
   - Pick a permission from a searchable `Combobox` (populated from `GET /api/v1/iam/permissions`, or typed/selected key) and optional scope filter (`scope_type`, `scope_id`).
   - Calls `GET /api/v1/iam/review/permissions/{permission}` (with optional `?scope_type=&scope_id=`).
   - Renders `members[]` (`AdaptiveEntityTable`): `display_name` (or fallback), `role_name` (`role`), `source_type` / `source`, `scope` badge, `expires_at` (Jalali `Asia/Tehran`), and `via_implies` badge when inherited.
3. **By member (`mode=member`).**
   - Pick a member from a searchable `Combobox` (from `/api/v1/members`).
   - Calls `GET /api/v1/iam/review/members/{subject}`.
   - Shows member header (`display_name`, `status` badge: `active`, `suspended`, `removed`, `disabled`) and `permissions[]` (`AdaptiveEntityTable`): `permission`, `role_name` (`role`), `source_type` / `source`, `scope` badge, `max_amount_minor_units` (when present), `expires_at`, and `via_implies`.
4. **Export CSV.** Action «خروجی CSV» downloads `GET /api/v1/iam/review/permissions/{permission}?format=csv` or `GET /api/v1/iam/review/members/{subject}?format=csv`.

## States
- **Initial (nothing selected):** `EmptyState` prompting to pick a permission or member.
- **Loading:** `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash).
- **Empty:** no matching grants renders `EmptyState` (`accessReview.empty`).
- **Error:** failure renders `InlineLoadError` with `common.retry`. A `403` renders `NotAllowed` (or structured refusal sentence).

## Rules
- **Site-scoped delegation:** A site manager holding `iam.review.read` at a site scope sees only grants within their permitted sites; org-wide grants outside their scope are filtered by the server.
- **Display names:** Never show raw `subject` IDs when `display_name` is present; fall back to «عضو بدون نام» per `org/members-and-invite.md`.
- **Read-only view:** Revoking or editing an assignment links to `/org/members` (when `iam.assignments.manage` is held); this page itself makes no writes.

## API gaps
- None for read and CSV export.

## Acceptance
- Given an owner, when I open `/org/access-review` in "By permission" mode and pick `finance.entries.void`, then every active member holding it (direct or via `implies`) appears with their role, scope, and expiry.
- Given I switch to "By member" mode and pick a cashier, then their effective permissions, site scope, and `max_amount_minor_units` appear.
- Given a site manager, when I review a member or permission, then only grants within my permitted sites are returned.

## Screens
- `/org/access-review` at 390, 768, 1440 (layout: [m3-layouts/access-review](../../ui/m3-layouts/access-review.md))
- Storybook: `none yet`

## Open questions
- Should `/org/access-review` be its own nav section under Org (recommended) or a tab inside `/org/roles`? Recommended default: own nav section «بررسی دسترسی‌ها» under `/org/access-review` so both `/org/roles` and `/org/members` can deep-link to it cleanly.
- Default mode on open: "By permission" (recommended) or "By member"?
