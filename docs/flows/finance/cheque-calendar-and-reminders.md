---
id: finance/cheque-calendar-and-reminders
module: finance
personas: [owner, admin, site_manager, accountant, developer]
devices: [phone, tablet, desktop]
routes: [/finance/cheques/calendar, /finance]
permissions: [finance.cheques.read, finance.guarantees.manage, finance.accounts.read, structure.sites.read]
entitlement: finance
status: "approved 2026-12-08"
---

# Cheque calendar and cheque reminders (سررسید چک و یادآور)

> M4 flow spec and layout draft (#608, slice 6 of #456). Nothing here is owner-approved. Copy keys use the `chequeCalendar.*` and `reminders.*` prefixes. Layout: [docs/ui/m4-layouts/cheque-calendar-and-reminders.md](../../ui/m4-layouts/cheque-calendar-and-reminders.md). Source: [money model section 18.6](../../design/2026-11-26-money-domain-model.md#186-calendar-and-reminders), [ADR-086](../../decisions/086-cheques.md), `apps/api/openapi/openapi.yaml` (`/api/v1/cheques/calendar`, `/api/v1/cheques/reminders`).

## Job
See the cash-flow of cheque due dates for an account or a site, day by day, with the balance after issued cheques, and see on the finance home the few cheque items that need action today.

## Entry points
- `/finance/cheques/calendar`, from the finance module section «سررسید چک‌ها» and from the cheque register.
- Reminder strip on `/finance`, above the finance tiles. Each row links to the filtered register or calendar.

## Steps

### A. Calendar (`/finance/cheques/calendar`)
1. Filters: account (`money_account_id`) or site (`site_id`), and a date range (`from`, `to`, Jalali pickers). Defaults: from today (Tehran), to today plus 30 days. One of account or site may be set; the API accepts both.
2. The page calls `GET /api/v1/cheques/calendar` and renders a **date-grouped row list at every width** (no month grid). Each day is a group header with the Jalali date and weekday, then the day's cheques:
   - Issued cheques (due that day): counterparty, serial, amount, status.
   - Received cheques (due that day): counterparty, serial, amount, status.
   - Day footer: issued due total, received total, and the running balance after issued cheques for that day (`balance_after_issued_cheques_minor_units`).
3. A summary card on top shows `current_balance_minor_units`, `prior_due_issued_minor_units` (issued cheques due before `from`) and `opening_balance_minor_units`.
4. Tapping a cheque opens the cheque sheet from the register (`/finance/cheques?open=<id>`).
5. Days with no cheques are omitted; the running balance carries into the next shown day.

### B. Reminders (`/finance` strip)
1. The strip calls `GET /api/v1/cheques/reminders` with the current site filter when one is set.
2. One row per reminder kind; a kind with zero items is hidden (not shown as zero). The strip is hidden when every kind is zero.
3. Row kinds, in order:
   - **Issued due in 3 days with a short balance** (`issued_due_short_balance`): counterparty, due date, amount, account shortfall (`shortfall_minor_units`). Links to the calendar filtered by the account.
   - **Received due today, not deposited** (`received_due_today_undeposited`): links to the register, received tab.
   - **Delivered, not registered in Sayad** (`delivered_unregistered_sayad`): links to the register, issued tab.
   - **Overdue guarantees** (`overdue_guarantees`): shown only when `guarantees_included` is true; otherwise the row is hidden and no text explains it. Links to the guarantee register.
4. The strip is part of the finance home attention pattern; its row design follows the needs-attention strip (see [M2 needs-attention strip](../../ui/m2-layouts/needs-attention-strip.md)).

## States
- **Loading:** calendar shows day-group skeletons delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash); the strip shows no rows until loaded (no placeholder rows).
- **Empty calendar:** no cheques in range renders `EmptyState` (`chequeCalendar.empty`) with the range shown; no create action on this page.
- **Empty strip:** renders nothing. No empty-state copy on `/finance`.
- **Error:** calendar shows `InlineLoadError` with `common.retry`. The strip fails silently with a single retry link under the module heading; it never blocks the tiles.
- **Permission:** calendar and strip need `finance.cheques.read`; the guarantee row needs `finance.guarantees.manage` (the API omits it otherwise). Without `finance.cheques.read` the page shows `NotAllowed` and the strip is hidden.
- **Site or account out of scope (403 or 404):** the filter resets to the caller's default scope and shows `chequeCalendar.scopeReset`.

