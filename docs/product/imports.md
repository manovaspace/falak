# Imports

Status date: 2026-12-05. Code at `origin/main` `20f2f067`.

This file covers the imports module: how outside data is staged as batches of lines, how a person reviews each line, and what a review does. The module has an API and a database, and no source adapter yet. It has no web pages.

Its entitlement key is `imports` (`apps/api/internal/modules/entitlements/entitlements.go`). Routes are mounted at `apps/api/internal/httpapi/routes.go:868` with the module guard at line 873.

The design is in money design section 20 (`docs/design/2026-11-26-money-domain-model.md`, cited by `apps/api/internal/modules/imports/doc.go`). Issue #832 is the tracking issue named there.

## Purpose

A source adapter (for example, a bank statement or a marketplace report) hands a batch of lines to Falak. A person then decides what each line means. Nothing is posted to money by the import itself (`doc.go`: "Accepting never posts money").

## Batches and lines

- A batch is one import from one source. It holds lines.
- A line has an external id (its id in the source), the raw values as received, a mapping result (an object), and a suggested match to an existing record, if the module found one (`apps/api/internal/modules/imports/handler.go:225-236`).
- A line is stored once per organization, source and external id. The table has a unique key on those three columns (`apps/api/internal/platform/migrations/00099_imports.sql:60`). Importing the same data twice creates no new lines.

## Routes

Source: `apps/api/internal/modules/imports/handler.go:40-44`.

| Route | Permission | Scope |
| --- | --- | --- |
| `POST /api/v1/imports/batches` | `imports.review` | Any-of site or org (`handler.go:41`) |
| `GET /api/v1/imports/batches` | `imports.read` | Batch scopes (`batchQueryScopes`, `access.go:15-27`) |
| `GET /api/v1/imports/batches/:id` | `imports.read` | Any-of site or org |
| `POST /api/v1/imports/batches/:id/lines/:line_id/review` | `imports.review` | Any-of site or org |

Access checks. A batch that is account-scoped needs the permission at the organization. Any other batch needs it at the batch's site (`requireBatchPermission`, `access.go:50-58`; `requireSitePermission`, `access.go:60-75`).

Who holds these (matrix in [permissions-visibility.md](permissions-visibility.md)): `imports.read` and `imports.review` belong to owner, admin and developer. No other role holds them.

## Review actions

A reviewer acts on one line at a time. A line can be reviewed only once, while it is pending (`ErrLineAlreadyReviewed`, `apps/api/internal/modules/imports/state.go`).

| Action | Result state | Extra input |
| --- | --- | --- |
| `accept_as_draft` | `accepted_as_draft` | None |
| `match` | `matched` | `matched_record_id` is required. Without it the request is refused (`ErrInvalidAction`, `store_postgres.go:177-179`). |
| `skip` | `skipped` | None |

Source: `apps/api/internal/modules/imports/state.go:8-23`.

### What a review writes

Rule. A review sets the line's state. Nothing else is written. The code in `ReviewLine` (`apps/api/internal/modules/imports/store_postgres.go:175` onward) does not create an expense, a draft, a payment or a ledger entry.

Consequence. `accept_as_draft` is recorded, but no draft money record is made from it yet. The design says a reviewer "accepts a line as a draft" (`doc.go`). The step that turns an accepted line into a draft is not built. See [known-gaps.md](known-gaps.md).

Rule. The money design says accepting never posts money. This matches the code. No money write is made from an import.

## Adapter

The module has no source adapter (`doc.go`: "The module has no adapter yet"). The first adapter is an open owner question (M9; see [open-decisions.md](open-decisions.md)). Until one exists, batches can be created only through the API, by a person with `imports.review`.

## Open questions

- The first source adapter (M9). See [open-decisions.md](open-decisions.md).
- What `accept_as_draft` should create. See [known-gaps.md](known-gaps.md).
