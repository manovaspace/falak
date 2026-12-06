"use client";

import type { EntityListQueryState } from "@manovaspace/ui";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useEffect, useMemo, useRef, useState } from "react";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import { useDialog } from "../../components/Dialog";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { AppListPage } from "../../components/page/AppListPage";
import { useI18n } from "../../lib/i18n";
import type { InventoryListState } from "../../lib/inventory-list";
import { singleField } from "../../lib/list/filter-fields";
import { useShellTitle } from "../../lib/shell-title";
import type {
  CatalogActions,
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
} from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import { apiErrorMessageKey } from "../../shared/errors";
import {
  useInventoryItemsPage,
  useInventoryLocationsPage,
} from "./api/inventory";
import { useCategories } from "./api/lookups";
import CatalogDetailPanel from "./CatalogDetailPanel";
import CatalogEntryDialog, { catalogTitleKeys } from "./CatalogEntryDialog";
import { CatalogMobileList } from "./CatalogMobileList";
import { CatalogPagination } from "./CatalogPagination";
import { CatalogTableHeader } from "./CatalogTableHeader";
import { CatalogTableRows } from "./CatalogTableRows";
import {
  type CatalogRow,
  type LoadStatus,
  type NameSort,
  PAGE_SIZE,
  SEARCH_COUNT_KEYS,
  SEARCH_DEBOUNCE_MS,
  STATUS_LABEL_KEY,
  STATUSES,
  type StatusFilter,
  smallCatalogRows,
} from "./model/catalog";

