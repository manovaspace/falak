"use client";

import {
  Button,
  EntityBrowser,
  EntityDataTable,
  type EntityFilterChip,
  type EntityListQueryState,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useState } from "react";
import { type ActivitySort, useActivityMovements } from "../lib/data/activity";
import type { DateRange } from "../lib/date-filter";
import {
  activePreset,
  effectiveDateRange,
  getBusinessToday,
  presetRange,
} from "../lib/date-presets";
import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import { rowKeyActivates } from "../lib/row-key-activates";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  defaultActivityFilter,
  type Store,
  type Transaction,
  type User,
} from "../lib/store";
import ActivityFilters from "./ActivityFilters";
import Icon from "./Icon";
import ListToolbar from "./ListToolbar";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import { MobileRowsSkeleton, TableRowsSkeleton } from "./loading/Skeletons";
import { Badge } from "./ui";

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
      <span className="text-xs">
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

function formatDay(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    { dateStyle: "medium", timeZone: "UTC" },
  ).format(new Date(`${date}T00:00:00Z`));
}

export type ActivityPageProps = {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (filter: ActivityFilter) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  onBack?: () => void;
  onOpenTransaction: (id: string) => void;
  itemsPickerHref: string;
  user: User;
};

export default function ActivityPage({
  store,
  filter,
  onFilterChange,
  dateRange,
  onDateRangeChange,
  onBack: _onBack,
  onOpenTransaction,
  itemsPickerHref,
  user,
}: ActivityPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [sort, setSort] = useState<ActivitySort>("newest");
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const today = getBusinessToday();

  // The API does the matching, so wait for a pause in typing before asking.
  useEffect(() => {
    const timer = setTimeout(() => setDebouncedSearch(search.trim()), 300);
    return () => clearTimeout(timer);
  }, [search]);

  // Staff only ever see their own operations and supervisors start from theirs
  // (the API enforces both); everyone else starts from all operators.
  const isStaff = user.role === "staff";
  const isSupervisor = user.role === "supervisor";
  const defaultUserId = isStaff || isSupervisor ? user.id : ALL_FILTER_VALUE;
  const effectiveUserId = isStaff
    ? user.id
    : filter.userId === ALL_FILTER_VALUE
      ? defaultUserId
      : filter.userId;
  const effectiveFilter: ActivityFilter = {
    ...filter,
    userId: effectiveUserId,
  };

  const {
    transactions,
    total,
    operationTotal,
    status,
    hasMore,
    isFetching,
    isFetchingMore,
    loadMore,
    retry,
    loadedRows,
  } = useActivityMovements(
    { filter: effectiveFilter, dateRange, sort, today, query: debouncedSearch },
    true,
  );
  const loading = status === "loading";
  // Filter and sort changes keep the previous rows on screen; the spinner only
  // appears when a refresh runs long enough to be worth showing.
  const refreshing = useDelayedLoading(
    isFetching && !loading && !isFetchingMore,
    300,
  );

  const handleFilterPatch = (patch: Partial<ActivityFilter>) => {
    const { userId: _ignored, ...allowed } = patch;
    onFilterChange({ ...filter, ...(isStaff ? allowed : patch) });
  };

  const handleResetAll = () => {
    onFilterChange({ ...defaultActivityFilter, userId: defaultUserId });
    onDateRangeChange({ from: "" });
    setSearch("");
  };

  const selectedItem =
    filter.itemIds.length > 0
      ? store.items.find((item) => item.id === filter.itemIds[0])
      : null;
  const selectedUser = store.users.find((u) => u.id === effectiveUserId);
  const selectedCategory =
    filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE
      ? store.categories.find((c) => c.id === filter.categoryId)
      : null;
  const selectedLocation =
    filter.locationId && filter.locationId !== ALL_FILTER_VALUE
      ? store.locations.find((l) => l.id === filter.locationId)
      : null;
  const selectedReason =
    filter.reasonId && filter.reasonId !== ALL_FILTER_VALUE
      ? store.reasons.find((r) => r.id === filter.reasonId)
      : null;

  const preset = activePreset(dateRange, today);
  const range = effectiveDateRange(dateRange, today);
  const dateIsDefault = preset === "today";

  const filterChips: EntityFilterChip[] = [];

  if (filter.types.length > 0) {
    filterChips.push({
      key: "type",
      label: `${t("filterByType")}: ${filter.types.map((type) => t(type)).join(locale === "fa" ? "، " : ", ")}`,
      onRemove: () => handleFilterPatch({ types: [] }),
    });
  }

  if (selectedCategory) {
    filterChips.push({
      key: "category",
      label: `${t("categories")}: ${localized(selectedCategory, locale)}`,
      onRemove: () => handleFilterPatch({ categoryId: ALL_FILTER_VALUE }),
    });
  }

  if (filter.itemIds.length > 0) {
    filterChips.push({
      key: "item",
      label:
        filter.itemIds.length === 1 && selectedItem
          ? `${t("filterByItem")}: ${localized(selectedItem, locale)}`
          : `${t("filterByItem")}: ${localizeDigits(String(filter.itemIds.length))}`,
      onRemove: () => handleFilterPatch({ itemIds: [] }),
    });
  }

  if (selectedLocation) {
    filterChips.push({
      key: "location",
      label: `${t("filterByLocation")}: ${localized(selectedLocation, locale)}`,
      onRemove: () => handleFilterPatch({ locationId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedReason) {
    filterChips.push({
      key: "reason",
      label: `${t("filterByReason")}: ${localized(selectedReason, locale)}`,
      onRemove: () => handleFilterPatch({ reasonId: ALL_FILTER_VALUE }),
    });
  }

  if (!isStaff && effectiveUserId !== defaultUserId) {
    filterChips.push({
      key: "user",
      label: `${t("filterByUser")}: ${selectedUser ? localized(selectedUser, locale) : effectiveUserId}`,
      onRemove: () => handleFilterPatch({ userId: defaultUserId }),
    });
  }

  if (!dateIsDefault) {
    filterChips.push({
      key: "date",
      label: `${t("date")}: ${
        range.all
          ? t("datePresetAll")
          : range.to && range.to !== range.from
            ? `${formatDay(range.from, locale)} ${t("rangeTo")} ${formatDay(range.to, locale)}`
            : formatDay(range.from, locale)
      }`,
      onRemove: () => onDateRangeChange({ from: "" }),
    });
  }

  const showAllTime = () => onDateRangeChange(presetRange("all", today));
  const operators = isStaff
    ? null
    : store.users.map((u) => ({ id: u.id, name: localized(u, locale) }));

  // Loading rows are rendered by the table itself so they match its columns.
  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: status === "error",
    isEmpty: !loading && transactions.length === 0,
    hasActiveFilters: filterChips.length > 0 || search.trim() !== "",
    loadErrorMessage: t("historyLoadFailed"),
    emptyMessage: t("noActivity"),
    emptyContent: (
      <span className="flex flex-col items-center gap-3 py-2">
        <span>{t("noActivityToday")}</span>
        <Button variant="outline" size="sm" onClick={showAllTime}>
          {t("showAllTime")}
        </Button>
      </span>
    ),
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
      {transactions.map((tx) => (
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

  const footer =
    status === "error" ? (
      <div className="pt-2">
        <Button variant="outline" onClick={retry}>
          {t("retry")}
        </Button>
      </div>
    ) : hasMore ? (
      <div className="flex flex-col items-center gap-2 pt-2">
        <span className="text-xs text-muted-foreground tabular-nums">
          {t("movementsShownRows")
            .replace("{shown}", formatNumber(loadedRows, locale))
            .replace("{total}", formatNumber(total, locale))}
        </span>
        <Button
          variant="outline"
          disabled={isFetchingMore}
          aria-busy={isFetchingMore || undefined}
          onClick={loadMore}
        >
          {isFetchingMore && <LoadingSpinner size="sm" className="me-2" />}
          {t("showMore")}
        </Button>
      </div>
    ) : null;

  return (
    // Pulls the toolbar up into the shell's top padding; the header already shows the title.
    <div className="page -mt-2 !pt-0 !pb-4">
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:sr-only"
        title={t("history")}
        description={`${formatNumber(operationTotal, locale)} ${t("transactions")}`}
        resultMeta={
          <span className="flex items-center gap-2 text-xs text-muted-foreground font-medium tabular-nums">
            {formatNumber(operationTotal, locale)} {t("transactions")}
            {refreshing && <LoadingSpinner size="sm" />}
          </span>
        }
        toolbar={
          <ListToolbar
            id="activity"
            search={{
              value: search,
              onChange: setSearch,
              placeholder: t("search"),
            }}
            sort={{
              options: [
                { value: "newest", label: t("sortNewest") },
                { value: "oldest", label: t("sortOldest") },
              ],
              value: sort,
              onChange: setSort,
            }}
            filter={{
              activeCount: filterChips.length,
              onReset: handleResetAll,
              resultCount: status === "ready" ? operationTotal : undefined,
              children: (
                <ActivityFilters
                  store={store}
                  filter={effectiveFilter}
                  onFilterChange={handleFilterPatch}
                  dateRange={dateRange}
                  onDateRangeChange={onDateRangeChange}
                  today={today}
                  operators={operators}
                  allowAllOperators={!isSupervisor}
                  itemsPickerHref={itemsPickerHref}
                />
              ),
            }}
          />
        }
        footer={footer}
      >
        <EntityDataTable
          colSpan={6}
          state={queryState}
          header={tableHeader}
          mobile={loading ? <MobileRowsSkeleton /> : mobileList}
        >
          {loading ? (
            <TableRowsSkeleton
              widths={["w-28", "w-20", "w-3/5", "w-2/5", "w-24", "w-12"]}
            />
          ) : null}
          {transactions.map((tx) => {
            const operator = store.users.find((u) => u.id === tx.userId);
            return (
              <TableRow
                key={tx.id}
                tabIndex={0}
                role="button"
                aria-label={`${t(tx.type)}, ${formatDate(tx.createdAt, locale)}${
                  operator ? `, ${localized(operator, locale)}` : ""
                }`}
                className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                onClick={() => onOpenTransaction(tx.id)}
                onKeyDown={(event) => {
                  if (!rowKeyActivates(event)) return;
                  event.preventDefault();
                  onOpenTransaction(tx.id);
                }}
              >
                <TableCell className="py-3 px-4 text-xs tabular-nums text-muted-foreground whitespace-nowrap">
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
                  {operator ? localized(operator, locale) : "—"}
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
