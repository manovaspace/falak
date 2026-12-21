---
title: Discrepancies inbox and detail — M2 layout draft
flow_spec: docs/flows/discrepancies/inbox-and-detail.md
routes: [/discrepancies]
status: approved 2026-12-08
---

# Discrepancies inbox and detail (`/discrepancies`)

Layout draft for [docs/flows/discrepancies/inbox-and-detail.md](../../flows/discrepancies/inbox-and-detail.md), incorporating all owner answers in [docs/ui/decisions.md](../decisions.md#2026-12-02--m2-owner-answers) (2026-12-02).

## Component tree (existing pieces only)

- `AppShell`
  - `< lg`: `MobileTopBar` (menu `IconButton`, `discrepancies.title`, shell bell `Button` + `Badge`)
  - `>= lg`: `ShellHeader` (`discrepancies.title`, module launcher `Button`, `OrgWorkspaceSwitcher`, shell bell `Button` + `Badge`, `Popover` user menu)
  - `SubscriptionNotice` (conditional read-only alert)
- `AppListPage` (`max-w-6xl`, wraps `@manovaspace/ui/experimental` `ListPage`; no `addAction`, since discrepancies are system-generated)
  - `search`: sticky `SearchInput` with filtered total in placeholder (`discrepancies.searchPlaceholder`)
  - `filters`: `FilterSheet` (`status` defaulting to `open`, `kind` [9 kinds], `module`, `site` when `> 1` permitted site, `assignee`, `due` [`overdue`, `due_today`, `upcoming`, `all`]) + horizontal removable active filter chips row
  - Body (`AdaptiveEntityTable`, sorted oldest first `detected_at` ascending):
    - `< lg`: `EntityMobileListBody` containing `RowList` (`variant="flush"`) + `Row` cards (1 column at `390 px`, 2-column grid at `768 px`) showing `Badge` (`discrepancies.kind.<kind>`), site name (multi-site), `ToneBadge` (`status`), `DataValue` (`difference` + `unit`), `assigned_role` / `assignee_subject`, and `ToneBadge` (`due_on`, overdue highlighted)
    - `>= lg`: `EntityDataTable` (`TableHeader`, `TableRow`, `TableHead`, `TableCell`) with `<= 5` `Essential` columns (`kind` + title, site, `difference` + `unit`, `status`, `due_on`) and `Standard` columns (`hidden lg:table-cell`: `assigned_role`/`assignee`, `detected_at`)
  - `InfiniteScrollTrigger` (with `discrepancies.showMore` fallback)
- `ResponsiveSheet` (`variant="full"`, opens on `Row` / `TableRow` press or `?open=<id>`)
  - Header: `SheetTitle` (`discrepancies.detailTitle`), `IconButton` close `X`
  - Notices (`Alert`): inline saved notice (`discrepancies.resolvedSaved` / `discrepancies.dismissedSaved`) or error `Alert`
  - Meta & assignment `Card`: `ToneBadge` (`status`), `Badge` (`kind`), `discrepancies.selfClosedBadge` (when auto-closed), site, `detected_at` (`Asia/Tehran`), `assigned_role`, `EntityPicker` / `Select` for `assignee_subject`, and `OptionalWheelDatePicker` for Jalali `due_on`
  - Comparison `Card`: 3 `Stat` readouts (`expected`, `actual`, `difference` with `unit` via `DataValue` / `PriceValue`)
  - Source & resulting refs `RowList` (`variant="inset"`): `Row` items resolved via `Describer.DescribeMany` (`Link` to `Summary.Path` when `Summary.Accessible === true`; plain generic `Row` omitting amount when `Accessible === false`)
  - History `RowList` (`variant="inset"`, `discrepancies.historySection`): creation, assignee changes, due-date changes, and resolution/dismissal events with `Asia/Tehran` timestamps and actors
  - Resolution `Card`:
    - When `open` and `can("discrepancies.resolve")`: `Select` for fixed list (`corrected`, `explained`, `written off`, `dismissed`) + `Textarea` (`resolution_note` / `dismiss_reason`, required for `written off` and `dismissed`, and for `explained` on quantity and price variances)
    - When `resolved` or `dismissed`: read-only summary (`resolution_kind`, note, actor, `resolved_at`)
  - Footer (`SheetFooter` sticky 1:2):
    - When `open` and `can("discrepancies.resolve")`: secondary `Button` (`common.cancel` / dismiss) first, primary/destructive submit `Button` last
    - After save (sheet stays open on item): `Button` (`discrepancies.nextAction`) to advance directly to the next open discrepancy in the filtered list

## Layout at 390, 768 and 1440 px

| Width | Shell & header | List body | Detail sheet composition |
| --- | --- | --- | --- |
| `390 px` (phone) | `MobileTopBar`; no FAB | `AppListPage` sticky `SearchInput` + `FilterSheet` button + active `status=open` chip; 1-column `EntityMobileListBody` `RowList` cards, oldest first | `ResponsiveSheet` (`variant="full"`, `100dvh`); stacked `Card`s (Meta/Assignee/Due → Comparison 3-row `Stat` → Source/Resulting `RowList` → History `RowList` → Resolve form); sticky `SheetFooter` |
| `768 px` (tablet) | `MobileTopBar`; no FAB | `AppListPage` sticky search + filter chips; 2-column `EntityMobileListBody` card grid, oldest first | `ResponsiveSheet` (`variant="full"`, `max-h-[min(100dvh,52rem)]`); `AmountsComparison` renders 3-up `Stat` row; `SourceRefs` and `ResultingRefs` grouped; sticky `SheetFooter` |
| `1440 px` (desktop) | `ShellHeader` (workspace level, no `ModuleNavbar`) | `AppListPage` (`max-w-6xl`); `EntityDataTable` with `<= 5` `Essential` columns + `Standard` columns (`hidden lg:table-cell`), oldest first | `ResponsiveSheet` (`variant="full"`, wide bottom panel); 2-column `MetaCard` + `AmountsComparisonCard` at top, 2-column `SourceRefs` + `ResultingRefs` grid below, `HistoryList`, in-sheet `ResolutionSection`, and `SheetFooter` |

## Permission gates (`can(permission)`)

Workspace-level screen (`entitlement: none`). All controls use `can(permission)` over declarative config (no builder pattern) plus server `AllowedScopes` on `site_id` and `Describer` per-ref access.

| Element | Gate | Behaviour when denied / scoped |
| --- | --- | --- |
| Shell nav item & `/discrepancies` route | `can("discrepancies.read")` | `hidden` for `cashier` and `staff`; direct access shows `NotAllowed` |
| Inbox rows, site filter & detail view | `can("discrepancies.read")` within `AllowedScopes` | `site_manager` sees only assigned sites (org-wide `site_id = NULL` and other sites `hidden`); single-site orgs hide `site` column/filter |
| `Expected` / `Actual` / `Difference` | `can("discrepancies.read")` + module cost/sensitive gate | `read-only`; `hidden` if masked by underlying sensitive-field rule |
| `Assignee` (`EntityPicker`) & `Due on` (`OptionalWheelDatePicker`) | `can("discrepancies.resolve")` within site scope | `editable` while `open` for `.resolve` (logged in history); `read-only` for `accountant`/`supervisor` (`.read`-only) or once final |
| Source & resulting refs (`RowList`) | `Describer.DescribeMany` (`Summary.Accessible`) | `read-only` clickable `Link` when `Accessible === true`; `half-hidden` (generic label, amount omitted, non-navigable) when `Accessible === false` |
| Resolve / dismiss form & `SheetFooter` submit actions | `can("discrepancies.resolve")` (`allowed_actions`) | `hidden` for `accountant`/`supervisor` (`.read`-only) and once `resolved` or `dismissed` |
| `discrepancies.nextAction` button | `can("discrepancies.read")` on saved final state | Shown after resolve/dismiss when advancing an open queue |

## Empty, loading and error states

- **Loading:** List shows `Skeleton` rows delayed by `SKELETON_DELAY_MS` (`useDelayedLoading`, 150 ms delay so fast responses avoid skeleton flash). Opening `ResponsiveSheet` shows detail `Skeleton`s while `GET /api/v1/discrepancies/:id` and `DescribeMany` resolve.
- **Empty:** Zero discrepancies in scope renders `EmptyState` (`discrepancies.emptyTitle`, `discrepancies.emptyHint`). Filtered no-match renders `EmptyState` (`discrepancies.noMatch`) with `common.clearFilters`.
- **Error:**
  - List or detail fetch failure: `InlineLoadError` with `common.retry`.
  - `404` on detail (missing or outside `AllowedScopes`): closes sheet and refreshes list or displays `discrepancies.notFound`.
  - Missing resolution kind, missing required note for `written off` or `dismissed`, or stale `409` already finalized: inline `Alert` inside sheet preserving form inputs.
  - `forbidden` / `subscription_suspended`: `SubscriptionNotice` or shell `NotAllowed`.

## Future changes

1. **New discrepancy kind (among the 9 Money §15 kinds or beyond):** Register its label key (`discrepancies.kind.<kind>`), default `assigned_role`, and filter option in the declarative config; list badges, `FilterSheet`, and detail cards render it automatically.
2. **New source module `Describer`:** Implement `Describer.DescribeMany` in the new Go module; `SourceRefs` and `ResultingRefs` in `ResponsiveSheet` gain clickable cross-module drill-down and access masking (`Accessible: false`) without UI changes.
3. **New resolution outcome or bulk triage action:** Extend the fixed resolution `Select` options + conditional-note predicate in `ResolutionSection`, or add row selection to `AdaptiveEntityTable`.