## Rules
- **Dates are Jalali in Tehran.** Day groups use the Jalali date with Persian digits on `fa`; calendar ranges are Tehran days. Use the Jalali date helpers from the `jalali-calendar` convention.
- **Running balance is for issued cheques only.** Received cheques appear in the day list but do not change the running balance. The balance is the figure owners use for cash flow; it does not change the account balance shown elsewhere, which excludes uncleared cheques (ADR-086).
- **Two balances on the account.** The account view shows "balance" and "balance after due cheques" separately (see the account flows); this calendar does not replace that.
- **Range limit.** The range is at most the API's accepted span; the page clamps to 90 days and shows `chequeCalendar.rangeClamped`. The API limit is not stated in the spec (see gaps).
- **Reminders are read-only.** No reminder can be dismissed or snoozed in v1.
- **Reminder thresholds are the API's.** Three days and the short-balance rule are computed by the server; the UI does not recompute them.
- **No month grid.** Phone, tablet and desktop share the same date-grouped list.

## API gaps
- **Calendar range limit is undocumented.** The OpenAPI spec says `to` defaults to `from + 30 days` but states no maximum. The UI clamp of 90 days is a guess; confirm the server limit.
- **Calendar has no direction filter.** Issued-only or received-only views need client filtering of the same response.
- **`delivered_unregistered_sayad` is kept as legacy/import safety.** The state machine sets `sayad_registered_at` when a cheque is registered, and `deliver` requires `registered`, so a cheque moved through the normal flow never matches. Owner decision (`#1446` Phase 2, Option 5A) keeps the check unchanged for legacy/imported rows rather than changing it to `sayad_confirmed_at == nil`.
- **No site name in the calendar response.** The response carries `site_id` only; the page label needs a site lookup (`structure.sites.read`).
- **Reminder counts are not separate.** The strip needs counts per kind; the endpoint returns full lists, so the strip downloads every cheque in each list. A count-only response would be lighter.

## Acceptance
- Given cheques due on three days in the range, when I open the calendar, then there are three day groups in date order, each with its issued and received rows and a running balance.
- Given a received cheque due on a day, when I view the balance, then the running balance does not include it.
- Given no reminders of any kind, when I open `/finance`, then no reminder strip is rendered and the tiles are unchanged.
- Given one issued cheque short of funds due in three days, when I open `/finance`, then one row appears with the shortfall and the other kinds are hidden.
- Given a user without `finance.guarantees.manage`, when reminders load, then no guarantee row appears and no text says it was omitted.

## Screens
- `/finance/cheques/calendar` at 390, 768, 1440 (layout: [m4-layouts/cheque-calendar-and-reminders](../../ui/m4-layouts/cheque-calendar-and-reminders.md))
- `/finance` reminder strip at 390, 768, 1440 (same layout file)
- Storybook: `none yet`

## Open questions
- Should the calendar default range be 30 days or the current Tehran month? Recommended default: 30 days, matching the API.
- Should `delivered_unregistered_sayad` instead flag cheques delivered but not confirmed (`sayad_confirmed_at` null)? Recommended default: keep the design wording for v1 and let the owner decide; the row stays hidden when zero.
- Should the reminder strip be shown to `accountant` and `site_manager` or only to owner and admin? Recommended default: every role with `finance.cheques.read`, scoped to their sites.