export {
  CATALOG_KINDS,
  type CatalogPageParams,
  type CatalogQuery,
  catalogPageQuery,
  smallCatalogRows,
} from "./model/catalog";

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
  const [searchInput, setSearchInput] = useState("");
  const q = useDebouncedValue(searchInput.trim(), SEARCH_DEBOUNCE_MS);
  // The page is stored with the query it belongs to, so any change to the
  // query starts again at page 1 without an effect.
  const queryKey = `${catalog}|${q}|${statusFilter}|${sort}`;
  const [pageState, setPageState] = useState({ key: queryKey, page: 1 });
  const page = pageState.key === queryKey ? pageState.page : 1;
  const setPage = (next: number) => setPageState({ key: queryKey, page: next });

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

  // The detail view reads its own entry; the list queries wait until it closes.
  const listActive = !selectedEntityId;
  const serverBacked = catalog === "items" || catalog === "locations";
  const categories = useCategories(
    listActive && (catalog === "items" || catalog === "categories"),
  );
  // The status pill is not part of the list state: it goes to the shared
  // hooks as isActive, and "all" leaves is_active out of the query.
  const isActive =
    statusFilter === "all" ? undefined : statusFilter === "active";
  const sortKey = sort === "nameAsc" ? "name_asc" : "name_desc";
  const listState: InventoryListState = {
    q,
    page,
    size: PAGE_SIZE,
    itemSort: sortKey,
    locationSort: sortKey,
    status: "all",
  };
  const itemsPage = useInventoryItemsPage(
    listState,
    listActive && catalog === "items",
    false,
    isActive,
  );
  const locationsPage = useInventoryLocationsPage(
    listState,
    listActive && catalog === "locations",
    isActive,
  );
  const server = catalog === "items" ? itemsPage : locationsPage;

  const staticRows = useMemo(
    () =>
      smallCatalogRows(
        catalog === "categories"
          ? (categories.data ?? [])
          : catalog === "reasons"
            ? store.reasons
            : [],
        { q, status: statusFilter, sort, locale },
      ),
    [catalog, categories.data, store.reasons, q, statusFilter, sort, locale],
  );

  const rows: CatalogRow[] = serverBacked
    ? server.items
    : staticRows.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE);
  const total = serverBacked ? server.total : staticRows.length;
  const rowsStatus: LoadStatus = serverBacked
    ? server.status
    : catalog === "categories"
      ? categories.status
      : "ready";
  const retry = serverBacked
    ? server.retry
    : catalog === "categories"
      ? categories.retry
      : () => undefined;

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));
  // Rows removed on the last page move the view back inside the new total.
  useEffect(() => {
    if (rowsStatus === "ready" && page > totalPages) {
      setPageState({ key: queryKey, page: totalPages });
    }
  }, [rowsStatus, page, totalPages, queryKey]);

  const categoryById = useMemo(
    () =>
      new Map<string, NamedEntity>(
        (categories.data ?? []).map((category) => [category.id, category]),
      ),
    [categories.data],
  );

  // The count lives in the search placeholder; a failed or loading list shows the plain label.
  const searchPlaceholder =
    rowsStatus === "ready"
      ? t(SEARCH_COUNT_KEYS[catalog]).replace(
          "{n}",
          localizeDigits(String(total)),
        )
      : t("search");

  const hasActiveFilters =
    statusFilter !== "active" || searchInput.trim() !== "";

  const handleClearAll = () => {
    setSearchInput("");
    navigate({ status: "active" }, "replace");
  };

  const queryState: EntityListQueryState = {
    isLoading: rowsStatus === "loading",
    isError: false,
    isEmpty: rowsStatus === "ready" && total === 0,
    hasActiveFilters,
    loadErrorMessage: t("catalogLoadFailed"),
    emptyMessage: t("noEntriesYet"),
    emptyFilteredMessage: t("noResults"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: handleClearAll,
  };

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
      initialValue={editingEntry.value}
      onClose={() => setEditingEntry(null)}
      onSave={async (entry) => {
        if (await saveEntry(entry, false)) setEditingEntry(null);
      }}
    />
  );

  if (selectedEntityId) {
    return (
      <>
        <CatalogDetailPanel
          kind={catalog}
          id={selectedEntityId}
          store={store}
          catalog={actions}
          onBack={closeEntity}
          onEdit={(value) => {
            setEditingEntry({ kind: catalog, value });
          }}
        />
        {editDialog}
      </>
    );
  }

  const statusActiveCount = statusFilter === "active" ? 0 : 1;

  return (
    <>
      <AppListPage
        aria-label={t(catalog)}
        addAction={
          store.canManageCatalog && catalog !== "reasons"
            ? {
                label: t(catalogTitleKeys[catalog]),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setAddingEntry(true),
              }
            : undefined
        }
        search={{
          id: "catalog",
          placeholder: searchPlaceholder,
          value: searchInput,
          onValueChange: setSearchInput,
        }}
        sort={{
          options: [
            { value: "nameAsc", label: t("sortNameAsc") },
            { value: "nameDesc", label: t("sortNameDesc") },
          ],
          value: sort,
          onValueChange: (value) => setSort(value as NameSort),
        }}
        filters={{
          activeCount: statusActiveCount,
          resultCount: rowsStatus === "ready" ? total : undefined,
          chips:
            statusFilter === "active"
              ? []
              : [
                  {
                    id: "status",
                    label: t(STATUS_LABEL_KEY[statusFilter]),
                    onRemove: () => navigate({ status: "active" }, "replace"),
                  },
                ],
          sheet: {
            // Reset puts the status back to its default, active only.
            onReset: () => navigate({ status: "active" }, "replace"),
            resetDisabled: statusActiveCount === 0,
            // Default is "active", not "no filter": every option stays and
            // the value is never null, so the sheet has no all row.
            fields: [
              singleField<StatusFilter>({
                id: "status",
                label: t("status"),
                options: STATUSES.map((value) => ({
                  value,
                  label: t(STATUS_LABEL_KEY[value]),
                })),
                value: statusFilter,
                onChange: (status) => navigate({ status }, "replace"),
              }),
            ],
          },
        }}
        footer={
          totalPages > 1 ? (
            <CatalogPagination
              page={page}
              totalPages={totalPages}
              onPageChange={setPage}
            />
          ) : undefined
        }
      >
        {rowsStatus === "error" ? (
          <InlineLoadError message={t("catalogLoadFailed")} onRetry={retry} />
        ) : (
          <AdaptiveEntityTable
            colSpan={catalog === "items" ? 5 : 4}
            state={queryState}
            header={<CatalogTableHeader catalog={catalog} />}
            mobile={
              <CatalogMobileList
                catalog={catalog}
                rows={rows}
                entityHref={entityHref}
                pushedDetail={pushedDetail}
              />
            }
          >
            <CatalogTableRows
              catalog={catalog}
              rows={rows}
              categoryById={categoryById}
              onOpen={openEntity}
            />
          </AdaptiveEntityTable>
        )}
      </AppListPage>

      {addingEntry && (
        <CatalogEntryDialog
          kind={catalog}
          onClose={() => setAddingEntry(false)}
          onSave={async (entry) => {
            if (await saveEntry(entry, true)) setAddingEntry(false);
          }}
        />
      )}
      {editDialog}
    </>
  );
}
