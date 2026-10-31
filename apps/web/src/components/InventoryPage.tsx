"use client";

import {
  Badge,
  Button,
  cn,
  EntityBrowser,
  EntityDataTable,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  Tabs,
  TabsList,
  TabsTrigger,
} from "@manovaspace/ui";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  useInventoryItemsPage,
  useInventoryLocationsPage,
} from "../lib/data/inventory";
import { useLedgerPage } from "../lib/data/ledger";
import { describeError } from "../lib/errors";
import { type Locale, useI18n } from "../lib/i18n";
import {
  DEFAULT_INVENTORY_FILTER,
  DEFAULT_INVENTORY_SORT,
  type InventoryListState,
  type InventorySort,
} from "../lib/inventory-list";
import {
  clampPage,
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type PageSize,
  pageForSizeChange,
} from "../lib/list";
import { actionMeta } from "../lib/operations";
import { rowKeyActivates } from "../lib/row-key-activates";
import {
  type CatalogActions,
  type InventoryFilter,
  type Item,
  type ItemMovement,
  itemBalance,
  itemMovements,
  matchesInventoryFilter,
  type NamedEntity,
  type StockStatus,
  type Store,
  stockStatus,
} from "../lib/store";
import CatalogEntryDialog from "./CatalogEntryDialog";
import { useDialog } from "./Dialog";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { ItemAvatar } from "./ItemAvatar";
import ListToolbar, { FilterGroup, type SortOption } from "./ListToolbar";
import { EmptyState, IconButton, PageTitle } from "./ui";

export type InventoryTab = "items" | "locations";

export type InventoryView =
  | { kind: "list" }
  | { kind: "item"; itemId: string }
  | { kind: "location"; locationId: string };

const RECENT_MOVEMENT_LIMIT = 10;

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

function formatDate(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(date));
}

/** The server cannot sort yet, so the page keeps the same ordering controls. */
function sortInventoryItems(
  items: readonly Item[],
  sort: InventorySort,
  store: Store,
  locale: Locale,
): Item[] {
  const direction = sort === "nameDesc" || sort === "stockHigh" ? -1 : 1;
  const compareNames = (a: Item, b: Item) =>
    localized(a, locale).localeCompare(localized(b, locale), locale);
  return [...items].sort((a, b) =>
    sort === "stockLow" || sort === "stockHigh"
      ? (itemBalance(store, a.id) - itemBalance(store, b.id)) * direction
      : compareNames(a, b) * direction,
  );
}

/** Wait for a pause in typing before sending the query to the server. */
function useDebouncedValue<T>(value: T, delay: number): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(timer);
  }, [value, delay]);
  return debounced;
}

export function StockStatusBadge({ status }: { status: StockStatus }) {
  const { t } = useI18n();
  const labels = { ok: "inStock", low: "lowStock", out: "outOfStock" } as const;
  const variants = {
    ok: "outline",
    low: "outline",
    out: "destructive",
  } as const;
  const toneClasses = {
    ok: "border-status-success/30 text-success-ink bg-status-success/10",
    low: "border-amber-500/30 text-amber-700 bg-amber-50 dark:text-amber-400 dark:bg-amber-950/40 dark:border-amber-800",
    out: "",
  } as const;

  return (
    <Badge
      variant={variants[status]}
      className={cn("text-xs font-medium", toneClasses[status])}
    >
      {t(labels[status])}
    </Badge>
  );
}

export function ItemMovementRow({
  store,
  item,
  movement,
}: {
  store: Store;
  item: Item;
  movement: ItemMovement;
}) {
  const { locale, t } = useI18n();
  const { transaction, line } = movement;
  const meta = actionMeta[transaction.type];
  const sign = line.to && !line.from ? "+" : line.from && !line.to ? "−" : "";
  const placeOf = (label: string, locationId?: string) => {
    const location = store.locations.find((entry) => entry.id === locationId);
    return location ? `${label}: ${localized(location, locale)}` : null;
  };
  const places = [
    placeOf(t("source"), line.from),
    placeOf(t("destination"), line.to),
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <article className="activity-row">
      <span className={`activity-row__icon action-card--${meta.tone}`}>
        <Icon name={meta.icon} />
      </span>
      <span className="activity-row__copy">
        <strong>{t(transaction.type)}</strong>
        <small>
          {formatDate(transaction.createdAt, locale)}
          {places && ` · ${places}`}
        </small>
      </span>
      <span className="balance-value">
        <strong>
          {sign}
          {formatNumber(line.quantity, locale)}
        </strong>
        <small>{t(item.unit)}</small>
      </span>
    </article>
  );
}

