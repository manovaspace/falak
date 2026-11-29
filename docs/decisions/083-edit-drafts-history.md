---
title: ADR-083 Edit, drafts and history
description: Money records use entity-specific mutation rules, optimistic concurrency and module-owned revisions, while server drafts and imports remain outside accounted facts until confirmed.
rule: "Apply entity-specific edit, void and immutability rules with optimistic concurrency and shared revisions, and keep server drafts outside every balance, report, stock position and obligation until full validation posts them."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [052, 053, 079, 082, 084]
enforced_by: "planned: apps/api/internal/modules/expenses/drafts_integration_test.go:TestDraftsNeverCountAndPostingValidates (manovaspace/falak#470, existing slice issue); planned: apps/api/internal/modules/expenses/history_integration_test.go:TestPostedEditAndRestoreRepostWithoutTouchingPayments (manovaspace/falak#453 planned slice 2; slice issue pending); planned: apps/api/internal/platform/revisions/recorder_test.go:TestRecorderExpectedVersionConflict (manovaspace/falak#453 planned slice 2; slice issue pending); planned: apps/api/internal/modules/imports/pipeline_integration_test.go:TestImportedLinesLandAsDraftsOrMatches (manovaspace/falak#461 planned slice 1; slice issue pending); planned: apps/api/internal/modules/imports/pipeline_integration_test.go:TestImportExternalIDIdempotency (manovaspace/falak#461 planned slice 2; slice issue pending)"
scope: clients
tags: [architecture, finance, revisions, drafts, imports, concurrency, audit]
---

# ADR-083: Edit, drafts and history

## Status

Accepted, 2026-11-28. The owner accepted this decision in the
[money design ADR plan](../design/2026-11-26-money-domain-model.md#28-adrs-what-they-are-and-what-the-owner-decides).

## Context

Owners need to know who changed a record, what changed and how to restore it. That need is distinct
from an organization audit log, immutable money history and simultaneous collaborative editing.
Drafts also need to survive devices without affecting money before review, and imports need the
same human confirmation.

The accepted design defines [version history and edit rules](../design/2026-11-26-money-domain-model.md#13-version-history-and-edit-rules),
[drafts](../design/2026-11-26-money-domain-model.md#14-drafts-پیشنویس),
[imports](../design/2026-11-26-money-domain-model.md#20-imports-and-integrations) and
[date and time](../design/2026-11-26-money-domain-model.md#21-date-and-time) as separate but
compatible rules.

## Decision

### Mutation and history by entity

Apply the design's entity-specific rules rather than one generic edit policy:

| Entity or state | Rule and history |
| --- | --- |
| Draft document | Freely editable with revisions; its author or a manager may delete it with an audit record. |
| Posted document | Edit through revisions; reverse the previous journal entry and post the new one in the same transaction. Refuse a closed period or a total below the paid amount. |
| Void document | Terminal: no edit or restore; duplicate as new instead. The void is the last revision. |
| Payment | Insert-only; void once with a reason. Document history records payment and void actions. |
| Journal entry | Insert-only and never directly voided; reverse with a new entry. |
| Inventory movement | Insert-only; correct with an adjustment movement. |
| Party | Editable with revisions. |
| Party payment detail | Immutable; add a new row and deactivate the old one so payments retain the exact detail used. |
| Category, money account, site | Labels and notes are editable; kind, currency and site type are immutable once used. Audit before/after, without restore. |
| Configuration | Editable with audited before/after; changes remain subject to ADR-053 review. |
| Day close | Editable until closed, with revisions; reopening is audited. |
| Cheque and asset | Details follow their entity rules; status, movement and disposal changes are events rather than direct history edits. |
| Valuation | Never edited directly; an amount or event-time change recomputes it while the previous value remains in history. |
| Discrepancy | Open, then resolved or dismissed with a resolution; never deleted. |

Restoring a posted document is itself an edit. Apply the old snapshot through the same validation,
append a `restored` revision, reverse the current journal entry and post the restored one. Restore
never changes payments, links, attachments or Inventory, and a closed period refuses it.

Record edits use optimistic concurrency with `expected_version`; a stale write returns 409. There
is no collaborative multi-cursor editing and no whole-workspace time travel.

The shared `internal/platform/revisions` mechanism records snapshot and diff while holding the
entity lock, checks `expected_version`, appends the revision and increments `version` in the same
transaction. Each module retains its own `<schema>.<entity>_revisions` table; grants are
`SELECT, INSERT` only, row-level security is forced, and there is no `ON DELETE`. There is no shared
history table. Revision reads apply the same sensitive-field masking as record reads. Financial
history is retained for the life of the organization by default.

### Drafts, posting and imports

A server draft changes no balance, report, stock or obligation. It may contain partial data and can
be edited freely. It survives devices and is visible to its author and authorized managers. A draft
older than 30 days appears in “needs attention”. Posting requires the appropriate permission and
runs full validation. Once posted, the record follows the mutation table and is never deleted.

The browser-only expense draft becomes a server draft under the
[migration rule](../design/2026-11-26-money-domain-model.md#26-migration-from-today). Draft deletion
is audited even though the draft never touched money.

Every source uses the one import pipeline: adapter, import batch, staged lines, review, then draft
or match. Review may accept a line as a draft, match an existing record or skip it. Imported data
never becomes posted money without a person's confirmation in v1. Every imported line carries its
external id, so repeating an import creates nothing new. Normal posting rules, permissions and
valuations apply afterward. POS and existing-software adapters remain deferred, as recorded in
[Not built now](../design/2026-11-26-money-domain-model.md#24-not-built-now-and-why-the-design-still-allows-it).

Moments affected by edits and imports retain the common date rule: store an event instant as UTC
`timestamptz`, display it in Asia/Tehran, and keep due dates and business dates as calendar dates.
Changing an entry's amount or `occurred_at` recomputes valuation from the new event moment and keeps
the previous valuation in history; editing never silently rewrites a past instant as date-only noon.

A second approver is not built now. Drafts preserve the seam: a later rule may leave entries above
an amount as drafts until a holder of `finance.entries.post` confirms them.

## Rejected alternatives

- Google-Docs-style collaborative editing and workspace time travel were rejected; revision diff,
  restore and optimistic concurrency provide the needed control without co-editing.
- Directly editing or deleting payments, journal postings, inventory movements or used payment
  details was rejected because corrections must remain explicit history.
- Browser-only drafts and partially validated posted records were rejected because they neither
  support manager review nor protect accounted facts.
- Automatically posting imports or identifying repeated lines only by their content was rejected;
  imports require review and external-id idempotency.
- A shared cross-module revisions table was rejected for the same module-ownership reason as shared
  links in ADR-082.

## Consequences

- Posted edits and restores create visible revision and ledger effects while preserving independent
  payments, links, attachments and stock facts.
- Concurrent stale writes fail explicitly rather than overwriting a newer revision.
- Drafts and imports can be incomplete without contaminating balances, reports, stock, obligations,
  exports or payment allocations.
- Revisions share code but remain module-owned, access-masked and transactionally consistent with
  the record change.
- Future approval rules and import adapters extend the same posting path rather than introducing a
  second way to create money facts.
