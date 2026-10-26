"use client";

import {
  Badge,
  Button,
  cn,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  EntityPagination,
  EntitySearchField,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  Tabs,
  TabsList,
  TabsTrigger,
} from "@manovaspace/ui";
import { useState } from "react";
import { type Locale, useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import {
  addCatalogEntry,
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
import Icon from "./Icon";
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

export function ItemAvatar({ item }: { item: Item }) {
  return (
    <span className={`item-avatar item-avatar--${item.color}`}>
      {item.glyph}
    </span>
  );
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
    ok: "border-emerald-500/30 text-emerald-700 bg-emerald-50 dark:text-emerald-400 dark:bg-emerald-950/40 dark:border-emerald-800",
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
  const movements = itemMovements(store, item.id).slice(
    0,
    RECENT_MOVEMENT_LIMIT,
  );

  return (
    <div className="page space-y-4 max-w-5xl mx-auto px-4 py-6">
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
        <dl className="detail-summary__facts">
          <div>
            <dt>{t("totalStock")}</dt>
            <dd>
              {formatNumber(itemBalance(store, item.id), locale)} {t(item.unit)}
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
      </section>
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
      <section className="section-block">
        <div className="section-heading">
          <h2>{t("recentActivity")}</h2>
        </div>
        {movements.length ? (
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
          <EmptyState icon="history" title={t("noActivity")} />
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

  return (
    <div className="page space-y-4 max-w-5xl mx-auto px-4 py-6">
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
        <EmptyState icon="box" title={t("noStockInLocation")} />
      )}
    </div>
  );
}

export default function InventoryPage({
  store,
  update,
  filter,
  onFilterChange,
}: {
  store: Store;
  update: (updater: (store: Store) => Store) => void;
  filter: InventoryFilter;
  onFilterChange: (filter: InventoryFilter) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [tab, setTab] = useState<InventoryTab>("items");
  const [view, setView] = useState<InventoryView>({ kind: "list" });
  const [query, setQuery] = useState("");
  const [addingItem, setAddingItem] = useState(false);
  const [page, setPage] = useState(1);

  const backToList = () => setView({ kind: "list" });

  if (view.kind === "item") {
    const item = store.items.find((entry) => entry.id === view.itemId);
    if (!item) {
      return (
        <div className="page p-6">
          <EmptyState icon="box" title={t("noResults")} />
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
          <EmptyState icon="location" title={t("noResults")} />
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

  const normalizedQuery = query.toLowerCase().trim();

  const filters: { id: InventoryFilter; label: string }[] = [
    { id: "all", label: t("all") },
    { id: "low", label: t("lowStock") },
    { id: "out", label: t("outOfStock") },
  ];

  const matchingQueryItems = store.items.filter((item) =>
    localized(item, locale).toLowerCase().includes(normalizedQuery),
  );

  const filterCounts: Record<InventoryFilter, number> = {
    all: matchingQueryItems.length,
    low: matchingQueryItems.filter((item) =>
      matchesInventoryFilter(store, item, "low"),
    ).length,
    out: matchingQueryItems.filter((item) =>
      matchesInventoryFilter(store, item, "out"),
    ).length,
  };

  const items = matchingQueryItems.filter((item) =>
    matchesInventoryFilter(store, item, filter),
  );

  const locations = store.locations.filter((location) =>
    localized(location, locale).toLowerCase().includes(normalizedQuery),
  );

  const pageSize = 15;
  const totalPages = Math.max(1, Math.ceil(items.length / pageSize));
  const safePage = Math.min(Math.max(1, page), totalPages);
  const start = (safePage - 1) * pageSize;
  const paginatedItems = items.slice(start, start + pageSize);

  const shouldShowSearch = tab === "items" || store.locations.length > 6;

  const handleQueryChange = (val: string) => {
    setQuery(val);
    setPage(1);
  };

  const handleFilterChange = (newFilter: InventoryFilter) => {
    onFilterChange(newFilter);
    setPage(1);
  };

  const handleTabChange = (val: string) => {
    setTab(val as InventoryTab);
    setQuery("");
    setPage(1);
  };

  const handleClearAll = () => {
    setQuery("");
    onFilterChange("all");
    setPage(1);
  };

  const filterChips: EntityFilterChip[] = [];
  if (query) {
    filterChips.push({
      key: "search",
      label: `${t("search")}: ${query}`,
      onRemove: () => handleQueryChange(""),
    });
  }
  if (tab === "items" && filter !== "all") {
    filterChips.push({
      key: "status",
      label: `${t("status")}: ${t(filter === "low" ? "lowStock" : "outOfStock")}`,
      onRemove: () => handleFilterChange("all"),
    });
  }

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:justify-end [&>div:first-child]:items-center [&>div:first-child]:mb-1 [&>div:first-child>div:first-child]:sr-only"
        title={t("inventory")}
        description={
          tab === "items"
            ? `${formatNumber(items.length, locale)} ${t("items")} · ${t("allStock")}`
            : `${formatNumber(locations.length, locale)} ${t("locations")}`
        }
        resultMeta={
          <span className="text-xs text-muted-foreground font-medium tabular-nums">
            {tab === "items"
              ? `${formatNumber(items.length, locale)} ${t("items")}`
              : `${formatNumber(locations.length, locale)} ${t("locations")}`}
          </span>
        }
        primaryAction={
          tab === "items" ? (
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
            <Tabs
              value={tab}
              onValueChange={handleTabChange}
              className="w-full sm:w-auto"
            >
              <TabsList className="grid w-full grid-cols-2 sm:w-auto">
                <TabsTrigger value="items" className="text-xs">
                  {t("items")}
                </TabsTrigger>
                <TabsTrigger value="locations" className="text-xs">
                  {t("locations")}
                </TabsTrigger>
              </TabsList>
            </Tabs>

            <EntityFilterBar
              chips={filterChips}
              clearAllLabel={t("clearAllFilters")}
              onClearAll={handleClearAll}
              removeChipLabel={t("clearFilter")}
              filtersLabel={t("filters")}
              filtersSheetTitle={t("filters")}
              showResultsLabel={t("showResults")}
            >
              {shouldShowSearch && (
                <EntitySearchField
                  id="inventory-search"
                  label={t(tab === "items" ? "searchItems" : "searchLocations")}
                  placeholder={t(
                    tab === "items" ? "searchItems" : "searchLocations",
                  )}
                  value={query}
                  onValueChange={handleQueryChange}
                  onClear={() => handleQueryChange("")}
                  clearLabel={t("clearFilter")}
                />
              )}

              {tab === "items" ? (
                <div
                  className="flex flex-wrap items-center gap-1.5"
                  aria-label={t("status")}
                >
                  {filters.map((entry) => {
                    const count = filterCounts[entry.id];
                    const isSelected = filter === entry.id;
                    return (
                      <Button
                        key={entry.id}
                        type="button"
                        size="sm"
                        variant={isSelected ? "default" : "outline"}
                        className={cn(
                          "h-8 gap-1.5 rounded-lg text-xs font-medium cursor-pointer transition-colors",
                          !isSelected &&
                            "text-muted-foreground hover:text-foreground",
                        )}
                        onClick={() => handleFilterChange(entry.id)}
                      >
                        <span>{entry.label}</span>
                        <Badge
                          variant={isSelected ? "secondary" : "outline"}
                          className={cn(
                            "px-1.5 py-0 text-[10px] tabular-nums font-medium",
                            entry.id === "low" &&
                              count > 0 &&
                              !isSelected &&
                              "text-amber-600 border-amber-300 dark:text-amber-400 dark:border-amber-700",
                            entry.id === "out" &&
                              count > 0 &&
                              !isSelected &&
                              "text-rose-600 border-rose-300 dark:text-rose-400 dark:border-rose-700",
                          )}
                        >
                          {localizeDigits(String(count))}
                        </Badge>
                      </Button>
                    );
                  })}
                </div>
              ) : null}
            </EntityFilterBar>
          </div>
        }
        footer={
          tab === "items" && totalPages > 1 ? (
            <div className="pt-2">
              <EntityPagination
                page={safePage}
                totalPages={totalPages}
                prevLabel={locale === "fa" ? "قبلی" : "Previous"}
                nextLabel={locale === "fa" ? "بعدی" : "Next"}
                pageOf={({ page: p, total: tot }) =>
                  locale === "fa"
                    ? `صفحه ${p} از ${tot}`
                    : `Page ${p} of ${tot}`
                }
                onPageChange={setPage}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </div>
          ) : undefined
        }
      >
        {tab === "items" ? (
          <EntityDataTable
            colSpan={5}
            state={{
              isLoading: false,
              isError: false,
              isEmpty: items.length === 0,
              hasActiveFilters: Boolean(query || filter !== "all"),
              loadErrorMessage: t("noResults"),
              emptyMessage: t("noResults"),
              emptyFilteredMessage: t("noResults"),
              clearFiltersLabel: t("clearAllFilters"),
              onClearFilters: handleClearAll,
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
                  <TableHead className="py-2.5 px-4 text-xs font-semibold">
                    {t("totalStock")}
                  </TableHead>
                  <TableHead className="py-2.5 px-4 text-xs font-semibold">
                    {t("status")}
                  </TableHead>
                  <TableHead className="py-2.5 px-4 text-xs font-semibold w-10 text-end">
                    <span className="sr-only">›</span>
                  </TableHead>
                </TableRow>
              </TableHeader>
            }
            mobile={
              <div className="entity-list inventory-list">
                {paginatedItems.map((item) => {
                  const category = store.categories.find(
                    (c) => c.id === item.categoryId,
                  );
                  return (
                    <button
                      type="button"
                      key={item.id}
                      className="entity-card"
                      onClick={() => setView({ kind: "item", itemId: item.id })}
                    >
                      <ItemAvatar item={item} />
                      <span className="entity-card__copy">
                        <strong>{localized(item, locale)}</strong>
                        {category && (
                          <small>{localized(category, locale)}</small>
                        )}
                      </span>
                      <span className="balance-value">
                        <strong>
                          {formatNumber(itemBalance(store, item.id), locale)}
                        </strong>
                        <small>{t(item.unit)}</small>
                      </span>
                      <StockStatusBadge status={stockStatus(store, item)} />
                      <Icon name="chevron" />
                    </button>
                  );
                })}
              </div>
            }
          >
            {paginatedItems.map((item) => {
              const category = store.categories.find(
                (c) => c.id === item.categoryId,
              );
              return (
                <TableRow
                  key={item.id}
                  className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                  onClick={() => setView({ kind: "item", itemId: item.id })}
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
                  <TableCell className="py-3 px-4 text-xs font-semibold tabular-nums text-foreground">
                    {formatNumber(itemBalance(store, item.id), locale)}{" "}
                    <span className="font-normal text-muted-foreground">
                      {t(item.unit)}
                    </span>
                  </TableCell>
                  <TableCell className="py-3 px-4">
                    <StockStatusBadge status={stockStatus(store, item)} />
                  </TableCell>
                  <TableCell className="py-3 px-4 text-end text-muted-foreground">
                    <Icon name="chevron" />
                  </TableCell>
                </TableRow>
              );
            })}
          </EntityDataTable>
        ) : (
          <EntityDataTable
            colSpan={3}
            state={{
              isLoading: false,
              isError: false,
              isEmpty: locations.length === 0,
              hasActiveFilters: Boolean(query),
              loadErrorMessage: t("noResults"),
              emptyMessage: t("noResults"),
              emptyFilteredMessage: t("noResults"),
              clearFiltersLabel: t("clearAllFilters"),
              onClearFilters: () => setQuery(""),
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
                    (item) => itemBalance(store, item.id, location.id) !== 0,
                  ).length;
                  return (
                    <button
                      type="button"
                      key={location.id}
                      className="entity-card"
                      onClick={() =>
                        setView({ kind: "location", locationId: location.id })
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
                  className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                  onClick={() =>
                    setView({ kind: "location", locationId: location.id })
                  }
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
      </EntityBrowser>

      {addingItem && (
        <CatalogEntryDialog
          kind="items"
          store={store}
          onClose={() => setAddingItem(false)}
          onSave={(entry) => {
            update((current) => addCatalogEntry(current, entry));
            setAddingItem(false);
          }}
        />
      )}
    </div>
  );
}