export function ItemDetailPage({
  store,
  item,
  onBack,
}: {
  store: Store;
  item: Item;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const category = store.categories.find(
    (entry) => entry.id === item.categoryId,
  );
  const { transactions, isError, retry } = useLedgerPage(
    { item_ids: item.id },
    RECENT_MOVEMENT_LIMIT,
  );
  const movements = itemMovements(transactions, item.id).slice(
    0,
    RECENT_MOVEMENT_LIMIT,
  );
  const panelRef = useRef<HTMLDivElement>(null);

  // The row that opened this view is gone; put focus on the detail panel so
  // keyboard users stay oriented. InventoryPage returns focus to the row on back.
  useEffect(() => {
    panelRef.current?.focus();
  }, []);

  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className="page space-y-4 max-w-5xl mx-auto px-4 py-6 focus:outline-none"
    >
      <PageTitle
        title={localized(item, locale)}
        subtitle={category ? localized(category, locale) : undefined}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <section className="detail-summary">
        <ItemAvatar item={item} />
        {store.balancesVisible ? (
          <dl className="detail-summary__facts">
            <div>
              <dt>{t("totalStock")}</dt>
              <dd>
                {formatNumber(itemBalance(store, item.id), locale)}{" "}
                {t(item.unit)}
              </dd>
            </div>
            <div>
              <dt>{t("minimumStock")}</dt>
              <dd>
                {item.minStock === undefined
                  ? t("notSet")
                  : `${formatNumber(item.minStock, locale)} ${t(item.unit)}`}
              </dd>
            </div>
            <div>
              <dt>{t("status")}</dt>
              <dd>
                <StockStatusBadge status={stockStatus(store, item)} />
              </dd>
            </div>
          </dl>
        ) : (
          <p className="text-sm text-muted-foreground">{t("stockHidden")}</p>
        )}
      </section>
      {store.balancesVisible && (
        <section className="section-block">
          <div className="section-heading">
            <h2>{t("stockByLocation")}</h2>
          </div>
          <div className="management-list">
            {store.locations.map((location) => (
              <article className="management-row" key={location.id}>
                <span className="list-dot" />
                <span>
                  <strong>{localized(location, locale)}</strong>
                </span>
                <span className="balance-value">
                  <strong>
                    {formatNumber(
                      itemBalance(store, item.id, location.id),
                      locale,
                    )}
                  </strong>
                  <small>{t(item.unit)}</small>
                </span>
              </article>
            ))}
          </div>
        </section>
      )}
      <section className="section-block">
        <div className="section-heading">
          <h2>{t("recentActivity")}</h2>
        </div>
        {isError ? (
          <InlineLoadError message={t("historyLoadFailed")} onRetry={retry} />
        ) : movements.length ? (
          <div className="activity-list">
            {movements.map((movement, index) => (
              <ItemMovementRow
                key={`${movement.transaction.id}-${index}`}
                store={store}
                item={item}
                movement={movement}
              />
            ))}
          </div>
        ) : (
          <EmptyState title={t("noActivity")} />
        )}
      </section>
    </div>
  );
}

