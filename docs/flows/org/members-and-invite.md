---
id: org/members-and-invite
module: org
personas: [owner, admin]
devices: [desktop, tablet, phone]
routes: [/org/members, /invite]
permissions: [users.staff.manage, iam.roles.read, iam.assignments.manage]
entitlement: none
status: current
---

# Members and invitations (اعضا و دعوت)

## Job
Invite people into the organization, change their tier, suspend or remove them, and resend or revoke pending invitations.

## Entry points
- Shell navigation to `/org/members`.
- Button «دعوت عضو» (invite member) on the members page, shown only when my tier can invite someone.
- Row actions on a member (tier, suspend, reactivate, remove, roles).
- «ارسال مجدد» (resend) and «لغو» (revoke) on a pending invitation.

## Steps
1. Open `/org/members`. Empty list shows «هنوز عضوی نیست» (no members yet). Rows are paged 20 at a time.
2. Tap «دعوت عضو» (invite member). Step 1: choose the contact channel (phone is the default; email is the alternative), enter the contact, choose the tier (owner, admin or member, as offered to me), and for member choose a role.
3. Submit. The API creates the invitation. Step 2 shows the invitation link, `/invite#<token>`, once. It is shown for both channels.
4. Copy the link and send it. The link cannot be shown again; resend creates a new one.
5. Pending invitations list below the members table with a status. Expired ones show «منقضی شده» (expired).
6. Resend creates a new invitation with the same tier and role. A member invitation without a role opens the form pre-filled so I can pick one.
7. Revoke asks for confirmation, then deletes the invitation.
8. Row actions: change tier (owner only, options from `tierChangeOptions`), suspend («این عضو تعلیق شود؟» / «تعلیق»), reactivate, remove («حذف از سازمان؟» / «حذف عضو»), and «roles» to open the account access sheet (Falak role assignments, see `org/roles.md`).
9. Connected AI assistants (`GET /api/v1/oauth/connections?scope=org`, gated by `iam.roles.read`) and AI assistant activity log (`GET /api/v1/iam/mcp-audit`, gated by `iam.audit.read`): inspect members' delegated MCP connections, revoke according to the hierarchy rule (owners can revoke anyone; admins can revoke plain members only), and filter MCP tool calls by decision (`allowed` / `denied`).

## States
- **Empty:** «هنوز عضوی نیست» (no members yet).
- **No permission:** the page needs `users.staff.manage`. Without it, `NotAllowed` shows: «به این بخش دسترسی ندارید» (you do not have access to this section).
- **Invite blocked (role):** member invitations need `iam.roles.read` and `iam.assignments.manage`. Without them the member option is disabled (inferred from the dialog gate).
- **Invite refused for tier:** «فقط مالک سازمان می‌تواند مدیر یا مالک دعوت کند.» (only the owner can invite an admin or owner).
- **Seats full:** «ظرفیت اعضای طرح شما پر شده است. یکی از دعوت‌های باز را لغو کنید یا طرح را ارتقا دهید.» (plan member seats are full; revoke an open invitation or upgrade the plan). Shown on invite and resend when the API returns `plan_limit_reached`.
- **Last owner:** removing or demoting the last owner is refused with the `last_owner` message.
- **Error families:** `invalid_tier`, `invalid_contact`, `invite_expired`, `role_required`, `not_owner`, `session_expired` and status errors each map to their own message.

## Rules
- Member management uses organization tiers (owner, admin, member) enforced by the API on `/api/v1/members*`. No Falak permission is checked there. The page gate `users.staff.manage` is UI only.
- Who may invite: `invitableTiers(callerTier)` decides which tiers I see. Owner can invite owner, admin and member. Admin can invite member only.
- Who may act on a row (`canManageMember`): owner on anyone; admin on plain members only. No row actions on my own row.
- Owner, admin and developer are not offered as invitation roles. Admin and owner Falak roles are set only by an owner with `users.admins.manage` (see `org/roles.md`). The developer role is set only by Manova staff, never by a tenant.
- Invitation roles require `iam.assignments.manage` on the API.
- Suspend keeps Falak roles; they return on reactivate. Remove strips Falak roles («{name} از این سازمان حذف می‌شود و نقش‌های Falak او برداشته می‌شود.»).
- Invitation links use `/invite#<token>`; the token stays in the fragment.
- Pending list hides itself when I cannot manage members.
- The organization tier is labelled «سطح دسترسی سازمان» (Organization access level) with the values «مالک سازمان» (Organization owner), «مدیر سازمان» (Organization admin) and «عضو» (Member), and is shown apart from product roles. On a member row the tier is a secondary line under the name; the Falak roles stay the main badges. The member sheet shows the tier as its subtitle. Tiers and roles stay separate; a merge is revisited only if the confusion survives the rename (manovaspace/falak#415) (D: 2026-11-24).
- A member shows as the first non-empty of name, phone (in the reader's digits) and email. A member with none shows «عضو بدون نام» (Unnamed member). The subject id is never shown. The members list API carries the name only today, so an unnamed member shows «عضو بدون نام» until the API adds phone or email (D: 2026-11-24, manovaspace/falak#417).
- Confirm dialogs and exit prompts: cancel first, action last, like sheet footers (D: 2026-11-24, manovaspace/falak#414).

## Acceptance
- Given I am an admin, when I open `/org/members`, then the invite button offers member only and no owner or admin tier.
- Given I am the owner, when I invite a phone contact as admin, then the second step shows one invitation link and the note that it is shown once.
- Given the plan has no free member seats, when I submit an invite, then the seats-full message shows and no invitation is created.
- Given I open a member row as admin, when the row is another admin, then no row actions are offered.
- Given I suspend a member, when I confirm «تعلیق», then the member row shows suspended and their Falak roles are kept.
- Given I revoke a pending invitation, when I confirm, then it leaves the pending list.

## Screens
- `/org/members` at 390, 768, 1440
- Invite dialog, step 1 and step 2, at 390, 1440
- Confirm dialogs (suspend, remove) at 390, 1440
- Storybook: `pages-organdpeople--members`

## Open questions
- Handbook says the invite sheet shows the seat count. The members page and dialog show no seats meter; the only seat signal is the seats-full error.
- Handbook says email invitations send the link. The dialog shows the link for both channels; decide whether email should also send it.
- The members page gate is `users.staff.manage` in the UI only, while the API uses organization tiers. Decide whether a Falak permission should also gate the API.
- Self-removal (leaving the organization) uses the same members endpoint (see `me/profile.md`). Confirm the API allows it for every tier, including the last owner (refused).
