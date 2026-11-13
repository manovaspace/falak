"use client";

import { EntityPagination, RowList } from "@manovaspace/ui";
import { Fragment, type ReactNode } from "react";
import { useI18n } from "../../lib/i18n";
import {
  applyItemPicker,
  type CountFilter,
  type ItemPickerState,
  type ItemSort,
  type PickerRow,
  pageOf,
  type StockFilter,
} from "../../lib/item-picker";
import ListToolbar, {
  FilterGroup,
  FilterMultiGroup,
  type SortOption,
} from "../ListToolbar";
import { EmptyPanel } from "../ui";

export interface ItemPickerProps<T extends PickerRow> {
  id: string;
  rows: readonly T[];
  state: ItemPickerState;
  onChange: (next: ItemPickerState) => void;
  sorts: ItemSort[];
  categories: SortOption<string>[];
  showStock?: boolean;
  showCount?: boolean;
  pageSize?: number;
  renderItem: (row: T) => ReactNode;
  emptyState?: ReactNode;
}

/**
 * Shared item list for wizards: search, category/stock/count filters and sort
 * in the standard ListToolbar, then pages. Selection lives with the caller, so
 * it survives every change of query, filter, sort or page.
 */
export function ItemPicker<T extends PickerRow>({
  id,
  rows,
  state,
  onChange,
  sorts,
  categories,
  showStock = false,
  showCount = false,
  pageSize = 10,
  renderItem,
  emptyState,
}: ItemPickerProps<T>) {
  const { locale, t, localizeDigits } = useI18n();
  const matching = applyItemPicker(rows, state, locale);
  const pageView = pageOf(matching, state.page, pageSize);

  // Any change to the list starts again from the first page.
  const update = (patch: Partial<ItemPickerState>) =>
    onChange({ ...state, page: 1, ...patch });

  const sortLabels: Record<ItemSort, string> = {
    nameAsc: t("sortNameAsc"),
    stockFirst: t("sortStockFirst"),
    stockHigh: t("sortStockHigh"),
  };
  const sortOptions = sorts.map((value) => ({
    value,
    label: sortLabels[value],
  }));
  const stockOptions: SortOption<StockFilter>[] = [
    { value: "all", label: t("allItems") },
    { value: "inStock", label: t("inStock") },
    { value: "outOfStock", label: t("outOfStock") },
  ];
  const countOptions: SortOption<CountFilter>[] = [
    { value: "all", label: t("allItems") },
    { value: "counted", label: t("counted") },
    { value: "uncounted", label: t("notCounted") },
  ];

  const activeCount =
    (state.categoryIds.length > 0 ? 1 : 0) +
    (showStock && state.stock !== "all" ? 1 : 0) +
    (showCount && state.count !== "all" ? 1 : 0);

  // With stock first, mark where the zero-balance items start on this page.
  const showNoStockDivider =
    state.sort === "stockFirst" && state.stock === "all";
  const startsNoStock = (row: T, previous: T | undefined) =>
    showNoStockDivider &&
    row.balance === 0 &&
    (previous === undefined || previous.balance !== 0);

  return (
    <>
      <ListToolbar
        id={id}
        search={{
          value: state.query,
          onChange: (query) => update({ query }),
          placeholder: t("searchItems"),
        }}
        sort={
          sorts.length > 1
            ? {
                options: sortOptions,
                value: state.sort,
                onChange: (sort) => update({ sort }),
              }
            : undefined
        }
        filter={{
          activeCount,
          resultCount: matching.length,
          onReset: () =>
            update({ categoryIds: [], stock: "all", count: "all" }),
          children: (
            <>
              <FilterMultiGroup
                label={t("category")}
                options={categories}
                values={state.categoryIds}
                onChange={(categoryIds) => update({ categoryIds })}
              />
              {showStock && (
                <FilterGroup
                  label={t("stockBalance")}
                  options={stockOptions}
                  value={state.stock}
                  onChange={(stock) => update({ stock })}
                />
              )}
              {showCount && (
                <FilterGroup
                  label={t("countStatus")}
                  options={countOptions}
                  value={state.count}
                  onChange={(count) => update({ count })}
                />
              )}
            </>
          ),
        }}
      />
      {pageView.rows.length > 0 ? (
        <RowList variant="inset" className="selection-list">
          {pageView.rows.map((row, index) => (
            <Fragment key={row.id}>
              {startsNoStock(row, pageView.rows[index - 1]) && (
                <li className="px-4 pt-3 pb-1 text-xs font-semibold text-muted-foreground list-none">
                  {t("noStockItems")}
                </li>
              )}
              {renderItem(row)}
            </Fragment>
          ))}
        </RowList>
      ) : (
        (emptyState ?? <EmptyPanel title={t("noResults")} />)
      )}
      {pageView.totalPages > 1 && (
        <EntityPagination
          page={pageView.page}
          totalPages={pageView.totalPages}
          prevLabel={t("paginationPrevious")}
          nextLabel={t("paginationNext")}
          pageOf={({ page: p, total: tot }) =>
            t("pageOf")
              .replace("{page}", localizeDigits(String(p)))
              .replace("{total}", localizeDigits(String(tot)))
          }
          onPageChange={(page) => onChange({ ...state, page })}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
        />
      )}
    </>
  );
}

export default ItemPicker;
