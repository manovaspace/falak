# Expenses module

`internal/modules/expenses` owns predefined expense categories, purchase
metadata, object references, and CSV reporting. Its tables live in the
`expenses` schema (`00016`), and every query qualifies `expenses.<table>` rather
than relying on `search_path`. It depends on the platform database pool,
object-store port, and identity middleware through route composition. It never
queries or updates inventory tables and never reads identity tables: uploader
and recorder display names come through the expenses `Identity` port, whose
in-process strategy is `identity.NewClient` and whose HTTP strategy is
`identity.HTTPClient`. It can run as `cmd/expenses` beside `cmd/all` without code
changes; with `IDENTITY_MODE=http` it reads roles and display names from
`cmd/identity`.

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

Status is `unpaid` at zero paid, `paid` when the paid total reaches the expense
total, and `partial` in between. `is_overdue` is true only while money remains
outstanding and `due_on` is before the current Tehran calendar day, so an expense
due today is not overdue yet.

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
the paid total, and a second void of the same row is `409`. A trigger rejects
changes to recorded fields and every delete, so the ledger stays auditable.

CSV export keeps its original 13 columns and appends `due_on`, `paid_toman`,
`remaining_toman`, and `status`, in that order, so existing spreadsheet imports
keep working.

## Version history

Every change to a expense appends one revision to `expenses.expense_revisions`
(migration `00048_receipt_revisions.sql`). The revision is written in the same
transaction as the change, while the expense's row is locked. The expense's
`version` (`bigint`) always equals its latest revision. The shared pattern
(storage, grants, restore rules, and how another module adds history) is
documented in the Manova Handbook under "Version history" for Falak, at
`handbook/docs/clients/manova/products/falak/version-history.md`.

| Action | Written by | `details` |
| --- | --- | --- |
| `created` | `POST /api/v1/expenses` | none |
| `updated` | `PUT /api/v1/expenses/:id` when at least one field changed | none |
| `payment_recorded` | `POST /api/v1/expenses/:id/payments` | `payment_id`, `entered_amount`, `amount_minor_units`, `method` |
| `payment_voided` | `POST /api/v1/expenses/:id/payments/:paymentId/void` | `payment_id`, `amount_minor_units`, `reason` |
| `restored` | `POST /api/v1/expenses/:id/revisions/:revision/restore` | none; `restored_from` names the revision copied |

Each revision stores a `snapshot`, the expense's editable fields after the
action. Every key is always present: `title`, `category_id`, `amount`,
`quantity`, `quantity_unit`, `notes`, `purchase_at`, `due_on`,
`payer_account_id`, `receiver_id`, `extras`, and `lines`. The expense file,
the uploader, and payments are not part of the snapshot, so a restore never
touches payments. `changes` lists the snapshot fields that differ, as
`{field, before, after}`, sorted by field (from `revisions.Diff`).

`PUT /api/v1/expenses/:id` accepts an optional `expected_version`, and the
restore route takes `expected_version` in its body. A mismatch returns `409
expense_version_conflict`. Payment and void actions bump `version` too. An
edit or restore that changes nothing appends no revision.

Expenses created before `00048` have no revision rows. Listing their history
returns one synthesized `created` revision, with the uploader as actor and the
expense's `created_at` as time. The first write stores that baseline as
revision 1, with the state before the write, and then stores its own revision,
both in one transaction.

Routes:

| Route | Permission | Behaviour |
| --- | --- | --- |
| `GET /api/v1/expenses/:id/revisions` | `expenses.history.read` | Newest first, with `page` and `page_size`. Items have no `snapshot`; they include `details` and `actor {subject, name}`. |
| `GET /api/v1/expenses/:id/revisions/:revision` | `expenses.history.read` | One revision with its `snapshot`. Unknown revision returns `404 expense_revision_not_found`. |
| `POST /api/v1/expenses/:id/revisions/:revision/restore` | `expenses.history.restore` | Body `{expected_version}`. Applies the snapshot through the same validation as an edit (`applyExpenseUpdate`) and appends a `restored` revision. |

System roles `owner`, `admin`, and `developer` hold both history permissions.
`supervisor` and `staff` hold neither by default.

The history table is append-only. The runtime role has `SELECT, INSERT` on
`expenses.expense_revisions` and no other right, and row-level security is
forced. The foreign key to `expenses.expenses` has no `ON DELETE` clause, so
deleting a expense that has history is refused. No code path deletes a
expense today; the store notes that a expense is never deleted.

## File lifecycle

The API accepts one PDF, JPEG, or PNG, checks the content signature, and
enforces `RECEIPT_MAX_BYTES` (default 10 MiB). Fiber's request body limit also
includes multipart overhead. The file is optional: an expense can be recorded
from its amount, category, and purchase time alone, in which case every file
column stays NULL together (migration 00012). Bytes are uploaded to the private
environment bucket using an opaque `expenses/{uuid}` key before metadata is
inserted; a failed upload or database insert triggers best-effort object
deletion. Clients never choose object keys. Downloads stream through an
authenticated API route and do not expose provider URLs. Keep object
retention/versioning and recovery coordinated with PostgreSQL backups.

`ExpenseCreationApplication.Create(ctx, input)` owns private key generation,
storage availability, title/notes limits and filename normalization, upload,
metadata insertion, and cleanup. Its input contains plain purchase fields and
file bytes, without HTTP, database, or storage adapter types. The HTTP handler
parses multipart data, checks file size/content signature and purchase fields,
and maps workflow failures and the created expense into the existing responses.
Storage availability is checked before title/notes limits, preserving the
existing validation order.

Upload and metadata insertion use the request's `c.UserContext()`, carrying
Orbit trace and correlation values. Cleanup also runs after an upload error
because the provider may have written the object before reporting failure.
It uses `context.WithoutCancel` and a five-second timeout, retaining context
values while allowing cleanup after request cancellation. Deletion errors
remain ignored; a successful metadata insert retains the object, even if
writing the HTTP response later fails. Metadata-only updates remain direct
database operations and do not replace or remove files.

Expense listing uses the [shared pagination contract](../../internal/platform/pagination/pagination.go)
described in [OpenAPI](../../openapi/openapi.yaml). Filters are `q`
(title, notes, filename), `category_id`, `from`, and `to`. RFC3339 `from` bounds
are inclusive and RFC3339 `to` bounds are exclusive. A date-only `from` starts
at midnight in `Asia/Tehran`; a date-only `to` includes that date by ending at
the next Tehran midnight, exclusively. List rows sort by purchase time,
creation time, then ID, all descending. Count and list queries use the same
filters. CSV export accepts the same filters, ignores `page` and `page_size`,
and streams every matching row in deterministic purchase-time and ID order.

## Export

`expenses.export` protects UTF-8 CSV. The export uses stable headers, UTC
RFC3339 timestamps, exact decimal strings, RFC-compliant quoting, and an
apostrophe prefix for formula-leading text. Import the CSV into Google Sheets
for analysis. Direct Sheets API sync would require a separate OAuth and
credential-storage design.
