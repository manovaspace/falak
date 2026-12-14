---
id: me/profile
module: me
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/me]
permissions: []
entitlement: none
status: current
---

# My profile (پروفایل من)

## Job
Keep my name, sign-in methods and devices in order, switch or leave an organization, and sign out.

## Entry points
- Shell navigation to `/me`.
- Workspace switcher in the shell header (same actions as on `/me`).

## Steps
1. Open `/me`. Sections: profile, sign-in methods, language, workspace switcher (when I have an organization), account actions, sign-out, system version.
2. Name: tap the name row to open the edit sheet. Required; up to 120 characters; empty shows «نامتو وارد کن.» (enter your name). The hint «این نام توی پروفایل و سوابق انبار و خریدها نشون داده میشه.» (this name shows in your profile and in inventory and purchase records). Save calls `PUT /api/v1/auth/profile`.
3. Phone: shown if set. Role: the label of my Falak role. Status: a badge.
4. Sign-in methods: loaded from `GET /api/v1/auth/sign-in-methods`.
   - Password: set or change through a sheet (`PUT /api/v1/auth/password`).
   - Google: connect or disconnect. Connect starts `POST /api/v1/auth/google/link/start` (needs a workspace address). Disconnect asks to confirm.
5. Connected AI assistants (when an organization is active): lists the caller's delegated OAuth/MCP connections via `GET /api/v1/oauth/connections` and lets the caller revoke any connection immediately (`DELETE /api/v1/oauth/connections/{connection_id}`). Members without `settings.mcp.use` see a notice and can submit an access request (`POST /api/v1/me/access-requests`).
6. Language: change the interface language (fa or en).
7. Workspace switcher: pick another organization. The switch runs, the cache is cleared, then the home opens.
8. Account actions:
   - «دستگاه‌ها و دسترسی» (devices and access): sign out everywhere. Keep this device or not. Calls `POST /api/v1/auth/sessions/revoke`.
   - «ترک این سازمان» (leave this organization): confirm. Calls the members endpoint on my own row. On success, switch to the next organization, or sign out if none.
9. Sign out: the logout button signs out and opens `/login`.

## States
- **Name empty:** «نامتو وارد کن.» (enter your name) in the sheet; save stays off.
- **Google last method:** «این تنها راه ورود شماست. اول رمز عبور تنظیم کنید.» (this is your only way in; set a password first). Disconnect stays off.
- **Google disconnect blocked:** disconnect is off unless I have a password or more than one Google link (`lib/sign-in-methods.ts`).
- **Connect without slug:** Google connect is off when there is no workspace address.
- **Leave refused, last owner:** «شما آخرین مالک این سازمان هستید. اول مالک دیگری تعیین کنید.» (you are the last owner of this organization; name another owner first).
- **Leave confirm:** «دسترسی شما به این سازمان از بین می‌رود. برای برگشت باید دوباره دعوت شوید.» (your access to this organization will end; you must be invited again to return).
- **Switch failed:** the switch shows failed state; retry is allowed (`useOrgSwitch`).

## Rules
- `/me` needs no permission and no organization tier. Every signed-in user can open it.
- Sign-in methods API: `GET /api/v1/auth/sign-in-methods`; Google start `POST /api/v1/auth/google/start`; link `POST /api/v1/auth/google/link/start`.
- Google return from linking goes to `/me`.
- Sign out: `POST /api/v1/auth/logout`, then `/login`.
- Sign out everywhere: `POST /api/v1/auth/sessions/revoke`.
- Leaving an organization uses the members endpoint `DELETE /api/v1/members/{subject}` on my own subject. Whether the API allows self-removal for every tier is inferred; the last owner is refused.
- Org switch: `completeOrgSwitch` switches, then clears the cache, then goes home (`lib/org-switch.ts`).
- Logout from `/me` does not clear the query cache. The shell's logout does (see Open questions).

## Acceptance
- Given I am a plain member, when I open `/me`, then I see profile, sign-in methods, language, switcher and account actions with no permission error.
- Given I set my name to empty, when I save, then «نامتو وارد کن.» shows and nothing is saved.
- Given I have only Google as sign-in method, when I look at disconnect, then it is off with «این تنها راه ورود شماست. اول رمز عبور تنظیم کنید.»
- Given I am the last owner, when I tap «ترک این سازمان» and confirm, then «شما آخرین مالک این سازمان هستید. اول مالک دیگری تعیین کنید.» shows and I stay in the organization.
- Given I have two organizations, when I switch to the other, then the home of that organization opens.
- Given I tap sign out on `/me`, when the action completes, then I am on `/login`.

## Screens
- `/me` at 390, 768, 1440
- Name edit sheet at 390, 1440
- Password sheet at 390, 1440
- Leave confirm at 390, 1440
- Storybook: `none yet`

## Open questions
- `/me` logout does not clear the query cache; the shell logout does. Decide whether `/me` should clear it too, so no data from the previous account stays in memory.
- Confirm the API lets a member leave through the members endpoint for every tier.
- Handbook `accounts-and-access.md` lists "sign out everywhere" and "leave" as account actions. Confirm the wording matches the code.
