> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Expense editing, version history and expenses list UX

Date: 2026-11-15. Owner request: `/finance/expenses` list and expense detail review.

## Decisions

| # | Question | Decision |
| --- | --- | --- |
| L1 | Paging | Scroll-to-load. The list loads the next page when a sentinel near the end of the list enters the viewport; a "load more" button stays as the fallback and the retry after a failed page. Page and size leave the URL; search, filters and sort stay. |
| L2 | Filters | One horizontally scrollable pill row under the search field (owner choice). Options of a short filter (expense status) are one-tap toggle pills; a long filter (category) is one pill that opens a picker and shows the chosen value. The funnel sheet is removed. Kit component first (`@manovaspace/ui` `FilterPillBar`), then every `ListToolbar` caller adopts it. |
| L3 | Page title | The shell header shows the page title at every width (mobile showed the module name). Pages stop drawing their own `h1`. Detail pages set the header title through a shell title context (`useShellTitle`). |
| L4 | Expense card | The title gets its own full-width line, clamped to two lines: it is the identifier people scan for, so it never shares a line with figures. The repeated expense icon, the chevron and the quick-pay `+` go; the whole card stays one press target. Line 2: purchase date · category (muted). Line 3: status badge and, when partly paid, the remaining amount at the start; the total at the end. |
| D1 | Close controls | One close control: the header X. The footer `بستن` is removed; the footer carries the expense's actions (record payment) or nothing. |
| D2 | Editing | Expense fields are editable in the detail dialog by holders of `expenses.write`. Edits send the version they started from; a stale edit is refused with `409 expense_version_conflict` and the dialog reloads. |
| D3 | History | Every change to a expense appends a revision: created, updated, restored, payment recorded, payment voided. Holders of `expenses.history.read` see the history; holders of `expenses.history.restore` restore an older revision. Restore appends a new revision (it never rewrites or deletes one), so the backend keeps the whole tree: `parent_revision` links each revision to the head it replaced and `restored_from` names the revision a restore copied. The UI only offers "restore this version" (one way); there is no redo or branch browser. |

## Version history pattern (reusable)

Every Falak module that audits record changes follows the same shape, so a
later organization-wide audit page can read each module's history through a
port without cross-module SQL:

- Table `<schema>.<entity>_revisions`, append-only: the runtime role is granted
  `SELECT, INSERT` only, row-level security forced like every tenant table.
- Columns: `id`, `org_id`, `<entity>_id`, `revision` (1-based, per record),
  `parent_revision` (null for the first), `restored_from` (only for restores),
  `action`, `actor_subject`, `created_at`, `snapshot jsonb` (the record's
  editable state after the action), `changes jsonb` (field diffs
  `[{field, before, after}]`), `details jsonb` (action-specific facts, such as
  the payment of a payment action).
- Revision numbers and the version are `bigint`; the migration linter refuses 32-bit integer columns.
- The record carries `version bigint`, equal to its latest revision. Writes
  that edit the record accept an expected version and refuse a stale one.
- Package `apps/api/internal/platform/revisions` owns the action names, the
  `Change` type and the `Diff` function; each module owns its table and SQL.
- Permissions per module: `<module>.history.read` and
  `<module>.history.restore`.
- Records created before the history existed have no rows. Reading their
  history returns one synthesized `created` revision from the current state;
  the first write stores that baseline (revision 1, actor = uploader, time =
  record creation) before its own revision, in the same transaction.

## Expenses API

Migration `00048_receipt_revisions.sql`:
- `expenses.expenses.version bigint NOT NULL DEFAULT 1`.
- `expenses.expense_revisions` as above, `action` checked against
  `created, updated, restored, payment_recorded, payment_voided`, unique
  `(org_id, expense_id, revision)`, foreign key `(org_id, expense_id)` to
  `expenses.expenses (org_id, id)` without cascade.

Snapshot fields: `title, category_id, amount, quantity, quantity_unit, notes,
purchase_at, due_on, payer_account_id, receiver_id, extras, lines`.
The expense file, uploader and payments are not part of the snapshot; a
restore never touches payments.

Routes (expenses module):

| Route | Permission | Behaviour |
| --- | --- | --- |
| `PUT /api/v1/expenses/:id` | `expenses.write` | Existing route. Optional `expected_version`; mismatch → 409 `expense_version_conflict`. A change appends an `updated` revision; no change appends nothing. Response includes `version`. |
| `POST /api/v1/expenses` | `expenses.write` | Appends revision 1 `created`. |
| `POST /api/v1/expenses/:id/payments` and `.../void` | `expenses.payments.record` | Append `payment_recorded` / `payment_voided` with `details` (recorded: `payment_id, entered_amount, amount_minor_units, method`; voided: `payment_id, amount_minor_units, reason`) and bump `version`. |
| `GET /api/v1/expenses/:id/revisions` | `expenses.history.read` | Newest first, `page`/`page_size` like other lists. Each item: `revision, parent_revision, restored_from, action, actor {subject, name}, created_at, changes, details`. |
| `GET /api/v1/expenses/:id/revisions/:revision` | `expenses.history.read` | One revision with its `snapshot`. |
| `POST /api/v1/expenses/:id/revisions/:revision/restore` | `expenses.history.restore` | Body `{expected_version}`. Applies the snapshot through the same validation as an edit, appends `restored`. Restoring a snapshot equal to the current state appends nothing and returns the expense. 404 `expense_revision_not_found`. |

System roles: owner, admin and developer get both history permissions.

## Web

- Expense detail dialog: header = title + overflow actions (Edit when
  `expenses.write`, Version history when `expenses.history.read`) + X.
- Edit is a view inside the same dialog with the editable fields, Save and
  Cancel; Save sends `expected_version`.
- Version history is a view inside the same dialog: a newest-first timeline
  (action, actor, Jalali date and time, the changed fields as
  `field: before → after`). An older revision opens its snapshot read-only
  with "بازگردانی این نسخه" for `expenses.history.restore` holders, behind a
  confirm dialog.
