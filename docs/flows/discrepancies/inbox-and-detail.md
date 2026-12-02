---
id: discrepancies/inbox-and-detail
module: workspace
personas: [owner, admin, site_manager, accountant, supervisor, developer]
devices: [phone, tablet, desktop]
routes: [/discrepancies]
permissions: [discrepancies.read, discrepancies.resolve, parties.sensitive.read, inventory.cost.read, people.payroll.read]
entitlement: none
status: draft
---

# Discrepancies inbox and detail

> Proposed M2 flow spec and layout draft for owner review (#532). Copy uses catalog keys only (`discrepancies.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Provide one cross-module inbox where every detected mismatch (starting in M2 with `cash_over_short` and `reconciliation_difference`, and supporting all nine kinds from Money §15) is reviewed, traced back to its source records, and either resolved with a resolution kind or dismissed with a required reason — without ever blocking ongoing operations.

Users by role (from `AGENTS.md` and `gh issue view 527`):

- **Developer:** Full org-wide access (`discrepancies.read`, `discrepancies.resolve`).
- **Owner:** Full org-wide inbox read and resolve/dismiss across all modules and sites.
- **Admin:** Full org-wide inbox read and resolve/dismiss across all modules and sites.
- **Site manager:** Site-scoped `discrepancies.read` and `discrepancies.resolve` for assigned sites only (`AllowedScopes`). Org-wide records with no site and other sites' records are hidden.
- **Accountant:** Proposed read (and optional resolve for finance kinds such as `reconciliation_difference` and `settlement_mismatch`); #527 defaults only mention owner, manager/admin, and site manager — pending owner confirmation.
- **Supervisor:** Proposed read/resolve for inventory discrepancy kinds in later milestones (M7); currently no default `discrepancies.*` grant in #527 — pending owner confirmation.
- **Cashier:** Hidden (no `discrepancies.*` permission).
- **Staff:** Hidden (no `discrepancies.*` permission).

## Entry points

- Needs-attention strip on `/` or module homes (`/finance`, `/sales`, `/inventory`, `/assets`) -> `/discrepancies?status=open` (or pre-filtered by `module` / `site`).
- Notification bell item (`link_ref` from `GET /api/v1/me/notifications`) -> `/discrepancies?open=<id>`.
- Direct link from a closed day close (`cash_over_short` banner) or money account reconciliation (`reconciliation_difference` banner) -> `/discrepancies?open=<id>`.
- Shell navigation item `discrepancies.nav.title` -> `/discrepancies`.

## Steps

1. **Open inbox (`/discrepancies`):** List loads via `GET /api/v1/discrepancies` using `AppListPage` + `AdaptiveEntityTable`. Each row shows the discrepancy kind badge (`discrepancies.kind.<kind>`), site name (for multi-site orgs), status badge (`open` | `resolved` | `dismissed`), `difference` with `unit`, `assigned_role` / `assignee_subject`, `due_on` (highlighting overdue items when `due_on < today` in `Asia/Tehran`), and `detected_at`.
2. **Search and filter:**
   - Type in sticky `SearchInput` (count in placeholder, debounced server search).
   - Tap filter button to open `FilterSheet` with rows for `status` (`open`, `resolved`, `dismissed`, `all`), `kind` (9 kinds), `module`, `site` (when user can see >1 site), `assignee`, and `due` (`overdue`, `due_today`, `upcoming`, `all`). Active filters render as removable chips below the toolbar.
3. **Open detail (`GET /api/v1/discrepancies/:id`):**
   - Tap a row to open the `full` `Sheet` (`discrepancies.detailTitle`).
   - Top summary shows status badge, `kind`, `site`, `detected_at` (Tehran), `due_on` (Jalali date), `assigned_role`, and `assignee`.
   - Comparison block displays `expected`, `actual`, and `difference` in `unit` (formatted with Persian digits on `fa`).
   - Source refs block (`discrepancies.sourcesTitle`) lists every linked `refs.Ref` resolved through `Describer.DescribeMany` (e.g. day close, money account reconciliation, purchase bill, receive batch). Tapping an accessible source opens its route (`Summary.Path`); inaccessible sources show generic label without amount.
4. **Resolve (`POST /api/v1/discrepancies/:id/resolve`):**
   - When `status === "open"` and `"resolve"` is in `allowed_actions`, tap `discrepancies.resolveAction`.
   - In-sheet resolve view (or nested confirmation view inside the same `full` `Sheet`) shows `resolution_kind` (choices specific to the discrepancy `kind`, per Money §15) and `resolution_note`.
   - Tap `discrepancies.confirmResolve` (footer: cancel first, primary last). Status updates to `resolved` with `resolved_by`, `resolved_at`, and any `resulting_refs` (e.g. adjustment entry or credit note).
5. **Dismiss (`POST /api/v1/discrepancies/:id/dismiss`):**
   - When `status === "open"` and `"dismiss"` is in `allowed_actions`, tap `discrepancies.dismissAction`.
   - Enter required `dismiss_reason` and confirm (`discrepancies.confirmDismiss`, destructive button last). Status becomes `dismissed` (final).

## States

- **Loading:** Inbox renders row skeletons for minimum skeleton duration without layout flash. Opening the detail sheet renders detail skeletons while `GET /api/v1/discrepancies/:id` and `DescribeMany` load.
- **Empty:** No discrepancies exist (`total === 0` with no filters) -> `EmptyState` with `discrepancies.emptyTitle` and `discrepancies.emptyHint`. Filter/search no-match -> `discrepancies.noMatch` + `common.clearFilters`.
- **Error:**
  - List or detail fetch error: `InlineLoadError` with `common.retry`.
  - `404` on detail (record missing or outside site scope): close sheet and refresh list or show `discrepancies.notFound`.
  - Resolve/dismiss validation or server error (e.g. missing `resolution_kind`, missing `dismiss_reason`, already finalized `409`): inline error inside sheet; inputs remain intact.
  - `forbidden` / `subscription_suspended`: `SubscriptionNotice` or shell `NotAllowed`.
- **Ready:** `status === "open"`. Action buttons (`resolve`, `dismiss`) appear based on `allowed_actions`; source links navigate when `Summary.Accessible === true`.
- **Saved:** After resolve or dismiss succeeds, the sheet stays in-sheet (or updates the record) showing inline banner `discrepancies.resolvedSaved` / `discrepancies.dismissedSaved` and refreshes the inbox list and summary counts.
- **Resolved (final):** `status === "resolved"`. Resolve and dismiss actions are `hidden`; resolution kind, note, actor, `resolved_at`, and `resulting_refs` (including self-closed closing ref when closed via `CloseBySource`) display `read-only`.
- **Dismissed (final):** `status === "dismissed"`. Resolve and dismiss actions are `hidden`; dismiss reason, actor, and `resolved_at` display `read-only`.
- **Self-closed:** Automatically resolved by a source correction (e.g. reopened and corrected day close, or missing entries recorded before a reconciliation). Displays `discrepancies.selfClosedBadge` with the closing `resulting_ref`.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Kind | `discrepancies.kind` | System-set | `discrepancies.read` within site scope | `read-only` |
| Status | `discrepancies.status` | System-set | `discrepancies.read` within site scope | `read-only` |
| Site | `discrepancies.site` | System-set | `discrepancies.read`; `AllowedScopes` filters visible sites | `hidden` for single-site orgs; `read-only` for multi-site orgs |
| Expected / Actual / Difference / Unit | `discrepancies.expected`, `.actual`, `.difference` | System-set | `discrepancies.read` (and module sensitivity for unit price/cost if applicable) | `read-only`; `hidden` if masked by underlying sensitive-field rule |
| Detected at | `discrepancies.detectedAt` | System-set | `discrepancies.read` | `read-only` (UTC `timestamptz` displayed in `Asia/Tehran`) |
| Assigned role | `discrepancies.assignedRole` | System-set | `discrepancies.read` | `read-only` |
| Assignee | `discrepancies.assignee` | Optional | `discrepancies.read` / `.resolve` (reassignment capability pending owner answer) | `read-only` (or `editable` on `open` if reassignment is enabled in M2) |
| Due on | `discrepancies.dueOn` | Optional | `discrepancies.read` (Jalali `date`) | `read-only` |
| Source refs (`DescribeMany`) | `discrepancies.sourceRefs` | System-set | Evaluated per ref by `Describer` (`Accessible`, `Label`, `Amount`) | `read-only` clickable link when `Summary.Accessible === true`; `half-hidden` (generic label, amount omitted, non-navigable) when `Accessible === false` |
| Resolution kind | `discrepancies.resolutionKind` | Required on resolve | `discrepancies.resolve` within site scope | `hidden` if user lacks `discrepancies.resolve` or status is `dismissed`; `editable` inside resolve form when `open`; `read-only` when `resolved` |
| Resolution note / Dismiss reason | `discrepancies.resolutionNote` / `.dismissReason` | Optional on resolve (per owner rule); Required on dismiss | `discrepancies.resolve` within site scope | `hidden` without `discrepancies.resolve` while `open`; `editable` inside resolve/dismiss form; `read-only` once `resolved` or `dismissed` |
| Resulting refs (`DescribeMany`) | `discrepancies.resultingRefs` | System-set | `discrepancies.read` + `Describer` access check | `hidden` while `open`; `read-only` clickable link when `Accessible === true` or `half-hidden` when `Accessible === false` |
| Resolved by / Resolved at | `discrepancies.resolvedMeta` | System-set | `discrepancies.read` | `hidden` while `open`; `read-only` once `resolved` or `dismissed` |

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar (menu trigger, discrepancies.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow (status, kind, module, site, assignee, due)
│   ├── DiscrepancyCardList (AdaptiveEntityTable mobile cards: kind badge, site, status badge, difference + unit, due_on badge)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DiscrepancyDetailSheet (full Sheet, opens on row tap)
    ├── SheetHeader (close X, discrepancies.detailTitle)
    ├── StatusAndOverdueBanner (status, assigned_role, assignee, due_on, detected_at)
    ├── AmountsComparisonCard (expected, actual, difference + unit)
    ├── SourceRefsList (RowList of linked records via Describer)
    ├── ResolutionView (read-only when resolved/dismissed; or in-sheet resolve/dismiss form)
    ├── InlineAlert (errors or saved notice)
    └── StickySheetFooter (secondary: discrepancies.dismissAction | primary: discrepancies.resolveAction; hidden when final or read-only)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, discrepancies.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow
│   ├── DiscrepancyCardList (2-column adaptive card grid)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DiscrepancyDetailSheet (full Sheet)
    ├── SheetHeader (close X, discrepancies.detailTitle)
    ├── StatusAndMetaHeader (status badge, kind, site, assigned_role, assignee, due_on, detected_at)
    ├── AmountsComparisonRow (3-up Stat cards: expected, actual, difference)
    ├── SourceRefsAndResultingRefsSection (RowList)
    ├── ResolutionView (read-only summary or resolve/dismiss form)
    ├── InlineAlert
    └── StickySheetFooter (secondary first | primary last)
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader (discrepancies.title, allModules launcher, OrgWorkspaceSwitcher, notification bell, user menu)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow
│   ├── DiscrepancyDataTable (AdaptiveEntityTable, <= 5 Essential columns: kind + title, site, difference + unit, status, due_on; Standard: assigned_role/assignee, detected_at)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DiscrepancyDetailSheet (full Sheet with in-sheet resolve/dismiss transition)
    ├── SheetHeader (close X, discrepancies.detailTitle)
    ├── MetaAndComparisonGrid
    │   ├── StatusMetaCard (status, kind, site, assigned_role, assignee, due_on, detected_at)
    │   └── AmountsComparisonCard (expected, actual, difference + unit)
    ├── SourceRefsAndResultingRefsGrid (RowList of Describer summaries)
    ├── ResolutionSection (read-only summary or in-sheet resolve/dismiss form)
    ├── InlineAlert
    └── SheetFooter (secondary first | primary last)
```

## Money and time rules

- **Discrepancy record & 9 kinds (Money §15; #527):** Every detected mismatch creates one discrepancy (`quantity_short`, `quantity_over`, `price_variance`, `unbilled_receive`, `cash_over_short`, `settlement_mismatch`, `reconciliation_difference`, `cheque_bounced`, `asset_count_difference`) with `open -> resolved | dismissed` terminal states; records are never deleted.
- **Tolerance & never a hard block (Money §15; #527):** Mismatches inside item/category tolerance (`WithinTolerance`) do not open a discrepancy. Open discrepancies never hard-block day closes, payments, or stock movements.
- **Self-closing via port (Money §15; #527, #530, #531):** `CloseBySource(ref, closingRef)` automatically resolves open discrepancies when the originating module corrects the source (e.g., corrected day close or backdated missing entries explaining a reconciliation difference).
- **Default role ownership & site scope (Money §15, §23; #527):** Each kind maps to a default `assigned_role` in code (e.g., `site_manager` for `cash_over_short`); visibility and resolution are constrained by `AllowedScopes` on `site_id`.
- **Cross-module drill-down & masking (Money §12, §23; #487):** `Describer.DescribeMany` resolves source and resulting refs using the caller's principal, returning `Accessible: false` and omitting sensitive amounts when the caller lacks permission in the source module.
- **Date and time (Money §21):** `detected_at` and `resolved_at` are `timestamptz` displayed in `Asia/Tehran`; `due_on` is a civil `date` (Jalali date only, overdue comparison uses Tehran today).

## Owner questions

1. **Owner question:** What should the web route path for the discrepancies inbox be (`/discrepancies` at workspace level, or `/finance/discrepancies`)?
2. **Owner question:** When opening the inbox without query params, should it default to `status=open` (with `FilterSheet` allowing `resolved`, `dismissed`, `all`) or show `all`?
3. **Owner question:** Should `discrepancies.resolve` holders be able to reassign `assignee_subject` or change `due_on` directly from the discrepancy detail sheet? (#528 mentions reassignment notifications, while #527 lists only `resolve` and `dismiss` action routes.)
4. **Owner question:** Should `accountant` hold `discrepancies.read` (and/or `discrepancies.resolve` for finance kinds), and should `supervisor` hold `discrepancies.read` for inventory kinds? (#527 specifies defaults only for owner, manager/admin, and site manager.)
5. **Owner question:** After resolving or dismissing a discrepancy, should the detail sheet stay open showing the saved final state, or close immediately back to the inbox list?
6. **Owner question:** When resolving a discrepancy, is `resolution_note` optional across all resolution kinds or required for specific choices (such as explaining cash over/short or accepting a loss)?
