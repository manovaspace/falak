"use client";

import {
  Badge,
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
import { useEffect, useMemo, useRef, useState } from "react";
import {
  useInventoryItemsPage,
  useInventoryLocationsPage,
} from "../lib/data/inventory";
import { useCategories } from "../lib/data/inventory-lookups";
import { apiErrorMessageKey } from "../lib/errors";
import { type Locale, useI18n } from "../lib/i18n";
import type { InventoryListState } from "../lib/inventory-list";
import { singleField } from "../lib/list/filter-fields";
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
import { useDebouncedValue } from "../lib/use-debounced-value";
import AdaptiveEntityTable from "./AdaptiveEntityTable";
import CatalogDetailPanel from "./CatalogDetailPanel";
import CatalogEntryDialog, { catalogTitleKeys } from "./CatalogEntryDialog";
import { useDialog } from "./Dialog";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { ItemAvatar } from "./ItemAvatar";
import ListToolbar from "./ListToolbar";
import { ListPage, PageAddButton } from "./page/ListPage";

const KINDS: CatalogKind[] = ["items", "locations", "categories", "reasons"];
/** Search placeholder copy per tab: the filtered total goes in the placeholder. */
const SEARCH_COUNT_KEYS = {
  items: "searchItemsCount",
  locations: "searchLocationsCount",
  categories: "searchCategoriesCount",
  reasons: "searchReasonsCount",
} as const;
type StatusFilter = "all" | "active" | "inactive";
const STATUSES: StatusFilter[] = ["active", "inactive", "all"];
type NameSort = "nameAsc" | "nameDesc";
type LoadStatus = "loading" | "ready" | "error";
type CatalogRow = Item | NamedEntity;
const STATUS_LABEL_KEY = {
  all: "allStatuses",
  active: "activeOnly",
  inactive: "inactiveOnly",
} as const;

/** Rows per page. Items and locations use the same size as the server page. */
const PAGE_SIZE = 20;
/** Debounce for typing in the search box before the server query runs. */
const SEARCH_DEBOUNCE_MS = 300;

function StatusBadge({ active }: { active: boolean }) {
  const { t } = useI18n();
  return (
    <Badge
      variant={active ? "default" : "secondary"}
      className={
        active
          ? "border-status-success/20 bg-status-success/15 text-xs text-success-ink"
          : "text-xs"
      }
    >
      {active ? t("active") : t("inactive")}
    </Badge>
  );
}

export const CATALOG_KINDS: readonly CatalogKind[] = KINDS;

export interface CatalogPageParams {
  q: string;
  page: number;
  status: StatusFilter;
  sort: NameSort;
}

/**
 * The query both `/items` and `/locations` accept for a catalog page: the
 * sort values they share, and `is_active` for the status pill.
 */
export interface CatalogQuery {
  page: number;
  page_size: number;
  sort: "name_asc" | "name_desc";
  q?: string;
  is_active?: boolean;
}

/**
 * Wire query for one page of `/items` or `/locations`. Search, status and name
 * order are sent to the server; a blank search and the "all" status are omitted.
 */
export function catalogPageQuery(params: CatalogPageParams): CatalogQuery {
  const q = params.q.trim();
  return {
    page: params.page,
    page_size: PAGE_SIZE,
    sort: params.sort === "nameAsc" ? "name_asc" : "name_desc",
    ...(q ? { q } : {}),
    ...(params.status === "all"
      ? {}
      : { is_active: params.status === "active" }),
  };
}

/**
 * Search, status and name order for the small in-memory lists (categories and
 * waste reasons). Never used for items or locations, which page on the server.
 */
export function smallCatalogRows<
  T extends { name: Record<Locale, string>; active?: boolean },
>(
  entries: readonly T[],
  params: { q: string; status: StatusFilter; sort: NameSort; locale: Locale },
): T[] {
  const needle = normalizeSearchText(params.q);
  return entries
    .filter((entry) => {
      if (
        needle &&
        !normalizeSearchText(localizedName(entry, params.locale)).includes(
          needle,
        )
      ) {
        return false;
      }
      if (params.status === "all") return true;
      const isActive = entry.active !== false;
      return params.status === "active" ? isActive : !isActive;
    })
    .sort(
      (a, b) =>
        localizedName(a, params.locale).localeCompare(
          localizedName(b, params.locale),
          params.locale,
        ) * (params.sort === "nameAsc" ? 1 : -1),
    );
}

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
        ? (rows as Item[]).map((item) =>
            mobileRow(
              item.id,
              <ItemAvatar item={item} />,
              localizedName(item, locale),
              `${t(item.unit)} · ${t(item.condition)}`,
              item.active !== false,
            ),
          )
        : (rows as NamedEntity[]).map((entry) =>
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

  return (
    <>
      <ListPage
        aria-label={t(catalog)}
        primaryAction={
          store.canManageCatalog && catalog !== "reasons" ? (
            <PageAddButton
              label={t(catalogTitleKeys[catalog])}
              onClick={() => setAddingEntry(true)}
            />
          ) : null
        }
        toolbar={
          <ListToolbar
            id="catalog"
            search={{
              value: searchInput,
              onChange: setSearchInput,
              placeholder: searchPlaceholder,
            }}
            sort={{
              options: [
                { value: "nameAsc", label: t("sortNameAsc") },
                { value: "nameDesc", label: t("sortNameDesc") },
              ],
              value: sort,
              onChange: setSort,
            }}
            variant="framed"
            filter={{
              activeCount: statusFilter === "active" ? 0 : 1,
              // Reset puts the status back to its default, active only.
              onReset: () => navigate({ status: "active" }, "replace"),
              resultCount: rowsStatus === "ready" ? total : undefined,
              fields: [
                // Default is "active", not "no filter": every option stays and
                // the value is never null, so the sheet has no all row.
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
            }}
            chips={
              statusFilter === "active"
                ? []
                : [
                    {
                      id: "status",
                      label: t(STATUS_LABEL_KEY[statusFilter]),
                      onRemove: () => navigate({ status: "active" }, "replace"),
                    },
                  ]
            }
          />
        }
        footer={
          totalPages > 1 ? (
            <div className="touch-target-group">
              <EntityPagination
                page={page}
                totalPages={totalPages}
                prevLabel={t("paginationPrevious")}
                nextLabel={t("paginationNext")}
                pageOf={({ page: p, total: tot }) =>
                  t("expensesPageOf")
                    .replace("{page}", String(p))
                    .replace("{of}", String(tot))
                }
                onPageChange={setPage}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </div>
          ) : undefined
        }
      >
        {rowsStatus === "error" ? (
          <InlineLoadError message={t("catalogLoadFailed")} onRetry={retry} />
        ) : (
          <AdaptiveEntityTable
            colSpan={catalog === "items" ? 5 : 4}
            state={queryState}
            header={tableHeader}
            mobile={mobileList}
          >
            {catalog === "items"
              ? (rows as Item[]).map((item) => {
                  const category = categoryById.get(item.categoryId);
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
              : (rows as NamedEntity[]).map((entry) => (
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
        )}
      </ListPage>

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
