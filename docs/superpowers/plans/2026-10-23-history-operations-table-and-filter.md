# History Page Operations Table and Filter Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Transform the Fryto Ops History page into a focused, paginated operations table/list with robust date filtering (From/To auto-updating rules) and a comprehensive filter dropdown menu using `@manovaspace/ui`.

**Architecture:** 
1. Create a pure, test-driven date range filter utility (`date-filter.ts`) implementing the specified From/To auto-update rules and date boundary comparisons.
2. Build a Jalali/Gregorian-aware `DatePicker` component adhering to `@manovaspace/ui` Popover and design system tokens.
3. Build a unified `OperationsFilterMenu` using `@manovaspace/ui` `DropdownMenu` (with submenus/groups for Operation Type, Item, and Operator).
4. Refactor the History page to use `@manovaspace/ui`'s `EntityBrowser`, `EntityDataTable`, and `EntityPagination`, completely stripping out the day/week/month segmented control, the calendar strip picker, and the period chart.

**Tech Stack:** Next.js 16 (React 19), `@manovaspace/ui`, `@manovaspace/tokens`, Tailwind CSS 4, `react-multi-date-picker`, TypeScript, Bun test runner.

## Global Constraints

- Never use raw inline styles or hardcoded hex codes. Always use Tailwind semantic tokens (`bg-card`, `border-border`, `text-foreground`, etc.).
- Import UI primitives from `@manovaspace/ui` and tokens from `@manovaspace/tokens`.
- Bilingual Persian/English: All user-visible numerals in `fa` must render in Persian digits (`۰-۹`) via `DataValue` or `formatLocaleNumber`.
- Mobile + Desktop responsiveness: Use `EntityDataTable` to deliver a wide desktop table and tactile mobile cards.
- Strict conventional commits (`feat(web):`, `fix(web):`, `test(web):`).
- All quality gates must exit 0: `bun run typecheck`, `bun run build`, and unit test suite.

---

### Task 1: Date Range Filter Logic & Unit Tests

**Files:**
- Create: `clients/fryto/ops/apps/web/src/lib/date-filter.ts`
- Create: `clients/fryto/ops/apps/web/src/lib/date-filter.test.ts`

**Interfaces:**
- Produces:
  ```ts
  export type DateRange = {
    from: string; // ISO date format "YYYY-MM-DD"
    to?: string;   // ISO date format "YYYY-MM-DD"
  };
  export function getTodayDateString(now?: Date): string;
  export function updateDateRangeFrom(current: DateRange, newFrom: string): DateRange;
  export function updateDateRangeTo(current: DateRange, newTo?: string): DateRange;
  export function isTransactionInDateRange(txDate: string | Date, range: DateRange): boolean;
  ```

- [ ] **Step 1: Write failing unit tests for DateRange update rules and filtering**
  Test cases covering:
  - When `to` is undefined/empty and user selects `from` -> `to` is automatically set to `from`.
  - When user selects `from` that is after current `to` -> `to` is automatically updated to the new `from`.
  - When user selects `from` that is in the past (before current `to`) -> `to` remains untouched.
  - Transactions within `[startOfDay(from), endOfDay(to || from)]` are matched correctly.
  - Transactions before `from` or after `to` are excluded.

- [ ] **Step 2: Run test to confirm failure**
  ```bash
  rtk bun --cwd=clients/fryto/ops test apps/web/src/lib/date-filter.test.ts
  ```

- [ ] **Step 3: Implement `date-filter.ts`**
  Implement `getTodayDateString`, `updateDateRangeFrom`, `updateDateRangeTo`, and `isTransactionInDateRange`.

- [ ] **Step 4: Run test to confirm green**
  ```bash
  rtk bun --cwd=clients/fryto/ops test apps/web/src/lib/date-filter.test.ts
  ```

