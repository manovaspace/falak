"use client";

import {
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ItemAvatar } from "../../components/ItemAvatar";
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
import type { Item, NamedEntity } from "../../lib/store";
import { formatNumber } from "../../shared/format";
import { stockBadgeStatus } from "./model/detail";
import { StockStatusBadge } from "./StockStatusBadge";

export function ItemList({
  items,
  total,
  status,
  list,
  itemsList,
  stockVisible,
  categories,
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
  /** Full category reference list, used for each row's category name. */
  categories: readonly NamedEntity[];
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
              <TableRow className="border-border hover:bg-transparent">
                <TableHead>
                  <span className="block px-1 text-xs text-muted-foreground">
                    {t("item")}
                  </span>
                </TableHead>
                {stockVisible && (
                  <TableHead>
                    <span className="block px-1 text-xs text-muted-foreground text-end">
                      {t("totalStock")}
                    </span>
                  </TableHead>
                )}
                {stockVisible && (
                  <TableHead>
                    <span className="block px-1 text-xs text-muted-foreground">
                      {t("status")}
                    </span>
                  </TableHead>
                )}
              </TableRow>
            </TableHeader>
          }
          mobile={
            <RowList variant="flush">
              {rows.map((item) => {
                const category = categories.find(
                  (c) => c.id === item.categoryId,
                );
                const badge = stockBadgeStatus(item.stockStatus);
                return (
                  <Row
                    key={item.id}
                    data-row-id={item.id}
                    onPress={() => onOpenItem(item.id)}
                    leading={<ItemAvatar item={item} size={48} />}
                    trailing={
                      stockVisible && item.stock !== undefined ? (
                        <div className="flex flex-col items-end shrink-0 ms-3 text-end">
                          <span className="text-base font-bold tabular-nums text-foreground">
                            {formatNumber(item.stock, locale)}
                          </span>
                          <span className="text-xs text-muted-foreground">
                            {t(item.unit)}
                          </span>
                        </div>
                      ) : undefined
                    }
                  >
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
                        {category && badge && <span>·</span>}
                        {stockVisible && badge && (
                          <StockStatusBadge status={badge} variant="dot" />
                        )}
                      </div>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          }
        >
          {rows.map((item) => {
            const category = categories.find((c) => c.id === item.categoryId);
            const badge = stockBadgeStatus(item.stockStatus);
            return (
              <TableRow
                key={item.id}
                data-row-id={item.id}
                className="h-13 cursor-pointer border-border"
                onClick={() => onOpenItem(item.id)}
              >
                <TableCell>
                  <div className="py-0.5 px-1">
                    {/* The row click above serves pointers; this button is the keyboard and AT action (Enter/Space click bubbles to the row). */}
                    <button
                      type="button"
                      className="flex items-center gap-3 min-w-0 w-full text-start rounded-md focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                    >
                      <ItemAvatar item={item} size={40} />
                      <span className="flex flex-col min-w-0">
                        <span className="font-semibold text-sm text-foreground truncate">
                          {localized(item, locale)}
                        </span>
                        {category && (
                          <span className="text-xs text-muted-foreground truncate">
                            {localized(category, locale)}
                          </span>
                        )}
                      </span>
                    </button>
                  </div>
                </TableCell>
                {stockVisible && (
                  <TableCell>
                    <div className="py-0.5 px-1 text-end text-xs font-semibold tabular-nums text-foreground">
                      {item.stock !== undefined && (
                        <>
                          {formatNumber(item.stock, locale)}{" "}
                          <span className="font-normal text-muted-foreground">
                            {t(item.unit)}
                          </span>
                        </>
                      )}
                    </div>
                  </TableCell>
                )}
                {stockVisible && (
                  <TableCell>
                    <div className="py-0.5 px-1">
                      {badge && <StockStatusBadge status={badge} />}
                    </div>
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
