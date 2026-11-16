"use client";

import {
  Button,
  EntityBrowser,
  type EntityFilterChip,
  type EntityListQueryState,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useMemo, useState } from "react";
import { countLabel } from "../lib/count-label";
import {
  type ActivitySort,
  activityListQuery,
  useActivityMovements,
} from "../lib/data/activity";
import {
  NAME_PLACEHOLDER_CLASS,
  transactionNameRefs,
} from "../lib/data/activity-lookups";
import {
  type NameLookup,
  useCategories,
  useItem,
  useLocation,
  useNames,
} from "../lib/data/inventory-lookups";
import type { DateRange } from "../lib/date-filter";
import {
  activePreset,
  effectiveDateRange,
  getBusinessToday,
  presetRange,
} from "../lib/date-presets";
import { formatNumber } from "../lib/format";
import { formatDateTime } from "../lib/format-date";
import { type Locale, useI18n } from "../lib/i18n";
import { type ListEmptyState, type ListLabels, ListResults } from "../lib/list";
import { localizedName } from "../lib/localized-name";
import { actionMeta } from "../lib/operations";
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
import AdaptiveEntityTable from "./AdaptiveEntityTable";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import ListToolbar from "./ListToolbar";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import { MobileRowsSkeleton } from "./loading/Skeletons";
import { ToneBadge } from "./ui";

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
  names,
}: {
  transaction: Transaction;
  store: Store;
  names: NameLookup;
}) {
  const { locale } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return <span>—</span>;

  const fromLoc = firstLine.from ? names.location(firstLine.from) : undefined;
  const toLoc = firstLine.to ? names.location(firstLine.to) : undefined;
  const reason = firstLine.reasonId
    ? store.reasons.find((r) => r.id === firstLine.reasonId)
    : undefined;
  // Only a location still being fetched shows a placeholder; a name that never
  // resolves falls through to the summary built from what is known.
  const pending =
    names.status === "loading" &&
    ((firstLine.from && !fromLoc) || (firstLine.to && !toLoc));
  if (pending)
    return <span className={NAME_PLACEHOLDER_CLASS} aria-hidden="true" />;

  if (transaction.type === "transfer" && fromLoc && toLoc) {
    return (
      <span className="text-xs">
        {localizedName(fromLoc, locale)} → {localizedName(toLoc, locale)}
      </span>
    );
  }

  if (transaction.type === "receive" && toLoc) {
    return <span>{localizedName(toLoc, locale)}</span>;
  }

  if (fromLoc) {
    return (
      <span>
        {localizedName(fromLoc, locale)}
        {reason ? ` (${localizedName(reason, locale)})` : ""}
      </span>
    );
  }

  return reason ? <span>{localizedName(reason, locale)}</span> : <span>—</span>;
}

export function ActivityItemSummary({
  transaction,
  names,
}: {
  transaction: Transaction;
  names: NameLookup;
}) {
  const { locale, t } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return null;
  const item = names.item(firstLine.itemId);
  const extraLines = transaction.lines.length - 1;
  const quantity = formatNumber(firstLine.quantity, locale);
  const extra = extraLines > 0 ? ` +${formatNumber(extraLines, locale)}` : "";

  if (!item) {
    // Still loading: placeholder. Never resolved (deleted or foreign): dash.
    if (names.status === "loading") {
      return (
        <small>
          <span className={NAME_PLACEHOLDER_CLASS} aria-hidden="true" />{" "}
          {quantity}
          {extra}
        </small>
      );
    }
    return (
      <small>
        — {quantity}
        {extra}
      </small>
    );
  }

  return (
    <small>
      {localizedName(item, locale)} {quantity} {t(item.unit)}
      {extra}
    </small>
  );
}

