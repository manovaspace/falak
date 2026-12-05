---
id: discrepancies/inbox-and-detail
module: workspace
personas: [owner, admin, site_manager, accountant, supervisor, developer]
devices: [phone, tablet, desktop]
routes: [/discrepancies]
permissions: [discrepancies.read, discrepancies.resolve, parties.sensitive.read, inventory.cost.read, people.payroll.read]
entitlement: none
status: "draft, owner answers recorded"
---

# Discrepancies inbox and detail

> M2 flow spec and layout draft with owner answers recorded (2026-12-02, #532). Copy uses catalog keys only (`discrepancies.*`); Persian and English strings are added to `apps/web/src/lib/i18n.tsx` during implementation.

## Purpose and users

Provide one workspace-level cross-module inbox at `/discrepancies` where every detected mismatch (starting in M2 with `cash_over_short`, tip-box mismatch, and `reconciliation_difference`, and supporting all nine kinds from Money §15) is reviewed, traced back to its source records, optionally reassigned or rescheduled (with history logging), and finalized using a fixed resolution list (`corrected`, `explained`, `written off`, `dismissed`) — without ever blocking ongoing operations.

Navigation and actions are gated via one `can(permission)` check over declarative config (no builder pattern).

Users by role (from `AGENTS.md`, `gh issue view 527`, and owner answers 2026-12-02):

- **Developer:** Full org-wide access (`discrepancies.read`, `discrepancies.resolve`).
- **Owner:** Full org-wide inbox read and resolve/dismiss/reassign/reschedule across all modules and sites.
- **Admin:** Full org-wide inbox read and resolve/dismiss/reassign/reschedule across all modules and sites.
- **Site manager:** Site-scoped `discrepancies.read` and `discrepancies.resolve` for assigned sites only (`AllowedScopes`). Org-wide records with no site and other sites' records are hidden.
- **Accountant:** Holds `discrepancies.read` (read-only access to inbox and detail within permitted scope; resolving, dismissing, reassigning, and changing due date require `discrepancies.resolve`).
- **Supervisor:** Holds `discrepancies.read` (read-only access to inbox and detail within permitted scope; resolving, dismissing, reassigning, and changing due date require `discrepancies.resolve`).
- **Cashier:** Hidden (no `discrepancies.*` permission).
- **Staff:** Hidden (no `discrepancies.*` permission).

## Entry points

- Needs-attention strip on `/` (one combined row) or module homes (`/finance`, `/sales`, `/inventory`, `/assets`) -> `/discrepancies?status=open` (site split lives inside `/discrepancies`).
- Notification bell item (`link_ref` from `GET /api/v1/me/notifications`) -> `/discrepancies?open=<id>`.
- Direct link from a closed day close (`cash_over_short` / tip-box banner) or money account reconciliation (`reconciliation_difference` banner) -> `/discrepancies?open=<id>`.
- Shell navigation item `discrepancies.nav.title` -> `/discrepancies`.

## Steps

1. **Open inbox (`/discrepancies`):** List loads via `GET /api/v1/discrepancies` using `AppListPage` + `AdaptiveEntityTable`. Without query params, defaults to `status=open` sorted **oldest first** (`detected_at` ascending). Each row shows the discrepancy kind badge (`discrepancies.kind.<kind>`), site name (for multi-site orgs, allowing per-site breakdown), status badge (`open` | `resolved` | `dismissed`), `difference` with `unit`, `assigned_role` / `assignee_subject`, `due_on` (highlighting overdue items when `due_on < today` in `Asia/Tehran`), and `detected_at`.
2. **Search and filter:**
   - Type in sticky `SearchInput` (count in placeholder, debounced server search).
   - Tap filter button to open `FilterSheet` with rows for `status` (`open`, `resolved`, `dismissed`, `all`), `kind` (9 kinds), `module`, `site` (when user can see >1 site — site split lives here), `assignee`, and `due` (`overdue`, `due_today`, `upcoming`, `all`). Active filters render as removable chips below the toolbar.
3. **Open detail (`GET /api/v1/discrepancies/:id`):**
   - Tap a row to open the `full` `Sheet` (`discrepancies.detailTitle`).
   - Top summary shows status badge, `kind`, `site`, `detected_at` (Tehran), `due_on` (Jalali date), `assigned_role`, and `assignee`.
   - When `status === "open"` and `can('discrepancies.resolve')`, the detail sheet lets the user assign/reassign `assignee_subject` and change `due_on` (Jalali `OptionalWheelDatePicker`); both changes are logged in the discrepancy's history (`discrepancies.historySection`).
   - Comparison block displays `expected`, `actual`, and `difference` in `unit` (formatted with Persian digits on `fa`).
   - Source refs block (`discrepancies.sourcesTitle`) lists every linked `refs.Ref` resolved through `Describer.DescribeMany` (e.g. day close, money account reconciliation, purchase bill, receive batch). Tapping an accessible source opens its route (`Summary.Path`); inaccessible sources show generic label without amount.
   - History block (`discrepancies.historySection`) lists creation, assignee changes, due-date changes, and resolution/dismissal events with Tehran timestamps and actors.
4. **Resolve or dismiss (`POST /api/v1/discrepancies/:id/resolve` / `dismiss`):**
   - When `status === "open"` and `can('discrepancies.resolve')` (`"resolve"` / `"dismiss"` in `allowed_actions`), user opens the resolve/dismiss flow inside the same `full` `Sheet`.
   - Select resolution from the fixed list: `corrected`, `explained`, `written off` (`written_off`), `dismissed`.
   - Enter note (`resolution_note` / `dismiss_reason`): **required** for `written off` and `dismissed`, and for `explained` on a `quantity_short`, `quantity_over` or `price_variance` (accepting a variance is a decision); optional for `corrected` and for `explained` on the other kinds.
   - Confirm submission (footer: `common.cancel` first, primary/destructive confirm action last).
   - After saving, the detail sheet **stays on the item** showing the saved final state, an inline `"Resolved"` (or dismissed) confirmation notice, and a `"Next"` button (`discrepancies.nextAction`) to advance directly to the next open discrepancy in the filtered list.

## States

- **Loading:** Inbox renders row skeletons for minimum skeleton duration without layout flash. Opening the detail sheet renders detail skeletons while `GET /api/v1/discrepancies/:id` and `DescribeMany` load.
- **Empty:** No discrepancies exist (`total === 0` with no filters) -> `EmptyState` with `discrepancies.emptyTitle` and `discrepancies.emptyHint`. Filter/search no-match -> `discrepancies.noMatch` + `common.clearFilters`.
- **Error:**
  - List or detail fetch error: `InlineLoadError` with `common.retry`.
  - `404` on detail (record missing or outside site scope): close sheet and refresh list or show `discrepancies.notFound`.
  - Resolve/dismiss/reassign validation or server error (e.g. missing resolution choice, missing required note for `written off` or `dismissed`, already finalized `409`): inline error inside sheet; inputs remain intact.
  - `forbidden` / `subscription_suspended`: `SubscriptionNotice` or shell `NotAllowed`.
- **Ready:** `status === "open"`. Action controls (`resolve`, `dismiss`, assignee edit, due-date edit) appear only when `can('discrepancies.resolve')` (`allowed_actions`); source links navigate when `Summary.Accessible === true`.
- **Saved:** After resolve or dismiss succeeds, the sheet **stays open on the item**, showing the saved final state, inline notice `"Resolved"` (`discrepancies.resolvedSaved` / `discrepancies.dismissedSaved`), and a `"Next"` button (`discrepancies.nextAction`) to load the next open discrepancy; refreshes the inbox list and summary counts in the background.
- **Resolved (final):** `status === "resolved"`. Resolve, dismiss, assignee, and due-date edit actions are `hidden`; resolution kind (`corrected`, `explained`, `written off`), note, actor, `resolved_at`, `resulting_refs` (including self-closed closing ref when closed via `CloseBySource`), and `"Next"` action (when coming from an open queue) display `read-only` / available.
- **Dismissed (final):** `status === "dismissed"`. Resolve, dismiss, assignee, and due-date edit actions are `hidden`; dismiss choice, required note/reason, actor, and `resolved_at` display `read-only`.
- **Self-closed:** Automatically resolved by a source correction (e.g. reopened and corrected day close, or missing entries recorded before a reconciliation). Displays `discrepancies.selfClosedBadge` with the closing `resulting_ref`.

## Fields

Field visibility uses the IAM design states: `hidden`, `half-hidden`, `read-only`, `editable`.

| Field | Copy key | Required | Permission / site scope rule | Field state by condition |
| --- | --- | --- | --- | --- |
| Kind | `discrepancies.kind` | System-set | `discrepancies.read` within site scope | `read-only` |
| Status | `discrepancies.status` | System-set | `discrepancies.read` within site scope | `read-only` |
| Site | `discrepancies.site` | System-set | `discrepancies.read`; `AllowedScopes` filters visible sites | `hidden` for single-site orgs; `read-only` for multi-site orgs (site split in list & filter sheet) |
| Expected / Actual / Difference / Unit | `discrepancies.expected`, `.actual`, `.difference` | System-set | `discrepancies.read` (and module sensitivity for unit price/cost if applicable) | `read-only`; `hidden` if masked by underlying sensitive-field rule |
| Detected at | `discrepancies.detectedAt` | System-set | `discrepancies.read` | `read-only` (UTC `timestamptz` displayed in `Asia/Tehran`) |
| Assigned role | `discrepancies.assignedRole` | System-set | `discrepancies.read` | `read-only` |
| Assignee | `discrepancies.assignee` | Optional | `discrepancies.read` / `.resolve` within site scope | `editable` on `open` when `can('discrepancies.resolve')` (logged in history); `read-only` for `.read`-only or once final |
| Due on | `discrepancies.dueOn` | Optional | `discrepancies.read` / `.resolve` within site scope (Jalali `date`) | `editable` (Jalali picker) on `open` when `can('discrepancies.resolve')` (logged in history); `read-only` for `.read`-only or once final |
| History | `discrepancies.history` | System-set | `discrepancies.read` within site scope | `read-only` (logs open, assignee changes, due-date changes, resolution/dismissal) |
| Source refs (`DescribeMany`) | `discrepancies.sourceRefs` | System-set | Evaluated per ref by `Describer` (`Accessible`, `Label`, `Amount`) | `read-only` clickable link when `Summary.Accessible === true`; `half-hidden` (generic label, amount omitted, non-navigable) when `Accessible === false` |
| Resolution kind | `discrepancies.resolutionKind` | Required on resolve/dismiss | `discrepancies.resolve` within site scope | Fixed list (`corrected`, `explained`, `written off`, `dismissed`); `hidden` without `discrepancies.resolve` while `open`; `editable` inside resolve/dismiss form when `open`; `read-only` once final |
| Resolution note / Dismiss reason | `discrepancies.resolutionNote` / `.dismissReason` | Required for `written off` and `dismissed`, and for `explained` on `quantity_short`, `quantity_over` and `price_variance`; optional for `corrected` and for `explained` on other kinds | `discrepancies.resolve` within site scope | `hidden` without `discrepancies.resolve` while `open`; `editable` inside resolve/dismiss form; `read-only` once `resolved` or `dismissed` |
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
│   ├── ActiveFilterChipsRow (default: status=open; plus kind, module, site, assignee, due)
│   ├── DiscrepancyCardList (AdaptiveEntityTable mobile cards, oldest first: kind badge, site, status badge, difference + unit, due_on badge)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DiscrepancyDetailSheet (full Sheet, opens on row tap)
    ├── SheetHeader (close X, discrepancies.detailTitle)
    ├── StatusAndOverdueBanner (status, assigned_role, editable/read-only assignee & due_on, detected_at)
    ├── AmountsComparisonCard (expected, actual, difference + unit)
    ├── SourceRefsList (RowList of linked records via Describer)
    ├── HistoryList (assignee changes, due-date changes, resolution events)
    ├── ResolutionView (read-only when resolved/dismissed; or in-sheet resolve/dismiss form with fixed list + conditional required note)
    ├── InlineAlert (errors or "Resolved" saved notice)
    └── StickySheetFooter (open + .resolve: dismiss | resolve; saved final state: discrepancies.nextAction)
```

### 768 px (tablet)

```text
AppShell
├── MobileTopBar (menu trigger, discrepancies.title, notification bell)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow (default: status=open)
│   ├── DiscrepancyCardList (2-column adaptive card grid, oldest first)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DiscrepancyDetailSheet (full Sheet)
    ├── SheetHeader (close X, discrepancies.detailTitle)
    ├── StatusAndMetaHeader (status badge, kind, site, assigned_role, editable/read-only assignee & due_on, detected_at)
    ├── AmountsComparisonRow (3-up Stat cards: expected, actual, difference)
    ├── SourceRefsAndResultingRefsSection (RowList)
    ├── HistoryList (assignee changes, due-date changes, resolution events)
    ├── ResolutionView (read-only summary or resolve/dismiss form)
    ├── InlineAlert ("Resolved" notice or error)
    └── StickySheetFooter (open: secondary first | primary last; saved: discrepancies.nextAction)
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader (discrepancies.title, allModules launcher, OrgWorkspaceSwitcher, notification bell, user menu)
├── SubscriptionNotice (if read-only/suspended)
├── AppListPage (max-w-6xl)
│   ├── StickySearchToolbar (SearchInput with count placeholder · FilterSheet button)
│   ├── ActiveFilterChipsRow (default: status=open)
│   ├── DiscrepancyDataTable (AdaptiveEntityTable, oldest first, <= 5 Essential columns: kind + title, site, difference + unit, status, due_on; Standard: assigned_role/assignee, detected_at)
│   └── InfiniteScrollTrigger / ShowMoreButton
└── DiscrepancyDetailSheet (full Sheet with in-sheet resolve/dismiss transition)
    ├── SheetHeader (close X, discrepancies.detailTitle)
    ├── MetaAndComparisonGrid
    │   ├── StatusMetaCard (status, kind, site, assigned_role, editable/read-only assignee & due_on, detected_at)
    │   └── AmountsComparisonCard (expected, actual, difference + unit)
    ├── SourceRefsAndResultingRefsGrid (RowList of Describer summaries)
    ├── HistoryList (assignee changes, due-date changes, resolution events)
    ├── ResolutionSection (read-only summary or resolve/dismiss form with fixed list + conditional required note)
    ├── InlineAlert ("Resolved" notice or error)
    └── SheetFooter (open: secondary first | primary last; saved: discrepancies.nextAction)
```

## Money and time rules

- **Workspace route & default query (Decisions 9, 10):** Inbox lives at `/discrepancies` and opens on `status=open` sorted oldest first (`detected_at` ascending).
- **Discrepancy record & 9 kinds (Money §15; #527):** Every detected mismatch creates one discrepancy (`quantity_short`, `quantity_over`, `price_variance`, `unbilled_receive`, `cash_over_short`, `settlement_mismatch`, `reconciliation_difference`, `cheque_bounced`, `asset_count_difference`) with `open -> resolved | dismissed` terminal states; records are never deleted.
- **Fixed resolution list & required notes (Decision 14):** Resolutions come from the fixed list (`corrected`, `explained`, `written off`, `dismissed`). A note is required for `written off` and `dismissed`, and for `explained` on `quantity_short`, `quantity_over` and `price_variance` (`IsVarianceKind`). The API refuses a missing note with `400 discrepancy_resolution_note_required`.
- **Reassignment & due-date audit trail (Decision 11):** Updating `assignee_subject` or `due_on` from the detail sheet requires `discrepancies.resolve` and writes an entry to the discrepancy's history.
- **Tolerance & never a hard block (Money §15; #527):** Mismatches inside item/category tolerance (`WithinTolerance`) do not open a discrepancy. Open discrepancies never hard-block day closes, payments, or stock movements.
- **Self-closing via port (Money §15; #527, #530, #531):** `CloseBySource(ref, closingRef)` automatically resolves open discrepancies when the originating module corrects the source (e.g., corrected day close or backdated missing entries explaining a reconciliation difference).
- **Default role ownership, permissions & site scope (Money §15, §23; #527; Decisions 12, 23):** Each kind maps to a default `assigned_role` in code (e.g., `site_manager` for `cash_over_short`); `accountant` and `supervisor` hold `discrepancies.read`, while resolve/dismiss/reassign/reschedule require `discrepancies.resolve`, gated via one `can(permission)` check over declarative config and constrained by `AllowedScopes` on `site_id`.
- **Cross-module drill-down & masking (Money §12, §23; #487):** `Describer.DescribeMany` resolves source and resulting refs using the caller's principal, returning `Accessible: false` and omitting sensitive amounts when the caller lacks permission in the source module.
- **Date and time (Money §21):** `detected_at` and `resolved_at` are `timestamptz` displayed in `Asia/Tehran`; `due_on` is a civil `date` (Jalali date only, overdue comparison uses Tehran today).

## Open questions

None open — questions 9–14 answered on 2026-12-02; see [docs/ui/decisions.md](../../ui/decisions.md#2026-12-02--m2-owner-answers).
