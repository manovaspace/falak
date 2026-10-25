"use client";

import {
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  type EntityListQueryState,
  EntityPagination,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useState } from "react";
import {
  type DateRange,
  getTodayDateString,
  isTransactionInDateRange,
  updateDateRangeFrom,
  updateDateRangeTo,
} from "../lib/date-filter";
import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  defaultActivityFilter,
  filterTransactions,
  type Store,
  type Transaction,
  type User,
} from "../lib/store";
import DatePicker from "./DatePicker";
import Icon from "./Icon";
import SearchableSelect from "./SearchableSelect";
import { Badge, Button, IconButton } from "./ui";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

function formatDate(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(date));
}

export const actionToneMap: Record<
  ActionType,
  "success" | "warning" | "danger" | "neutral"
> = {
  receive: "success",
  transfer: "neutral",
  waste: "danger",
  consume: "warning",
  adjust: "neutral",
};

export function TransactionMovementSummary({
  transaction,
  store,
}: {
  transaction: Transaction;
  store: Store;
}) {
  const { locale } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return <span>—</span>;

  const fromLoc = firstLine.from
    ? store.locations.find((l) => l.id === firstLine.from)
    : undefined;
  const toLoc = firstLine.to
    ? store.locations.find((l) => l.id === firstLine.to)
    : undefined;
  const reason = firstLine.reasonId
    ? store.reasons.find((r) => r.id === firstLine.reasonId)
    : undefined;

  if (transaction.type === "transfer" && fromLoc && toLoc) {
    return (
      <span className="font-mono text-xs">
        {localized(fromLoc, locale)} → {localized(toLoc, locale)}
      </span>
    );
  }

  if (transaction.type === "receive" && toLoc) {
    return <span>{localized(toLoc, locale)}</span>;
  }

  if (fromLoc) {
    return (
      <span>
        {localized(fromLoc, locale)}
        {reason ? ` (${localized(reason, locale)})` : ""}
      </span>
    );
  }

  return reason ? <span>{localized(reason, locale)}</span> : <span>—</span>;
}

export function ActivityItemSummary({
  transaction,
  store,
}: {
  transaction: Transaction;
  store: Store;
}) {
  const { locale, t } = useI18n();
  const [firstLine] = transaction.lines;
  const item = firstLine
    ? store.items.find((entry) => entry.id === firstLine.itemId)
    : undefined;
  if (!firstLine || !item) return null;
  const extraLines = transaction.lines.length - 1;

  return (
    <small>
      {localized(item, locale)} {formatNumber(firstLine.quantity, locale)}{" "}
      {t(item.unit)}
      {extraLines > 0 && ` +${formatNumber(extraLines, locale)}`}
    </small>
  );
}

