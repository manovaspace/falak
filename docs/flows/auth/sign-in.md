---
id: auth/sign-in
module: auth
personas: [shift staff, manager, owner, admin]
devices: [phone, tablet, desktop]
routes: [/login, /]
permissions: []
entitlement: none
status: current
---

# Sign-in (ورود)

## Job
Get into my organization's workspace with my mobile number, username or email, or Google, and land on its home.

## Entry points
- Any ops page while signed out: the ops layout sends me to `/login`.
- Tenant host `<slug>.falak.<env>/login`, opened directly.
- Bare product host `falak.<env>/`: the workspace opener (`app/falak-home`). I type a workspace address; the browser goes to `<slug>.falak.<env>/login`.
- Sign out (`/me` or shell header): lands on `/login`.
- «دعوت‌نامه دارم» (I have an invitation) on the method list: `/invite`.
- Google return with an error code in the query: the refusal shows once.

## Steps
1. On the bare host, type a workspace address in the opener field and submit «باز کردن» (open). The opener takes a slug, a host or a pasted URL, strips the suffix and scheme, then checks the slug.
2. On `<slug>.falak.<env>/login`, the tenant's name shows in the title «ورود به {name}» (sign in to {name}). Without a tenant: «ورود به فلک».
3. Pick a method: «ادامه با گوگل» (continue with Google), «شماره موبایل» (mobile number), «نام کاربری یا ایمیل» (username or email), «دعوت‌نامه دارم» (I have an invitation).
4. On the mobile or account form, type the identifier and «رمز عبور» (password). «نمایش» (show) and «پنهان» (hide) toggle the password. Submit «ورود» (sign in).
5. Identifier rules: a mobile number becomes an Iranian E.164 number; Persian digits become Latin. An account is trimmed, lower-cased, has no spaces and is at most 320 characters.
6. The browser sends `POST /api/v1/auth/login` with the identifier, the password and the host's organization. It then reads `GET /api/v1/auth/session` and opens `/`.
7. On `/`, the shell loads `GET /api/v1/orgs`. The host's organization is bound. One organization opens directly. Two or more with none chosen show the org picker (see `me/profile.md` for switching).

## States
- **Unavailable:** «درِ ورود هنوز وا ونه. یه ذره صبر کنین.» (sign-in is unavailable, wait a moment) when the network fails, the server errors or the answer is unusable.
- **Wrong credentials:** «شماره، نام کاربری یا رمز درست نیست؛ یه دفه دیگه چشاتونو وا کنین.» (phone, username or password is wrong) on the form. A disabled account gets the same text (inferred: 401 and 403 both map to "invalid").
- **Invalid identifier:** «نام کاربری یا ایمیل را درست وارد کنید.» (enter a valid username or email) or «شماره موبایل درست ونه.» (invalid mobile number).
- **No organization:** «سازمان فعال این حساب مشخص نشد. با مدیر سیستم تماس بگیرید.» (no active organization for this account; contact the system admin).
- **Google refused:** a notice above the form. The notice keys are `google_not_allowed`, `google_email_mismatch`, `google_cancelled`, `invite_invalid`, `state_expired`, `sign_up_disabled`, `google_failed`. The generic failure text is «ورود با گوگل انجام نشد. دوباره امتحان کنید.» (Google sign-in did not work; try again).
- **Quick sign-in:** the block «ورود سریع» (quick sign-in) shows only when `GET /api/v1/auth/demo-accounts` lists roles. Otherwise no block and no error.
- **Unknown tenant host:** `/tenant-not-found`, HTTP 404, title «این نشانی به هیچ سازمانی تعلق ندارد» (this address belongs to no organization).
- **Tenant lookup failed:** `/tenant-unavailable`, HTTP 503, title «فعلاً نمی‌توانیم این سازمان را باز کنیم» (we cannot open this organization right now). The page never falls back to another tenant.
- **Not a member:** «شما عضو این سازمان نیستید» (you are not a member of this organization). Button «رفتن به سازمان خودم» (go to my organization) only when the account has exactly one organization with a slug. Always «خروج از حساب» (sign out).
- **No Falak role:** «دسترسی شما در حال آماده‌سازی است» (your access is being set up), body: you signed in but no role is set for you; ask an admin. Action: sign out.

## Rules
- The host selects and brands the workspace. It never grants access. Every API call is scoped by the organization in the token.
- Sign-in needs no permission. Organization tiers and Falak roles are checked after sign-in.
- Google is offered only on a tenant host and only when Google is enabled. The browser leaves only for `https://accounts.google.com`.
- After sign-in, the shell checks in this order: org suspended, membership suspended, org not provisioned, not a member, org picker, module off, forbidden, ready (`lib/route-gate.ts`). Suspended org text: «این سازمان متوقف شده است» (this organization is stopped). Suspended membership: «دسترسی شما به این سازمان متوقف شده است» (your access to this organization is stopped). Not provisioned: «این سازمان هنوز در فلک فعال نشده است» (this organization is not yet active in Falak).
- A removed membership on a tenant host shows the not-a-member screen.
- The last method used on this device is stored in `localStorage` key `falak.login-method`. It is used to choose the first form (inferred).
- No password reset or one-time-code sign-in exists in the web app (inferred from the file set).

## Acceptance
- Given I am on `falak.<env>/`, when I type `fryto` in the opener and submit «باز کردن», then the browser opens `fryto.falak.<env>/login`.
- Given I type a reserved or malformed slug in the opener, when I submit, then the opener shows its validation message and nothing navigates (inferred: exact text not extracted).
- Given I am on a tenant `/login` with a valid account, when I enter the right identifier and password and submit «ورود», then I land on `/` in that organization.
- Given I enter a wrong password, when I submit, then the form shows «شماره، نام کاربری یا رمز درست نیست؛ یه دفه دیگه چشاتونو وا کنین.»
- Given Google is enabled and I tap «ادامه با گوگل» on a tenant host, when the start call answers, then the browser goes only to `accounts.google.com`.
- Given the address is `/login` with a Google error code, when the page loads, then the matching notice shows once.
- Given the host's slug belongs to no organization, when I open `/login`, then the not-found page shows with HTTP 404.

## Screens
- `/login` on a tenant host at 390, 768, 1440
- `/` on the bare host (opener) at 390, 768, 1440
- `/tenant-not-found` at 390, 1440
- `/tenant-unavailable` at 390, 1440
- Storybook: `pages-auth-login--fryto-tenant`, `pages-auth-login--platform-default`, `flows-auth-signin--switch-to-mobile-method`, `pages-workspace-launcher--default`

## Open questions
- No password reset path exists on the sign-in page. Does the owner want one, or should admins set passwords only through invitations? `docs/accounts-and-access.md` §4 says only the member sets a password.
- The "no Falak role" gate counts only the five system roles in the session (`lib/session-user.ts`, `lib/session/refresh.ts`). A member whose only role is custom may see «دسترسی شما در حال آماده‌سازی است». Check what the API sends in session `roles` for custom roles.
- Demo quick sign-in depends on `GET /api/v1/auth/demo-accounts`. Confirm it is off outside the demo environment (inferred: not verified at runtime).
- Opener validation text is not in `i18n.tsx` under a key I extracted. Confirm the wording.
