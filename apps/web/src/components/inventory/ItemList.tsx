"use client";

import { TableCell, TableHead, TableHeader, TableRow } from "@manovaspace/ui";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import {
  DEFAULT_INVENTORY_STATUS,
  type InventoryItemSort,
  type InventoryListState,
} from "../../lib/inventory-list";
import { localized } from "../../lib/inventory-view";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type PageSize,
} from "../../lib/list";
import { rowKeyActivates } from "../../lib/row-key-activates";
import {
  type Item,
  itemBalance,
  type StockView,
  stockStatus,
} from "../../lib/store";
import AdaptiveEntityTable from "../AdaptiveEntityTable";
import Icon from "../Icon";
import { InlineLoadError } from "../InlineLoadError";
import { ItemAvatar } from "../ItemAvatar";
import { StockStatusBadge } from "./StockStatusBadge";

export function ItemList({
  items,
  total,
  status,
  list,
  itemsList,
  stockVisible,
  stock,
  labels,
  emptyState,
  onOpenItem,
  onPageChange,
  onSizeChange,
  onRetry,
}: {
  items: Item[];
  total: number;
  status: "loading" | "ready" | "error";
  list: InventoryListState;
  itemsList: InventoryListState;
  stockVisible: boolean;
  stock: StockView;
  labels: ListLabels;
  emptyState: ListEmptyState;
  onOpenItem: (itemId: string) => void;
  onPageChange: (page: number) => void;
  onSizeChange: (size: PageSize) => void;
  onRetry: () => void;
}) {
  const { locale, t } = useI18n();

  return (
    <ListResults<Item, InventoryItemSort>
      mode="pages"
      storageKey="inventory.items"
      pageSize={list.size}
      query={{
        page: list.page,
        size: list.size,
        q: list.q,
        filters:
          itemsList.status === DEFAULT_INVENTORY_STATUS
            ? {}
            : { status: itemsList.status },
        sort: itemsList.itemSort,
      }}
      total={total}
      status={status}
      items={items}
      onPageChange={onPageChange}
      onSizeChange={onSizeChange}
      onLoadMore={() => undefined}
      hasMore={false}
      emptyState={emptyState}
      labels={labels}
      errorState={
        <InlineLoadError message={t("loadFailed")} onRetry={onRetry} />
      }
      renderItems={(rows) => (
        <AdaptiveEntityTable
          colSpan={stockVisible ? 5 : 3}
          state={{
            isLoading: false,
            isError: false,
            isEmpty: false,
            loadErrorMessage: t("noResults"),
            emptyMessage: t("noItemsYet"),
          }}
          header={
            <TableHeader>
              <TableRow className="border-b border-border bg-muted/40 hover:bg-muted/40">
                <TableHead className="py-2.5 px-4 text-xs font-semibold">
                  {t("item")}
                </TableHead>
                <TableHead className="py-2.5 px-4 text-xs font-semibold">
                  {t("category")}
                </TableHead>
                {stockVisible && (
                  <TableHead className="py-2.5 px-4 text-xs font-semibold">
                    {t("totalStock")}
                  </TableHead>
                )}
                {stockVisible && (
                  <TableHead className="py-2.5 px-4 text-xs font-semibold">
                    {t("status")}
                  </TableHead>
                )}
                <TableHead className="py-2.5 px-4 text-xs font-semibold w-10 text-end">
                  <span className="sr-only">›</span>
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <div className="entity-list inventory-list">
              {rows.map((item) => {
                const category = stock.categories.find(
                  (c) => c.id === item.categoryId,
                );
                return (
                  <button
                    type="button"
                    key={item.id}
                    data-row-id={item.id}
                    className="entity-card"
                    onClick={() => onOpenItem(item.id)}
                  >
                    <ItemAvatar item={item} />
                    <span className="entity-card__copy">
                      <strong>{localized(item, locale)}</strong>
                      {category && <small>{localized(category, locale)}</small>}
                    </span>
                    {stockVisible && (
                      <>
                        <span className="balance-value">
                          <strong>
                            {formatNumber(itemBalance(stock, item.id), locale)}
                          </strong>
                          <small>{t(item.unit)}</small>
                        </span>
                        <StockStatusBadge status={stockStatus(stock, item)} />
                      </>
                    )}
                    <Icon name="chevron" />
                  </button>
                );
              })}
            </div>
          }
        >
          {rows.map((item) => {
            const category = stock.categories.find(
              (c) => c.id === item.categoryId,
            );
            return (
              <TableRow
                key={item.id}
                data-row-id={item.id}
                tabIndex={0}
                role="button"
                aria-label={`${localized(item, locale)}, ${formatNumber(itemBalance(stock, item.id), locale)} ${t(item.unit)}`}
                className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                onClick={() => onOpenItem(item.id)}
                onKeyDown={(event) => {
                  if (!rowKeyActivates(event)) return;
                  event.preventDefault();
                  onOpenItem(item.id);
                }}
              >
                <TableCell className="py-3 px-4">
                  <div className="flex items-center gap-3">
                    <ItemAvatar item={item} />
                    <span className="font-semibold text-sm text-foreground">
                      {localized(item, locale)}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                  {category ? localized(category, locale) : "—"}
                </TableCell>
                {stockVisible && (
                  <TableCell className="py-3 px-4 text-xs font-semibold tabular-nums text-foreground">
                    {formatNumber(itemBalance(stock, item.id), locale)}{" "}
                    <span className="font-normal text-muted-foreground">
                      {t(item.unit)}
                    </span>
                  </TableCell>
                )}
                {stockVisible && (
                  <TableCell className="py-3 px-4">
                    <StockStatusBadge status={stockStatus(stock, item)} />
                  </TableCell>
                )}
                <TableCell className="py-3 px-4 text-end text-muted-foreground">
                  <Icon name="chevron" />
                </TableCell>
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      )}
    />
  );
}
