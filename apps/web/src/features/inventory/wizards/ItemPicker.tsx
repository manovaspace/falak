"use client";

import { EmptyState, RowList } from "@manovaspace/ui";
import { Fragment, type ReactNode } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ListToolbar, { type SortOption } from "../../../components/ListToolbar";
import { PickerPagination } from "../../../components/PickerPagination";
import type { WizardItemsPage } from "../../../lib/data/wizard-queries";
import { useI18n } from "../../../lib/i18n";
import {
  type ItemPickerState,
  type ItemSort,
  PICKER_PAGE_SIZE,
  type StockFilter,
} from "../../../lib/item-picker";
import { singleField } from "../../../lib/list/filter-fields";
import type { Item } from "../../../lib/store";

export interface ItemPickerProps {
  id: string;
  /** The server page for the current picker request. */
  page: WizardItemsPage;
  state: ItemPickerState;
  onChange: (next: ItemPickerState) => void;
  sorts: ItemSort[];
  categories: SortOption<string>[];
  showStock?: boolean;
  renderItem: (item: Item) => ReactNode;
  /** Shown when the page has no rows. */
  emptyState?: ReactNode;
}

/**
 * Shared item list for wizards: search, category and stock filters and sort in
 * the standard ListToolbar, then server pages. Search, filters, sort and paging
 * all go to the server through `page`; selection lives with the caller, so it
 * survives every change of query, filter, sort or page.
 */
export function ItemPicker({
  id,
  page,
  state,
  onChange,
  sorts,
  categories,
  showStock = false,
  renderItem,
  emptyState,
}: ItemPickerProps) {
  const { t } = useI18n();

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

  const activeCount =
    (state.categoryId ? 1 : 0) + (showStock && state.stock !== "all" ? 1 : 0);

  // With stock first, mark where the zero-balance items start on this page.
  const showNoStockDivider =
    state.sort === "stockFirst" && state.stock === "all";
  const startsNoStock = (item: Item, previous: Item | undefined) =>
    showNoStockDivider &&
    isNoStock(item) &&
    (previous === undefined || !isNoStock(previous));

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
          resultCount: page.total,
          onReset: () => update({ categoryId: "", stock: "all" }),
          fields: [
            singleField<string>({
              id: "category",
              label: t("category"),
              options: categories,
              value: state.categoryId,
              allValue: "",
              onChange: (categoryId) => update({ categoryId }),
            }),
            ...(showStock
              ? [
                  singleField<StockFilter>({
                    id: "stock",
                    label: t("stockBalance"),
                    options: stockOptions,
                    value: state.stock,
                    allValue: "all",
                    onChange: (stock) => update({ stock }),
                  }),
                ]
              : []),
          ],
        }}
      />
      {page.status === "error" ? (
        <InlineLoadError message={t("listLoadFailed")} onRetry={page.retry} />
      ) : page.items.length > 0 ? (
        <RowList variant="inset" className="selection-list">
          {page.items.map((item, index) => (
            <Fragment key={item.id}>
              {startsNoStock(item, page.items[index - 1]) && (
                <li className="px-4 pt-3 pb-1 text-xs font-semibold text-muted-foreground list-none">
                  {t("noStockItems")}
                </li>
              )}
              {renderItem(item)}
            </Fragment>
          ))}
        </RowList>
      ) : page.status === "loading" ? (
        <EmptyState title={t("loading")} />
      ) : (
        (emptyState ?? <EmptyState title={t("noResults")} />)
      )}
      <PickerPagination
        page={state.page}
        total={page.total}
        pageSize={PICKER_PAGE_SIZE}
        onPageChange={(next) => onChange({ ...state, page: next })}
      />
    </>
  );
}

/** Zero or negative stock, as the stock-first order places them last. */
function isNoStock(item: Item): boolean {
  return item.stock !== undefined && item.stock <= 0;
}

export default ItemPicker;
