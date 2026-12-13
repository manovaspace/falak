# Expenses module

`internal/modules/expenses` owns the finance schema `expenses`: categories and
natures, entries and transfers, payments and allocations, money accounts and
providers, cheques and guarantees, reconciliations, drafts, valuation,
attachments, purchase hooks, and CSV export. Every query qualifies
`expenses.<table>` rather than relying on `search_path`. It depends on the
platform database pool, object-store port, and identity middleware through route
composition. It never queries or updates inventory tables and never reads
identity tables: uploader and recorder display names come through the expenses
`Identity` port, whose in-process strategy is `identity.NewClient` and whose HTTP
strategy is `identity.HTTPClient`. It can run as `cmd/expenses` beside `cmd/all`
without code changes; with `IDENTITY_MODE=http` it reads roles and display names
from `cmd/identity`.

## Tenancy

Every category, expense, payment, and export query filters on `org_id`. The
Postgres store resolves the organization from the request context with
`tenancy.MustOrg(ctx)` at the store boundary; handlers never pass it, and no
query relies on row-level security alone. Inserts write the resolved
organization, including the initial payment and the development seed, which
uses the configured default organization. An id owned by another organization
reads as missing, so cross-organization get, update, payment, and void calls
return not found instead of touching that row. Since `00028` the payment
`idempotency_key` is unique per organization, so two organizations can use the
same caller key without replaying each other's payment. `00029` adds the
`app.org_id` row-level policy as defense in depth.

## Categories, natures, toggles and extras (ADR-079, ADR-053)

Each organization owns its categories in `expenses.expense_categories` (migration
`00062_finance_categories_natures.sql`):

- **Ten closed natures:** `sales`, `cost_of_sales`, `staff`, `operating`,
  `other_income`, `tax`, `assets`, `owner`, `financing`, and `held_for_others`.
  Opposite entry direction represents a refund or correction of that nature.
- **Tree up to 3 levels:** `parent_id` and `depth` (`1..3`). Children inherit
  their parent's `nature` by default and may override it at creation. Once any
  expense (draft or posted) references a category, changing `nature` fails with
  `409 expense_category_nature_locked` (extensible via `CategoryUsageChecker`).
- **Six core-field toggles:** `counterparty`, `person`, `site`, `item_lines`,
  `attachment`, and `period`, each `required | optional | hidden`. Categories
  store, validate, and enforce all six toggles (`400
  expense_core_field_required` / `400 expense_core_field_hidden`): `person` is
  backed by `person_party_id` and `period` by `period_from` / `period_to`
  (`00065_finance_entries.sql`), following the edit rules that keep older
  entries editable unless hidden fields are explicitly supplied.
- **Standard category mapping:** optional `standard_category_code` references the
  global read-only `expenses.standard_categories` catalog.
- **Restaurant template:** `provisioning` seeds the 3-level restaurant template
  across all 10 natures for newly provisioned organizations. Existing
  organizations keep their categories mapped by slug (`ingredients`, `produce`,
  `packaging` → `cost_of_sales`; `equipment` → `assets`; `utilities`, `other`,
  and unknown slugs → `operating`) with `optional` toggles.
- **Audit:** `POST /api/v1/expense-categories` and
  `PATCH /api/v1/expense-categories/:id` append `category.created` /
  `category.updated` rows with `before`/`after` JSON snapshots to the
  append-only `expenses.expense_audit` table (no restore).
- **Custom fields cap:** `expenses.org_field_configs` allows at most 10 custom
  `extras` fields per organization (`fieldconfig.MaxCustomFieldsPerOrg`).

## Money and purchase time

- Currency is Rial (`IRR`); user entry is in Toman.
- The API stores the exact entered decimal and exact normalized Rial amount in
  minor units (`amount_minor_units`). For now, one Toman equals ten Rials.
- Currency and denomination are normalized tables; future rates are
  effective-dated. No currency conversion runs in the current release.
- `purchase_at` defaults to server time and accepts an ISO instant. Persist UTC;
  the shared UI picker displays/edits in `Asia/Tehran`.

## Payments

`expense_payments` is an append-only ledger. Each row records one movement of
money against an expense: the entered Toman amount, its exact Rial minor units,
`paid_at`, `method` (`cash`, `card`, `transfer`, `cheque`, or `other`), optional
`reference` and `note`, the recording subject, and an optional
`idempotency_key`. No paid total is stored on `expenses`; list, detail, and CSV
reads derive `paid`, `remaining`, `status`, and `is_overdue` from the sum of
non-voided ledger rows, so the three outputs cannot disagree.

