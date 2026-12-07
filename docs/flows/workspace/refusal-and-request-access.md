---
id: workspace/refusal-and-request-access
module: workspace
personas: [cashier, staff, supervisor, site_manager, accountant, admin, owner]
devices: [phone, tablet, desktop]
routes: [/org/access-requests]
permissions: [iam.assignments.manage]
entitlement: none
status: "draft, pending owner approval"
---

# Refusal sentence, capability manifest, and request access (پیام عدم دسترسی و درخواست دسترسی)

> M3 flow spec and layout draft (#541, #455). Nothing here is owner-approved. Copy keys use the `access.*` prefix and are added to `apps/web/src/lib/i18n.tsx` during implementation. Layout: [docs/ui/m3-layouts/refusal-and-request-access.md](../../ui/m3-layouts/refusal-and-request-access.md). Design and API source: [IAM design section 7 and 8](../../design/2026-11-27-iam-design.md#8-capabilities-for-the-web), `apps/api/internal/modules/identity/capabilities.go`, `field_capabilities.go`, `structured_403.go`, `access_requests.go`.

## Job
Ensure every refusal explains why an action or page is blocked and who can fix it, let the member send a one-tap access request with an optional note, and let managers review incoming requests.

## Entry points
- Any `403` API response with structured fields (`reason`, `missing_permission`, `fixable_by`) or `NotAllowed` route gate across the app.
- `/org/members` (or `/org/access-requests`) incoming requests queue for holders of `iam.assignments.manage`.

## Steps
1. **Capability manifest & freshness (background).**
   - At sign-in and organization switch, the web provider loads `GET /api/v1/me/capabilities` (`modules`, `permissions`, `fields`, `version`).
   - Every API response carries `X-Capabilities-Version`. On mismatch with the loaded manifest `version`, the provider refetches `/api/v1/me/capabilities` automatically.
   - Navigation hides routes whose module or permission is absent; form builders render fields as `editable`, `read_only`, `masked`, or `hidden` per `fields`, and drop `hidden` fields from submit payloads; record footers render only `allowed_actions`.
2. **Structured `403` refusal sentence (anywhere in the app).**
   - When a `403` occurs (e.g., direct link, stale tab, or amount limit exceeded), the UI maps `reason` to a localized Persian/English sentence:
     - `forbidden`: «شما دسترسی لازم برای این کار را ندارید.»
     - `scope`: «این دسترسی را در این مرکز ندارید.»
     - `module_not_enabled`: «این بخش برای سازمان شما فعال نیست.»
     - `amount_limit_exceeded`: «مبلغ از سقف مجاز شما بیشتر است.»
     - `period_closed`: «این دوره مالی بسته شده است.»
   - Below the sentence, show who can fix it from `fixable_by` (e.g., «مالک سازمان یا مدیر می‌تواند این دسترسی را بدهد.»).
3. **Request access (`POST /api/v1/me/access-requests`).**
   - When `missing_permission` is present (and `reason` is `forbidden` or `scope`), show button «درخواست دسترسی».
   - Tapping it opens a compact `Dialog` / `Sheet` showing the requested permission label, optional site/location scope, and an optional `Textarea` note (`max 500` characters).
   - Submit calls `POST /api/v1/me/access-requests` (`{ permission, scope, note }`) and shows an inline confirmation (`Alert` «درخواست شما ارسال شد»).
4. **Manager queue (`GET /api/v1/iam/access-requests`).**
   - Holders of `iam.assignments.manage` see pending requests on `/org/access-requests` (or a section/tab on `/org/members`) via `AppListPage` (`AdaptiveEntityTable`).
   - Each row shows requester (`subject` / display name), `permission`, `scope`, `note`, `status` badge (`pending`), and `created_at` (Jalali `Asia/Tehran`), plus a shortcut to `/org/members` to grant the role.

## States
- **Submitting request:** submit button disabled, note preserved; `400` / `429` mapped to localized inline `Alert`.
- **Queue loading / empty / error:** `Skeleton` rows, `EmptyState` («درخواست دسترسی بازی وجود ندارد»), `InlineLoadError` with `common.retry`.

## Rules
- **Never show raw server error text.** Every `reason` and error `code` maps through `apps/web/src/lib/i18n.tsx`.
- **Developer role hidden:** `fixable_by` already excludes `developer` on the server.
- **No direct permission checks in pages:** Pages read the capability provider and `allowed_actions` (enforced in #538).

## API gaps
- `GET /api/v1/iam/access-requests` has no approve/dismiss endpoint (`PATCH` or `POST .../resolve|dismiss`); `status` is always `"pending"` in `iam_audit`. A manager can grant the role on `/org/members`, but cannot mark the request resolved or dismissed (tracked in draft issue #1123).

## Acceptance
- Given a cashier who hits a `403` with `reason: "scope"`, `missing_permission: "finance.entries.write"`, `fixable_by: ["owner", "admin"]`, when the refusal renders, then the localized scope sentence, who can fix it, and «درخواست دسترسی» appear.
- Given the cashier submits «درخواست دسترسی» with a note, when `POST /api/v1/me/access-requests` returns 201, then an inline confirmation shows and the request appears in `GET /api/v1/iam/access-requests` for the owner.

## Screens
- Refusal + request-access dialog (cross-cutting) and `/org/access-requests` at 390, 768, 1440 (layout: [m3-layouts/refusal-and-request-access](../../ui/m3-layouts/refusal-and-request-access.md))
- Storybook: `none yet`

## Open questions
- Should the incoming access-requests queue live at its own route `/org/access-requests` or as a tab/section on `/org/members`? Recommended default: section/tab on `/org/members` (or `/org/access-requests` linked from the notification bell) so managers handle invitations and access requests in one place.
- Should «درخواست دسترسی» be shown for `amount_limit_exceeded` as well, or only `forbidden` and `scope`? Recommended default: `forbidden` and `scope` only in v1 (`amount_limit_exceeded` shows who can approve or raise the limit).