export function LocationDetailPage({
  store,
  location,
  onBack,
}: {
  store: Store;
  location: NamedEntity;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const rows = store.items
    .map((item) => ({
      item,
      balance: itemBalance(store, item.id, location.id),
    }))
    .filter((row) => row.balance !== 0);
  const panelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    panelRef.current?.focus();
  }, []);

  // A location page is a balance page; without the permission it would show an
  // empty shelf for every location.
  if (!store.balancesVisible) {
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

  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className="page space-y-4 max-w-5xl mx-auto px-4 py-6 focus:outline-none"
    >
      <PageTitle
        title={localized(location, locale)}
        subtitle={`${formatNumber(rows.length, locale)} ${t("items")}`}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      {rows.length ? (
        <div className="management-list">
          {rows.map(({ item, balance }) => {
            const category = store.categories.find(
              (c) => c.id === item.categoryId,
            );
            return (
              <article className="management-row" key={item.id}>
                <ItemAvatar item={item} />
                <span>
                  <strong>{localized(item, locale)}</strong>
                  {category && <small>{localized(category, locale)}</small>}
                </span>
                <span className="balance-value">
                  <strong>{formatNumber(balance, locale)}</strong>
                  <small>{t(item.unit)}</small>
                </span>
              </article>
            );
          })}
        </div>
      ) : (
        <EmptyState
          title={t("noStockInLocation")}
          description={t("noStockInLocationHint")}
        />
      )}
    </div>
  );
}

