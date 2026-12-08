# People module

`internal/modules/people` stores an organization's payroll and KPI records: employees, KPI
categories and monthly evaluations. People is a **separately subscribed module**: the
entitlement `people` (not part of `DEFAULT_MODULES`) and the permissions `people.manage` and
`people.payroll.read` (Owner, Admin and Developer system roles) are both required.

## Storage

One versioned JSON document per organization in `people.org_state` (migration `00035`), in
the shape the web already uses, so the payroll and KPI rules stay in `@falak/people`. Row-level
security forces `org_id = current_setting('app.org_id')` like every tenant table. The document
is replaced as a whole under **optimistic concurrency**: a write names the version it was
based on and is refused when someone else saved first. A relational model can replace the
document later without changing the route.

## Routes

| Route | Answer |
| --- | --- |
| `GET /api/v1/people/state` | `{version, state, updated_by, updated_at}`. Before the first save: `{version: 0, state: null}`. `Cache-Control: no-store`. Each employee in `state.employees` carries the read-only `party_id` and `engagement_id` of its link, or `null` when it has none (an employee saved before the link existed). See [Employees as parties](#employees-as-parties). |
| `PUT /api/v1/people/state` | Body `{version, state}`. `version` is the version last read (0 for none). A save drops `party_id` and `engagement_id` from each employee before it stores the document, so a client cannot write the links. The answer carries the links that hold after the save. `200` with the new version, `400` for an invalid document (`invalid_people_record`) or an amount that is not a whole Toman (`fractional_toman`, with `details.items`), `409 {error: "version_conflict", current_version}` for a stale write (nothing is changed). |

A disabled module answers `403 {error: "module_not_enabled", module: "people"}` before the
permission check (ADR-045 D8).

Both routes need `people.manage` and `people.payroll.read`. The document holds every employee's
base wage, allowances and deductions, so a caller with only `people.manage` gets `403` on the read
and on the save, and the refused save reaches no store. Neither permission implies the other.

## Validation

`Validate` checks only what the server relies on: at most 1 MiB, `schemaVersion` 1, the lists
`employees`, `categories` and `evaluations`, at most 2000 employees, and per employee a
unique id of at most 64 characters, a name, and an optional account `subject` of at most 128
characters. Pay amounts and scores belong to the web's domain model, with one rule the server
checks: each base wage, allowance, deduction and KPI category cap must be a whole Toman (see
Payslips).

## Employees as parties

Every employee is a party with one staff role and one full-time engagement in the party
directory (`parties`, ADR-081). `people.employee_parties` maps each employee id to its
`party_id` and `engagement_id`; the link is by stored id, never by name or phone.

The state answer (`GET` and the `PUT` answer) shows the link on each employee as read-only
`party_id` and `engagement_id` (the ids are the link's, `null` when the employee has no link). The
fields come from `people.employee_parties` in the same read transaction as the document. They are
not part of the stored document, and every other field of the document is returned as stored.

A party can be more than an employee: an owner, a member, a customer or a supplier can share it.
People changes such a party only as far as the employee owns it:

- **Engagement.** The staff engagement always follows the employee's position and active flag.
- **Name and active flag.** People writes the party's name and active flag only when the party
  has no active role other than staff and no account subject. Otherwise the directory name stays
  and the party's active flag is left as it is.
- **Account subject.** An employee with a subject sets or changes the party's subject, and is
  refused (`400 invalid_people_record`) when another party holds it. An employee without a
  subject never clears a subject already on the party: it may come from an invitation or a
  member link.
- **Deactivated or removed.** The staff engagement becomes inactive. The party becomes inactive
  only under the rule above. The account subject is never cleared, so the party keeps its member.
- **Removed from the document.** The employee's link is deleted. The party stays in the directory.
  A different employee id can then take the same subject: the same party is reused and linked to
  the new id.

A save creates a party for a new employee (inactive only when the employee is inactive and has no
subject), and writes the document and its parties in one transaction. Two employees in one
document cannot share an account subject.

- Pay, allowances, deductions and KPI stay in the document and never leave People.
- The engagement's collaboration type, site, dates and insurance are not in the People document.
  A new engagement is `full_time` with no site, and a save never writes those fields again.

Migration `00063` created the links for the employees that existed then; `00090` links the
employees saved after it (see `migrations.md`).

## Pay periods

A pay period is a Jalali (Solar Hijri) month, keyed `YYYY-MM`: `1405-09` is Azar 1405. The key
is the same string as before, but its meaning is Jalali, not Gregorian. Every route and function
that takes a period (payslips, generation, work logs, the work-log list, the evaluation period,
`CalculatePay`, `CalculateWorkPay`) reads it this way.

A work day belongs to the Jalali month of its date in Tehran time (UTC+03:30, no DST). The month
is derived from the work date and is not stored. The date range of a period is the Gregorian civil
dates of its first day (inclusive) to the first day of the next month (exclusive), from
`internal/platform/jalali`, the one conversion the ledger's fiscal periods also use.

Dev data: rows keyed under the old Gregorian meaning are dev data. No migration converts or deletes
them. Payslips are referenced by RESTRICT foreign keys and by ledger journal entries, so the dev
database is reset by its owner instead.

## Payslips

A payslip is one employee's pay for one period, kept in `people.payslips` with its amounts
as lines in `people.payslip_lines`. The pay is still computed from the People document: the
Go port of `calculatePay` (`payroll.go`) and the TypeScript one agree on the shared vectors in
`packages/people/test-vectors/payroll.json`, which both test suites read.

Money is stored in Rial minor units (currency `IRR`, ten Rials per Toman), as text in JSON,
the same convention as expenses. The document holds whole Toman; a whole-Toman amount converts
to minor units by multiplying by ten (12,345,678 Toman is `"123456780"`).

Whole Toman is a rule (manovaspace/falak#1105). An amount that is not a whole Toman is refused at
input: `PUT /api/v1/people/state` and `POST /api/v1/people/engagement-rates` answer `400
fractional_toman`, and `details.items` lists each amount. Generation never rounds an amount and
never drops one silently. If a fraction is still stored (old data), generation answers `422
fractional_toman`, lists each amount by person, field, or rate, and writes nothing. An amount out
of range is not drafted and is counted in `invalid`.

| Route | Permission | Answer |
| --- | --- | --- |
| `GET /api/v1/people/payslips?period=YYYY-MM` | `people.payroll.read` | The live payslips of the period, without lines. |
| `GET /api/v1/people/payslips/{id}` | `people.payroll.read` | One payslip with its lines. |
| `POST /api/v1/people/payslips/generate` `{period}` | `people.manage` | Creates or refreshes drafts; returns the counts. `422 fractional_toman` when an amount or a rate of the period is not a whole Toman; `details.items` lists each one and nothing is written. |
| `PATCH /api/v1/people/payslips/{id}` `{version, note}` | `people.manage` | Changes the note of a draft only (`409 payslip_not_draft` otherwise). |
| `POST /api/v1/people/payslips/{id}/approve` `{version}` | `people.manage` | Draft to approved. |
| `POST /api/v1/people/payslips/{id}/void` `{version, reason}` | `people.manage` | Draft or approved to void; a reason is required. Paid and void payslips refuse (`payslip_not_voidable`). |
| `POST /api/v1/people/payslips/{id}/pay` `{version, money_account_id, method}` | `people.manage` + `finance.payments.record` on the account's site | Approved to paid: records the net (less any advance settlement, which is not paid in cash) from the money account against the payslip's entry. |
| `POST /api/v1/people/payslips/{id}/payment/void` `{version, reason}` | `people.manage` + `finance.payments.void` on the account's site | Paid to approved: voids the payment through the finance void rules (refund event, reconciliation self-close) and clears the pay fields. The salary entry stays posted, so the payslip can be paid again or voided. Without a paid payslip: `payslip_not_paid`; a voided payment: `payment_already_voided`; a closed period: `period_closed`. A caller without `people.payroll.read` gets the payslip's id, period, status and version only. |

A caller without `people.payroll.read` is refused (403) on every payslip read, so it never
receives an amount or a person. No new permission key was added.

A caller without `people.payroll.read` gets no amount and no person from any payslip action: an edit or money action returns only the payslip's id, period, status and version, and a refused generation lists each amount by source, id and field without its value.

Generation (one transaction, the document row locked first):

- an active employee with a party link gets a draft; `party_id` and `engagement_id` come from
  `people.employee_parties`;
- a draft whose document values did not change is left alone, with no revision and no version bump;
- a changed draft is refreshed in place and recorded as `updated`;
- an approved, paid or void payslip is never overwritten (counted as `locked`); a void one does not
  block a new draft for the period;
- an inactive employee is not paid; an active employee without a link is counted as `unlinked`;
- a draft for an employee the run no longer drafts is kept and listed as `stale_drafts`; a manager
  voids it.

Revisions use the shared Recorder: `created`, `updated`, `approved`, `paid`, `payment_voided`, `voided` (the void and
the payment reversal carry their reason in `details`; the reversal also carries the voided payment's id). Hourly pay (#545) is in the work-logs section below; advances (#546) are in the section after it.

## Work logs (hourly and daily pay)

Hourly and daily engagements are paid from logged hours or shifts (manovaspace/falak#545,
money design section 10.3). Three tables hold it:

- `people.engagement_rates` is the rate history of an engagement: a row per date the rate takes
  effect, in Rial minor units, per hour for hourly and per shift for daily. A rate change is a new
  row, never an edit. A row is refused for an engagement that is neither hourly nor daily.
- `people.work_logs` records one day of one engagement: `minutes` (hourly, 1 to 1440) or `shifts`
  (daily, 1 to 10), with party, site and an optional note. One live log per engagement per day. Logs
  are never edited or deleted. A wrong log is voided: the row keeps `voided_at`, `voided_by_subject`
  and `void_reason` (all set together, reason 1 to 500 characters), and the void counts for no pay.
  A voided log does not hold its day, so the engagement can record that day again
  (manovaspace/falak#1176, migration 00109). The database refuses a log whose engagement has no rate
  in effect on that date or whose date is outside the engagement's dates. Its triggers allow one
  change to a row, the void of a live log: the three void columns go from null to set, and every
  other column stays as it was written. A second void, an un-void and a delete are refused.
- `parties.engagements` is read, not changed: it holds the type, the dates and the site.

| Route | Answer |
| --- | --- |
| `POST /api/v1/people/work-logs` | Records one log. `201` with the log, `400` for an invalid body or a log the database refuses, `403` when the caller lacks `people.work_logs.record` at the log's site, `409` for a second live log on the same day. |
| `GET /api/v1/people/work-logs?period=YYYY-MM` | The live logs of the month the caller may see, in date order. Voided logs are not listed. Hours and shifts only, no money. |
| `POST /api/v1/people/work-logs/{id}/void` `{reason}` | Voids one live log. Needs `people.work_logs.record` at the log's site; the void key is that record key, a default the owner did not name. `200` with the voided log. `400` `reason_required` for a blank reason or `invalid_reason` over 500 characters, `403` without the permission at the log's site, `404` `not_found` for an unknown log, `409` `conflict` when the log is already void. The void changes no rate and no other field. The void records the subject id in `voided_by`, as `recorded_by` does. |
| `GET /api/v1/people/engagement-rates?engagement_id=` | The rate in effect on the civil day in Tehran (`rate_in_effect`, or null) and the whole history in date order. Needs `people.payroll.read` alone; a caller without it gets `403` and no amount. An engagement with no rate, or one the organization does not have, gets an empty history. |
| `POST /api/v1/people/engagement-rates` | Sets a rate from a date. Needs `people.manage` and `people.payroll.read`. A rate must be a multiple of 10 Rial minor units; any other rate is refused with `400 fractional_toman`. |

`people.work_logs.record` is site-scoped: a site manager records and reads logs for the sites its
grant names. The route checks the permission at any site; the handler checks the log's site.

Pay for a period is a pure function, `CalculateWorkPay` (`work_log_pay.go`). Each log is priced at
the rate in effect on its date, `rate * minutes / 60` for hourly and `rate * shifts` for daily,
rounded half up to a whole Rial per log. Logs outside the period are skipped.

Payslip generation (`GeneratePayslips`) prices the period's logs with `CalculateWorkPay` and adds
one `work` line per engagement (code `hourly:<engagement id>` or `daily:<engagement id>`). The work
total adds to gross and net pay. A log that cannot be priced (no rate in effect, out of the
engagement dates) stops generation with `409 conflict`, so no party is paid short. A voided log is
excluded in the query itself (`ListWorkLogsForPeriod`), so both the list and the pay see live logs only.
A void after a payslip for that period is approved or paid leaves that payslip unchanged; the void does
not regenerate it.

## Staff advances

An advance is money the business gives a staff member before pay (money design sections 3 and 7).
It is posted through the finance ledger, never written by People:

- **Recording** (`POST /api/v1/people/advances`) posts a financing `out` entry (category
  `staff_advance`, nature `financing`) and the payment that hands the cash over, from a money
  account, allocated to it. The party's current account then owes the business the amount. The
  party must be linked to a People employee. The caller needs `people.manage`,
  `people.payroll.read`, `finance.entries.write` and `finance.payments.record` on the account's
  site, and the amount limit of the account applies (the same check a payment makes). An advance
  is never staff cost, because its nature is `financing`.
- **Settlement on a payslip** (`PUT /api/v1/people/payslips/{id}/advance-settlement`). A draft
  payslip carries the part of the party's advance it repays, in whole Toman, below its net pay and
  no more than the current account owes now. Zero removes it. Regenerating the draft keeps it,
  because the settlement is stored apart from the document lines, and the payslip's amounts and
  `behind` flag do not change.
- **Pay.** Paying the payslip pays the net less the settlement in cash. In the same transaction the
  settlement posts a financing `in` entry (the repayment) with a non-cash payment (no money account),
  and a non-cash payment against the salary entry for the same amount. The current account falls by
  the settled amount; the salary entry does not keep owing it. The open balance is read under a
  per-party lock, so two payslips cannot settle the same advance.
- **Payment reversal** (`POST /api/v1/people/payslips/{id}/payment/void`) also voids the repayment
  and the offset payments and the repayment entry. The settlement stays on the approved payslip, so a
  new pay settles it again.

Storage: `people.payslip_advance_settlements` (migration `00102`), one row per payslip with the
amount and, once paid, the ids of the repayment entry and its two payments. A settlement change is
recorded in the payslip revisions as `advance_set`.

Every payslip detail answer carries `advance_settlement_minor_units` (Rial minor units as text, `"0"`
when the payslip has no settlement). `GET /api/v1/people/payslips/{id}`, the settlement route and the
approve, pay, void, payment void and note routes all return it, so a reload shows the cash to pay.
The field is part of the amounts a caller without `people.payroll.read` never gets: those callers
receive only `id`, `period`, `status` and `version` from the action routes, and the read is refused.

Not built: advance limits, loans with schedules or interest, and voiding an advance from People (the
finance routes void it like any financing entry, and refuse while a repayment is allocated).

## Linking to accounts

An employee may carry `subject`, the Orbit account of the same person. Payroll facts and
access facts then join on one member directory. A worker who never signs in has no `subject`;
an account without a payroll record is not an employee (a contractor, a machine identity).

## Operating

Enable the module for an organization with the operator command (the check constraint on
`entitlements.org_modules` accepts `people`):

```bash
cd apps/api
go run ./cmd/entitlements enable --org <org-id> --module people
```

Disabling it hides the screens and refuses the routes; the stored records stay.

## Finding fractional Toman amounts

Use this read-only report to list the amounts that are not a whole Toman, so an operator can fix
them before generation runs again. The rule is in [Payslips](#payslips). The query reads the stored
People documents (`people.org_state`) and the engagement rates (`people.engagement_rates`). It
changes nothing.

Run it as a role with `BYPASSRLS` (or a superuser), because the tables have forced row-level
security. Without that role, set `app.org_id` to one organization first:

```sql
SET app.org_id = '<organization uuid>';
```

```sql
WITH employees AS (
  SELECT s.org_id, e.value AS employee
  FROM people.org_state s
  CROSS JOIN LATERAL jsonb_array_elements(s.state -> 'employees') AS e(value)
  WHERE jsonb_typeof(s.state -> 'employees') = 'array'
),
employee_amounts AS (
  SELECT org_id, employee ->> 'id' AS id, 'baseWageToman' AS field, employee -> 'baseWageToman' AS amount
  FROM employees
  UNION ALL
  SELECT org_id, employee ->> 'id', 'allowances.' || k.key, k.value
  FROM employees
  CROSS JOIN LATERAL jsonb_each(CASE WHEN jsonb_typeof(employee -> 'allowances') = 'object' THEN employee -> 'allowances' ELSE '{}'::jsonb END) AS k(key, value)
  UNION ALL
  SELECT org_id, employee ->> 'id', 'deductions.' || k.key, k.value
  FROM employees
  CROSS JOIN LATERAL jsonb_each(CASE WHEN jsonb_typeof(employee -> 'deductions') = 'object' THEN employee -> 'deductions' ELSE '{}'::jsonb END) AS k(key, value)
),
category_amounts AS (
  SELECT s.org_id, c.value ->> 'id' AS id, 'maxBonusToman' AS field, c.value -> 'maxBonusToman' AS amount
  FROM people.org_state s
  CROSS JOIN LATERAL jsonb_array_elements(s.state -> 'categories') AS c(value)
  WHERE jsonb_typeof(s.state -> 'categories') = 'array'
)
SELECT org_id, 'people_state' AS source, id, field, amount #>> '{}' AS amount
FROM (SELECT * FROM employee_amounts UNION ALL SELECT * FROM category_amounts) a
WHERE jsonb_typeof(amount) = 'number' AND (amount #>> '{}')::numeric % 1 <> 0
UNION ALL
SELECT org_id, 'engagement_rate', engagement_id::text || ' ' || effective_from::text, 'rate_minor_units', rate_minor_units::text
FROM people.engagement_rates
WHERE rate_minor_units % 10 <> 0
ORDER BY org_id, source, id, field;
```

Each row is one amount that is not a whole Toman. For a People amount, `amount` is in Toman. For an
engagement rate, `id` is the engagement id and the effective date, and `amount` is in Rial minor
units. The fix for a People amount is a `PUT /api/v1/people/state` with a whole Toman value. The database
refuses updates and deletes of a rate row, so a fractional rate cannot be corrected in place. Decide
the correction with the owner before generation runs for a period that uses that rate.


**Rollout for an existing organization.** People used to be available to every organization and
lived in each manager's browser. After this change it is a subscription, so enable it for the
organizations that use it (Fryto, tenant #1) when the change is deployed, or the People entry disappears.
There is no import from the browser: the one-time import of records saved in a browser by an older build
was removed with no migration shim, so those records are not read.