- [ ] **Step 5: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/lib/date-filter.ts apps/web/src/lib/date-filter.test.ts
  rtk git -C clients/fryto/ops commit -m "feat(web): add date range filter transition logic and unit tests"
  ```

---

### Task 2: Jalali/Gregorian DatePicker Component

**Files:**
- Create: `clients/fryto/ops/apps/web/src/components/DatePicker.tsx`
- Modify: `clients/fryto/ops/apps/web/src/lib/i18n.tsx` (add datepicker translations)

**Interfaces:**
- Consumes: `Popover`, `PopoverTrigger`, `PopoverContent`, `Button`, `CalendarIcon` from `@manovaspace/ui`, `react-multi-date-picker`
- Produces:
  ```ts
  export type DatePickerProps = {
    value?: string; // "YYYY-MM-DD"
    onValueChange: (value: string) => void;
    label?: string;
    placeholder?: string;
    locale?: "fa" | "en";
    disabled?: boolean;
    clearable?: boolean;
    onClear?: () => void;
    className?: string;
  };
  export function DatePicker(props: DatePickerProps): React.JSX.Element;
  ```

- [ ] **Step 1: Add date translation keys in `i18n.tsx`**
  Add `fromDate`, `toDate`, `selectDate`, `clearDate` in both `fa` and `en` messages.

- [ ] **Step 2: Implement `DatePicker.tsx`**
  - Uses `@manovaspace/ui`'s `Popover`, `PopoverTrigger`, `PopoverContent`, `Button`, and `CalendarIcon`.
  - Integrates `react-multi-date-picker` with `persian` / `persian_fa` for `fa` and `gregorian` / `gregorian_en` for `en`.
  - Shows localized formatted date string on button trigger (Persian calendar + digits when `locale === "fa"`).
  - Emits clean `YYYY-MM-DD` string on date selection.
  - Supports optional clear button when clearable.

- [ ] **Step 3: Verify TypeScript compilation**
  ```bash
  rtk bun --cwd=clients/fryto/ops/apps/web run typecheck
  ```

- [ ] **Step 4: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/components/DatePicker.tsx apps/web/src/lib/i18n.tsx
  rtk git -C clients/fryto/ops commit -m "feat(web): add localized Jalali/Gregorian DatePicker component"
  ```

---

### Task 3: OperationsFilterMenu Component (`@manovaspace/ui` DropdownMenu)

**Files:**
- Create: `clients/fryto/ops/apps/web/src/components/OperationsFilterMenu.tsx`
- Modify: `clients/fryto/ops/apps/web/src/lib/i18n.tsx` (add filter menu translations)

**Interfaces:**
- Consumes: `DropdownMenu`, `DropdownMenuTrigger`, `DropdownMenuContent`, `DropdownMenuGroup`, `DropdownMenuLabel`, `DropdownMenuSeparator`, `DropdownMenuRadioGroup`, `DropdownMenuRadioItem`, `DropdownMenuSub`, `DropdownMenuSubTrigger`, `DropdownMenuSubContent`, `Button`, `FunnelIcon`, `Badge` from `@manovaspace/ui`.
- Produces:
  ```ts
  export type OperationsFilterState = {
    type: ActionType | typeof ALL_FILTER_VALUE;
    itemId: string;
    userId: string;
  };
  export function OperationsFilterMenu({
    filter,
    onFilterChange,
    store,
  }: {
    filter: OperationsFilterState;
    onFilterChange: (patch: Partial<OperationsFilterState>) => void;
    store: Store;
  }): React.JSX.Element;
  ```

- [ ] **Step 1: Add filter menu keys in `i18n.tsx`**
  Add `filters`, `filterByType`, `filterByItem`, `filterByUser`, `activeFilters`, `clearAllFilters` in `fa` and `en`.

- [ ] **Step 2: Implement `OperationsFilterMenu.tsx`**
  - Renders a clean filter button using `@manovaspace/ui` `Button` with `FunnelIcon` and an active filter count `Badge`.
  - Opens `DropdownMenuContent` containing:
    - Operation Type radio group (All, Receive, Transfer, Waste, Consume, Adjust).
    - Submenu for Items (All items, or search/scrollable list of catalog items).
    - Submenu for Users/Operators (All users, or list of users).
    - Clear All option if any filter is active.

