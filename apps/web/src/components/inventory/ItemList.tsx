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
          colSpan={stockVisible ? 3 : 1}
          state={{
            isLoading: false,
            isError: false,
            isEmpty: false,
            loadErrorMessage: t("noResults"),
            emptyMessage: t("noItemsYet"),
          }}
          header={
            <TableHeader>
              <TableRow className="border-b border-border hover:bg-transparent">
                <TableHead className="h-10 px-3 text-xs font-medium text-muted-foreground text-start">
                  {t("item")}
                </TableHead>
                {stockVisible && (
                  <TableHead className="h-10 px-3 text-xs font-medium text-muted-foreground text-end">
                    {t("totalStock")}
                  </TableHead>
                )}
                {stockVisible && (
                  <TableHead className="h-10 px-3 text-xs font-medium text-muted-foreground text-start">
                    {t("status")}
                  </TableHead>
                )}
              </TableRow>
            </TableHeader>
          }
          mobile={
            <div className="overflow-hidden rounded-xl border border-border bg-card divide-y divide-border max-md:border-0 max-md:rounded-none">
              {rows.map((item) => {
                const category = stock.categories.find(
                  (c) => c.id === item.categoryId,
                );
                return (
                  <button
                    type="button"
                    key={item.id}
                    data-row-id={item.id}
                    className="w-full min-h-[64px] px-3 py-2 flex items-center justify-between text-start transition-colors hover:bg-muted/50 active:bg-muted focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                    onClick={() => onOpenItem(item.id)}
                  >
                    <div className="flex items-center gap-3 min-w-0">
                      <ItemAvatar item={item} size={48} />
                      <div className="flex flex-col min-w-0">
                        <span className="font-semibold text-sm text-foreground truncate">
                          {localized(item, locale)}
                        </span>
                        <div className="flex items-center gap-1.5 text-xs text-muted-foreground truncate">
                          {category && (
                            <span className="truncate">
                              {localized(category, locale)}
                            </span>
                          )}
                          {category && stockVisible && <span>·</span>}
                          {stockVisible && (
                            <StockStatusBadge
                              status={stockStatus(stock, item)}
                              variant="dot"
                            />
                          )}
                        </div>
                      </div>
                    </div>
                    {stockVisible && (
                      <div className="flex flex-col items-end shrink-0 ms-3 text-end">
                        <span className="text-base font-bold tabular-nums text-foreground">
                          {formatNumber(itemBalance(stock, item.id), locale)}
                        </span>
                        <span className="text-[11px] text-muted-foreground">
                          {t(item.unit)}
                        </span>
                      </div>
                    )}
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
                className="h-[52px] cursor-pointer border-b border-border hover:bg-muted/50 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                onClick={() => onOpenItem(item.id)}
                onKeyDown={(event) => {
                  if (!rowKeyActivates(event)) return;
                  event.preventDefault();
                  onOpenItem(item.id);
                }}
              >
                <TableCell className="py-2.5 px-3">
                  <div className="flex items-center gap-3 min-w-0">
                    <ItemAvatar item={item} size={40} />
                    <div className="flex flex-col min-w-0">
                      <span className="font-semibold text-sm text-foreground truncate">
                        {localized(item, locale)}
                      </span>
                      {category && (
                        <span className="text-xs text-muted-foreground truncate">
                          {localized(category, locale)}
                        </span>
                      )}
                    </div>
                  </div>
                </TableCell>
                {stockVisible && (
                  <TableCell className="py-2.5 px-3 text-end text-xs font-semibold tabular-nums text-foreground">
                    {formatNumber(itemBalance(stock, item.id), locale)}{" "}
                    <span className="font-normal text-muted-foreground">
                      {t(item.unit)}
                    </span>
                  </TableCell>
                )}
                {stockVisible && (
                  <TableCell className="py-2.5 px-3">
                    <StockStatusBadge status={stockStatus(stock, item)} />
                  </TableCell>
                )}
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      )}
    />
  );
}
