"use client";

import {
  Badge,
  Button,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  type EntityListQueryState,
  EntityPagination,
  EntitySearchField,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useState } from "react";
import { type Locale, useI18n } from "../lib/i18n";
import {
  addCatalogEntry,
  type CatalogKind,
  type Item,
  type NamedEntity,
  type Store,
  updateCategory,
  updateItem,
  updateLocation,
  updateReason,
} from "../lib/store";
import { useAdaptiveList } from "../lib/useAdaptiveList";
import CatalogDetailPanel from "./CatalogDetailPanel";
import CatalogEntryDialog, { catalogTitleKeys } from "./CatalogEntryDialog";
import Icon from "./Icon";
import { IconButton } from "./ui";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

function ItemAvatar({ item }: { item: Item }) {
  return (
    <span className={`item-avatar item-avatar--${item.color}`}>
      {item.glyph}
    </span>
  );
}

export default function CatalogPage({
  store,
  update,
}: {
  store: Store;
  update: (updater: (store: Store) => Store) => void;
}) {
  const { locale, t } = useI18n();
  const [catalog, setCatalog] = useState<CatalogKind>("items");
  const [statusFilter, setStatusFilter] = useState<
    "all" | "active" | "inactive"
  >("active");
  const [selectedEntityId, setSelectedEntityId] = useState<string | null>(null);
  const [addingEntry, setAddingEntry] = useState(false);
  const [editingEntry, setEditingEntry] = useState<{
    kind: CatalogKind;
    value: Item | NamedEntity;
  } | null>(null);

  const activeEntities = store[catalog];

  const matchesStatus = (entity: { active?: boolean }) => {
    if (statusFilter === "all") return true;
    const isActive = entity.active !== false;
    return statusFilter === "active" ? isActive : !isActive;
  };

  const statusFilteredEntities = (
    activeEntities as (Item | NamedEntity)[]
  ).filter(matchesStatus);

  const {
    query: catalogQuery,
    setQuery: setCatalogQuery,
    clearQuery,
    shouldShowSearch,
    paginatedItems,
    totalPages,
    page,
    setPage,
    totalMatching,
  } = useAdaptiveList(statusFilteredEntities, {
    threshold: 6,
    pageSize: 15,
    filter: (entity, q) =>
      localized(entity, locale).toLowerCase().includes(q.toLowerCase().trim()),
  });

  const hasCatalogResults = totalMatching > 0;
  const visibleCount = totalMatching;

  const handleClearAll = () => {
    clearQuery();
    setStatusFilter("all");
    setPage(1);
  };

  const filterChips: EntityFilterChip[] = [];
  if (catalogQuery.trim() !== "") {
    filterChips.push({
      key: "q",
      label: `${t("search")}: ${catalogQuery.trim()}`,
      onRemove: () => {
        clearQuery();
        setPage(1);
      },
    });
  }
  if (statusFilter !== "all") {
    filterChips.push({
      key: "status",
      label: `${t("status")}: ${t(
        statusFilter === "active" ? "activeOnly" : "inactiveOnly",
      )}`,
      onRemove: () => {
        setStatusFilter("all");
        setPage(1);
      },
    });
  }

  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: !hasCatalogResults,
    hasActiveFilters: statusFilter !== "all" || catalogQuery !== "",
    loadErrorMessage:
      locale === "fa" ? "خطا در بارگذاری اطلاعات" : "Error loading data",
    emptyMessage: t("noResults"),
    emptyFilteredMessage: t("noResults"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: handleClearAll,
  };

  const tableHeader = (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {catalog === "items" ? t("items") : t("name")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {catalog === "items"
            ? t("categories")
            : catalog === "reasons"
              ? t("reasonType")
              : t(catalog)}
        </TableHead>
        {catalog === "items" && (
          <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
            {t("unit")} / {t("conditions")}
          </TableHead>
        )}
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-28 text-center">
          {t("status")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-16 text-end">
          <span className="sr-only">
            {locale === "fa" ? "عملیات" : "Actions"}
          </span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  const mobileList = (
    <div className="divide-y divide-border">
      {catalog === "items"
        ? (paginatedItems as Item[]).map((item) => {
            const isActive = item.active !== false;
            return (
              <button
                type="button"
                key={item.id}
                className="flex w-full items-center justify-between gap-3 p-3 text-start hover:bg-surface-sunken/60 transition-colors"
                onClick={() => setSelectedEntityId(item.id)}
              >
                <div className="flex items-center gap-2.5 min-w-0">
                  <ItemAvatar item={item} />
                  <div className="min-w-0">
                    <p className="text-xs font-semibold truncate text-foreground">
                      {localized(item, locale)}
                    </p>
                    <p className="text-[11px] text-muted-foreground truncate">
                      {t(item.unit)} · {t(item.condition)}
                    </p>
                  </div>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  <Badge
                    variant={isActive ? "default" : "secondary"}
                    className={
                      isActive
                        ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/20 text-[10px]"
                        : "text-[10px]"
                    }
                  >
                    {isActive ? t("active") : t("inactive")}
                  </Badge>
                  <Icon
                    name="chevron"
                    className="size-4 text-muted-foreground"
                  />
                </div>
              </button>
            );
          })
        : (paginatedItems as NamedEntity[]).map((entry) => {
            const isActive = entry.active !== false;
            return (
              <button
                type="button"
                key={entry.id}
                className="flex w-full items-center justify-between gap-3 p-3 text-start hover:bg-surface-sunken/60 transition-colors"
                onClick={() => setSelectedEntityId(entry.id)}
              >
                <div className="flex items-center gap-2.5 min-w-0">
                  <span className="list-dot" />
                  <div className="min-w-0">
                    <p className="text-xs font-semibold truncate text-foreground">
                      {localized(entry, locale)}
                    </p>
                    {entry.type && (
                      <p className="text-[11px] text-muted-foreground truncate">
                        {t(entry.type)}
                      </p>
                    )}
                  </div>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  <Badge
                    variant={isActive ? "default" : "secondary"}
                    className={
                      isActive
                        ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/20 text-[10px]"
                        : "text-[10px]"
                    }
                  >
                    {isActive ? t("active") : t("inactive")}
                  </Badge>
                  <Icon
                    name="chevron"
                    className="size-4 text-muted-foreground"
                  />
                </div>
              </button>
            );
          })}
    </div>
  );

  const editDialog = editingEntry && (
    <CatalogEntryDialog
      kind={editingEntry.kind}
      store={store}
      initialValue={editingEntry.value}
      onClose={() => setEditingEntry(null)}
      onSave={(entry) => {
        if (entry.kind === "items") {
          update((current) => updateItem(current, entry.value));
        } else if (entry.kind === "categories") {
          update((current) => updateCategory(current, entry.value));
        } else if (entry.kind === "locations") {
          update((current) => updateLocation(current, entry.value));
        } else if (entry.kind === "reasons") {
          update((current) => updateReason(current, entry.value));
        }
        setEditingEntry(null);
      }}
    />
  );

  const selectedEntity = selectedEntityId
    ? catalog === "items"
      ? store.items.find((i) => i.id === selectedEntityId)
      : (store[catalog] as NamedEntity[]).find((e) => e.id === selectedEntityId)
    : null;

  if (selectedEntityId && selectedEntity) {
    return (
      <>
        <CatalogDetailPanel
          kind={catalog}
          id={selectedEntityId}
          store={store}
          update={update}
          onBack={() => setSelectedEntityId(null)}
          onEdit={() => {
            setEditingEntry({ kind: catalog, value: selectedEntity });
          }}
        />
        {editDialog}
      </>
    );
  }

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-2 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:mb-0 [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:first-child]:gap-2 [&>div:first-child_h2]:text-base [&>div:first-child_h2]:sm:text-lg [&>div:first-child_h2]:font-bold [&>div:first-child_h2]:inline-flex [&>div:first-child_h2]:items-baseline [&>div:first-child_h2]:gap-2 [&>div:first-child_p]:inline-block [&>div:first-child_p]:mt-0 [&>div:first-child_p]:text-xs [&>div:first-child_.shrink-0]:pt-0"
        title={t("catalog")}
        description={`${visibleCount} ${t(catalog)}`}
        primaryAction={
          <Button
            size="sm"
            className="h-8 gap-1.5 text-xs rounded-lg"
            onClick={() => setAddingEntry(true)}
          >
            <Icon name="plus" />
            <span>{t(catalogTitleKeys[catalog])}</span>
          </Button>
        }
        toolbar={
          <EntityFilterBar
            chips={filterChips}
            clearAllLabel={t("clearAllFilters")}
            onClearAll={handleClearAll}
            removeChipLabel={t("clearFilter")}
            filtersLabel={t("filters")}
            filtersSheetTitle={t("filters")}
            showResultsLabel={t("showResults")}
            className="text-xs"
          >
            {shouldShowSearch && (
              <EntitySearchField
                id="catalog-search"
                label={t("search")}
                placeholder={t("search")}
                value={catalogQuery}
                onValueChange={setCatalogQuery}
                onClear={clearQuery}
                clearLabel={t("clearFilter")}
              />
            )}

            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <span className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("catalog")}
              </span>
              <div className="flex flex-wrap items-center gap-1.5">
                {(["items", "locations", "categories", "reasons"] as const).map(
                  (entry) => (
                    <Button
                      key={entry}
                      type="button"
                      variant={catalog === entry ? "default" : "outline"}
                      size="sm"
                      className="h-8 text-xs rounded-lg"
                      onClick={() => {
                        setCatalog(entry);
                        clearQuery();
                        setPage(1);
                        setSelectedEntityId(null);
                      }}
                    >
                      {t(entry)}
                    </Button>
                  ),
                )}
              </div>
            </div>

            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <span className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("status")}
              </span>
              <div className="flex flex-wrap items-center gap-1.5">
                {(["active", "inactive", "all"] as const).map((filter) => (
                  <Button
                    key={filter}
                    type="button"
                    variant={statusFilter === filter ? "secondary" : "ghost"}
                    size="sm"
                    className="h-8 text-xs rounded-lg"
                    onClick={() => {
                      setStatusFilter(filter);
                      setPage(1);
                    }}
                  >
                    {t(
                      filter === "all"
                        ? "allStatuses"
                        : filter === "active"
                          ? "activeOnly"
                          : "inactiveOnly",
                    )}
                  </Button>
                ))}
              </div>
            </div>
          </EntityFilterBar>
        }
        footer={
          totalPages > 1 ? (
            <div className="pt-2">
              <EntityPagination
                page={page}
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
        <EntityDataTable
          colSpan={catalog === "items" ? 5 : 4}
          state={queryState}
          header={tableHeader}
          mobile={mobileList}
        >
          {catalog === "items"
            ? (paginatedItems as Item[]).map((item) => {
                const category = store.categories.find(
                  (c) => c.id === item.categoryId,
                );
                const isActive = item.active !== false;
                return (
                  <TableRow
                    key={item.id}
                    className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                    onClick={() => setSelectedEntityId(item.id)}
                  >
                    <TableCell className="py-3 px-4 text-xs font-medium">
                      <div className="flex items-center gap-2.5">
                        <ItemAvatar item={item} />
                        <span className="font-semibold text-foreground">
                          {localized(item, locale)}
                        </span>
                      </div>
                    </TableCell>
                    <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                      {category ? localized(category, locale) : "—"}
                    </TableCell>
                    <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                      {t(item.unit)} · {t(item.condition)}
                    </TableCell>
                    <TableCell className="py-3 px-4 text-center">
                      <Badge
                        variant={isActive ? "default" : "secondary"}
                        className={
                          isActive
                            ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/20 text-[10px]"
                            : "text-[10px]"
                        }
                      >
                        {isActive ? t("active") : t("inactive")}
                      </Badge>
                    </TableCell>
                    <TableCell className="py-3 px-4 text-end">
                      <IconButton
                        icon="chevron"
                        label={t("edit")}
                        className="size-7"
                      />
                    </TableCell>
                  </TableRow>
                );
              })
            : (paginatedItems as NamedEntity[]).map((entry) => {
                const isActive = entry.active !== false;
                return (
                  <TableRow
                    key={entry.id}
                    className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                    onClick={() => setSelectedEntityId(entry.id)}
                  >
                    <TableCell className="py-3 px-4 text-xs font-medium">
                      <div className="flex items-center gap-2.5">
                        <span className="list-dot" />
                        <span className="font-semibold text-foreground">
                          {localized(entry, locale)}
                        </span>
                      </div>
                    </TableCell>
                    <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                      {entry.type ? t(entry.type) : "—"}
                    </TableCell>
                    <TableCell className="py-3 px-4 text-center">
                      <Badge
                        variant={isActive ? "default" : "secondary"}
                        className={
                          isActive
                            ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 border-emerald-500/20 text-[10px]"
                            : "text-[10px]"
                        }
                      >
                        {isActive ? t("active") : t("inactive")}
                      </Badge>
                    </TableCell>
                    <TableCell className="py-3 px-4 text-end">
                      <IconButton
                        icon="chevron"
                        label={t("edit")}
                        className="size-7"
                      />
                    </TableCell>
                  </TableRow>
                );
              })}
        </EntityDataTable>
      </EntityBrowser>

      {addingEntry && (
        <CatalogEntryDialog
          kind={catalog}
          store={store}
          onClose={() => setAddingEntry(false)}
          onSave={(entry) => {
            update((current) => addCatalogEntry(current, entry));
            setAddingEntry(false);
          }}
        />
      )}
      {editDialog}
    </div>
  );
}
