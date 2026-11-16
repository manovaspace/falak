"use client";

import {
  Alert,
  AlertDescription,
  Button,
  EntityBrowser,
  FloatingActionButton,
} from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import {
  useInventoryItemsPage,
  useInventoryLocationsPage,
} from "../lib/data/inventory";
import { useLocationOptions } from "../lib/data/inventory-detail";
import {
  useCategories,
  useItem,
  useLocation,
} from "../lib/data/inventory-lookups";
import { focusRow } from "../lib/focus-row";
import { useI18n } from "../lib/i18n";
import {
  inventoryListLabels,
  inventoryTotalLabel,
} from "../lib/inventory-labels";
import {
  DEFAULT_INVENTORY_STATUS,
  type InventoryListState,
  type InventoryTab,
  type InventoryView,
  withInventorySearch,
} from "../lib/inventory-list";
import { clampPage, type PageSize, pageForSizeChange } from "../lib/list";
import type { CatalogActions, Store } from "../lib/store";
import { useDebouncedValue } from "../lib/use-debounced-value";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { AddItemDialog } from "./inventory/AddItemDialog";
import {
  inventoryItemsEmptyState,
  inventoryLocationsEmptyState,
} from "./inventory/EmptyStates";
import { InventoryToolbar } from "./inventory/InventoryToolbar";
import { ItemDetailPage } from "./inventory/ItemDetailPage";
import { ItemList } from "./inventory/ItemList";
import { LocationDetailPage } from "./inventory/LocationDetailPage";
import { LocationList } from "./inventory/LocationList";
import { ListPageSkeleton } from "./loading/Skeletons";
import { EmptyPanel } from "./ui";

