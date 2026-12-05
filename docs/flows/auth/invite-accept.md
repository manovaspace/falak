---
id: auth/invite-accept
module: auth
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/invite]
permissions: []
entitlement: none
status: current
---

# Accept invitation (پذیرفتن دعوت‌نامه)

## Job
Join an organization with the invitation I was sent, creating my account if I have none.

## Entry points
- Invitation link `/invite#<token>` sent by a member admin. The token is in the URL fragment, never in the query.
- `/invite` with no token: the entry form «پیوستن با دعوت‌نامه» (join with an invitation) asks for «کد دعوت‌نامه» (invitation code).
- Sign-in method «دعوت‌نامه دارم» (I have an invitation) opens `/invite`.

## Steps
1. The page reads the token from the fragment, then removes it from the address bar.
2. The page previews the invitation (`POST /api/v1/public/invites/preview`) and shows «پیوستن به {org}» (join {org}) and «این دعوت‌نامه تا {date} معتبر است.» (this invitation is valid until {date}).
3. If I am signed in, the page offers «پذیرفتن دعوت» (accept invitation) and calls `POST /api/v1/invites/accept`. A different account: «تغییر حساب» (switch account) signs out first.
4. If I am signed out and the invitation is for a new account, enter «نام» (name, 1 to 200 characters) and a new password (at least 8 characters).
5. Phone invitation: tap «ارسال کد تأیید» (send verification code). The API sends a 6-digit code by text message (`POST /api/v1/public/invites/phone-code`). Enter «کد تأیید» (verification code), which is exactly 6 digits. Resend is available after 60 seconds.
6. Submit «ساختن حساب و پذیرفتن» (create account and accept). The page calls `POST /api/v1/public/invites/accept`.
7. Email invitation: no code step (inferred from the form rules). Google is offered only for email invitations on a tenant host, with the hint «با همان نشانی ایمیلی که دعوت‌نامه به آن رسیده وارد شوید.» (sign in with the same email address the invitation went to).
8. On success, the page shows «به سازمان پیوستید. حالا وارد شوید.» (you joined the organization; sign in now) and the sign-in form. If the account already exists, the page signs me in first (two-step sign-in) and then accepts.

## States
- **Loading:** the preview is pending; the page shows a placeholder, no form.
- **Refused:** the API answers 400 or 404. The invitation is treated as unusable and no form is shown (inferred: copy not extracted; check `isInviteRefused`).
- **Other host:** the invitation belongs to another organization. The page points to that organization's address: «این دعوت‌نامه برای سازمان {org} است. برای پذیرفتن آن، به نشانی همان سازمان بروید.» (this invitation is for {org}; open that organization's address to accept).
- **Account exists:** the API answers 409. The page sends me to sign in, and does not create a second account.
- **Code required:** no code entered yet; submit stays blocked.
- **Code invalid:** «کد درست نیست یا منقضی شده» (code is wrong or expired).
- **Failure reasons:** `account-exists`, `invalid`, `code-required`, `code-invalid`, `sign-up-disabled`, `workspace-full`, `rate-limited`, `unavailable`. Each maps to its own message; `workspace-full` means the plan's member seats are full (inferred from the name; see `org/plan-and-usage.md`).
- **Offline or unavailable:** the network or server failed; retry is allowed.

## Rules
- The invitation sets the organization and the tier or role the new member gets. The invitee chooses neither.
- Phone invitations require the texted 6-digit code (`phone_code`, `^[0-9]{6}$`). The owner merged this in PR #380. `docs/accounts-and-access.md` §6 still says password only; the code wins.
- The token never leaves the fragment and is removed from the address bar after reading.
- Password must be at least 8 characters. Display name must be 1 to 200 characters.
- Accepting never grants Falak permissions beyond the role the invitation carries.

## Acceptance
- Given I open `/invite#<valid token>` as a new phone invitee, when the preview loads, then I see «پیوستن به {org}» and the expiry line, and the token is gone from the address bar.
- Given I enter a name and an 8-character password, when I tap «ارسال کد تأیید» and enter the texted 6-digit code, then «ساختن حساب و پذیرفتن» creates the account and shows «به سازمان پیوستید. حالا وارد شوید.»
- Given I enter a 5-digit or wrong code, when I submit, then «کد درست نیست یا منقضی شده» shows and no account is created.
- Given the account already exists, when I submit the new-account form, then I am sent to sign in and no second account is created.
- Given the invitation is for another organization, when the preview loads on this host, then the other-organization message shows with no accept button.
- Given I am signed in and the invitation is valid, when I tap «پذیرفتن دعوت», then the organization is joined and I can open its home.

## Screens
- `/invite` (entry form) at 390, 768, 1440
- `/invite#<token>` (new account, phone) at 390, 768, 1440
- `/invite#<token>` (signed in, accept) at 390, 1440
- Storybook: `none yet`

## Open questions
- Email invitations skip the code step (inferred). Confirm this is intended.
- Refused and expired invitations show no specific copy in the code I read. Decide the wording.
- `docs/accounts-and-access.md` §6 says phone invites use password only. Update the handbook to the texted code.
- Confirm the SMS sender and rate limit values (`rate-limited`) with the owner.