export function ActivityRow({
  transaction,
  names,
  operatorName,
  onOpen,
  detailed = false,
}: {
  transaction: Transaction;
  names: NameLookup;
  operatorName: string | undefined;
  onOpen: () => void;
  detailed?: boolean;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  return (
    <Row
      chevron
      className="cursor-pointer"
      onPress={onOpen}
      leading={
        <span className={`activity-row__icon action-card--${meta.tone}`}>
          <Icon name={meta.icon} />
        </span>
      }
      trailing={
        detailed && transaction.flagged ? (
          <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
        ) : undefined
      }
    >
      <div className="min-w-0 space-y-0.5">
        <strong className="block text-sm font-semibold">
          {t(transaction.type)}
        </strong>
        {detailed && (
          <ActivityItemSummary transaction={transaction} names={names} />
        )}
        <small className="block text-xs text-muted-foreground">
          {operatorName ?? "—"} ·{" "}
          {formatDateTime(transaction.createdAt, locale)}
        </small>
      </div>
    </Row>
  );
}

/**
 * Tablet/mobile card for one operation batch: type badge, item summary,
 * movement arrow and the operator with the localized (Jalali on `fa`) date.
 */
export function ActivityCard({
  transaction,
  names,
  store,
  operatorName,
  onOpen,
}: {
  transaction: Transaction;
  names: NameLookup;
  store: Store;
  operatorName: string | undefined;
  onOpen: () => void;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];

  return (
    <Row
      chevron
      className="cursor-pointer"
      onPress={onOpen}
      leading={
        <span className={`activity-row__icon action-card--${meta.tone}`}>
          <Icon name={meta.icon} />
        </span>
      }
    >
      <div className="min-w-0 space-y-1">
        <div className="flex flex-wrap items-center gap-1.5">
          <ToneBadge tone={actionToneMap[transaction.type]}>
            {t(transaction.type)}
          </ToneBadge>
          {transaction.flagged && (
            <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
          )}
        </div>
        <ActivityItemSummary transaction={transaction} names={names} />
        <small className="block text-xs text-muted-foreground">
          <TransactionMovementSummary
            transaction={transaction}
            store={store}
            names={names}
          />
        </small>
        <small className="block text-xs text-muted-foreground">
          {operatorName ?? "—"} ·{" "}
          {formatDateTime(transaction.createdAt, locale)}
        </small>
      </div>
    </Row>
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

  const listQuery = activityListQuery({
    filter: effectiveFilter,
    dateRange,
    sort,
    today,
    query: debouncedSearch,
  });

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
    operatorNames,
  } = useActivityMovements(listQuery, true);
  // Names for the loaded rows only; the rows already carry operator names.
  const nameRefs = useMemo(
    () => transactionNameRefs(transactions),
    [transactions],
  );
  const names = useNames(nameRefs);
  const operatorLabel = (userId: string): string | undefined =>
    userId === user.id
      ? localizedName(user, locale)
      : operatorNames.get(userId);
  const loading = status === "loading";
  // A same-query refresh keeps the rows on screen; the spinner only appears
  // when it runs long enough to be worth showing. Filter changes are a new
  // query, so they start from an empty accumulator instead.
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

  // Labels for the active filter chips come from the server by id; a filter
  // whose name never resolves keeps its chip with a dash.
  const singleItem = useItem(
    filter.itemIds.length === 1 ? (filter.itemIds[0] ?? "") : "",
  );
  const categories = useCategories();
  const selectedCategory =
    filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE
      ? categories.data?.find((c) => c.id === filter.categoryId)
      : undefined;
  const selectedLocationId =
    filter.locationId && filter.locationId !== ALL_FILTER_VALUE
      ? filter.locationId
      : "";
  const selectedLocation = useLocation(selectedLocationId);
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
      label: `${t("filterByType")}: ${filter.types.map((type) => t(type)).join(t("listSeparator"))}`,
      onRemove: () => handleFilterPatch({ types: [] }),
    });
  }

  if (selectedCategory) {
    filterChips.push({
      key: "category",
      label: `${t("categories")}: ${localizedName(selectedCategory, locale)}`,
      onRemove: () => handleFilterPatch({ categoryId: ALL_FILTER_VALUE }),
    });
  }

  if (filter.itemIds.length > 0) {
    filterChips.push({
      key: "item",
      label:
        filter.itemIds.length === 1 && singleItem.data
          ? `${t("filterByItem")}: ${localizedName(singleItem.data, locale)}`
          : `${t("filterByItem")}: ${localizeDigits(String(filter.itemIds.length))} ${countLabel("item", filter.itemIds.length, t)}`,
      onRemove: () => handleFilterPatch({ itemIds: [] }),
    });
  }

  if (selectedLocationId) {
    filterChips.push({
      key: "location",
      label: `${t("filterByLocation")}: ${selectedLocation.data ? localizedName(selectedLocation.data, locale) : "—"}`,
      onRemove: () => handleFilterPatch({ locationId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedReason) {
    filterChips.push({
      key: "reason",
      label: `${t("filterByReason")}: ${localizedName(selectedReason, locale)}`,
      onRemove: () => handleFilterPatch({ reasonId: ALL_FILTER_VALUE }),
    });
  }

  if (!isStaff && effectiveUserId !== defaultUserId) {
    filterChips.push({
      key: "user",
      label: `${t("filterByUser")}: ${operatorLabel(effectiveUserId) ?? "—"}`,
      onRemove: () => handleFilterPatch({ userId: defaultUserId }),
    });
  }

  const showAllTime = () => onDateRangeChange(presetRange("all", today));

  // Only filters the viewer picked count toward the filter badge; the period
  // chip below is always shown so an empty result can be traced to it.
  const activeFilterCount = filterChips.length + (dateIsDefault ? 0 : 1);
  // The default period (no range in the URL means today) is labelled and
  // removed like "show all times", so the chip never hides what is applied.
  filterChips.push({
    key: "date",
    label: `${t("date")}: ${
      dateIsDefault
        ? t("datePresetToday")
        : range.all
          ? t("datePresetAll")
          : range.to && range.to !== range.from
            ? `${formatDay(range.from, locale)} ${t("rangeTo")} ${formatDay(range.to, locale)}`
            : formatDay(range.from, locale)
    }`,
    onRemove: dateIsDefault
      ? showAllTime
      : () => onDateRangeChange({ from: "" }),
  });

  // The shared list owns empty, error and load-more states; the table only
  // renders the grouped operations it is given.
  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    loadErrorMessage: t("historyLoadFailed"),
    emptyMessage: t("noActivity"),
  };

  const emptyState: ListEmptyState = {
    none: (
      <span className="flex flex-col items-center gap-3 py-2">
        <span>{t("noActivityToday")}</span>
        <Button variant="outline" size="sm" onClick={showAllTime}>
          {t("showAllTime")}
        </Button>
      </span>
    ),
    noMatch: (
      <span className="flex flex-col items-center gap-3 py-2">
        <span>{t("noOperationsFound")}</span>
        <span className="flex flex-wrap items-center justify-center gap-2">
          <Button
            variant="outline"
            size="sm"
            className="min-h-11"
            onClick={showAllTime}
          >
            {t("showAllTime")}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="min-h-11"
            onClick={handleResetAll}
          >
            {t("clearAllFilters")}
          </Button>
        </span>
      </span>
    ),
    pageEmpty: <span>{t("noActivity")}</span>,
  };

  // A failed request is not an empty ledger: until it succeeds, the header
  // shows a dash instead of counting zero operations.
  const totalLabel =
    status === "error"
      ? "—"
      : `${formatNumber(operationTotal, locale)} ${countLabel("operation", operationTotal, t)}`;

  const labels: ListLabels = {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("pageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{total}", localizeDigits(String(of))),
    showing: (_from, to, total) =>
      `${t("showingRows")
        .replace("{to}", localizeDigits(String(to)))
        .replace(
          "{total}",
          localizeDigits(String(total)),
        )} ${countLabel("row", total, t)}`,
    loadMore: t("paginationLoadMore"),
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

  return (
    // Pulls the toolbar up into the shell's top padding; the header already shows the title.
    <div className="page -mt-2 !pt-0 !pb-4">
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:sr-only"
        aria-label={t("history")}
        resultMeta={
          <span className="flex items-center gap-2 text-xs text-muted-foreground font-medium tabular-nums">
            {totalLabel}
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
              activeCount: activeFilterCount,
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
                  showOperators={!isStaff}
                  selectedOperatorName={operatorLabel(effectiveUserId)}
                  allowAllOperators={!isSupervisor}
                  itemsPickerHref={itemsPickerHref}
                />
              ),
            }}
            chips={
              filterChips.length > 0
                ? filterChips.map((chip) => ({
                    id: chip.key,
                    label: chip.label,
                    onRemove: chip.onRemove,
                  }))
                : undefined
            }
            onClearChips={filterChips.length > 1 ? handleResetAll : undefined}
          />
        }
      >
        {loading && transactions.length === 0 ? (
          <AdaptiveEntityTable
            colSpan={6}
            state={{ ...tableState, isLoading: true }}
            header={tableHeader}
            mobile={<MobileRowsSkeleton />}
          >
            {null}
          </AdaptiveEntityTable>
        ) : null}

        <ListResults<Transaction, ActivitySort>
          mode="load-more"
          storageKey="activity.ledger"
          pageSize={listQuery.size}
          query={listQuery}
          total={total}
          status={status}
          items={transactions}
          loadedCount={loadedRows}
          onPageChange={() => undefined}
          onSizeChange={() => undefined}
          onLoadMore={loadMore}
          hasMore={hasMore}
          emptyState={emptyState}
          labels={labels}
          errorState={
            <InlineLoadError message={t("historyLoadFailed")} onRetry={retry} />
          }
          renderItems={(items) => (
            <AdaptiveEntityTable
              colSpan={6}
              state={tableState}
              header={tableHeader}
              mobile={
                <div className="activity-list">
                  <RowList variant="flush">
                    {items.map((tx) => (
                      <ActivityCard
                        key={tx.id}
                        transaction={tx}
                        names={names}
                        store={store}
                        operatorName={operatorLabel(tx.userId)}
                        onOpen={() => onOpenTransaction(tx.id)}
                      />
                    ))}
                  </RowList>
                </div>
              }
            >
              {items.map((tx) => {
                const operator = operatorLabel(tx.userId);
                return (
                  <TableRow
                    key={tx.id}
                    className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                    onClick={() => onOpenTransaction(tx.id)}
                  >
                    <TableCell className="py-3 px-4 text-xs tabular-nums text-muted-foreground whitespace-nowrap">
                      {/* The row click above serves pointers; this button is the keyboard and AT action (Enter/Space click bubbles to the row). */}
                      <button
                        type="button"
                        aria-label={`${t(tx.type)}, ${formatDateTime(tx.createdAt, locale)}${
                          operator ? `, ${operator}` : ""
                        }`}
                        className="block w-full text-start tabular-nums rounded-md focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                      >
                        {formatDateTime(tx.createdAt, locale)}
                      </button>
                    </TableCell>
                    <TableCell className="py-3 px-4">
                      <ToneBadge tone={actionToneMap[tx.type]}>
                        {t(tx.type)}
                      </ToneBadge>
                    </TableCell>
                    <TableCell className="py-3 px-4 text-xs font-medium">
                      <ActivityItemSummary transaction={tx} names={names} />
                    </TableCell>
                    <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                      <TransactionMovementSummary
                        transaction={tx}
                        store={store}
                        names={names}
                      />
                    </TableCell>
                    <TableCell className="py-3 px-4 text-xs text-muted-foreground whitespace-nowrap">
                      {operator ?? "—"}
                    </TableCell>
                    <TableCell className="py-3 px-4 text-end whitespace-nowrap">
                      {tx.flagged && (
                        <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
                      )}
                    </TableCell>
                  </TableRow>
                );
              })}
            </AdaptiveEntityTable>
          )}
        />
      </EntityBrowser>
    </div>
  );
}

export { ActivityPage };
