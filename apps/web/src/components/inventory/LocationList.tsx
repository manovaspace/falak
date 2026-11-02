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
          colSpan={3}
          state={{
            isLoading: false,
            isError: false,
            isEmpty: false,
            loadErrorMessage: t("noResults"),
            emptyMessage: t("noLocationsYet"),
          }}
          header={
            <TableHeader>
              <TableRow className="border-b border-border bg-muted/40 hover:bg-muted/40">
                <TableHead className="py-2.5 px-4 text-xs font-semibold">
                  {t("location")}
                </TableHead>
                <TableHead className="py-2.5 px-4 text-xs font-semibold">
                  {t("items")}
                </TableHead>
                <TableHead className="py-2.5 px-4 text-xs font-semibold w-10 text-end">
                  <span className="sr-only">›</span>
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <div className="entity-list location-list">
              {rows.map((location) => {
                const count = itemCount(location.id);
                return (
                  <button
                    type="button"
                    key={location.id}
                    data-row-id={location.id}
                    className="entity-card"
                    onClick={() => onOpenLocation(location.id)}
                  >
                    <span className="location-row__icon">
                      <Icon name="location" />
                    </span>
                    <span className="entity-card__copy">
                      <strong>{localized(location, locale)}</strong>
                      <small>
                        {formatNumber(count, locale)}{" "}
                        {countLabel("item", count, t)}
                      </small>
                    </span>
                    <Icon name="chevron" />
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
                aria-label={`${localized(location, locale)}, ${formatNumber(count, locale)} ${countLabel("item", count, t)}`}
                className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                onClick={() => onOpenLocation(location.id)}
                onKeyDown={(event) => {
                  if (!rowKeyActivates(event)) return;
                  event.preventDefault();
                  onOpenLocation(location.id);
                }}
              >
                <TableCell className="py-3 px-4">
                  <div className="flex items-center gap-3">
                    <span className="location-row__icon text-muted-foreground">
                      <Icon name="location" />
                    </span>
                    <span className="font-semibold text-sm text-foreground">
                      {localized(location, locale)}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="py-3 px-4 text-xs text-muted-foreground tabular-nums">
                  {formatNumber(count, locale)} {countLabel("item", count, t)}
                </TableCell>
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
