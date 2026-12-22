"use client";

import {
  Button,
  type EntityListQueryState,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import Link from "next/link";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../components/InlineLoadError";
import { LoadingSpinner } from "../../components/loading/LoadingSpinner";
import { MobileRowsSkeleton } from "../../components/loading/Skeletons";
import { AppListPage } from "../../components/page/AppListPage";
import { ToneBadge } from "../../components/ui";
import type { DateRange } from "../../lib/date-filter";
import { useI18n } from "../../lib/i18n";
import { type ListEmptyState, ListResults } from "../../lib/list";
import { transactionHref } from "../../lib/operations";
import type {
  ActivityFilter,
  InventoryTransaction,
  Store,
  User,
} from "../../lib/store";
import { formatDateTime } from "../../shared/format-date";
import { ActivityItemPicker } from "./ActivityItemPicker";
import {
  ActivityCard,
  ActivityItemSummary,
  actionToneMap,
  TransactionMovementSummary,
} from "./activity/ActivityRow";
import { useActivityPage } from "./activity/use-activity-page";
import type { ActivitySort } from "./model/activity";

export {
  ActivityCard,
  ActivityItemSummary,
  ActivityRow,
  actionToneMap,
  TransactionMovementSummary,
} from "./activity/ActivityRow";

export type ActivityPageProps = {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (filter: ActivityFilter) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  onBack?: () => void;
  onOpenTransaction: (id: string) => void;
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
  user,
}: ActivityPageProps) {
  const { locale, t } = useI18n();
  const {
    search,
    setSearch,
    sort,
    setSort,
    setFiltersOpen,
    itemPickerOpen,
    setItemPickerOpen,
    handleFilterPatch,
    handleResetAll,
    showAllTime,
    filterChips,
    filterFields,
    activeFilterCount,
    searchPlaceholder,
    labels,
    listQuery,
    transactions,
    total,
    operationTotal,
    status,
    hasMore,
    loadMore,
    retry,
    loadedRows,
    names,
    operatorLabel,
    loading,
    refreshing,
  } = useActivityPage({
    store,
    filter,
    onFilterChange,
    dateRange,
    onDateRangeChange,
    user,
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
          <Button variant="outline" size="touch" onClick={showAllTime}>
            {t("showAllTime")}
          </Button>
          <Button variant="ghost" size="touch" onClick={handleResetAll}>
            {t("clearAllFilters")}
          </Button>
        </span>
      </span>
    ),
    pageEmpty: <span>{t("noActivity")}</span>,
  };
  const headLabelClass =
    "block px-2 text-xs font-semibold text-muted-foreground";
  const tableHeader = (
    <TableHeader>
      <TableRow className="bg-surface-sunken/40">
        <TableHead className="w-40">
          <span className={headLabelClass}>{t("date")}</span>
        </TableHead>
        <TableHead className="w-28">
          <span className={headLabelClass}>{t("filterByType")}</span>
        </TableHead>
        <TableHead>
          <span className={headLabelClass}>{t("summary")}</span>
        </TableHead>
        <TableHead>
          <span className={headLabelClass}>{t("movement")}</span>
        </TableHead>
        <TableHead className="w-36">
          <span className={headLabelClass}>{t("operator")}</span>
        </TableHead>
        <TableHead className="w-24">
          <span className={`${headLabelClass} text-end`}>{t("status")}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  return (
    <AppListPage
      aria-label={t("history")}
      search={{
        id: "activity",
        placeholder: searchPlaceholder,
        value: search,
        onValueChange: setSearch,
      }}
      sort={{
        options: [
          { value: "newest", label: t("sortNewest") },
          { value: "oldest", label: t("sortOldest") },
        ],
        value: sort,
        onValueChange: (value) => setSort(value as ActivitySort),
      }}
      filters={{
        activeCount: activeFilterCount,
        resultCount: status === "ready" ? operationTotal : undefined,
        onOpenChange: setFiltersOpen,
        chips: filterChips.map((chip) => ({
          id: chip.key,
          label: chip.label,
          onRemove: chip.onRemove,
        })),
        onClearChips: filterChips.length > 1 ? handleResetAll : undefined,
        sheet: {
          fields: filterFields,
          onReset: handleResetAll,
          resetDisabled: activeFilterCount === 0,
        },
      }}
    >
      {refreshing && (
        <div className="flex justify-end">
          <LoadingSpinner size="sm" />
        </div>
      )}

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

      <ListResults<InventoryTransaction, ActivitySort>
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
              <div className="overflow-hidden">
                <RowList variant="flush">
                  {items.map((tx) => (
                    <ActivityCard
                      key={tx.id}
                      transaction={tx}
                      names={names}
                      store={store}
                      operatorName={operatorLabel(tx.userId)}
                      onOpen={() => onOpenTransaction(tx.id)}
                      href={transactionHref(tx.id)}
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
                  className="cursor-pointer"
                  onClick={() => onOpenTransaction(tx.id)}
                >
                  <TableCell>
                    <div className="px-2 py-1 text-xs text-muted-foreground">
                      <Link
                        href={transactionHref(tx.id)}
                        prefetch={false}
                        onClick={(event) => {
                          event.stopPropagation();
                          onOpenTransaction(tx.id);
                        }}
                        aria-label={`${t(tx.type)}, ${formatDateTime(tx.createdAt, locale)}${
                          operator ? `, ${operator}` : ""
                        }`}
                        className="block w-full text-start tabular-nums rounded-md hover:underline focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                      >
                        {formatDateTime(tx.createdAt, locale)}
                      </Link>
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="px-2 py-1">
                      <ToneBadge tone={actionToneMap[tx.type]}>
                        {t(tx.type)}
                      </ToneBadge>
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="px-2 py-1 text-xs font-medium">
                      <ActivityItemSummary transaction={tx} names={names} />
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="px-2 py-1 text-xs text-muted-foreground">
                      <TransactionMovementSummary
                        transaction={tx}
                        store={store}
                        names={names}
                      />
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="px-2 py-1 text-xs text-muted-foreground">
                      {operator ?? "—"}
                    </div>
                  </TableCell>
                  <TableCell>
                    <div className="px-2 py-1 text-end">
                      {tx.flagged && (
                        <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              );
            })}
          </AdaptiveEntityTable>
        )}
      />
      {itemPickerOpen && (
        <ActivityItemPicker
          selectedIds={filter.itemIds}
          categoryId={filter.categoryId}
          onClose={() => setItemPickerOpen(false)}
          onConfirm={(itemIds) => {
            handleFilterPatch({ itemIds });
            setItemPickerOpen(false);
          }}
        />
      )}
    </AppListPage>
  );
}

export { ActivityPage };