export default function InventoryPage({
  store,
  catalog,
  list,
  onListChange,
}: {
  store: Store;
  catalog: CatalogActions;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { confirm } = useDialog();
  const [tab, setTab] = useState<InventoryTab>("items");
  const [view, setView] = useState<InventoryView>({ kind: "list" });
  const [returnFocusId, setReturnFocusId] = useState<string | null>(null);
  const lastOpenedRowId = useRef<string | null>(null);
  const [addingItem, setAddingItem] = useState(false);
  // Roles without inventory.balance.read browse the catalog, not the stock:
  // no quantities, status badges, stock filters or alert counts.
  const stockVisible = store.balancesVisible;
  const listVisible = view.kind === "list";

  // Search and paging are server-side: one page of `/items` or `/locations`,
  // never the whole catalog filtered in memory.
  const itemsPage = useInventoryItemsPage(list, listVisible && tab === "items");
  const locationsPage = useInventoryLocationsPage(
    list,
    listVisible && tab === "locations",
  );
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
    onListChange({ ...list, q: nextQuery, page: 1 });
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
    const candidates = Array.from(
      document.querySelectorAll<HTMLElement>("[data-row-id]"),
    ).filter((row) => row.dataset.rowId === returnFocusId);
    const target =
      candidates.find((row) => row.offsetParent !== null) ?? candidates[0];
    target?.focus();
    setReturnFocusId(null);
  }, [view.kind, returnFocusId]);

  const filterCounts = useMemo<Record<InventoryFilter, number>>(
    () => ({
      all: store.items.length,
      low: store.items.filter((item) =>
        matchesInventoryFilter(store, item, "low"),
      ).length,
      out: store.items.filter((item) =>
        matchesInventoryFilter(store, item, "out"),
      ).length,
    }),
    [store],
  );

  // The stock filter is applied to the returned page because `/items` has no
  // status filter yet; counts above stay global and come from the read model.
  const visibleItems = useMemo(() => {
    const rows =
      stockVisible && list.filter !== "all"
        ? itemsPage.items.filter((item) =>
            matchesInventoryFilter(store, item, list.filter),
          )
        : itemsPage.items;
    return sortInventoryItems(rows, list.sort, store, locale);
  }, [itemsPage.items, list.filter, list.sort, locale, stockVisible, store]);

  const openRow = (nextView: InventoryView, rowId: string) => {
    lastOpenedRowId.current = rowId;
    setReturnFocusId(null);
    setView(nextView);
  };

  function backToList() {
    setView({ kind: "list" });
    setReturnFocusId(lastOpenedRowId.current);
  }

  // Row detail views use the full catalog the store already holds; the list
  // itself only reads the server page.
  if (view.kind === "item") {
    const item = store.items.find((entry) => entry.id === view.itemId);
    if (!item) {
      return (
        <div className="page p-6">
          <EmptyState title={t("itemNotFound")} />
        </div>
      );
    }
    return <ItemDetailPage store={store} item={item} onBack={backToList} />;
  }

  if (view.kind === "location") {
    const location = store.locations.find(
      (entry) => entry.id === view.locationId,
    );
    if (!location) {
      return (
        <div className="page p-6">
          <EmptyState title={t("locationNotFound")} />
        </div>
      );
    }
    return (
      <LocationDetailPage
        store={store}
        location={location}
        onBack={backToList}
      />
    );
  }

  const filters: { id: InventoryFilter; label: string }[] = [
    { id: "all", label: t("all") },
    { id: "low", label: t("lowStock") },
    { id: "out", label: t("outOfStock") },
  ];

  const labels: ListLabels = {
    previous: locale === "fa" ? "قبلی" : "Previous",
    next: locale === "fa" ? "بعدی" : "Next",
    page: (page, of) =>
      locale === "fa"
        ? `صفحه ${localizeDigits(String(page))} از ${localizeDigits(String(of))}`
        : `Page ${page} of ${of}`,
    showing: (from, to, total) =>
      locale === "fa"
        ? `${localizeDigits(String(from))}–${localizeDigits(String(to))} از ${localizeDigits(String(total))}`
        : `${from}–${to} of ${total}`,
    loadMore: t("showMore"),
  };

  const itemsEmptyState: ListEmptyState = {
    none: (
      <EmptyState title={t("noItemsYet")} description={t("noItemsYetHint")} />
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
  const locationsEmptyState: ListEmptyState = {
    none: <EmptyState title={t("noLocationsYet")} />,
    noMatch: <EmptyState title={t("noLocationsFound")} />,
    pageEmpty: <EmptyState title={t("noLocationsOnPage")} />,
  };

  const handleQueryChange = (value: string) => {
    setSearchInput(value);
  };

  const handleFilterChange = (newFilter: InventoryFilter) => {
    onListChange({ ...list, filter: newFilter, page: 1 });
  };

  const handleSortChange = (sort: InventorySort) => {
    onListChange({ ...list, sort, page: 1 });
  };

  const handleTabChange = (value: string) => {
    setTab(value as InventoryTab);
    setSearchInput("");
    onListChange({
      ...list,
      q: "",
      page: 1,
      sort: DEFAULT_INVENTORY_SORT,
      filter: DEFAULT_INVENTORY_FILTER,
    });
  };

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

  const totalLabel =
    tab === "items"
      ? `${formatNumber(itemsPage.total, locale)} ${t("items")}`
      : `${formatNumber(locationsPage.total, locale)} ${t("locations")}`;

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:justify-end [&>div:first-child]:items-center [&>div:first-child]:mb-1 [&>div:first-child>div:first-child]:sr-only"
        title={t("inventory")}
        description={
          tab === "items" && stockVisible
            ? `${totalLabel} · ${t("allStock")}`
            : totalLabel
        }
        resultMeta={
          <span className="text-xs text-muted-foreground font-medium tabular-nums">
            {totalLabel}
          </span>
        }
        primaryAction={
          tab === "items" && store.canManageCatalog ? (
            <Button
              size="sm"
              className="gap-1.5 cursor-pointer text-xs font-semibold"
              onClick={() => setAddingItem(true)}
            >
              <Icon name="plus" />
              <span>{t("addItem")}</span>
            </Button>
          ) : null
        }
        toolbar={
          <div className="space-y-3">
            {stockVisible && (
              <Tabs
                value={tab}
                onValueChange={handleTabChange}
                className="w-full sm:w-auto"
              >
                <TabsList className="grid w-full grid-cols-2 sm:w-auto">
                  {/* The lists render inside EntityBrowser, not TabsContent, so
                      Radix must not point aria-controls at a missing panel. */}
                  <TabsTrigger
                    value="items"
                    aria-controls={undefined}
                    className="text-xs text-muted-foreground"
                  >
                    {t("items")}
                  </TabsTrigger>
                  <TabsTrigger
                    value="locations"
                    aria-controls={undefined}
                    className="text-xs text-muted-foreground"
                  >
                    {t("locations")}
                  </TabsTrigger>
                </TabsList>
              </Tabs>
            )}

            <ListToolbar
              id="inventory"
              search={{
                value: tab === "items" ? searchInput : "",
                onChange: handleQueryChange,
                placeholder: t(
                  tab === "items" ? "searchItems" : "searchLocations",
                ),
                disabled: tab === "locations",
                note:
                  tab === "locations"
                    ? t("locationsSearchUnavailable")
                    : undefined,
              }}
              sort={
                tab === "items"
                  ? {
                      options: [
                        { value: "nameAsc", label: t("sortNameAsc") },
                        { value: "nameDesc", label: t("sortNameDesc") },
                        ...(stockVisible
                          ? [
                              {
                                value: "stockLow",
                                label: t("sortStockLow"),
                              },
                              {
                                value: "stockHigh",
                                label: t("sortStockHigh"),
                              },
                            ]
                          : []),
                      ] as SortOption<InventorySort>[],
                      value: list.sort,
                      onChange: handleSortChange,
                    }
                  : undefined
              }
              filter={
                tab === "items" && stockVisible
                  ? {
                      activeCount: list.filter !== "all" ? 1 : 0,
                      onReset: () =>
                        handleFilterChange(DEFAULT_INVENTORY_FILTER),
                      children: (
                        <FilterGroup
                          label={t("status")}
                          options={filters.map((entry) => ({
                            value: entry.id,
                            label: `${entry.label} (${localizeDigits(String(filterCounts[entry.id]))})`,
                          }))}
                          value={list.filter}
                          onChange={handleFilterChange}
                        />
                      ),
                    }
                  : undefined
              }
            />
          </div>
        }
      >
        {tab === "items" ? (
          <ListResults<Item, InventorySort>
            mode="pages"
            storageKey="inventory.items"
            pageSize={list.size}
            query={{
              page: list.page,
              size: list.size,
              q: list.q,
              filters: { filter: list.filter },
              sort: list.sort,
            }}
            total={itemsPage.total}
            status={itemsPage.status}
            items={visibleItems}
            onPageChange={handlePageChange}
            onSizeChange={handleSizeChange}
            onLoadMore={() => undefined}
            hasMore={false}
            emptyState={itemsEmptyState}
            labels={labels}
            errorState={
              <InlineLoadError
                message={t("loadFailed")}
                onRetry={itemsPage.retry}
              />
            }
            renderItems={(items) => (
              <EntityDataTable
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
                    {items.map((item) => {
                      const category = store.categories.find(
                        (c) => c.id === item.categoryId,
                      );
                      return (
                        <button
                          type="button"
                          key={item.id}
                          data-row-id={item.id}
                          className="entity-card"
                          onClick={() =>
                            openRow({ kind: "item", itemId: item.id }, item.id)
                          }
                        >
                          <ItemAvatar item={item} />
                          <span className="entity-card__copy">
                            <strong>{localized(item, locale)}</strong>
                            {category && (
                              <small>{localized(category, locale)}</small>
                            )}
                          </span>
                          {stockVisible && (
                            <>
                              <span className="balance-value">
                                <strong>
                                  {formatNumber(
                                    itemBalance(store, item.id),
                                    locale,
                                  )}
                                </strong>
                                <small>{t(item.unit)}</small>
                              </span>
                              <StockStatusBadge
                                status={stockStatus(store, item)}
                              />
                            </>
                          )}
                          <Icon name="chevron" />
                        </button>
                      );
                    })}
                  </div>
                }
              >
                {items.map((item) => {
                  const category = store.categories.find(
                    (c) => c.id === item.categoryId,
                  );
                  return (
                    <TableRow
                      key={item.id}
                      data-row-id={item.id}
                      tabIndex={0}
                      role="button"
                      aria-label={`${localized(item, locale)}, ${formatNumber(itemBalance(store, item.id), locale)} ${t(item.unit)}`}
                      className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                      onClick={() =>
                        openRow({ kind: "item", itemId: item.id }, item.id)
                      }
                      onKeyDown={(event) => {
                        if (!rowKeyActivates(event)) return;
                        event.preventDefault();
                        openRow({ kind: "item", itemId: item.id }, item.id);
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
                          {formatNumber(itemBalance(store, item.id), locale)}{" "}
                          <span className="font-normal text-muted-foreground">
                            {t(item.unit)}
                          </span>
                        </TableCell>
                      )}
                      {stockVisible && (
                        <TableCell className="py-3 px-4">
                          <StockStatusBadge status={stockStatus(store, item)} />
                        </TableCell>
                      )}
                      <TableCell className="py-3 px-4 text-end text-muted-foreground">
                        <Icon name="chevron" />
                      </TableCell>
                    </TableRow>
                  );
                })}
              </EntityDataTable>
            )}
          />
        ) : (
          <ListResults<NamedEntity, InventorySort>
            mode="pages"
            storageKey="inventory.locations"
            pageSize={list.size}
            query={{
              page: list.page,
              size: list.size,
              q: "",
              filters: {},
              sort: list.sort,
            }}
            total={locationsPage.total}
            status={locationsPage.status}
            items={locationsPage.items}
            onPageChange={handlePageChange}
            onSizeChange={handleSizeChange}
            onLoadMore={() => undefined}
            hasMore={false}
            emptyState={locationsEmptyState}
            labels={labels}
            errorState={
              <InlineLoadError
                message={t("loadFailed")}
                onRetry={locationsPage.retry}
              />
            }
            renderItems={(locations) => (
              <EntityDataTable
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
                    {locations.map((location) => {
                      const itemCount = store.items.filter(
                        (item) =>
                          itemBalance(store, item.id, location.id) !== 0,
                      ).length;
                      return (
                        <button
                          type="button"
                          key={location.id}
                          data-row-id={location.id}
                          className="entity-card"
                          onClick={() =>
                            openRow(
                              {
                                kind: "location",
                                locationId: location.id,
                              },
                              location.id,
                            )
                          }
                        >
                          <span className="location-row__icon">
                            <Icon name="location" />
                          </span>
                          <span className="entity-card__copy">
                            <strong>{localized(location, locale)}</strong>
                            <small>
                              {formatNumber(itemCount, locale)} {t("items")}
                            </small>
                          </span>
                          <Icon name="chevron" />
                        </button>
                      );
                    })}
                  </div>
                }
              >
                {locations.map((location) => {
                  const itemCount = store.items.filter(
                    (item) => itemBalance(store, item.id, location.id) !== 0,
                  ).length;
                  return (
                    <TableRow
                      key={location.id}
                      data-row-id={location.id}
                      tabIndex={0}
                      role="button"
                      aria-label={`${localized(location, locale)}, ${formatNumber(itemCount, locale)} ${t("items")}`}
                      className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                      onClick={() =>
                        openRow(
                          { kind: "location", locationId: location.id },
                          location.id,
                        )
                      }
                      onKeyDown={(event) => {
                        if (!rowKeyActivates(event)) return;
                        event.preventDefault();
                        openRow(
                          { kind: "location", locationId: location.id },
                          location.id,
                        );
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
                        {formatNumber(itemCount, locale)} {t("items")}
                      </TableCell>
                      <TableCell className="py-3 px-4 text-end text-muted-foreground">
                        <Icon name="chevron" />
                      </TableCell>
                    </TableRow>
                  );
                })}
              </EntityDataTable>
            )}
          />
        )}
      </EntityBrowser>

      {addingItem && (
        <CatalogEntryDialog
          kind="items"
          store={store}
          onClose={() => setAddingItem(false)}
          onSave={async (entry) => {
            try {
              await catalog.save(entry, true);
              setAddingItem(false);
            } catch (error) {
              await confirm({
                title: t("actionFailedTitle"),
                body: describeError(error, t("actionFailedFallback")),
                confirmLabel: t("close"),
                cancelLabel: "",
                tone: "warning",
              });
            }
          }}
        />
      )}
    </div>
  );
}
