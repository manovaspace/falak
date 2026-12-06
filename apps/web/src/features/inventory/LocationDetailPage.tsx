"use client";

import { EmptyState, Row, RowList } from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ItemAvatar } from "../../components/ItemAvatar";
import ListToolbar from "../../components/ListToolbar";
import { IconButton, PageTitle } from "../../components/ui";
import { countLabel } from "../../lib/count-label";
import { useI18n } from "../../lib/i18n";
import { inventoryListLabels } from "../../lib/inventory-labels";
import {
  DEFAULT_INVENTORY_STATUS,
  defaultInventoryListState,
  type InventoryListState,
} from "../../lib/inventory-list";
import { localized } from "../../lib/inventory-view";
import {
  type ListEmptyState,
  ListResults,
  type PageSize,
} from "../../lib/list";
import type { Item, NamedEntity } from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import { formatNumber } from "../../shared/format";
import { useInventoryItemsPage } from "./api/inventory";
import { stockBadgeStatus } from "./model/detail";
import { StockStatusBadge } from "./StockStatusBadge";

export function LocationDetailPage({
  location,
  categories,
  stockVisible,
  onBack,
}: {
  location: NamedEntity;
  /** Full category reference list; each item's category is found here. */
  categories: readonly NamedEntity[];
  stockVisible: boolean;
  onBack: () => void;
}) {
  const { locale, localizeDigits, t } = useI18n();
  const panelRef = useRef<HTMLDivElement>(null);

  const [searchInput, setSearchInput] = useState("");
  const debouncedSearch = useDebouncedValue(searchInput, 300);
  const [page, setPage] = useState(1);
  const [size, setSize] = useState<PageSize>(10);

  // Only the items with a non-zero balance here, negative included so a
  // shortfall shows, one server page at a time. in_stock=true is that filter;
  // each row's stock at this location comes back with location_id.
  const listState: InventoryListState = {
    ...defaultInventoryListState,
    q: debouncedSearch.trim(),
    page,
    size,
    status: DEFAULT_INVENTORY_STATUS,
    location: location.id,
  };
  const itemsPage = useInventoryItemsPage(listState, stockVisible, true);

  useEffect(() => {
    panelRef.current?.focus();
  }, []);

  // A location page is a balance page; without the permission it would show an
  // empty shelf for every location.
  if (!stockVisible) {
    return (
      <div className="page space-y-4 max-w-5xl mx-auto px-4 py-6">
        <PageTitle
          title={localized(location, locale)}
          leading={
            <IconButton
              className="page-back"
              icon="back"
              label={t("back")}
              onClick={onBack}
            />
          }
        />
        <EmptyState
          title={t("stockHidden")}
          description={t("stockHiddenHint")}
        />
      </div>
    );
  }

  const labels = inventoryListLabels(t, localizeDigits);
  const emptyState: ListEmptyState = {
    none: (
      <EmptyState
        title={t("noStockInLocation")}
        description={t("noStockInLocationHint")}
      />
    ),
    noMatch: (
      <EmptyState
        title={t("noItemsFound")}
        description={t("noItemsFoundHint")}
      />
    ),
    pageEmpty: (
      <EmptyState
        title={t("noItemsOnPage")}
        description={t("noItemsOnPageHint")}
      />
    ),
  };

  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className="page space-y-4 max-w-5xl mx-auto px-4 py-6 focus:outline-none"
    >
      <PageTitle
        title={localized(location, locale)}
        subtitle={`${formatNumber(itemsPage.total, locale)} ${countLabel("item", itemsPage.total, t)}`}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <ListToolbar
        id="location-items"
        search={{
          value: searchInput,
          onChange: (value) => {
            setSearchInput(value);
            setPage(1);
          },
          placeholder: t("searchItems"),
        }}
      />
      <ListResults<Item, string>
        mode="pages"
        storageKey="inventory.location-items"
        pageSize={size}
        query={{
          page,
          size,
          q: listState.q,
          filters: {},
          sort: listState.itemSort,
        }}
        total={itemsPage.total}
        status={itemsPage.status}
        items={itemsPage.items}
        onPageChange={setPage}
        onSizeChange={(next) => {
          setSize(next);
          setPage(1);
        }}
        onLoadMore={() => undefined}
        hasMore={false}
        emptyState={emptyState}
        labels={labels}
        errorState={
          <InlineLoadError
            message={t("loadFailed")}
            onRetry={itemsPage.retry}
          />
        }
        renderItems={(rows) => (
          <div className="overflow-hidden rounded-xl border border-border bg-card max-md:border-0 max-md:rounded-none">
            <RowList>
              {rows.map((item) => {
                const category = categories.find(
                  (c) => c.id === item.categoryId,
                );
                const badge = stockBadgeStatus(item.stockStatus);
                return (
                  <Row
                    key={item.id}
                    leading={<ItemAvatar item={item} />}
                    trailing={
                      <span className="balance-value">
                        {item.stock !== undefined && (
                          <>
                            <strong>{formatNumber(item.stock, locale)}</strong>
                            <small>{t(item.unit)}</small>
                          </>
                        )}
                        {badge && <StockStatusBadge status={badge} />}
                      </span>
                    }
                  >
                    <span className="grid min-w-0 flex-1 text-start">
                      <strong>{localized(item, locale)}</strong>
                      {category && (
                        <small className="mt-0.5 text-xs text-muted-foreground">
                          {localized(category, locale)}
                        </small>
                      )}
                    </span>
                  </Row>
                );
              })}
            </RowList>
          </div>
        )}
      />
    </div>
  );
}
