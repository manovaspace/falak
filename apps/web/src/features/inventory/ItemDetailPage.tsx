"use client";

import type { InventoryBalance } from "@falak/core/api/generated";
import { EmptyState, Row, RowList } from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ItemAvatar } from "../../components/ItemAvatar";
import { BackButton, PageTitle } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { inventoryListLabels } from "../../lib/inventory-labels";
import { localized } from "../../lib/inventory-view";
import {
  type ListEmptyState,
  ListResults,
  PAGE_SIZES,
  type PageSize,
} from "../../lib/list";
import { type Item, itemMovements, type NamedEntity } from "../../lib/store";
import { formatNumber } from "../../shared/format";
import { useItemBalancesPage } from "./api/detail";
import { useLedgerPage } from "./api/ledger";
import { useItem, useNames } from "./api/lookups";
import { ItemMovementRow } from "./ItemMovementRow";
import { stockBadgeStatus } from "./model/detail";
import { StockStatusBadge } from "./StockStatusBadge";

const RECENT_MOVEMENT_LIMIT = 10;

export function ItemDetailPage({
  item,
  categories,
  stockVisible,
  onBack,
}: {
  item: Item;
  /** Full category reference list; the item's category is found here. */
  categories: readonly NamedEntity[];
  stockVisible: boolean;
  onBack: () => void;
}) {
  const { locale, localizeDigits, t } = useI18n();
  const category = categories.find((entry) => entry.id === item.categoryId);
  // The by-id row carries current_stock and stock_status when the caller may
  // read balances; undefined means no stock to show, never 0.
  const itemRow = useItem(item.id);
  const total = itemRow.data?.stock;
  const totalStatus = stockBadgeStatus(itemRow.data?.stockStatus);

  const [balancePage, setBalancePage] = useState(1);
  const [balanceSize, setBalanceSize] = useState<PageSize>(10);
  const balances = useItemBalancesPage(
    item.id,
    balancePage,
    balanceSize,
    stockVisible,
  );

  const { transactions, isError, retry } = useLedgerPage(
    { item_ids: item.id },
    RECENT_MOVEMENT_LIMIT,
  );
  const movements = itemMovements(transactions, item.id).slice(
    0,
    RECENT_MOVEMENT_LIMIT,
  );

  // One batch of names for every location on this page: balance rows and the
  // movement lines shown below.
  const locationIds = [
    ...balances.items.map((row: InventoryBalance) => row.location_id),
    ...movements.flatMap(({ line }) => [line.from, line.to]),
  ];
  const names = useNames({ itemIds: [], locationIds });

  const panelRef = useRef<HTMLDivElement>(null);

  // The row that opened this view is gone; put focus on the detail panel so
  // keyboard users stay oriented. InventoryPage returns focus to the row on back.
  useEffect(() => {
    panelRef.current?.focus();
  }, []);

  const balanceLabels = inventoryListLabels(t, localizeDigits);
  const balanceEmptyState: ListEmptyState = {
    none: <EmptyState title={t("noStockInLocation")} />,
    noMatch: <EmptyState title={t("noStockInLocation")} />,
    pageEmpty: <EmptyState title={t("noItemsOnPage")} />,
  };

  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className="pt-12 max-[35rem]:pt-8 pb-28 lg:pb-6 space-y-4 max-w-5xl mx-auto px-4 focus:outline-none"
    >
      <PageTitle
        title={localized(item, locale)}
        subtitle={category ? localized(category, locale) : undefined}
        leading={<BackButton label={t("back")} onClick={onBack} />}
      />
      <section className="mb-5 flex flex-wrap items-center gap-4 rounded-lg border border-border bg-card px-5 py-4 shadow-sm">
        <ItemAvatar item={item} />
        {stockVisible ? (
          itemRow.status === "error" ? (
            <InlineLoadError
              message={t("loadFailed")}
              onRetry={itemRow.retry}
            />
          ) : (
            <dl className="m-0 flex flex-1 flex-wrap gap-6">
              {total !== undefined && (
                <div className="grid">
                  <dt className="text-xs text-muted-foreground">
                    {t("totalStock")}
                  </dt>
                  <dd className="mt-0.5 text-sm font-semibold">
                    {formatNumber(total, locale)} {t(item.unit)}
                  </dd>
                </div>
              )}
              <div className="grid">
                <dt className="text-xs text-muted-foreground">
                  {t("minimumStock")}
                </dt>
                <dd className="mt-0.5 text-sm font-semibold">
                  {item.minStock === undefined
                    ? t("notSet")
                    : `${formatNumber(item.minStock, locale)} ${t(item.unit)}`}
                </dd>
              </div>
              {totalStatus && (
                <div className="grid">
                  <dt className="text-xs text-muted-foreground">
                    {t("status")}
                  </dt>
                  <dd className="mt-0.5 text-sm font-semibold">
                    <StockStatusBadge status={totalStatus} />
                  </dd>
                </div>
              )}
            </dl>
          )
        ) : (
          <p className="text-sm text-muted-foreground">{t("stockHidden")}</p>
        )}
      </section>
      {stockVisible && (
        <section className="mt-9 md:mt-12">
          <div className="flex items-center justify-between mb-4">
            <h2 className="m-0 text-lg font-semibold">
              {t("stockByLocation")}
            </h2>
          </div>
          <ListResults<InventoryBalance, string>
            mode="pages"
            storageKey="inventory.item-locations"
            pageSize={balanceSize}
            query={{
              page: balancePage,
              size: balanceSize,
              q: "",
              filters: {},
              sort: "",
            }}
            total={balances.total}
            status={balances.status}
            items={balances.items}
            onPageChange={setBalancePage}
            onSizeChange={(size) => {
              setBalanceSize(size);
              setBalancePage(1);
            }}
            onLoadMore={() => undefined}
            hasMore={false}
            emptyState={balanceEmptyState}
            labels={balanceLabels}
            // The smallest page size already holds every row of most items;
            // the pager only appears once there is a second page to reach.
            hidePager={balances.total <= PAGE_SIZES[0]}
            errorState={
              <InlineLoadError
                message={t("loadFailed")}
                onRetry={balances.retry}
              />
            }
            renderItems={(rows) => (
              <div className="overflow-hidden rounded-xl border border-border bg-card max-md:border-0 max-md:rounded-none">
                <RowList>
                  {rows.map((row) => {
                    const location = names.location(row.location_id);
                    return (
                      <Row
                        key={`${row.item_id}-${row.location_id}`}
                        leading={
                          <span className="block size-3 shrink-0 rounded-full bg-primary" />
                        }
                        trailing={
                          <span className="grid min-w-16 text-end">
                            <strong className="text-base">
                              {formatNumber(row.current_stock, locale)}
                            </strong>
                            <small className="mt-0.5 text-xs text-muted-foreground">
                              {t(item.unit)}
                            </small>
                          </span>
                        }
                      >
                        <span className="min-w-0 flex-1 text-start">
                          <strong>
                            {location ? localized(location, locale) : null}
                          </strong>
                        </span>
                      </Row>
                    );
                  })}
                </RowList>
              </div>
            )}
          />
        </section>
      )}
      <section className="mt-9 md:mt-12">
        <div className="flex items-center justify-between mb-4">
          <h2 className="m-0 text-lg font-semibold">{t("recentActivity")}</h2>
        </div>
        {isError ? (
          <InlineLoadError message={t("historyLoadFailed")} onRetry={retry} />
        ) : movements.length ? (
          <RowList variant="inset" className="overflow-hidden">
            {movements.map((movement, index) => (
              <ItemMovementRow
                key={`${movement.transaction.id}-${index}`}
                locationOf={names.location}
                item={item}
                movement={movement}
              />
            ))}
          </RowList>
        ) : (
          <EmptyState title={t("noActivity")} />
        )}
      </section>
    </div>
  );
}