The payable is the expense total minus the received shortfall: for a bill line
with known receives and a received quantity below the billed one, the shortfall
times the bill unit price (#674, money design section 15.1). The stored
`payable_reduction_minor_units` holds that amount. The reconcile refreshes it after
each receive, link or bill change, and the bill total never changes.

Status is `unpaid` at zero paid and a payable above zero, `paid` when the paid total
reaches the payable, and `partial` in between. `is_overdue` is true only while money
remains outstanding and `due_on` is before the current Tehran calendar day, so an
expense due today is not overdue yet.

`POST /api/v1/expenses/:id/payments` records a payment. The write locks the
expense row, sums the non-voided ledger, and inserts only when the new amount
still fits under the total. An overpayment returns `409` with the remaining
amount, and an expense edit that would drop the total below the money already
paid returns `409` as well. Both checks run under the expense lock, so two
concurrent payments cannot overpay the same expense. `entered_amount` and
`amount_minor_units` must agree at ten Rials per Toman; a table check enforces
the same rule.

The optional `idempotency_key` (at most 64 characters, unique per
organization) makes retries safe: a repeated request returns the payment that
already succeeded, even when
the expense is now fully paid. A key already used by a different expense is
`409`, never a cross-expense replay.

`POST /api/v1/expenses/:id/payments/:paymentId/void` marks the ledger row voided
in place, once, instead of rewriting or deleting it: it sets `voided_at`,
`voided_by_subject`, and a `void_reason` of 3–200 characters. Voiding only lowers
the paid total, and a second void of the same row is `409`. The
`expenses.expense_payments_append_only` trigger (tightened in migration `00061`)
rejects deletes and every non-void mutation (including `org_id`, `request_hash`,
and `site_id`), so the ledger stays auditable.

`POST /api/v1/expenses/:id/void` voids a posted expense itself with a reason of
3–200 characters (`finance.entries.write` + site scope). If any non-voided
payments remain on the expense (`voided_at IS NULL`), voiding is refused with
`409 expense_has_active_payments` so active payments must be voided first.
Otherwise voiding transitions `record_status` to `'void'`, sets `voided_at`,
`voided_by_subject`, and `void_reason`, and appends a terminal `voided`
revision. Subsequent edits, restores, payments, payment voids, and re-voids
against a voided expense fail with `409 expense_voided`.

### Payment allocations and entry visibility

Every finance payment response (`GET /api/v1/payments`, `GET /api/v1/payments/:id`,
`POST /api/v1/payments`, `POST /api/v1/payments/:id/allocations`,
`POST /api/v1/payments/:id/void`) returns each allocation with a `restricted`
boolean. The caller can read the allocated entry when they hold
`finance.entries.read` on the entry's site, or `finance.entries.read.own` on that
site and uploaded the entry. When the caller cannot read it, `restricted` is
`true` and the response omits `entry_type`, `entry_title`, `category_id`,
`category_name_fa`, `category_name_en` and `entry_total_minor_units`. The row keeps
`id`, `entry_id`, `amount_minor_units` and `created_at`, so the payment's
allocated and unallocated totals still add up. Implemented in
`restrictFinancePaymentAllocations` (`allowed_actions.go`). The party ledger
(`GET /api/v1/current-accounts/:partyId`) applies the same rule to every row that
names an entry: payment allocations (Term B), and personal-account rows (Term A)
that name an entry, such as a transfer, opening, adjustment or single-allocation
payment. Row visibility follows the account site, but the title follows the
entry's own site and uploader. An unreadable entry gives `restricted: true` and a
null `title`, and the row keeps its `entry_id`, amount and running balance. A
personal-account payment that allocates to several entries names no entry, so its
title (the payment note or reference) is not restricted. The spread
preview (`POST /api/v1/payments/spread`) lists only entries the caller can read,
and the legacy expense payment routes return only the allocation row of that
expense.

CSV export keeps its original 13 columns and appends `due_on`, `paid_toman`,
`remaining_toman`, and `status`, in that order, so existing spreadsheet imports
keep working.

## Version history

Every change to a posted expense appends one revision to
`expenses.expense_revisions` (migrations `00048_receipt_revisions.sql` and
`00061_revisions_immutability_and_void.sql`) through the shared
`internal/platform/revisions.Recorder`. In the caller's transaction, `Recorder`
acquires a row lock (`FOR UPDATE`), verifies `expected_version`, diffs snapshots
with `revisions.Diff`, inserts the revision row, and bumps `version` on
`expenses.expenses` so `version` always equals the latest revision. The shared
pattern (storage, grants, restore rules, and how another module adds history) is
documented in the Manova Handbook under "Version history" for Falak, at
`handbook/docs/clients/manova/products/falak/version-history.md`.

| Action | Written by | `details` |
| --- | --- | --- |
| `created` | `POST /api/v1/expenses` or `POST /api/v1/expenses/drafts/:id/post` | none |
| `updated` | `PUT /api/v1/expenses/:id` when at least one field changed | none |
| `payment_recorded` | `POST /api/v1/expenses/:id/payments` | `payment_id`, `entered_amount`, `amount_minor_units`, `method` |
| `payment_voided` | `POST /api/v1/expenses/:id/payments/:paymentId/void` | `payment_id`, `amount_minor_units`, `reason` |
| `restored` | `POST /api/v1/expenses/:id/revisions/:revision/restore` | none; `restored_from` names the revision copied |
| `voided` | `POST /api/v1/expenses/:id/void` | `reason`, `voided_at` |

Each revision stores a `snapshot`, the expense's editable fields after the
action. Every key is always present: `title`, `category_id`, `amount`,
`quantity`, `quantity_unit`, `notes`, `purchase_at`, `due_on`,
`account_id`, `provider_id`, `extras`, and `lines`. The expense file,
the uploader, attachments, links, and payments are not part of the snapshot, so
an edit or restore never touches payments, attachments, or cross-module links.
`changes` lists the snapshot fields that differ, as `{field, before, after}`,
sorted by field (from `revisions.Diff`).

`PUT /api/v1/expenses/:id` accepts an optional `expected_version`, and both
restore and void accept `expected_version` in the body. A mismatch returns
`409 expense_version_conflict` without inserting a revision or bumping
`version`. Payment and void actions bump `version` too. An edit or restore that
changes nothing appends no revision. Posted edits and restores also enforce:

- Period status via the `PeriodChecker` port seam (`403 period_closed` when a
  wired ledger period closes the expense date).
- Paid floor (`409 expense_total_below_paid` when `amount_minor_units` is
  reduced below recorded non-void payments).
- Same-transaction journal re-posting via the `LedgerReposter` port seam
  (`RepostExpenseTx`), wired in `apps/api/internal/app/run.go` via
  `WithLedgerReposter(expenses.NewLedgerJournalReposter())`.

Expenses created before `00048` have no revision rows. Listing their history
returns one synthesized `created` revision, with the uploader as actor and the
expense's `created_at` as time. The first write stores that baseline as
revision 1, with the state before the write, and then stores its own revision,
both in one transaction.

Routes:

| Route | Permission | Behaviour |
| --- | --- | --- |
| `GET /api/v1/expenses/:id/revisions` | `finance.history.read` | Newest first, with `page` and `page_size`. Items have no `snapshot`; they include `details` and `actor {subject, name}` with sensitive-field masking when caller lacks unmask permissions. |
| `GET /api/v1/expenses/:id/revisions/:revision` | `finance.history.read` | One revision with its `snapshot` (masked when caller lacks unmask permissions). Unknown revision returns `404 expense_revision_not_found`. |
| `POST /api/v1/expenses/:id/revisions/:revision/restore` | `finance.history.restore` | Body `{expected_version}`. Applies the snapshot through the same validation as an edit (`applyExpenseUpdate`) and appends a `restored` revision; rejects `void` expenses (`409 expense_voided`). |
| `POST /api/v1/expenses/:id/void` | `finance.entries.write` | Body `{reason, expected_version?}`. Marks the expense `void`, records `voided_at` / `voided_by_subject` / `void_reason`, and appends the terminal `voided` revision. |

On revision read endpoints (`GET /api/v1/expenses/:id/revisions` and
`GET /api/v1/expenses/:id/revisions/:revision`), callers missing unmask
permissions (`people.payroll.read`, `parties.sensitive.read`)
receive masked sensitive fields (`[masked]` / last-4 via `revisions.MaskMap` and
`revisions.MaskChanges`). Plain expense record reads (`GET /api/v1/expenses`,
`GET /api/v1/expenses/:id`, `PUT`, `void`, `restore`) stay unmasked until
parties (M2) and payroll add those permissions so edits never write a masked
value back; canonical storage and restore operations remain unmasked.

System roles `owner`, `admin`, and `developer` hold both history permissions.
`supervisor` and `staff` hold neither by default.

The history table is append-only at both the privilege and trigger layers. The
runtime role has `SELECT, INSERT` on `expenses.expense_revisions` and no other
right, `FORCE ROW LEVEL SECURITY` is enabled, and the
`expenses.expense_revisions_append_only` trigger blocks any `UPDATE` or `DELETE`
even for privileged roles. The foreign key to `expenses.expenses` has no
`ON DELETE` clause, so deleting an expense that has history is refused. No code
path deletes a posted expense; the store notes that a posted expense is never
deleted.

## File lifecycle

The API accepts PDF, JPEG, and PNG files. It checks each content signature and
enforces `RECEIPT_MAX_BYTES` (default 10 MiB). Fiber's body limit includes
multipart overhead. Files are optional.

Every finance upload path normalizes new images through `receiptimage` before
storage. This includes initial entry files, legacy expense files, drafts, and
entry and cheque attachments. The optional client checksum applies to the
incoming bytes. Stored metadata describes the normalized bytes: filename, media
type, byte count, and SHA-256. PDF bytes remain unchanged. Existing objects
remain unchanged. The original filename, media type, and checksum identify the
request separately from normalized metadata. Legacy creation retries hash the
original file, so a normalizer change does not change request identity.

Managed attachment routes accept optional UUID `operation_id` and `attachment_id`
fields. They scope operation identity to the owner and authenticated subject.
Identical retries reuse the original object and stored metadata, including at the
storage limit. Stored retries bypass normalization after incoming checksum and
byte-limit checks. Changed files or attachment metadata under one operation return
`409`. A reserved replay cannot upload different normalized bytes under the
original metadata. It returns `409` and preserves the reservation for recovery.
Concurrent attempts receive `503` while the first upload runs. Requests
without stable IDs retain the existing independent-upload behavior.

Legacy expense creation uses its creation key for stable upload identity. Stable
operations preserve an unattached uploaded object for retry until the recovery
worker fences the operation. Request cleanup never abandons another request's
object. A retained replay returns the existing attachment and adds no charge.

Production uses the `ObjectLifecycle` port for capacity reservations, immutable
uploads, retention, and durable deletion. The registry assigns an opaque key
before upload. Attachment insertion checks registry metadata through the same
database transaction and uses the registry resource UUID as the attachment ID.
The transaction retains the object with the attachment. Posting an existing
draft adds no storage charge. Failed requests schedule cleanup through the
registry. Uncertain uploads remain charged until recovery confirms deletion.
Provider upload failures and unavailable storage initialization return
`503 service_unavailable`.

Clients never choose object keys. Downloads use authenticated API routes and
never expose provider URLs. Coordinate object retention and recovery with
PostgreSQL backups.

`ExpenseCreationApplication.Create(ctx, input)` owns private key generation,
storage availability, title/notes limits and filename normalization, upload,
metadata insertion, and cleanup. Its input contains plain purchase fields and
file bytes, without HTTP, database, or storage adapter types. The HTTP handler
parses multipart data, checks file size/content signature and purchase fields,
and maps workflow failures and the created expense into the existing responses.
Storage availability is checked before title/notes limits, preserving the
existing validation order.

Upload and metadata insertion use `c.Context()`, which preserves organization,
trace, and correlation values. Cleanup uses `context.WithoutCancel` and a
five-second timeout. It preserves context values after request cancellation.
A successful metadata insert retains the object even if the response fails.
Metadata-only updates do not replace or remove files. Stores without the
lifecycle port retain the legacy object-store behavior for isolated tests.

Expense listing uses the [shared pagination contract](../../internal/platform/pagination/pagination.go)
described in [OpenAPI](../../openapi/openapi.yaml). Filters are `q`
(title, notes, filename), `category_id`, `account_id`, `provider_id`, `from`, and `to`.
`account_id` and `provider_id` are UUIDs that name the expense's account or
provider; a value that is not a UUID is `400 invalid_filter`. They combine with
the other filters (AND) in the list, the count, and the CSV export. RFC3339 `from` bounds
are inclusive and RFC3339 `to` bounds are exclusive. A date-only `from` starts
at midnight in `Asia/Tehran`; a date-only `to` includes that date by ending at
the next Tehran midnight, exclusively. List rows sort by purchase time,
creation time, then ID, all descending. Count and list queries use the same
filters. CSV export accepts the same filters, ignores `page` and `page_size`,
and streams every matching row in deterministic purchase-time and ID order.

## Accounts and providers

An expense names at most one **account** (حساب: the bank account that paid it,
the same fields as before the rename: holder name, holder subject, bank name,
and account reference) and at most one **provider** (تامین‌کننده: name,
description, phone). Both are organization reference lists in `expenses.accounts`
and `expenses.providers` (migration `00051_accounts_providers.sql`, which renamed
`bank_accounts` and `receivers` and the expense columns `payer_account_id` and
`receiver_id`). Every foreign key, index, and policy follows the rename; the
constraint and index names were renamed to match.

| Route | Permission | Behaviour |
| --- | --- | --- |
| `GET /api/v1/accounts` | `expenses.read` | Unpaged array ordered by holder name; `q` and `include_inactive`. |
| `POST /api/v1/accounts` | `expenses.write` | Creates an active account. |
| `GET /api/v1/accounts/:id` | `expenses.read` | One account with its `summary`. Inactive accounts are returned. `400 invalid_id` for a non-UUID, `404 account_not_found` when missing or in another organization. |
| `PATCH /api/v1/accounts/:id` | `expenses.write` | Changes only the fields sent. |
| `GET /api/v1/providers`, `POST /api/v1/providers`, `PATCH /api/v1/providers/:id` | as above | Same contract for providers. |
| `GET /api/v1/providers/:id` | `expenses.read` | One provider with its `summary`; `404 provider_not_found` when missing. |

**Provider names are unique among active providers.** A create, or a PATCH that
renames a provider or reactivates it, is refused with `409 provider_name_taken`
when another active provider of the same organization has the same name. The
comparison uses `search_norm`, so spacing, ZWNJ and Arabic or Persian yeh and
kaf spellings count as the same name. Inactive providers do not hold a name, and
an edit that keeps an active provider's name (for example a description change)
is never refused, even when an older duplicate row exists. The check runs in the
write transaction under a per-name advisory lock (`LockProviderName`). There is
no unique index: the existing demo database may hold duplicate rows, and an index
would fail to build until they are cleaned up.

`summary` covers every expense of the organization that names the account or
provider, in every status:

| Field | Meaning |
| --- | --- |
| `expense_count` | Number of expenses. |
| `total_entered_amount`, `total_minor_units` | Sum of the expense totals, in the same text form as an expense's `entered_amount` and `amount_minor_units`. |
| `paid_entered_amount`, `paid_minor_units` | Sum of the non-voided payments of those expenses. |
| `remaining_entered_amount`, `remaining_minor_units` | Sum of each expense's remaining amount, where an expense's remaining is its payable (total minus the received shortfall, #674) minus its paid amount, never below zero. |
| `unpaid_count` | Expenses whose remaining amount is above zero. |

The summary is one aggregate query per endpoint (`AccountExpenseSummary`,
`ProviderExpenseSummary` in `queries/expenses.sql`). Its per-expense clamp
(`GREATEST(total - paid, 0)`) is the same rule as `deriveExpenseForDay`, written
in SQL because the sum must be taken across expenses in one query.

Deprecated aliases: `GET|POST /api/v1/bank-accounts`, `PATCH /api/v1/bank-accounts/:id`,
`GET|POST /api/v1/receivers`, and `PATCH /api/v1/receivers/:id` are still
registered to the same handlers for one release. They appear in the OpenAPI
document with `deprecated: true` and `Deprecated` operation IDs. Remove them after the web release that uses `/accounts` and `/providers`.

Route prefixes: the expenses handler registers `/api/v1/entries`,
`/api/v1/transfers`, `/api/v1/accounts`, `/api/v1/money-accounts`, and
`/api/v1/providers` beside `/api/v1/expenses` and `/api/v1/expense-categories`,
and still serves the deprecated `/api/v1/bank-accounts` and `/api/v1/receivers`
prefixes (see `expensesRoutePrefixes` in `internal/httpapi/routes.go`). Any
reverse proxy or split-process routing outside this repository must send all of
those prefixes to the same process as `/api/v1/expenses`.

Error codes: `account_not_found`, `account_fields_required`,
`account_invalid_holder_subject`, `account_invalid_account_ref`,
`account_unavailable`, `money_account_not_found`, `money_account_invalid_kind`,
`money_account_invalid_currency`, `money_account_kind_locked`,
`money_account_currency_locked`, `money_account_site_required`,
`money_account_holder_party_required`, `money_account_tip_box_invalid`,
`money_account_tip_box_exists`, `money_account_invalid_field`,
`provider_not_found`, `provider_fields_required`,
`provider_invalid_description`, `provider_invalid_phone`,
`provider_unavailable`, `expense_invalid_account_id`,
`expense_invalid_provider_id`, and `payment_account_required` replace the
`bank_account_*`, `receiver_*`, `expense_invalid_payer_account_id`,
`expense_invalid_receiver_id`, and `payment_payer_account_required` codes.

## Money accounts and derived balances (ADR-079, ADR-083)

Migration `00064_money_accounts.sql` evolves `expenses.accounts` in place into
typed money accounts while preserving all existing UUIDs as `kind = 'bank_card'`
linked to their deduplicated holder parties (`holder_party_id`):

- **Closed kinds:** `cash_box` (with `is_tip_box` for the site's «صندوق انعام»
  tip box), `petty_cash`, `bank_account`, `bank_card`, `pos_terminal`,
  `marketplace`, and `personal`.
- **Database invariants:** `cash_box`, `is_tip_box = true`, and `pos_terminal`
  require `site_id`; `is_tip_box = true` requires `kind = 'cash_box'` and is
  unique per `(org_id, site_id)` while active; `petty_cash` and `personal`
  require `holder_party_id`; `currency` is a 3-letter uppercase code (default
  `IRR`).
- **Routes & permissions:** `GET/POST /api/v1/money-accounts` and
  `GET/PATCH /api/v1/money-accounts/:id` enforce `finance.accounts.read` and
  `finance.accounts.manage` with ADR-089 site scoping (accounts with `site_id IS
  NULL` are org-level and visible/manageable only to org-scoped grants).
  `card_number` and `iban` are masked to their last four characters unless the
  caller holds `parties.sensitive.read`. Legacy `/api/v1/accounts` and
  `/api/v1/bank-accounts` remain compatible for one release and serve org-level
  bank accounts only (`kind IN ('bank_card', 'bank_account') AND site_id IS
  NULL`; `POST /api/v1/accounts` resolves and sets `holder_party_id` via
  `EnsureAccountHolderPartyTx` in the same transaction).
- **Account use rule:** any request that sets or changes a money account (entries and transfers, immediate payments, drafts create/update/post, legacy expense create/update, revision restore, payments, cheques, cheque books) needs the path's write permission on the account's `site_id`. An organization-wide account (`site_id IS NULL`) needs that permission at organization level, so a site-scoped writer cannot use it. Edits that leave the stored account unchanged are not refused for the account. Posting a draft always applies the rule to its account. Legacy `account_id` on entries, drafts and expenses accepts any active `bank_card` or `bank_account`, site-bound or not, under this rule. Implemented in `site_scope.go` (`requireAccountSiteAccess`, `requireAccountIDSiteAccess`, `requireAccountChange`).
  `POST /guarantees` is not covered: it checks the effective guarantee site and may link an organization-wide account to a site guarantee. That is a record link only and moves no money.
- **Immutability & audit:** `kind` and `currency` cannot change once the account
  is referenced by `expenses.expenses` or by the `AccountUsageChecker` port seam
  (`#493` entries / `#494` payments), returning `409 money_account_kind_locked`
  or `409 money_account_currency_locked`. Account creates and updates append
  before/after JSON snapshots (`account.created`, `account.updated`,
  `target_type = 'money_account'`) to `expenses.expense_audit`.
- **Derived balance rule & movement port:** Balances are never stored on
  `expenses.accounts`. `DeriveBalance(opening, movements)` computes
  `opening + in + incoming_transfer + adjustment - out - outgoing_transfer -
  active_payments`, excluding drafts, voids, and uncleared cheques.
  `ListAccountMovements` / `ListAccountsMovements` combine posted `transfer`,
  `opening`, and `adjustment` entries with non-voided `expenses.payments`
  (`out` -> `active_payment`, `in` -> `in`, excluding NULL-account payments).
  `GET /api/v1/money-accounts` (1 batched query, supporting `?not_reconciled_days=N` evaluated against `Asia/Tehran` calendar days, `?is_tip_box=true|false`, and `?sort=oldest_reconciled`) and
  `GET /api/v1/money-accounts/:id` expose `balance_minor_units`. `CountMoneyAccounts` / `CountStaleMoneyAccounts` share the same filter with the 7-day threshold (`DefaultStaleReconciledDays`). Balances and reconciliation figures are not masked for readers without `people.payroll.read`, so such a reader can infer a payroll payment by comparing balances over time; this is accepted by default (#642, option A; see `docs/product/permissions-visibility.md`).

## Money account reconciliation (`00075_reconciliations.sql`, `#531`, `#568`)

Migration `00075_reconciliations.sql` adds nullable `adjustment_direction` (`'in' | 'out'`, defaulting NULL to `'in'` for backward compatibility) on `expenses.expenses` and creates the insert-only `expenses.reconciliations` table (with forced `tenant_isolation` RLS, `reconciliations_append_only` trigger rejecting `UPDATE`/`DELETE`, and `SELECT, INSERT` grants for `falak.app_role`).

- **Routes & permissions:**
  - `POST /api/v1/money-accounts/:id/reconciliations` and `/api/v1/finance/money-accounts/:id/reconciliations`: requires `finance.accounts.reconcile` (site-scoped to `account.site_id`, or org-wide when `site_id IS NULL`). Refuses `is_tip_box = true` accounts with `409 money_account_tip_box_reconcile_forbidden` (`allowed_actions` omits `"reconcile"` on tip-box accounts). Always stamps server `time.Now().UTC()` as `reconciled_at` (ignoring any client-supplied override).
  - `GET /api/v1/money-accounts/:id/reconciliations` and `/api/v1/finance/money-accounts/:id/reconciliations`: requires `finance.accounts.read` (same site scope), returning paginated history ordered newest first, including `discrepancy_status` and `discrepancy_resolution_kind` via `DiscrepancyStatusReader` without exposing discrepancy notes, actors, or refs.
- **Reconciliation workflow:** Inside one transaction, `ReconcileMoneyAccount` locks the money account row (`FOR UPDATE`), verifies `!is_tip_box`, derives `system_balance_minor` from posted non-voided movements up to server `reconciled_at`, and computes `difference_minor = counted_balance_minor - system_balance_minor`.
  - When `difference_minor == 0`, it records a clean reconciliation row and updates `last_reconciled_at` / `last_reconciled_diff_minor` on `expenses.accounts` without creating an entry or discrepancy.
  - When `difference_minor != 0`, a non-empty `reason` is required (`400 reason_required`); it posts a system `adjustment` entry (`adjustment_direction` `'in'` for positive diff, `'out'` for negative diff; `source_module='finance'`, `source_type='reconciliation'`, `source_id=reconciliation.id`), snapshots valuations, opens a `reconciliation_difference` discrepancy through the `DiscrepancyWriter` port (ADR-052, ADR-084), and updates `last_reconciled_at` / `last_reconciled_diff_minor`.
- **Self-closing discrepancy:** When later posted movements (entries with immediate/initial payments, standalone payments, transfers, or voids) dated at or before a prior reconciliation's `reconciled_at` bring the pre-reconciliation derived balance (excluding that reconciliation's adjustment entry) equal to `counted_balance_minor`, the open `reconciliation_difference` discrepancy closes automatically via `DiscrepancyWriter.CloseBySourceTx` with the explaining entry/payment as its resulting ref, while leaving the historical adjustment entry immutable per ADR-083/ADR-084.

## Unified entries, transfers, allocations, and `.own` permissions (`00065_finance_entries.sql`)

Migration `00065_finance_entries.sql` evolves `expenses.expenses` and
`expenses.expense_lines` in place into the unified M1 money-entry model while
keeping the existing table and constraint names, preserving every existing
UUID as `type = 'out'`, and backfilling `counterparty_party_id = provider_id`
when a matching party exists:

- **Types & instants:** User entry types are `in`, `out`, and `transfer`;
  schema-only system types (`opening`, `adjustment`, `reversal`) are reserved for
  system processes. `/api/v1/entries` creates only `in`/`out` (`transfer` -> `400
  entry_use_transfers`; system/invalid types -> `400 entry_type_not_allowed`).
  Opposite-direction entries (`sales`+`out`, `cost_of_sales`+`in`) represent
  refunds or corrections. `/entries` and `/transfers` accept `occurred_at` strictly
  as RFC 3339 instants with offset (stored in UTC `timestamptz`; date-only values
  return `400 invalid_date`). On `Entry` responses, `status` is `record_status`
  (`draft`/`posted`/`void`) and payment progress is exposed as `payment_status`.
- **Transfers (`/api/v1/transfers`):** Records `type = 'transfer'` between two
  distinct active organization money accounts with `nil` category, counterparty,
  person, site, lines, and allocations (`400 entry_transfer_invalid`). Requires
  `finance.transfers.record` on both accounts' sites (or org scope when an
  account has `site_id = NULL`). Editing or voiding a transfer via `/entries/:id`
  also requires `finance.transfers.record` on both accounts.
- **Lines, allocations & org overhead:** Lines support optional `category_id`
  (locking that category's nature via `isCategoryInUseTx`), `site_id`, and
  per-line `allocations` (`expenses.entry_allocations`). Allocation sets (at entry
  or line level) must sum to `10000` basis points, use distinct existing sites,
  and pass write permission on every allocated site (`400 entry_allocation_invalid`).
  Entries with entry-level allocations must keep `site_id = NULL` and are
  visible only to org-scoped grants. Updating an entry requires
  `expected_version` (`400 invalid_body` if missing, `409 expense_version_conflict`
  if stale), refuses changing `type` after posting (`400 entry_type_immutable`),
  replaces allocation sets whole, and records full diffs in `expense_revisions`.
- **Legacy `/api/v1/expenses` isolation:** `/api/v1/expenses*`, its drafts,
  exports, and account/provider summaries read and mutate `type = 'out'` rows
  only (non-`out` entries return `404`), and legacy writes setting `provider_id`
  also populate `counterparty_party_id`. Party display names are batch-resolved
  through `PartyReader.PartyNames` without joining `parties.*`.
- **Permissions & cross-module `Describer`:** `finance.entries.read` implies
  `finance.entries.read.own`; `finance.entries.write` implies `read` and
  `finance.entries.write.own`; `finance.entries.void` is separate and required on
  all void endpoints. Cashiers receive `read.own` + `write.own` (no `void`, no
  `transfers.record`) and receive `404` when targeting another user's entry or
  draft in their permitted site. `PostgresStore` implements `refs.Describer`
  (registered as `"finance"` for `entry`, `expense`, and `document`), failing
  closed without authorization, enforcing site scope + `.own`, and masking
  payroll entries unless the caller holds `people.payroll.read`.

Error codes added in `00065`: `entry_use_transfers`, `entry_type_not_allowed`,
`entry_transfer_invalid`, `entry_allocation_invalid`, and `entry_type_immutable`.

## First-class payments & multi-bill allocations (`00066_finance_payments.sql`)

Migration `00066_finance_payments.sql` introduces `expenses.payments`
(direction `in`/`out`, closed 9-value `method` enum, `money_account_id`,
`counterparty_party_id`, `payment_detail_id`, `site_id`, void-once + append-only
triggers) and `expenses.payment_allocations` (strictly append-only join to
`expenses.expenses` with `UNIQUE (payment_id, entry_id)`). It backfills all
existing `expenses.expense_payments` rows into `expenses.payments` and
full-amount allocations, keeping `expense_payments` frozen and unread.

- **Routes:**
  - `POST /api/v1/payments`: records an `in`/`out` payment against an active
    money account (inheriting its `site_id`, verifying `payment_detail_id` via
    `PartyReader.PartyPaymentDetailBelongsToParty`, checking closed fiscal periods
    on `paid_at`, and validating allocations under `FOR UPDATE` entry locks).
    Unallocated remainders stay as counterparty prepayment credit; payments without
    a counterparty must be fully allocated.
  - `POST /api/v1/payments/spread`: previews oldest-`due_on`-first allocations
    (nil `due_on` falls back to Tehran `occurred_at`) over caller-visible open
    counterparty entries.
  - `POST /api/v1/payments/:id/allocations`: allocates unallocated prepayment
    remainder onto additional entries of the same counterparty (append-only).
  - `POST /api/v1/payments/:id/void`: voids a payment once (requiring
    `finance.payments.void` on the payment site and every allocated entry's site,
    and checking closed periods on `paid_at`).
  - `GET /api/v1/payments` & `GET /api/v1/payments/:id`: reads payments under
    `finance.entries.read` site scope (`site_id IS NULL` requires org-wide read).
- **Immediate entry payment:** `POST /api/v1/entries` accepts an optional
  `payment` object saved atomically with the entry under entry-write permission
  only (allowing cashiers to record cash-box purchases without `finance.payments.record`).
- **Legacy compatibility:** `/api/v1/expenses/:id/payments` maps closed methods
  back and forth (`card <-> card_to_card`, `transfer <-> bank_transfer`); its void
  endpoint now requires `finance.payments.void` and refuses with `409
  payment_has_other_allocations` when the payment spans multiple entries.

## Cheques on expense payments and allowed actions (#1165)

**Cheque on an expense payment.** `POST /api/v1/expenses/:id/payments` accepts an
optional `cheque_id`. Use it when a cheque settles the payment.

- A cheque can settle a payment only when `method` is `cheque`. Otherwise the
  request returns `400 payment_invalid_method`.
- The cheque uses the same checks as `POST /api/v1/payments`
  (`validateAndLockChequeForPaymentTx`). The payment must be `out`, so an issued
  cheque settles it. A received cheque settles it only after the cheque is
  `transferred`. Otherwise the request returns `400 payment_invalid_direction`.
- The payment amount must equal the cheque `amount_minor_units`. Otherwise the
  request returns `400 invalid_amount`.
- A cheque in status `cancelled`, `bounced` or `returned` refuses the link with
  `409 cheque_invalid_transition`.
- A cheque that already has an active payment refuses the link with
  `409 cheque_already_linked_to_payment`. The check and the insert run under the
  expense lock. The partial unique index `payments_org_cheque_direction_active_uq`
  is the last guard.
- An unknown `cheque_id` returns `404 cheque_not_found`. An invalid UUID returns
  `400 invalid_id`.
- The link does not change the cheque status. The money account and site come from
  the cheque when the expense has none. The ledger does not post a cheque-linked
  payment yet (ledger Q4).
- A request without `cheque_id` behaves as before. A repeated `idempotency_key`
  with a different `cheque_id` returns `409`.
- `POST /api/v1/payments` still returns `409 conflict` for a second active link to
  the same cheque. Its code is not changed in this slice.

**Allowed actions on cheques and guarantees.** Each `Cheque` and `Guarantee`
response (create, list, read, transition, reverse-bounce and follow-up) carries
`allowed_actions`. The server computes it in `allowed_actions.go` from the state
machine in `cheque_machine.go`. Each action is the transition kind it runs:

- Cheque: `register`, `deliver`, `confirm`, `deposit`, `clear`, `bounce`,
  `transfer`, `cancel`, `return` and `reverse_bounce`.
- Guarantee: `return` and `enforce`.

An action is listed only when the caller holds the permission for that transition
on the record's site (`TransitionRequiredPermission`, or
`finance.guarantees.manage` for guarantees). Follow-up and replacement are not
transitions, so they are not listed.

`reverse_bounce` is listed only for an issued cleared cheque, and only when the
caller holds the organization owner role (`IsOrganizationOwner`) and
`finance.cheques.settle` on the site. Admins, developers and accountants do not
see it.

When the request has no permission checker, the list is empty. The list is fail
closed.

Tests: `cheque_allowed_actions_integration_test.go` (PostgreSQL),
`allowed_actions_checker_test.go` (fail closed) and `cheque_machine_test.go`
(transitions per status against the flow spec).

## Multi-file captioned attachments and «no receipt» (`00067_finance_attachments.sql`)

Money doc §0 #26, §5, and §26 replace the single-file columns on
`expenses.expenses` with a multi-file `expenses.attachments` table (`entry`
owners today, schema-ready for future `owner_type` values such as `cheque`),
ordered by `(position ASC, created_at ASC)`:

- **Generated `entry_id` FK:** `entry_id` is a `GENERATED ALWAYS AS (CASE WHEN owner_type = 'entry' THEN owner_id END) STORED`
  column with `FOREIGN KEY (org_id, entry_id) REFERENCES expenses.expenses (org_id, id) ON DELETE CASCADE`,
  so deleting a draft cascades to its attachment rows without triggers.
- **Draft vs. posted vs. void lifecycle:** Drafts (`record_status = 'draft'`)
  hard-delete attachment rows and retire their registry objects in the same
  transaction on `DELETE .../attachments/:attachmentId` and
  `DELETE /api/v1/expenses/drafts/:id`. Replacing or removing the first draft
  file also retires its previous object. Bytes remain charged until the
  deletion worker confirms provider deletion.
  Posted entries (`record_status = 'posted'`) soft-remove via `removed_at` /
  `removed_by_subject` and keep stored objects in place for audit. Void entries
  (`record_status = 'void'`) reject attachment mutations with `409 expense_voided`.
  Attachment mutations never bump `expenses.expenses.version` and never create
  revisions (`RestoreRevision` leaves attachments untouched per ADR-083).
- **Per-entry limit, checksum & search:** At most `20` non-removed attachments
  are allowed per owner (`409 attachment_limit_reached`). Upload computes
  lowercase hex `sha256` on the server and verifies an optional client-supplied
  `sha256` form field (`400 attachment_checksum_mismatch`). Caption (max 500
  chars, `kind` in `receipt | other`, `position` integer) and `original_filename`
  carry normalized trigram indexes (`search_norm(...)`), and `q=` search matches
  non-removed attachments.
- **«No receipt» signal & category toggle:** Entries, expenses, and drafts
  expose `attachment_count` (all non-removed attachments) and `has_receipt`
  (whether any non-removed attachment has `kind = 'receipt'`). `GET /api/v1/entries`
  supports `has_receipt=true|false`. Category core toggle `attachment` hides
  attachment uploads (`400 expense_core_field_hidden`) when `hidden`, and enforces
  at least one non-removed attachment (`400 expense_core_field_required`) on
  draft post and legacy expense creation when `required`.
- **Plan storage meter & legacy compatibility:** The initialized object registry
  supplies authoritative storage usage and serializes capacity reservations.
  Retained objects, pending deletions, and uncertain uploads remain charged.
  Stores without the lifecycle port use `StorageBytesUsage` and the legacy
  admission checks. That fallback includes soft-removed attachment bytes. Legacy
  `original_filename`, `media_type`, `file_size`, and `/file` download mirror
  the first non-removed attachment by `(position, created_at)`. Error codes
  added: `attachment_not_found`, `attachment_limit_reached`, and
  `attachment_checksum_mismatch`.

## Current account (`#496`)

Each party's current account («حساب جاری») is derived on read from posted
entries and non-voided payments — drafts and voided records never count.
`GET /api/v1/current-accounts` and `GET /api/v1/current-accounts/:partyId`
require `finance.entries.read` (`finance.entries.read.own`-only callers receive
`403`), honor site scoping (`scope: "sites"` for partial site-scoped views;
no-site movements require org scope), and return no card numbers, IBANs, or
national codes.

- **Two terms:**
  - **Term A (personal money accounts):** `−(derived balance)` of accounts with
    `kind = 'personal'` and `holder_party_id = P`, computed from the shared
    `ListAccountsMovements` / `AccountMovementDelta` formula (payments,
    transfers in/out, opening, adjustment). `petty_cash` accounts are business
    money and are excluded.
  - **Term B (owner and financing entries):** non-voided payment allocations
    against posted `in`/`out` entries whose category nature is `owner` or
    `financing` and whose party (`COALESCE(person_party_id, counterparty_party_id)`)
    is `P`, dated by `paid_at`. Payments made from `P`'s own personal account
    are skipped in Term B so they are counted only once (in Term A).
- **Sign convention:** positive (`business_owes`) means the business owes the
  person (e.g., paid a bill from their personal card, transferred from personal
  to business, or recorded an owner contribution `in`); negative (`party_owes`)
  means the person owes the business (e.g., took a staff advance `out`, owner
  withdrawal `out`, or received a business transfer into their personal card);
  zero is `settled`.
- **Owner rule:** `CurrentAccountNature(roles)` classifies parties holding the
  `owner` role as `owner` and all others as `financing`. Entries with an
  `owner`-nature category must name a party holding the `owner` role on create,
  legacy expense create, category/party edit, and draft post (`400
  entry_owner_party_required`). `financing` entries with an owner party remain
  allowed.
- **Paying someone back:** record a `transfer` (`POST /api/v1/transfers`) from a
  business money account to the person's `personal` account. Transfers have no
  category or nature, so repayment reduces the current account without affecting
  profit.

## Valuation (`00068_valuation_snapshot.sql`, `#497`)

Every posted money entry (including transfers), legacy posted expense, posted draft, immediate payment, and recorded payment snapshots its IRR equivalent in the tenant's enabled reference units (`expenses.org_valuation_units`, backfilled with `USD` decimals=2 and `GOLD_18K_GRAM` decimals=3) inside the same database transaction.

- **Rate selection & staleness:** Platform rates live in `rates.reference_units` and insert-only `rates.rate_quotes` (populated on startup and interval from `tgju.org` adapter `tgju-ajax-v1`, or by staff manual quotes via `POST /api/v1/staff/rate-quotes`). Snapshot lookup picks the latest quote with `quoted_at <= occurred_at` (or `paid_at` for payments), breaking equal `quoted_at` ties in favor of manual quotes (`is_manual = true`, then `fetched_at`, `id`). Quotes older than 24 hours relative to the event timestamp (`event_time - quoted_at > 24h`) are marked `is_stale = true` (24 hours exact is not stale); missing quotes write a NULL rate/equivalent row with `missing = true`. Subsequent feed quotes never mutate existing valuations, and voiding keeps the snapshot.
- **Edits, restores, and history:** Editing or restoring an entry such that `amount_minor_units` or `occurred_at` changes supersedes current active `expenses.valuations` rows (`superseded_at`, `superseded_reason = 'edited'`), inserts fresh snapshots for the new `occurred_at`, and records `valuations_before` / `valuations_after` in `expense_revisions.details`. Drafts carry no valuations until posted.
- **Tenant & staff routes:** `GET /api/v1/reference-units` requires `finance.entries.read`, `.own` or `reports.read` (the report unit switch). Other tenant reads (`GET /api/v1/rate-quotes`, `GET /api/v1/entries/:id/valuations`) require `finance.entries.read` or `.own`; `GET /api/v1/rate-quotes` omits staff `manual_actor` and `manual_reason`, and `GET /api/v1/entries/:id/valuations` omits `override_actor` unless the caller holds `finance.rates.override` at the entry's site. Manual per-entry unit override (`PUT /api/v1/entries/:id/valuations/:unit`) requires `finance.rates.override` at the entry's site, supersedes the active row (`superseded_reason = 'overridden'`), writes a `valuation_overridden` revision, and refuses voided entries (`409 expense_voided`). Payment valuations (`FinancePayment`, `ExpensePayment`, `EntryPayment`) are read-only in this slice. Staff can insert platform quotes with `POST /api/v1/staff/rate-quotes` (staff token only). Error codes added: `valuation_unit_not_found` and `valuation_rate_invalid`.

## Export

`expenses.export` protects UTF-8 CSV. The export uses stable headers, UTC
RFC3339 timestamps, exact decimal strings, RFC-compliant quoting, and an
apostrophe prefix for formula-leading text. Import the CSV into Google Sheets
for analysis. Direct Sheets API sync would require a separate OAuth and
credential-storage design.

## Bill-first receive allocations (`00091_bill_first_receive.sql`, `#620`, ADR-082)

A bill line (`out` entry) may carry `receive_allocations`: `{location_id, quantity}` entries that say how much of the line's item arrived at which location. Each allocation is a pending row in `expenses.receive_allocations`, keyed by a deterministic `request_id` (UUIDv5 of org, bill, line and allocation index, `internal/platform/refs`).

- **Submit.** `POST /api/v1/entries` calls the read-only `ReceivePort.ValidateReceive` (in process, `internal/httpapi/receive_port.go`, over the inventory store). Without the inventory entitlement the answer is `403 module_not_enabled` and nothing is saved. An inventory refusal (`item_not_found`, `location_not_found`, `storage_mismatch`) is `409` with that code. Each allocation's location site must be in the writer's scope (the account use rule, applied to this path).
- **Post.** The bill and `finance.purchase.posted` commit in one transaction (`InsertEntry`, `insertReceiveAllocationsTx`). The envelope carries every line with allocations.
- **Outcome.** `inventory.receive.recorded` sets the allocation `recorded` with its batch and received quantity. `inventory.receive.refused` sets it `failed` with the inventory error code. The consumer matches by `request_id` and claims the envelope in `expenses.processed_events` in the same transaction.
- **Correct.** `PUT /api/v1/entries/{id}/lines/{lineId}/receive-allocations` replaces the allocations of one line, only while every allocation of that line is `failed`. It needs the entry-level write rule of the entry update route (a masked 404 for `write.own` on another uploader's entry, 403 for a site the caller may not write). It appends an `updated` revision with a `receive_correction` detail and bumps the version, then re-emits `finance.purchase.posted` for that line alone with that version. A line with a pending or recorded allocation answers `409 expense_receive_not_correctable`; a voided bill answers `409 expense_voided`.
- **Index.** `allocation_index` is the position in the request list; a client `index` is ignored.
- **Lines are locked while referenced.** Replacing the lines of a bill that has any allocation row, linked or unlinked, answers `409 expense_receive_linked`: the row keeps a foreign key to its line.
- **Void.** Voiding a bill marks its allocations unlinked and emits `finance.purchase.voided`. Stock is never reversed.
- Entry reads show each allocation's status, error code, batch and received quantity.

Inventory's side (receive batches, `inventory.links`, the inbox and the outcome events) is in [inventory.md](inventory.md#bill-first-purchase-consumer-620-adr-082).

## Receive first: unbilled receipts and bill links (`00094_receive_first.sql`, `#621`, ADR-082)

- **Projection.** `ApplyReceiveOutcome` routes an `inventory.receive.recorded` envelope without `expense_id` to `applyReceiveFirstRecorded`. One transaction: `inbox.Claim` on `expenses.processed_events`, a void tombstone check, then `expenses.unbilled_receipts` (keyed by `(org_id, batch_id)`) and `expenses.unbilled_receipt_lines` (`line_index` from the event order). A replay under a new envelope id hits the key and writes nothing.
- **Void.** `ApplyReceiveVoided` consumes `inventory.receive.voided`: it writes `expenses.voided_receipts` and releases active links with `unlinked_reason = receive_voided`. A void that arrives first leaves a tombstone, so the late record writes no receipt. No producer emits the void in this release.
- **Unbilled list.** `GET /api/v1/unbilled-receipts` lists receipts that are not voided and have at least one stock line with no active link from a bill line of the same item, newest first, with supplier name, site and lines (quantities only). One SQL statement decides it (`uncoveredReceiptLineSQL`). `ReceiptsByBatch` reports `Linked` when every stock line is covered. Site scope applies through `finance.entries.read`.
- **Links.** `POST /entries/:id/lines/:lineId/receipt-links` links one out-bill line to one or more receipts (`batch_ids`, at most 50). `DELETE .../receipt-links/:batchId` unlinks. `GET` lists active links with the inventory describer's summary. Entry access uses `requireSiteEntryAccess` (write or write.own on the bill's site; a foreign own bill is 404). Each receipt's site needs write or write.own (403 otherwise). The receipt must hold stock of the line's item, and a second active link of the same receipt to the same line is 409.
- **Rules.** A receipt may link several bills; a bill line may link several receipts. A receipt whose every stock line is linked leaves the unbilled list; a partly linked receipt stays listed. Links are written only here (`expenses.receipt_links`); inventory is not called.
- **Locks.** Link, receive void and receive projection take a per (org, batch) transaction advisory lock (`expenses.receipt:<org>:<batch>`), in sorted batch order for a link. Links take no row lock on the receipt: the runtime role holds no UPDATE on `unbilled_receipts`.
- **Bill void.** Voiding a bill (`VoidEntry`, `VoidExpense`) releases its active links with `unlinked_reason = bill_voided` in the same transaction; the receipts return to the unbilled list.
- **Line replacement.** Replacing a bill's lines answers 409 `expense_receive_linked` while any receive allocation or active receipt link exists. Released links keep their rows; `receipt_links.line_id` has no foreign key to `expense_lines`, so the replacement can delete and re-insert lines. A line sent with a new id leaves its open price record behind; tracked in [#676](https://github.com/manovaspace/falak/issues/676).
- **Tables.** `unbilled_receipts`, `unbilled_receipt_lines`, `voided_receipts` and `receipt_links`, all forced under RLS. The active-link partial unique index is `receipt_links_active_key`.

## Asset lines and disposal drafts (`00097_asset_bill_lines.sql`, falak#624)

Expense lines accept `register_as_asset`, `asset_split` (`per_unit` or `group`) and `asset_id`.
A line that omits `register_as_asset` takes the default: it registers only for an out bill, an
assets-nature category, a site, a whole quantity from 1 to 200 and an enabled assets module.
Otherwise it is saved with `register_as_asset=false`, so the default never refuses a bill. An
explicit `register_as_asset=true` or an `asset_id` is checked strictly and refused with 400 or 403.
Drafts refuse explicit asset flags on save (400) and decide the default when they are posted.
Creating a bill through `POST /expenses` runs the same checks and events as `POST /entries`.
Asset flags are immutable after the bill is posted, so an edit that replaces lines of such a bill
returns 409 (`invalid_request`, "the lines of a bill with asset lines cannot be replaced"), and an edit
that sets asset flags returns 400. A line may also link receipts (receive-first) or carry receive
allocations; a void releases all of them in its transaction: the receipt links with reason
`bill_voided`, the allocations as unlinked, and one `finance.asset_line.voided`. A replacement is
refused while any receive allocation or active receipt link exists (`expense_receive_linked`), and
while any line registers an asset. Posting emits `finance.asset_line.posted`, voiding emits `finance.asset_line.voided`, both
through the outbox.

A disposal event from assets (`assets.asset.disposed`) creates one draft `in` entry with
`source_type = asset_disposal`, only for a sale with a positive price. The draft category is the
first active expense category with nature `assets`, or none. The unique index
`expenses_asset_disposal_draft_key` allows one such draft per asset.

Routes for an asset-sale draft (`type` is `in` in the draft body):

- `GET /expenses/drafts` lists bill drafts only (`type=out`, the default). `GET /expenses/drafts?type=in`
  lists asset-sale drafts only. Any other `type` is 400. A bill draft list therefore never offers an
  asset sale to be resumed as a bill.
- `GET /expenses/drafts/:id`, `POST /expenses/drafts/:id/post` and `DELETE /expenses/drafts/:id` accept
  both kinds, with the bill draft checks: author or site permission (403 for another site), money
  account site scope, amount limit, period lock and masking. Its `allowed_actions` are `post` and
  `delete` only.
- `PUT /expenses/drafts/:id` and the attachment routes answer 404 for an asset-sale draft. Post carries
  the changed fields instead.
- `POST /expenses/drafts/:id/post` makes an `in` entry. The category must be active and of nature
  `assets`, `sales` or `other_income`; any other category is 400 (`expense_category_unavailable`).
  Lines may not register or link an asset (400); no asset line is checked and no
  `finance.asset_line.*` event is emitted. A paid amount is recorded as an incoming payment (`direction
  in`) on the chosen account. The response is the entry view, as `POST /entries` answers.
- `DELETE /expenses/drafts/:id` removes the draft and writes a tombstone in
  `expenses.asset_disposal_tombstones` (migration `00097`). A replayed disposal event, or a new event for
  the same asset, then creates nothing; the same envelope is also refused by the inbox.

Posting never happens by itself: the disposal event only creates the draft.

## Purchase discrepancy hooks (#622, #658, ADR-084)

Expenses reads its own bill lines and receives, then asks the discrepancies module to judge them through the `ReceiveDiscrepancies` port (`internal/modules/expenses/discrepancy_reconcile.go`). The port has two hooks:

- `ReconcileBillLine`: the quantity and price records of one bill line. Called by `ReconcileBillLinesAfterCommit` after a bill is created, updated (`UpdateEntry`, including a line replacement), voided, a receive is recorded or voided, and a receive is linked or unlinked.
- `JudgeUnbilledReceive`: the unbilled record of one receive. Called by `judgeUnbilledAfterLink` and `judgeUnbilledAfterUnlink` (after a link or unlink), `judgeReleasedReceiptsAfterCommit` (after a bill void), `reconcileVoidedReceiveAfterCommit` (after a receive void), and by `SweepUnbilledReceives` in the daily sweep.

The calls run after commit and are best effort. A failure is logged and never returned, so a discrepancy problem cannot block a bill or a receive. The app adapter is `internal/app/discrepancy_adapter.go`. The rules, the open choices and the known gaps are in [discrepancies.md](discrepancies.md#purchase-discrepancies-622-658-adr-084).

The bill-line refs `finance/document_line` and `finance/document_line_price` are described by `describer.go`, with the bill's path and the line's label for a finance reader.