export function ActivityRow({
  transaction,
  store,
  onOpen,
  detailed = false,
}: {
  transaction: Transaction;
  store: Store;
  onOpen: () => void;
  detailed?: boolean;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  const user = store.users.find((entry) => entry.id === transaction.userId);
  return (
    <button type="button" className="activity-row" onClick={onOpen}>
      <span className={`activity-row__icon action-card--${meta.tone}`}>
        <Icon name={meta.icon} />
      </span>
      <span className="activity-row__copy">
        <strong>{t(transaction.type)}</strong>
        {detailed && (
          <ActivityItemSummary transaction={transaction} store={store} />
        )}
        <small>
          {user ? localized(user, locale) : "—"} ·{" "}
          {formatDate(transaction.createdAt, locale)}
        </small>
      </span>
      {detailed && transaction.flagged && (
        <Badge tone="warning">{t("flagged")}</Badge>
      )}
      <Icon name="chevron" className="activity-row__arrow" />
    </button>
  );
}

export type ActivityPageProps = {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (filter: ActivityFilter) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  onBack: () => void;
  onNavigateReports?: () => void;
  onOpenTransaction: (id: string) => void;
  user: User;
};

export default function ActivityPage({
  store,
  filter,
  onFilterChange,
  dateRange,
  onDateRangeChange,
  onBack,
  onNavigateReports,
  onOpenTransaction,
  user,
}: ActivityPageProps) {
  const { locale, t } = useI18n();
  const [page, setPage] = useState(1);
  const PAGE_SIZE = 15;

  const isStaff = user.role === "staff";
  const effectiveUserId = isStaff ? user.id : filter.userId;
  const effectiveFilter: ActivityFilter = {
    ...filter,
    userId: effectiveUserId,
  };

  const handleFromChange = (newFrom: string) => {
    const updated = updateDateRangeFrom(dateRange, newFrom);
    onDateRangeChange(updated);
    setPage(1);
  };

  const handleToChange = (newTo: string) => {
    const updated = updateDateRangeTo(dateRange, newTo);
    onDateRangeChange(updated);
    setPage(1);
  };

  const handleClearTo = () => {
    onDateRangeChange({ from: dateRange.from, to: undefined });
    setPage(1);
  };

  const handleFilterPatch = (patch: Partial<ActivityFilter>) => {
    if (isStaff && "userId" in patch) {
      delete patch.userId;
    }
    onFilterChange({ ...effectiveFilter, ...patch });
    setPage(1);
  };

  const handleResetAll = () => {
    const defaultUserId =
      user.role === "staff" || user.role === "supervisor"
        ? user.id
        : ALL_FILTER_VALUE;
    onFilterChange({
      ...defaultActivityFilter,
      userId: defaultUserId,
    });
    onDateRangeChange({ from: "", to: undefined });
    setPage(1);
  };

  // 1. Filter by ActivityFilter (type, itemId, userId, categoryId)
  const matchedTransactions = filterTransactions(
    store.transactions,
    effectiveFilter,
    store,
  );

  // 2. Filter by DateRange (from, to)
  // When dateRange.from is empty (the default visible state), default results to today
  const effectiveDateRange: DateRange =
    dateRange.from && dateRange.from.trim() !== ""
      ? dateRange
      : { from: getTodayDateString(), to: getTodayDateString() };

  const inRangeTransactions = matchedTransactions.filter((tx) =>
    isTransactionInDateRange(tx.createdAt, effectiveDateRange),
  );

  // 3. Sort by date descending (most recent first)
  const sortedTransactions = [...inRangeTransactions].sort((a, b) => {
    const timeA = new Date(a.createdAt).getTime();
    const timeB = new Date(b.createdAt).getTime();
    return timeB - timeA;
  });

  // 4. Pagination
  const totalPages = Math.max(
    1,
    Math.ceil(sortedTransactions.length / PAGE_SIZE),
  );
  const safePage = Math.min(Math.max(1, page), totalPages);
  const startIndex = (safePage - 1) * PAGE_SIZE;
  const paginatedTransactions = sortedTransactions.slice(
    startIndex,
    startIndex + PAGE_SIZE,
  );

  const selectedItem =
    filter.itemId !== ALL_FILTER_VALUE
      ? store.items.find((item) => item.id === filter.itemId)
      : null;

  const selectedUser =
    effectiveFilter.userId !== ALL_FILTER_VALUE
      ? store.users.find((u) => u.id === effectiveFilter.userId)
      : null;

  const selectedCategory =
    filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE
      ? store.categories.find((c) => c.id === filter.categoryId)
      : null;

  const hasActiveFilters =
    filter.type !== ALL_FILTER_VALUE ||
    filter.itemId !== ALL_FILTER_VALUE ||
    (!isStaff && effectiveFilter.userId !== ALL_FILTER_VALUE) ||
    Boolean(filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE) ||
    Boolean(dateRange.from && dateRange.from.trim() !== "");

  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: sortedTransactions.length === 0,
    hasActiveFilters,
    loadErrorMessage: "",
    emptyMessage: t("noActivity"),
    emptyFilteredMessage: t("noOperationsFound"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: handleResetAll,
  };

  const tableHeader = (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-40">
          {t("date")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-28">
          {t("filterByType")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("summary")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("movement")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-36">
          {t("operator")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-24 text-end">
          {t("status")}
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  const mobileList = (
    <div className="divide-y divide-border">
      {paginatedTransactions.map((tx) => (
        <ActivityRow
          key={tx.id}
          transaction={tx}
          store={store}
          detailed
          onOpen={() => onOpenTransaction(tx.id)}
        />
      ))}
    </div>
  );

  const filterChips: EntityFilterChip[] = [];

  if (filter.type !== ALL_FILTER_VALUE) {
    filterChips.push({
      key: "type",
      label: `${t("filterByType")}: ${t(filter.type)}`,
      onRemove: () => handleFilterPatch({ type: ALL_FILTER_VALUE }),
    });
  }

  if (selectedCategory) {
    filterChips.push({
      key: "category",
      label: `${t("categories")}: ${selectedCategory.name[locale]}`,
      onRemove: () => handleFilterPatch({ categoryId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedItem) {
    filterChips.push({
      key: "item",
      label: `${t("filterByItem")}: ${selectedItem.name[locale]}`,
      onRemove: () => handleFilterPatch({ itemId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedUser && !isStaff) {
    filterChips.push({
      key: "user",
      label: `${t("filterByUser")}: ${localized(selectedUser, locale)}`,
      onRemove: () =>
        handleFilterPatch({
          userId: user.role === "supervisor" ? user.id : ALL_FILTER_VALUE,
        }),
    });
  }

  if (dateRange.from && dateRange.from.trim() !== "") {
    filterChips.push({
      key: "date",
      label: `${t("date")}: ${dateRange.from}${dateRange.to && dateRange.to !== dateRange.from ? ` تا ${dateRange.to}` : ""}`,
      onRemove: () => onDateRangeChange({ from: "", to: undefined }),
    });
  }

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-2 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:mb-0 [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:first-child]:gap-2 [&>div:first-child_h2]:text-base [&>div:first-child_h2]:sm:text-lg [&>div:first-child_h2]:font-bold [&>div:first-child_h2]:inline-flex [&>div:first-child_h2]:items-baseline [&>div:first-child_h2]:gap-2 [&>div:first-child_p]:inline-block [&>div:first-child_p]:mt-0 [&>div:first-child_p]:text-xs [&>div:first-child_.shrink-0]:pt-0"
        title={t("history")}
        description={`${formatNumber(sortedTransactions.length, locale)} ${t("transactions")}`}
        primaryAction={
          <div className="flex items-center gap-1.5">
            {onNavigateReports &&
              (user.role === "admin" || user.role === "developer") && (
                <Button
                  variant="secondary"
                  className="h-7.5 px-2.5 text-xs"
                  icon="chart"
                  onClick={onNavigateReports}
                >
                  {t("reports")}
                </Button>
              )}
            <IconButton
              className="page-back size-8"
              icon="back"
              label={t("back")}
              onClick={onBack}
            />
          </div>
        }
        toolbar={
          <EntityFilterBar
            chips={filterChips}
            clearAllLabel={t("clearAllFilters")}
            onClearAll={handleResetAll}
            removeChipLabel={t("clearFilter")}
            filtersLabel={t("filters")}
            filtersSheetTitle={t("filters")}
            showResultsLabel={t("showResults")}
            className="text-xs"
          >
            {/* 1. Operation Type Dropdown */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("filterByType")}
              </Label>
              <Select
                value={filter.type}
                onValueChange={(val: string) =>
                  handleFilterPatch({
                    type: val as ActionType | typeof ALL_FILTER_VALUE,
                  })
                }
              >
                <SelectTrigger
                  size="sm"
                  className="w-full sm:w-36 h-8 text-xs rounded-lg border-border bg-card"
                >
                  <SelectValue placeholder={t("filterByType")} />
                </SelectTrigger>
                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50">
                  <SelectItem value={ALL_FILTER_VALUE} className="text-xs">
                    {locale === "fa" ? "همه عملیات‌ها" : "All operations"}
                  </SelectItem>
                  <SelectItem value="receive" className="text-xs">
                    {t("receive")}
                  </SelectItem>
                  <SelectItem value="transfer" className="text-xs">
                    {t("transfer")}
                  </SelectItem>
                  <SelectItem value="waste" className="text-xs">
                    {t("waste")}
                  </SelectItem>
                  <SelectItem value="consume" className="text-xs">
                    {t("consume")}
                  </SelectItem>
                  <SelectItem value="adjust" className="text-xs">
                    {t("adjust")}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            {/* 2. Category Dropdown */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("categories")}
              </Label>
              <Select
                value={filter.categoryId || ALL_FILTER_VALUE}
                onValueChange={(val: string) =>
                  handleFilterPatch({ categoryId: val })
                }
              >
                <SelectTrigger
                  size="sm"
                  className="w-full sm:w-36 h-8 text-xs rounded-lg border-border bg-card"
                >
                  <SelectValue placeholder={t("categories")} />
                </SelectTrigger>
                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                  <SelectItem value={ALL_FILTER_VALUE} className="text-xs">
                    {locale === "fa" ? "همه دسته‌بندی‌ها" : "All categories"}
                  </SelectItem>
                  {store.categories.map((c) => (
                    <SelectItem key={c.id} value={c.id} className="text-xs">
                      {c.name[locale]}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 3. Searchable Item Dropdown with search bar */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("items")}
              </Label>
              <SearchableSelect
                value={filter.itemId}
                onValueChange={(val: string) =>
                  handleFilterPatch({ itemId: val })
                }
                placeholder={t("filterByItem")}
                searchPlaceholder={
                  locale === "fa" ? "جستجوی کالا..." : "Search items..."
                }
                emptyMessage={
                  locale === "fa"
                    ? "کالایی با این نام یافت نشد"
                    : "No items found"
                }
                options={[
                  {
                    value: ALL_FILTER_VALUE,
                    label: locale === "fa" ? "همه کالاها" : "All items",
                  },
                  ...store.items
                    .filter(
                      (item) =>
                        !filter.categoryId ||
                        filter.categoryId === ALL_FILTER_VALUE ||
                        item.categoryId === filter.categoryId,
                    )
                    .map((item) => {
                      const category = store.categories.find(
                        (c) => c.id === item.categoryId,
                      );
                      return {
                        value: item.id,
                        label: item.name[locale],
                        sublabel: category?.name[locale],
                      };
                    }),
                ]}
                triggerClassName="w-full sm:w-44"
              />
            </div>

            {/* 4. Operator Dropdown */}
            {!isStaff && (
              <div className="flex flex-col gap-1 w-full sm:w-auto">
                <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                  {t("operator")}
                </Label>
                <Select
                  value={effectiveFilter.userId}
                  onValueChange={(val: string) =>
                    handleFilterPatch({ userId: val })
                  }
                >
                  <SelectTrigger
                    size="sm"
                    className="w-full sm:w-36 h-8 text-xs rounded-lg border-border bg-card"
                  >
                    <SelectValue placeholder={t("filterByUser")} />
                  </SelectTrigger>
                  <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                    <SelectItem value={ALL_FILTER_VALUE} className="text-xs">
                      {locale === "fa" ? "همه کاربران" : "All users"}
                    </SelectItem>
                    {store.users.map((u) => (
                      <SelectItem key={u.id} value={u.id} className="text-xs">
                        {localized(u, locale)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}

            {/* 5. DatePickers (From & To) */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("date")}
              </Label>
              <div className="flex items-center gap-1 w-full sm:w-auto h-8">
                <DatePicker
                  size="sm"
                  placeholder={t("fromDate")}
                  value={dateRange.from}
                  onValueChange={handleFromChange}
                  clearable
                  onClear={() => onDateRangeChange({ from: "", to: undefined })}
                  className="w-full sm:w-auto"
                />
                <span className="text-xs text-muted-foreground shrink-0">
                  تا
                </span>
                <DatePicker
                  size="sm"
                  placeholder={t("toDate")}
                  value={dateRange.to}
                  onValueChange={handleToChange}
                  clearable
                  onClear={handleClearTo}
                  minDate={dateRange.from}
                  className="w-full sm:w-auto"
                />
              </div>
            </div>
          </EntityFilterBar>
        }
        footer={
          totalPages > 1 ? (
            <div className="pt-2">
              <EntityPagination
                page={safePage}
                totalPages={totalPages}
                prevLabel={locale === "fa" ? "قبلی" : "Previous"}
                nextLabel={locale === "fa" ? "بعدی" : "Next"}
                pageOf={({ page: p, total: tot }) =>
                  locale === "fa"
                    ? `صفحه ${p} از ${tot}`
                    : `Page ${p} of ${tot}`
                }
                onPageChange={setPage}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </div>
          ) : null
        }
      >
        <EntityDataTable
          colSpan={6}
          state={queryState}
          header={tableHeader}
          mobile={mobileList}
        >
          {paginatedTransactions.map((tx) => {
            const user = store.users.find((u) => u.id === tx.userId);
            return (
              <TableRow
                key={tx.id}
                className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                onClick={() => onOpenTransaction(tx.id)}
              >
                <TableCell className="py-3 px-4 text-xs font-mono text-muted-foreground whitespace-nowrap">
                  {formatDate(tx.createdAt, locale)}
                </TableCell>
                <TableCell className="py-3 px-4">
                  <Badge tone={actionToneMap[tx.type]}>{t(tx.type)}</Badge>
                </TableCell>
                <TableCell className="py-3 px-4 text-xs font-medium">
                  <ActivityItemSummary transaction={tx} store={store} />
                </TableCell>
                <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                  <TransactionMovementSummary transaction={tx} store={store} />
                </TableCell>
                <TableCell className="py-3 px-4 text-xs text-muted-foreground whitespace-nowrap">
                  {user ? localized(user, locale) : "—"}
                </TableCell>
                <TableCell className="py-3 px-4 text-end whitespace-nowrap">
                  {tx.flagged && <Badge tone="warning">{t("flagged")}</Badge>}
                </TableCell>
              </TableRow>
            );
          })}
        </EntityDataTable>
      </EntityBrowser>
    </div>
  );
}

export { ActivityPage };
