"use client";

import { EmptyState } from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ListPageSkeleton } from "../../components/loading/Skeletons";
import { AppListPage } from "../../components/page/AppListPage";
import {
  useInventoryItemsPage,
  useInventoryLocationsPage,
} from "../../lib/data/inventory";
import { useLocationOptions } from "../../lib/data/inventory-detail";
import {
  useCategories,
  useItem,
  useLocation,
} from "../../lib/data/inventory-lookups";
import { focusRow } from "../../lib/focus-row";
import { useI18n } from "../../lib/i18n";
import { inventoryListLabels } from "../../lib/inventory-labels";
import {
  DEFAULT_INVENTORY_STATUS,
  type InventoryListState,
  type InventoryTab,
  type InventoryView,
  withInventorySearch,
} from "../../lib/inventory-list";
import { clampPage, type PageSize, pageForSizeChange } from "../../lib/list";
import type { CatalogActions, Store } from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import { AddItemDialog } from "./AddItemDialog";
import {
  inventoryItemsEmptyState,
  inventoryLocationsEmptyState,
} from "./EmptyStates";
import {
  useInventoryItemControls,
  useInventoryLocationControls,
} from "./InventoryToolbar";
import { ItemDetailPage } from "./ItemDetailPage";
import { ItemList } from "./ItemList";
import { LocationDetailPage } from "./LocationDetailPage";
import { LocationList } from "./LocationList";

export default function InventoryPage({
  store,
  catalog,
  list,
  onListChange,
  tab,
}: {
  store: Store;
  catalog: CatalogActions;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
  /** Items and locations are separate routes, so the route owns the tab. */
  tab: InventoryTab;
}) {
  const { t, localizeDigits } = useI18n();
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

  // Both control builders run before any early return; only the active tab's
  // controls are spread into AppListPage below.
  const itemControls = useInventoryItemControls({
    stockVisible,
    searchInput,
    onSearchChange: setSearchInput,
    list,
    onListChange,
    filterCounts,
    locations: locationOptions.items,
    total: activeStatus === "ready" ? activeTotal : undefined,
  });
  const locationControls = useInventoryLocationControls({
    searchInput,
    onSearchChange: setSearchInput,
    list,
    onListChange,
    total: activeStatus === "ready" ? activeTotal : undefined,
  });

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
        {status === "missing" && <EmptyState title={t("itemNotFound")} />}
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
        {status === "missing" && <EmptyState title={t("locationNotFound")} />}
        {status === "error" && (
          <InlineLoadError message={t("loadFailed")} onRetry={retry} />
        )}
      </div>
    );
  }

  const labels = inventoryListLabels(t, localizeDigits);
  const itemsEmptyState = inventoryItemsEmptyState(t, store.canManageCatalog);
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

  return (
    <>
      <AppListPage
        aria-label={t("inventory")}
        addAction={
          tab === "items" && store.canManageCatalog
            ? {
                label: t("addItem"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setAddingItem(true),
              }
            : undefined
        }
        {...(tab === "items" ? itemControls : locationControls)}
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
      </AppListPage>

      {addingItem && (
        <AddItemDialog
          store={store}
          catalog={catalog}
          onClose={() => setAddingItem(false)}
        />
      )}
    </>
  );
}
