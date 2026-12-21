---
id: org/offboarding
module: org
personas: [owner, admin, site_manager, developer]
devices: [phone, tablet, desktop]
routes: [/org/members]
permissions: [iam.members.suspend]
entitlement: none
status: "approved 2026-12-08"
---

# Member offboarding checklist and handover (تحویل مسئولیت‌ها پیش از تعلیق یا حذف)

> M3 flow spec and layout draft (#541, #455). Approved 2026-12-08. Copy keys use the `offboarding.*` prefix in `apps/web/src/lib/i18n/copy/org-members.ts`. Layout: [docs/ui/m3-layouts/offboarding.md](../../ui/m3-layouts/offboarding.md). Design and API source: [IAM design section 9](../../design/2026-11-27-iam-design.md#9-managing-members), `apps/api/internal/modules/identity/offboarding.go`, `apps/api/openapi/openapi.yaml`.

## Job
Inspect a member's open responsibilities (petty cash accounts, open expense drafts, assigned discrepancies, and future cheques/assets) before suspending or removing them, and hand those items over to another active member.

## Entry points
- `/org/members` row/sheet action «تعلیق» (Suspend) or «حذف عضو» (Remove) when caller holds `iam.members.suspend`.
- Direct action «چک‌لیست تحویل» on a member row/sheet in `/org/members`.

## Steps
1. **Trigger suspend or remove on `/org/members`.** Instead of opening the plain confirm dialog immediately, the UI opens the Offboarding `ResponsiveSheet` (`variant="full"`) and calls `GET /api/v1/iam/members/{subject}/offboarding`.
2. **Inspect open items (`total_open`).**
   - If `total_open == 0`: show an `Alert` («این عضو مورد بازی ندارد») and offer the final Confirm action («تعلیق» or «حذف عضو») directly in the footer.
   - If `total_open > 0`: group items into `Card` sections with `Checkbox` selection:
     - **تنخواه (Petty cash accounts):** `petty_cash_accounts[]` (`label`, `balance_minor_units`, `currency`, `site_id`).
     - **پیش‌نویس‌های باز (Open drafts):** `drafts[]` (`title`, `entered_amount`, `updated_at`).
     - **مغایرت‌های ارجاع‌شده (Assigned discrepancies):** `discrepancies[]` (`kind`, `difference`, `unit`, `detected_at`).
     - **چک‌ها و دارایی‌ها (Cheques / Assets):** `cheques[]` and `assets[]` shown when non-empty.
3. **Hand over selected items.**
   - Pick a target active member (`to_subject`, searchable `Combobox` from active org members) and optional `reason`.
   - Tap «تحویل موارد انتخاب‌شده» → `POST /api/v1/iam/members/{subject}/offboarding/handover` with `{ to_subject, reason, items: [{ kind, id }] }`.
   - On success, the sheet updates from the returned `OffboardingChecklist` (open items cleared from the list; audit recorded by the server).
4. **Proceed to suspend or remove.**
   - Even if some items remain open (`total_open > 0`), the owner/admin can proceed with «ادامه به تعلیق» / «ادامه به حذف» (IAM design §9: removal is allowed with open items; each item gets a new owner or is listed in the audit), gated by `ConfirmDialog` (cancel first, destructive action last).

## States
- **Loading:** `Skeleton` checklist cards delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash). The target member roster has its own loading and retryable error state.
- **Handing over:** submit button disabled, selections preserved.
- **Error:** `InlineLoadError` with `common.retry` on load failure; inline `Alert` on handover failure (e.g. `404` item no longer open, `403` insufficient scope with `fixable_by`).

## Rules
- **Permission and scope:** Requires `iam.members.suspend` (site-scoped). A site manager can inspect and hand over items only within their permitted sites.
- **Last owner guard:** Suspending or removing the last owner is still refused by the server (`last_owner`).
- **Confirm order:** Confirm dialogs put cancel first and the destructive action last.

## API gaps
- None for petty cash, drafts, and discrepancies. (`cheques` and `assets` ports return empty until M4/M5 ship.)

## Acceptance
- Given a member with 2 open drafts and 1 petty-cash account, when I tap «تعلیق» on `/org/members`, then the offboarding sheet lists all 3 items before the suspend confirmation.
- Given I select the 2 drafts and pick another active member, when I submit handover, then `POST .../handover` succeeds and `total_open` drops from 3 to 1.
- Given a member with `total_open == 0`, when I tap «حذف عضو», then the sheet shows no open items and lets me confirm removal in one tap.

## Screens
- `/org/members` (offboarding sheet) at 390, 768, 1440 (layout: [m3-layouts/offboarding](../../ui/m3-layouts/offboarding.md))
- Storybook: `pages-organdpeople--offboarding-open-items`, `pages-organdpeople--offboarding-empty`, `pages-organdpeople--offboarding-loading`, `pages-organdpeople--offboarding-error`

## Open questions
- Decided: when `total_open == 0`, the UI skips the offboarding sheet and goes straight to `ConfirmDialog`.
- Decided: «انتخاب همه» (Select all) is unchecked by default when `total_open > 0`.
