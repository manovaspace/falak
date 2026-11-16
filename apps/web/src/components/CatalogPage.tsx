"use client";

import {
  Badge,
  Button,
  type EntityListQueryState,
  EntityPagination,
  FloatingActionButton,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useMemo, useRef, useState } from "react";
import { countLabel } from "../lib/count-label";
import { apiErrorMessageKey } from "../lib/errors";
import { useI18n } from "../lib/i18n";
import { localizedName } from "../lib/localized-name";
import { normalizeSearchText } from "../lib/search-text";
import { useShellTitle } from "../lib/shell-title";
import type {
  CatalogActions,
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
} from "../lib/store";
import { useAdaptiveList } from "../lib/useAdaptiveList";
import AdaptiveEntityTable from "./AdaptiveEntityTable";
import CatalogDetailPanel from "./CatalogDetailPanel";
import CatalogEntryDialog, { catalogTitleKeys } from "./CatalogEntryDialog";
import { useDialog } from "./Dialog";
import Icon from "./Icon";
import { ItemAvatar } from "./ItemAvatar";
import ListToolbar from "./ListToolbar";

const KINDS: CatalogKind[] = ["items", "locations", "categories", "reasons"];
const COUNT_KINDS = {
  items: "item",
  locations: "location",
  categories: "category",
  reasons: "reason",
} as const;
type StatusFilter = "all" | "active" | "inactive";
const STATUSES: StatusFilter[] = ["active", "inactive", "all"];
type NameSort = "nameAsc" | "nameDesc";
const STATUS_LABEL_KEY = {
  all: "allStatuses",
  active: "activeOnly",
  inactive: "inactiveOnly",
} as const;

function StatusBadge({ active }: { active: boolean }) {
  const { t } = useI18n();
  return (
    <Badge
      variant={active ? "default" : "secondary"}
      className={
        active
          ? "border-status-success/20 bg-status-success/15 text-[11px] text-success-ink"
          : "text-[11px]"
      }
    >
      {active ? t("active") : t("inactive")}
    </Badge>
  );
}

export const CATALOG_KINDS: readonly CatalogKind[] = KINDS;