export default function InventoryPage({
  store,
  inventoryTruncated,
  catalog,
  list,
  onListChange,
  tab,
}: {
  store: Store;
  /** The inventory preload stopped at its page cap; stock may be incomplete. */
  inventoryTruncated: boolean;
  catalog: CatalogActions;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
  /** Items and locations are separate routes, so the route owns the tab. */
  tab: InventoryTab;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [view, setView] = useState<InventoryView>({ kind: "list" });
  const [returnFocusId, setReturnFocusId] = useState<string | null>(null);
  const lastOpenedRowId = useRef<string | null>(null);
  const [addingItem, setAddingItem] = useState(false);
  // Roles without inventory.balance.read browse the catalog, not the stock:
  // no quantities, status badges, stock filters or alert counts.
  const stockVisible = store.balancesVisible;
  const listVisible = view.kind === "list";
  // Detail views read one row by id; the list reads only its server page.
  const itemLookup = useItem(view.kind === "item" ? view.itemId : "");
  const locationLookup = useLocation(
    view.kind === "location" ? view.locationId : "",
  );
  // Category names are a small reference list, read in full.
  const categories = useCategories();

  // Search and paging are server-side: one page of `/items` or `/locations`,
  // never the whole catalog filtered in memory. Roles without balance access
  // do not get a status filter they cannot see.
  const itemsList = stockVisible
    ? list
    : { ...list, status: DEFAULT_INVENTORY_STATUS };
  const itemsPage = useInventoryItemsPage(
    itemsList,
    listVisible && tab === "items",
  );
  const locationsPage = useInventoryLocationsPage(
    list,
    listVisible && tab === "locations",
  );
  // The location filter's options: the first page of locations in name order.
  const locationOptions = useLocationOptions(listVisible && tab === "items");
  const activeTotal = tab === "items" ? itemsPage.total : locationsPage.total;
  const activeStatus =
    tab === "items" ? itemsPage.status : locationsPage.status;

  const [searchInput, setSearchInput] = useState(list.q);
  // Back/forward or the alerts sheet can change the URL under the field.
  useEffect(() => {
    setSearchInput(list.q);
  }, [list.q]);
  const debouncedSearch = useDebouncedValue(searchInput, 300);
  useEffect(() => {
    const nextQuery = debouncedSearch.trim();
    if (nextQuery === list.q) return;
    onListChange(withInventorySearch(list, nextQuery));
  }, [debouncedSearch, list, onListChange]);

  // Archiving the last row on a page shrinks the total; move back inside it
  // instead of leaving the URL on a page the server no longer has.
  const safePage = clampPage(list.page, activeTotal, list.size);
  useEffect(() => {
    if (!listVisible || activeStatus !== "ready") return;
    if (list.page !== safePage) onListChange({ ...list, page: safePage });
  }, [activeStatus, list, listVisible, onListChange, safePage]);

  // Back from a detail view must land keyboard focus on the row that opened it.
  useEffect(() => {
    if (view.kind !== "list" || !returnFocusId) return;
    focusRow(returnFocusId);
    setReturnFocusId(null);
  }, [view.kind, returnFocusId]);

  // Chip totals are the server's `status_counts`; they ignore the status
  // filter and page bounds, so they never collapse to the loaded rows.
  const filterCounts = itemsPage.statusCounts;

  const openRow = (nextView: InventoryView, rowId: string) => {
    lastOpenedRowId.current = rowId;
    setReturnFocusId(null);
    setView(nextView);
  };

  function backToList() {
    setView({ kind: "list" });
    setReturnFocusId(lastOpenedRowId.current);
  }

  // Each detail view reads its own row by id and shows its own loading, not
  // found and error states.
  if (view.kind === "item") {
    const { data: item, status, retry } = itemLookup;
    if (item) {
      return (
        <ItemDetailPage
          item={item}
          categories={categories.data ?? []}
          stockVisible={stockVisible}
          onBack={backToList}
        />
      );
    }
    return (
      <div className="page p-6">
        {status === "loading" && <ListPageSkeleton rows={3} />}
        {status === "missing" && <EmptyPanel title={t("itemNotFound")} />}
        {status === "error" && (
          <InlineLoadError message={t("loadFailed")} onRetry={retry} />
        )}
      </div>
    );
  }

  if (view.kind === "location") {
    const { data: location, status, retry } = locationLookup;
    if (location) {
      return (
        <LocationDetailPage
          location={location}
          categories={categories.data ?? []}
          stockVisible={stockVisible}
          onBack={backToList}
        />
      );
    }
    return (
      <div className="page p-6">
        {status === "loading" && <ListPageSkeleton rows={3} />}
        {status === "missing" && <EmptyPanel title={t("locationNotFound")} />}
        {status === "error" && (
          <InlineLoadError message={t("loadFailed")} onRetry={retry} />
        )}
      </div>
    );
  }

  const labels = inventoryListLabels(t, localizeDigits);
  const itemsEmptyState = inventoryItemsEmptyState(t);
  const locationsEmptyState = inventoryLocationsEmptyState(t);

  const handlePageChange = (page: number) => {
    onListChange({ ...list, page });
  };

  const handleSizeChange = (size: PageSize) => {
    if (size === list.size) return;
    onListChange({
      ...list,
      size,
      page: pageForSizeChange(list.page, list.size, size),
    });
  };

  // A failed tab is not an empty list: the count line shows a dash instead of
  // its zero until the active list succeeds. Zero rows from a ready list stays 0.
  const totalLabel = inventoryTotalLabel(
    tab,
    activeStatus,
    itemsPage.total,
    locationsPage.total,
    locale,
    t,
  );

  return (
    <div className="page !pt-2 sm:!pt-4 !pb-28 lg:!pb-4">
      {inventoryTruncated && (
        <Alert
          role="status"
          className="mb-3 max-w-6xl border-status-warning bg-status-warning/10 py-3 text-foreground"
        >
          <AlertDescription>{t("inventoryTruncated")}</AlertDescription>
        </Alert>
      )}
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between"
        aria-label={t("inventory")}
        stickyToolbar
        resultMeta={
          <span className="text-xs text-muted-foreground font-medium tabular-nums">
            {tab === "items" && stockVisible
              ? `${totalLabel} · ${t("allStock")}`
              : totalLabel}
          </span>
        }
        primaryAction={
          tab === "items" && store.canManageCatalog ? (
            <Button
              type="button"
              className="hidden lg:inline-flex size-11 rounded-full sm:size-auto sm:rounded-lg p-0 sm:px-3 sm:py-2 text-xs font-semibold touch-target gap-1.5 cursor-pointer shrink-0"
              onClick={() => setAddingItem(true)}
              aria-label={t("addItem")}
            >
              <Icon name="plus" className="size-5 shrink-0" />
              <span className="sr-only sm:not-sr-only">{t("addItem")}</span>
            </Button>
          ) : null
        }
        toolbar={
          <InventoryToolbar
            tab={tab}
            stockVisible={stockVisible}
            searchInput={searchInput}
            onSearchChange={setSearchInput}
            list={list}
            onListChange={onListChange}
            filterCounts={filterCounts}
            locations={locationOptions.items}
          />
        }
      >
        {tab === "items" ? (
          <ItemList
            items={itemsPage.items}
            total={itemsPage.total}
            status={itemsPage.status}
            list={list}
            itemsList={itemsList}
            stockVisible={stockVisible}
            categories={categories.data ?? []}
            labels={labels}
            emptyState={itemsEmptyState}
            onOpenItem={(itemId) => openRow({ kind: "item", itemId }, itemId)}
            onPageChange={handlePageChange}
            onSizeChange={handleSizeChange}
            onRetry={itemsPage.retry}
          />
        ) : (
          <LocationList
            locations={locationsPage.items}
            total={locationsPage.total}
            status={locationsPage.status}
            list={list}
            labels={labels}
            emptyState={locationsEmptyState}
            onOpenLocation={(locationId) =>
              openRow({ kind: "location", locationId }, locationId)
            }
            onPageChange={handlePageChange}
            onSizeChange={handleSizeChange}
            onRetry={locationsPage.retry}
          />
        )}
      </EntityBrowser>

      {tab === "items" && store.canManageCatalog && (
        <FloatingActionButton
          className="lg:hidden"
          label={t("addItem")}
          icon={<Icon name="plus" className="size-6" />}
          onClick={() => setAddingItem(true)}
        />
      )}

      {addingItem && (
        <AddItemDialog
          store={store}
          catalog={catalog}
          onClose={() => setAddingItem(false)}
        />
      )}
    </div>
  );
}
