"use client";

import {
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { countLabel } from "../../lib/count-label";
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
import type { NamedEntity } from "../../lib/store";
import { formatNumber } from "../../shared/format";

export function LocationList({
  locations,
  total,
  status,
  list,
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
  labels: ListLabels;
  emptyState: ListEmptyState;
  onOpenLocation: (locationId: string) => void;
  onPageChange: (page: number) => void;
  onSizeChange: (size: PageSize) => void;
  onRetry: () => void;
}) {
  const { locale, t } = useI18n();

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
              <TableRow className="border-border hover:bg-transparent">
                <TableHead>
                  <span className="block px-1 text-xs text-muted-foreground">
                    {t("location")}
                  </span>
                </TableHead>
                <TableHead>
                  <span className="block px-1 text-xs text-muted-foreground text-end">
                    {t("items")}
                  </span>
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <RowList variant="flush">
              {rows.map((location) => {
                const count = location.itemCount;
                return (
                  <Row
                    key={location.id}
                    data-row-id={location.id}
                    onPress={() => onOpenLocation(location.id)}
                    leading={
                      <div className="size-12 rounded-xl shrink-0 flex items-center justify-center bg-brand-soft text-primary">
                        <Icon name="location" className="size-4.5" />
                      </div>
                    }
                    trailing={
                      count !== undefined ? (
                        <span className="text-xs text-muted-foreground tabular-nums shrink-0 ms-3">
                          {formatNumber(count, locale)}{" "}
                          {countLabel("item", count, t)}
                        </span>
                      ) : undefined
                    }
                  >
                    <span className="flex min-h-11 items-center py-1.5 font-semibold text-sm text-foreground truncate">
                      {localized(location, locale)}
                    </span>
                  </Row>
                );
              })}
            </RowList>
          }
        >
          {rows.map((location) => {
            const count = location.itemCount;
            return (
              <TableRow
                key={location.id}
                interactive
                data-row-id={location.id}
                className="border-border"
              >
                <TableCell>
                  <div className="py-0.5 px-1">
                    <TableRowAction onClick={() => onOpenLocation(location.id)}>
                      <div className="flex items-center gap-3 min-w-0">
                        <span className="size-10 rounded-lg shrink-0 flex items-center justify-center bg-brand-soft text-primary">
                          <Icon name="location" className="size-4.5" />
                        </span>
                        <span className="flex min-h-11 items-center py-1.5 font-semibold text-sm text-foreground truncate">
                          {localized(location, locale)}
                        </span>
                      </div>
                    </TableRowAction>
                  </div>
                </TableCell>
                <TableCell>
                  <div className="py-0.5 px-1 text-end text-xs text-muted-foreground tabular-nums">
                    {count !== undefined && (
                      <>
                        {formatNumber(count, locale)}{" "}
                        {countLabel("item", count, t)}
                      </>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      )}
    />
  );
}
