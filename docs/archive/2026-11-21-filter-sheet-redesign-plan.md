> **Historic, not current.** Kept for history only. Current UI rules: [docs/ui/rules.md](../ui/rules.md); owner decisions: [docs/ui/decisions.md](../ui/decisions.md).

# Filter sheet redesign (DigiKala-style row sheet)

Date: 2026-11-21. Status: plan, kit slice in progress.

## Why

Today the Falak filter sheet (`components/ListToolbar.tsx`, `FilterGroup`, `FilterMultiGroup`) is a flat
page of every filter at once: wrapped pill groups, inline search boxes and pagers for locations and
operators, and wheel date pickers. Activity has seven groups, so the sheet is long, hard to scan and
does not show what is selected without scrolling.

The reference (DigiKala mobile filters) is a short list of rows. A row is one of:

- **navigation row**: label, current value underneath, chevron. Tapping opens a sub-page that chooses
  the value (single choice, multi choice, or custom content such as a date range).
- **toggle row**: label (optional icon and description) and a switch for boolean filters.

Footer: text "reset" action at the start and a wide primary button that carries the result count.

## Decisions

1. **Kit first** (owner rule 2026-11-15): the pattern lands in `@manovaspace/ui` as a `FilterSheet`
   composed component; Falak only maps its state to fields. Local `FilterGroup`/`FilterMultiGroup`
   are deleted once migrated.
2. **Declarative `fields` API**, not children. The sheet owns navigation state, focus, Escape and the
   footer, so every product gets the same flow.
3. Field kinds: `toggle`, `single`, `multi`, `link` (row that leaves the sheet, e.g. the items picker
   route) and `page` (custom sub-page content, e.g. date presets plus wheel pickers).
4. Sub-page behaviour: a `single` choice returns to the list as soon as an option is tapped; `multi`
   and `page` stay until the user taps the back button or the "done" footer button. Escape inside a
   sub-page goes back, Escape on the list closes the sheet.
5. Choices commit live (the app state is the source of truth and the result count updates), so there is
   no draft/apply step. The root primary button just closes the sheet.
6. Searchable sub-pages: `search` is client-side by default and server-driven when the caller passes
   `onValueChange` (locations and operators are paged on the server). `after` renders below the options
   (pager) and `status` replaces the options (loading or error).
7. Rows use the kit `Row`/`RowList` (56 px min height, `pressed` check for multi, `selected` check for
   single). Chevron mirrors in RTL. Active rows show the value in `text-primary`.
8. Layout: below `md` full screen; from `md` a tall bottom panel centred, max width `lg`.
   Touch targets stay at least 44 px.
9. Toggle rows use the existing kit `Switch size="touch"` (44 px hit area, 24 px visible pill).
10. The sheet returns to the list on open, not on close, so a sub-page does not flash the list while the
    sheet animates out.

## Mapping of today's Falak filters

| Page | Today | After |
| --- | --- | --- |
| Activity | date preset group + two wheel pickers; type multi; reason; category; items link; location search+pager; operator search+pager | `page` Date (presets + pickers), `multi` Type, `single` Reason, `single` Category, `link` Items, `single` Location (server search + pager), `single` Operator |
| Expenses | status group, category group | `single` Status, `single` Category |
| Members | two groups | `single` x2 |
| Expense categories | status | `single` (or a toggle if two states) |
| Staff | status | `single` |
| ItemPicker | two groups | `single` x2 |

`ListToolbar` `filter` prop changes from `children` to `fields` plus the existing `activeCount`,
`onReset`, `resultCount`. Result label: "مشاهده N مورد" / "Show N results" (existing `showResults`
string plus count).

## Slices

1. **Kit** (`manovaspace/design-system`, branch `feat/filter-sheet`): `FilterSheet`, tests, story,
   catalog docs, changeset (minor), API reports and agent index.
2. **Falak** (this repo, branch `feat/filter-sheet`): `ListToolbar` adopts `FilterSheet`, six call sites
   migrate, `FilterGroup`/`FilterMultiGroup` removed, i18n strings, tests, visual check at 390/768/1440.
   Needs the kit release; until then verified against a local build of the kit.

## Not in scope

- `EntityFilterBar` (kit Entity Browser mobile sheet) keeps its current sheet; a follow-up can move it
  to `FilterSheet`.
- Releasing the kit to npm and merging PRs wait for the owner.
