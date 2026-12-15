---
id: org/mcp
module: org
personas: [owner, admin]
devices: [phone, tablet, desktop]
routes: [/org/mcp]
permissions: [iam.roles.read, iam.audit.read, iam.assignments.manage, iam.members.suspend]
entitlement: none
status: current
---

# MCP governance (دستیارهای هوش مصنوعی)

## Job
Manage organization-wide MCP write settings, inspect and revoke connected AI assistants, and review the MCP tool-call audit log.

## Entry points
- Org overview `/org` → «دستیارهای هوش مصنوعی» (AI assistants).
- Direct route `/org/mcp`.

## Steps
1. Open `/org/mcp`. The page shows the MCP write settings card, the connected assistants card, and the activity log card when the caller has the matching permission.
2. Write settings (`GET/PUT /api/v1/iam/mcp-settings`): toggle draft staging with a `Switch` and set the organization Toman ceiling with `AmountInput`. Save is available after the settings load. The badge shows the saved state.
3. Connected assistants (`GET /api/v1/oauth/connections?scope=org`): show the endpoint URL, each active connection, the member name, the client name, and the connected time. Revoke uses a confirm dialog and follows the role hierarchy. Owners can revoke anyone except developer connections. Admins can revoke plain members only.
4. Activity log (`GET /api/v1/iam/mcp-audit`): filter by decision with `SegmentedControl` (`all`, `allowed`, `denied`). Show tool, member, client, decision, deny reason, unmasked fields, entity, amount, draft link, and time. Load more uses the cursor.
5. Revoke a connection (`DELETE /api/v1/oauth/connections/{connection_id}`). The list refreshes after success.

## States
- **No permission:** without `iam.roles.read` or `iam.audit.read`, the page shows `NotAllowed`.
- **Settings loading / error:** held `Skeleton`, then `InlineLoadError` with retry. Save is hidden until the settings load.
- **Connections loading / empty / error:** `Skeleton`, empty text, `InlineLoadError` with retry.
- **Roster loading / error:** member labels show a loading label; a roster error shows `InlineLoadError` with retry.
- **Audit loading / empty / error:** `Skeleton`, empty text, `InlineLoadError` with retry. `Load more` shows when `next_cursor` is present.
- **Revoke failure:** localized error notice.

## Rules
- Settings read needs `iam.roles.read`. Settings write needs `iam.assignments.manage`.
- Organization connections need `iam.roles.read`. Revoking another member's connection needs `iam.members.suspend` or `iam.assignments.manage` and follows the member hierarchy.
- Audit needs `iam.audit.read`.
- The page uses the capability manifest (`useCan`), not session permissions.
- Amounts use `minorUnitsToToman` and `formatNumber`. Dates use `formatDateTime` with the Jalali Tehran calendar.
- The MCP endpoint URL uses `NEXT_PUBLIC_MCP_URL` when set, then the host mapping in `defaultMcpResource`.

## Acceptance
- Given I am an owner, when I open `/org/mcp`, then I see settings, connections, and audit.
- Given I toggle draft staging and save, then the badge shows the saved state and the PUT body carries the new values.
- Given the audit has more than one page, when I tap «نمایش موارد بیشتر», then the next cursor page appends.
- Given I am an admin, when a connection belongs to an owner, then no revoke action shows.
- Given a connection belongs to a developer, when I am an owner, then no revoke action shows.
- Given the settings request fails, then a localized error and retry show and Save is hidden.

## Screens
- `/org/mcp` at 390, 768, 1440
- Storybook: `pages-organdpeople--mcp-governance`, `pages-organdpeople--mcp-governance-empty`, `pages-organdpeople--mcp-governance-error`

## Open questions
- None.
