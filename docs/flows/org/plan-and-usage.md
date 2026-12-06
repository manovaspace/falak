---
id: org/plan-and-usage
module: org
personas: [owner, admin]
devices: [desktop, tablet, phone]
routes: [/org/plan]
permissions: []
entitlement: none
status: current
---

# Plan and usage (طرح و مصرف)

## Job
See my organization's plan and how close each limit is.

## Entry points
- Shell navigation to `/org/plan`.
- Plan limit errors on other pages (members seats-full, item or expense limits) point the user here in words only; there is no link in code (inferred).

## Steps
1. Open `/org/plan`. There is no page gate; every signed-in member can open it.
2. Read the plan line «طرح فعلی: {plan}» (current plan: {plan}). With no plan on record: «هنوز طرحی برای این سازمان ثبت نشده است.» (no plan is recorded for this organization yet).
3. Read each meter with its label and value. Labels: «اعضا» (members), «کالاهای فعال» (active items), «خرید در این ماه» (purchases this month), «فضای فایل‌ها» (file storage).
4. A meter at 80% or more shows «نزدیک سقف طرحه.» (close to the plan limit). At the limit it shows «به سقف طرح رسیده.» (at the plan limit).

## States
- **No plan:** the plan line shows «هنوز طرحی برای این سازمان ثبت نشده است.»
- **Near limit:** a meter at 80% or more, with «نزدیک سقف طرحه.»
- **Limit reached:** a meter at its limit, with «به سقف طرح رسیده.»
- **Read-only subscription:** the shell notice «حساب شما فقط‌خواندنی است» appears on every page, including this one (`SubscriptionNotice`).
- **Error:** the plan could not load; the page shows the standard error state (inferred).

## Rules
- Plan read: `GET /api/v1/plan`, authenticated only. No Falak permission and no organization tier needed.
- Meter levels come from `meterLevel` in `features/org/model/plan.ts`.
- Meters: seats (members), active items, expenses per month, storage bytes. The members page does not show the seats meter (see `org/members-and-invite.md`).
- A full seat count blocks new invitations with `plan_limit_reached` (see `org/members-and-invite.md`).
- A module not included in the plan returns `module_not_in_plan` (409) from the API. The web maps it to «این ماژول در طرح سازمان نیست. برای افزودنش درخواست ارتقا بدهید.» (`apiErrorMessageKey`, shown under the module list) (D: 2026-11-24).
- Module list, switches and upgrade requests are on this page, through `features/org/api/modules.ts`:
  - `GET /api/v1/modules`, returning each module's `state` (`enabled`, `available`, `not_in_plan`), the open `request` and `can_manage`.
  - `POST /api/v1/modules/{key}/enable|disable` and `POST /api/v1/modules/{key}/requests`.
  - Enable and disable need `settings.modules.manage`, which only the owner holds. The web reads the permission from the session.
  - A change invalidates the module list and re-reads the session, so the `/` launcher and the shell follow.
  - `DELETE /api/v1/modules/{key}/requests/{id}` (cancel) has no web control yet.

## Acceptance
- Given I am a plain member, when I open `/org/plan`, then the page loads with the plan line and four meters.
- Given the organization's member seats are at 80% or more, when I open `/org/plan`, then the members meter shows «نزدیک سقف طرحه.»
- Given the organization's member seats are full, when I open `/org/plan`, then the members meter shows «به سقف طرح رسیده.»
- Given the organization has no plan on record, when I open `/org/plan`, then «هنوز طرحی برای این سازمان ثبت نشده است.» shows.
- Given the subscription is expired, when I open `/org/plan`, then «حساب شما فقط‌خواندنی است» shows in the shell.
- Given I hold `settings.modules.manage` and a module is in the plan and on, when I turn it off, then a confirm dialog says the data is kept, and only confirming turns it off.
- Given I hold `settings.modules.manage` and a module is outside the plan, when I tap «درخواست ارتقا», then the request is posted and the row shows «درخواست ارسال شد» instead of the button.
- Given I am a plain member, when I open `/org/plan`, then each module shows its state with no switch or request button, and «فقط مالک سازمان می‌تواند ماژول‌ها را روشن یا خاموش کند.» shows.

## Screens
- `/org/plan` at 390, 768, 1440
- `/org/plan` with a near-limit meter at 390, 1440
- Storybook: `pages-organdpeople--plan`

## Open questions
- The page has no gate, so every member sees plan and usage. Confirm this is intended.
- Decide where the plan-limit errors point: the plan page, the owner's contact, or nothing.
