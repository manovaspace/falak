"use client";

import { TableCell, TableHead, TableHeader, TableRow } from "@manovaspace/ui";
import { countLabel } from "../../lib/count-label";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import type {
  InventoryListState,
  InventoryLocationSort,
} from "../../lib/inventory-list";
import { localized } from "../../lib/inventory-view";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type PageSize,
} from "../../lib/list";
import { rowKeyActivates } from "../../lib/row-key-activates";
import { itemBalance, type NamedEntity, type StockView } from "../../lib/store";
import AdaptiveEntityTable from "../AdaptiveEntityTable";
import Icon from "../Icon";
import { InlineLoadError } from "../InlineLoadError";

export function LocationList({
  locations,
  total,
  status,
  list,
  stock,
  labels,
  emptyState,
  onOpenLocation,
  onPageChange,
  onSizeChange,
  onRetry,
}: {
  locations: NamedEntity[];
  total: number;
  status: "loading" | "ready" | "error";
  list: InventoryListState;
  stock: StockView;
  labels: ListLabels;
  emptyState: ListEmptyState;
  onOpenLocation: (locationId: string) => void;
  onPageChange: (page: number) => void;
  onSizeChange: (size: PageSize) => void;
  onRetry: () => void;
}) {
  const { locale, t } = useI18n();

  const itemCount = (locationId: string) =>
    stock.items.filter((item) => itemBalance(stock, item.id, locationId) !== 0)
      .length;

  return (
    <ListResults<NamedEntity, InventoryLocationSort>
      mode="pages"
      storageKey="inventory.locations"
      pageSize={list.size}
      query={{
        page: list.page,
        size: list.size,
        q: list.q,
        filters: {},
        sort: list.locationSort,
      }}
      total={total}
      status={status}
      items={locations}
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
          colSpan={2}
          state={{
            isLoading: false,
            isError: false,
            isEmpty: false,
            loadErrorMessage: t("noResults"),
            emptyMessage: t("noLocationsYet"),
          }}
          header={
            <TableHeader>
              <TableRow className="border-b border-border hover:bg-transparent">
                <TableHead className="h-10 px-3 text-xs font-medium text-muted-foreground text-start">
                  {t("location")}
                </TableHead>
                <TableHead className="h-10 px-3 text-xs font-medium text-muted-foreground text-end">
                  {t("items")}
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <div className="overflow-hidden rounded-xl border border-border bg-card divide-y divide-border max-md:border-0 max-md:rounded-none">
              {rows.map((location) => {
                const count = itemCount(location.id);
                return (
                  <button
                    type="button"
                    key={location.id}
                    data-row-id={location.id}
                    className="w-full min-h-[64px] px-3 py-2 flex items-center justify-between text-start transition-colors hover:bg-muted/50 active:bg-muted focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                    onClick={() => onOpenLocation(location.id)}
                  >
                    <div className="flex items-center gap-3 min-w-0">
                      <div className="location-row__icon size-12 rounded-xl shrink-0 flex items-center justify-center bg-primary/10 text-primary">
                        <Icon name="location" />
                      </div>
                      <div className="flex flex-col min-w-0">
                        <span className="font-semibold text-sm text-foreground truncate">
                          {localized(location, locale)}
                        </span>
                        <span className="text-xs text-muted-foreground truncate">
                          {formatNumber(count, locale)}{" "}
                          {countLabel("item", count, t)}
                        </span>
                      </div>
                    </div>
                  </button>
                );
              })}
            </div>
          }
        >
          {rows.map((location) => {
            const count = itemCount(location.id);
            return (
              <TableRow
                key={location.id}
                data-row-id={location.id}
                tabIndex={0}
                role="button"
                className="h-[52px] cursor-pointer border-b border-border hover:bg-muted/50 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                onClick={() => onOpenLocation(location.id)}
                onKeyDown={(event) => {
                  if (!rowKeyActivates(event)) return;
                  event.preventDefault();
                  onOpenLocation(location.id);
                }}
              >
                <TableCell className="py-2.5 px-3">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="location-row__icon size-10 rounded-lg shrink-0 flex items-center justify-center bg-primary/10 text-primary">
                      <Icon name="location" />
                    </div>
                    <span className="font-semibold text-sm text-foreground truncate">
                      {localized(location, locale)}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="py-2.5 px-3 text-end text-xs text-muted-foreground tabular-nums">
                  {formatNumber(count, locale)} {countLabel("item", count, t)}
                </TableCell>
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      )}
    />
  );
}