export default function CatalogPage({
  kind: catalog,
  store,
  actions,
}: {
  kind: CatalogKind;
  store: Store;
  actions: CatalogActions;
}) {
  const { confirm } = useDialog();
  const { locale, t, localizeDigits } = useI18n();
  useShellTitle(t(catalog));
  const router = useRouter();
  const pathname = usePathname();
  const params = useSearchParams();
  // True once this page pushed the detail entry itself, so "back" can pop it.
  const pushedDetail = useRef(false);

  // Navigation state lives in the URL so the browser back button works.
  const statusParam = params.get("status");
  const statusFilter: StatusFilter = STATUSES.includes(
    statusParam as StatusFilter,
  )
    ? (statusParam as StatusFilter)
    : "active";
  const selectedEntityId = params.get("id");

  const [sort, setSort] = useState<NameSort>("nameAsc");
  const [addingEntry, setAddingEntry] = useState(false);
  const [editingEntry, setEditingEntry] = useState<{
    kind: CatalogKind;
    value: Item | NamedEntity;
  } | null>(null);

  const navigate = (
    next: { status?: StatusFilter; id?: string | null },
    mode: "push" | "replace",
  ) => {
    const sp = new URLSearchParams();
    const status = next.status ?? statusFilter;
    const id = next.id === undefined ? null : next.id;
    if (status !== "active") sp.set("status", status);
    if (id) sp.set("id", id);
    const qs = sp.toString();
    const href = qs ? `${pathname}?${qs}` : pathname;
    if (mode === "push") router.push(href, { scroll: false });
    else router.replace(href, { scroll: false });
  };

  // Same URL that `navigate` pushes for a detail, used as the link target.
  const entityHref = (id: string) => {
    const sp = new URLSearchParams();
    if (statusFilter !== "active") sp.set("status", statusFilter);
    sp.set("id", id);
    return `${pathname}?${sp.toString()}`;
  };

  const openEntity = (id: string) => {
    pushedDetail.current = true;
    navigate({ id }, "push");
  };
  const closeEntity = () => {
    if (pushedDetail.current) {
      pushedDetail.current = false;
      router.back();
    } else {
      navigate({ id: null }, "replace");
    }
  };

  const activeEntities = store[catalog];

  const statusFilteredEntities = useMemo(
    () =>
      (activeEntities as (Item | NamedEntity)[])
        .filter((entity) => {
          if (statusFilter === "all") return true;
          const isActive = entity.active !== false;
          return statusFilter === "active" ? isActive : !isActive;
        })
        .sort(
          (a, b) =>
            localizedName(a, locale).localeCompare(
              localizedName(b, locale),
              locale,
            ) * (sort === "nameAsc" ? 1 : -1),
        ),
    [activeEntities, statusFilter, sort, locale],
  );

  const filterCatalogEntity = useCallback(
    (entity: Item | NamedEntity, q: string) => {
      const normalizedQuery = normalizeSearchText(q);
      if (!normalizedQuery) return true;
      return normalizeSearchText(localizedName(entity, locale)).includes(
        normalizedQuery,
      );
    },
    [locale],
  );

  const {
    query: catalogQuery,
    setQuery: setCatalogQuery,
    clearQuery,
    paginatedItems,
    totalPages,
    page,
    setPage,
    totalMatching,
  } = useAdaptiveList(statusFilteredEntities, {
    pageSize: 15,
    filter: filterCatalogEntity,
  });

  const hasCatalogResults = totalMatching > 0;
  const hasActiveFilters = statusFilter !== "active" || catalogQuery !== "";

  const handleClearAll = () => {
    clearQuery();
    navigate({ status: "active" }, "replace");
  };

  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: !hasCatalogResults,
    hasActiveFilters,
    loadErrorMessage: t("catalogLoadFailed"),
    emptyMessage: t("noEntriesYet"),
    emptyFilteredMessage: t("noResults"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: handleClearAll,
  };

  const headCell = "px-4 py-3 text-xs font-semibold text-muted-foreground";
  const tableHeader = (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className={headCell}>{t("name")}</TableHead>
        <TableHead className={headCell}>
          {catalog === "items"
            ? t("categories")
            : catalog === "reasons"
              ? t("reasonType")
              : t(catalog)}
        </TableHead>
        {catalog === "items" && (
          <TableHead className={headCell}>
            {t("unit")} / {t("conditions")}
          </TableHead>
        )}
        <TableHead className={`${headCell} w-28 text-center`}>
          {t("status")}
        </TableHead>
        <TableHead className={`${headCell} w-12`}>
          <span className="sr-only">{t("tableActions")}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  const rowClass =
    "cursor-pointer border-b border-border transition-colors hover:bg-surface-sunken/60";
  const cellClass = "px-4 py-3 text-sm";

  const mobileRow = (
    id: string,
    leading: React.ReactNode,
    title: string,
    subtitle: string | null,
    active: boolean,
  ) => (
    <Row
      key={id}
      asChild
      chevron
      className="cursor-pointer"
      leading={leading}
      trailing={<StatusBadge active={active} />}
    >
      <Link
        href={entityHref(id)}
        scroll={false}
        // Marks the entry as pushed by this page so closing it pops the history entry.
        onClick={() => {
          pushedDetail.current = true;
        }}
      >
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-semibold text-foreground">
            {title}
          </span>
          {subtitle && (
            <span className="mt-0.5 block truncate text-xs text-muted-foreground">
              {subtitle}
            </span>
          )}
        </span>
      </Link>
    </Row>
  );

  const mobileList = (
    <RowList variant="flush" className="[--page-gutter:0px]">
      {catalog === "items"
        ? (paginatedItems as Item[]).map((item) =>
            mobileRow(
              item.id,
              <ItemAvatar item={item} />,
              localizedName(item, locale),
              `${t(item.unit)} · ${t(item.condition)}`,
              item.active !== false,
            ),
          )
        : (paginatedItems as NamedEntity[]).map((entry) =>
            mobileRow(
              entry.id,
              <span className="list-dot" />,
              localizedName(entry, locale),
              entry.type ? t(entry.type) : null,
              entry.active !== false,
            ),
          )}
    </RowList>
  );

  const saveEntry = async (entry: CatalogEntry, creating: boolean) => {
    try {
      await actions.save(entry, creating);
      return true;
    } catch (error) {
      await confirm({
        title: t("actionFailedTitle"),
        body: t(apiErrorMessageKey(error)),
        confirmLabel: t("close"),
        cancelLabel: "",
        tone: "warning",
      });
      return false;
    }
  };

  const editDialog = editingEntry && (
    <CatalogEntryDialog
      kind={editingEntry.kind}
      store={store}
      initialValue={editingEntry.value}
      onClose={() => setEditingEntry(null)}
      onSave={async (entry) => {
        if (await saveEntry(entry, false)) setEditingEntry(null);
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
          catalog={actions}
          onBack={closeEntity}
          onEdit={() => {
            setEditingEntry({ kind: catalog, value: selectedEntity });
          }}
        />
        {editDialog}
      </>
    );
  }

  return (
    <div className="page !pt-4 !pb-28 lg:!pt-8 lg:!pb-10">
      <div className="mx-auto max-w-6xl space-y-4">
        <header className="flex items-center justify-between gap-3">
          <p className="text-xs sm:text-sm font-medium tabular-nums text-muted-foreground">
            {localizeDigits(String(totalMatching))}{" "}
            {countLabel(COUNT_KINDS[catalog], totalMatching, t)}
          </p>
          {store.canManageCatalog && catalog !== "reasons" && (
            <Button
              type="button"
              className="hidden lg:inline-flex size-11 rounded-full sm:size-auto sm:rounded-lg p-0 sm:px-3 sm:py-2 text-xs font-semibold touch-target shrink-0 gap-1.5 cursor-pointer"
              onClick={() => setAddingEntry(true)}
              aria-label={t(catalogTitleKeys[catalog])}
            >
              <Icon name="plus" className="size-5 shrink-0" />
              <span className="sr-only sm:not-sr-only">
                {t(catalogTitleKeys[catalog])}
              </span>
            </Button>
          )}
        </header>

        <ListToolbar
          id="catalog"
          search={{
            value: catalogQuery,
            onChange: setCatalogQuery,
            placeholder: t("search"),
          }}
          sort={{
            options: [
              { value: "nameAsc", label: t("sortNameAsc") },
              { value: "nameDesc", label: t("sortNameDesc") },
            ],
            value: sort,
            onChange: setSort,
          }}
          pills={{
            "aria-label": t("filters"),
            groups: [
              {
                // Default is "active", not "no filter": every option stays, value is never null,
                // and tapping the selected pill (onChange(null)) resets to the default.
                kind: "toggle",
                id: "status",
                label: t("status"),
                options: STATUSES.map((value) => ({
                  value,
                  label: t(STATUS_LABEL_KEY[value]),
                })),
                value: statusFilter,
                onChange: (value) => {
                  const status = STATUSES.find((s) => s === value) ?? "active";
                  setPage(1);
                  navigate({ status }, "replace");
                },
              },
            ],
            // The default status always holds a value, so clear-all shows only off the default.
            onClearAll: statusFilter !== "active" ? handleClearAll : undefined,
          }}
        />

        <div className="overflow-hidden rounded-2xl border border-border bg-card max-md:border-0 max-md:rounded-none">
          <AdaptiveEntityTable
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
                  return (
                    <TableRow
                      key={item.id}
                      className={rowClass}
                      onClick={() => openEntity(item.id)}
                    >
                      <TableCell className={cellClass}>
                        {/* The row click above serves pointers; this button is the keyboard and AT action (Enter/Space click bubbles to the row). */}
                        <button
                          type="button"
                          className="block w-full text-start rounded-md focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                        >
                          <div className="flex items-center gap-3">
                            <ItemAvatar item={item} />
                            <span className="font-semibold text-foreground">
                              {localizedName(item, locale)}
                            </span>
                          </div>
                        </button>
                      </TableCell>
                      <TableCell
                        className={`${cellClass} text-muted-foreground`}
                      >
                        {category ? localizedName(category, locale) : "—"}
                      </TableCell>
                      <TableCell
                        className={`${cellClass} text-muted-foreground`}
                      >
                        {t(item.unit)} · {t(item.condition)}
                      </TableCell>
                      <TableCell className={`${cellClass} text-center`}>
                        <StatusBadge active={item.active !== false} />
                      </TableCell>
                      <TableCell className={cellClass}>
                        <Icon
                          name="chevron"
                          className="size-4 text-muted-foreground rtl:-scale-x-100"
                        />
                      </TableCell>
                    </TableRow>
                  );
                })
              : (paginatedItems as NamedEntity[]).map((entry) => (
                  <TableRow
                    key={entry.id}
                    className={rowClass}
                    onClick={() => openEntity(entry.id)}
                  >
                    <TableCell className={cellClass}>
                      {/* The row click above serves pointers; this button is the keyboard and AT action (Enter/Space click bubbles to the row). */}
                      <button
                        type="button"
                        className="block w-full text-start rounded-md focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                      >
                        <div className="flex items-center gap-3">
                          <span className="list-dot" />
                          <span className="font-semibold text-foreground">
                            {localizedName(entry, locale)}
                          </span>
                        </div>
                      </button>
                    </TableCell>
                    <TableCell className={`${cellClass} text-muted-foreground`}>
                      {entry.type ? t(entry.type) : "—"}
                    </TableCell>
                    <TableCell className={`${cellClass} text-center`}>
                      <StatusBadge active={entry.active !== false} />
                    </TableCell>
                    <TableCell className={cellClass}>
                      <Icon
                        name="chevron"
                        className="size-4 text-muted-foreground rtl:-scale-x-100"
                      />
                    </TableCell>
                  </TableRow>
                ))}
          </AdaptiveEntityTable>
        </div>

        {totalPages > 1 ? (
          <div className="touch-target-group">
            <EntityPagination
              page={page}
              totalPages={totalPages}
              prevLabel={t("paginationPrevious")}
              nextLabel={t("paginationNext")}
              pageOf={({ page: p, total: tot }) =>
                t("receiptsPageOf")
                  .replace("{page}", String(p))
                  .replace("{of}", String(tot))
              }
              onPageChange={setPage}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
            />
          </div>
        ) : null}
      </div>

      {store.canManageCatalog && catalog !== "reasons" && (
        <FloatingActionButton
          className="lg:hidden"
          label={t(catalogTitleKeys[catalog])}
          icon={<Icon name="plus" className="size-6" />}
          onClick={() => setAddingEntry(true)}
        />
      )}

      {addingEntry && (
        <CatalogEntryDialog
          kind={catalog}
          store={store}
          onClose={() => setAddingEntry(false)}
          onSave={async (entry) => {
            if (await saveEntry(entry, true)) setAddingEntry(false);
          }}
        />
      )}
      {editDialog}
    </div>
  );
}