- [ ] **Step 3: Verify TypeScript compilation**
  ```bash
  rtk bun --cwd=clients/fryto/ops/apps/web run typecheck
  ```

- [ ] **Step 4: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/components/OperationsFilterMenu.tsx apps/web/src/lib/i18n.tsx
  rtk git -C clients/fryto/ops commit -m "feat(web): implement OperationsFilterMenu using @manovaspace/ui DropdownMenu"
  ```

---

### Task 4: History Page Integration with EntityBrowser & Pagination

**Files:**
- Modify: `clients/fryto/ops/apps/web/src/app/page.tsx`
- Delete: `clients/fryto/ops/apps/web/src/components/PeriodPicker.tsx` (if no longer referenced)
- Delete: `clients/fryto/ops/apps/web/src/components/ActivityChart.tsx` (if no longer referenced)

**Interfaces:**
- Consumes: `EntityBrowser`, `EntityDataTable`, `EntityPagination` from `@manovaspace/ui`, `DatePicker`, `OperationsFilterMenu`, `date-filter.ts`
- Refactors: `ActivityPage` in `apps/web/src/app/page.tsx` into a modern paginated operations ledger.

- [ ] **Step 1: Check references to `PeriodPicker` and `ActivityChart`**
  Verify they are only used in `ActivityPage`.

- [ ] **Step 2: Refactor `ActivityPage` in `page.tsx`**
  - Replace period state (`activityPeriod`) with `dateRange: DateRange` (initialized with today's date).
  - Remove segmented day/week/month buttons.
  - Remove `PeriodPicker` strip.
  - Remove `ActivityChart`.
  - Add toolbar containing:
    - `DatePicker` for "From" (with required auto-update logic).
    - `DatePicker` for "To" (optional, clearable).
    - `OperationsFilterMenu` for Type, Item, and User filters.
    - Active filter chip list with one-click dismiss.
  - Sort transactions descending by date (`createdAt` or `timestamp`).
  - Add pagination state (`page`, `pageSize = 15`) and render page slice.
  - Integrate `EntityDataTable`:
    - Desktop: Table headers (Date/Time, Type, Summary/Items, Movement, Operator, Details).
    - Mobile: Card items with tactile layout and click-to-open transaction detail.
    - Empty state: Localized empty message if no operations match the filter criteria.
  - Integrate `EntityPagination`:
    - Prev / Next buttons.
    - Localized `{page} of {total}` indicator using Persian numerals in `fa`.

- [ ] **Step 3: Delete unused legacy components**
  Remove `PeriodPicker.tsx` and `ActivityChart.tsx` (and remove their imports).

- [ ] **Step 4: Verify build and typecheck**
  ```bash
  rtk bun --cwd=clients/fryto/ops/apps/web run typecheck
  rtk bun --cwd=clients/fryto/ops/apps/web run build
  ```

- [ ] **Step 5: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/app/page.tsx apps/web/src/components/
  rtk git -C clients/fryto/ops commit -m "feat(web): rebuild History page with EntityBrowser, date filter, and pagination"
  ```

---

### Task 5: End-to-End Regression Tests & Quality Verification

**Files:**
- Create: `clients/fryto/ops/apps/web/src/lib/history-page.test.ts`

- [ ] **Step 1: Write integration tests for history filtering and pagination logic**
  - Test date filtering with various from/to boundaries.
  - Test combining date filter with operation type, item, and user filters.
  - Test pagination slicing and edge cases (0 results, 1 result, multi-page).

- [ ] **Step 2: Run all tests in Fryto Ops**
  ```bash
  rtk bun --cwd=clients/fryto/ops test
  ```

- [ ] **Step 3: Run Biome lint & format check**
  ```bash
  rtk bun --cwd=clients/fryto/ops run lint
  ```

- [ ] **Step 4: Run full workspace selfcheck**
  ```bash
  rtk bun --cwd=clients/fryto/ops run selfcheck
  ```

- [ ] **Step 5: Final commit**
  ```bash
  rtk git -C clients/fryto/ops commit -m "test(web): add regression tests for history operations table and filter"
  ```
