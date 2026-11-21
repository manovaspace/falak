"use client";

import {
  AlertTriangleIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  Button,
  DataValue,
  InfiniteScrollTrigger,
} from "@manovaspace/ui";
import { Fragment, type ReactNode, useEffect, useRef } from "react";
import { type MessageKey, messages, useOptionalI18n } from "../i18n";
import {
  clampPage,
  hasActiveListQuery,
  listEmptyVariant,
  pageSlice,
  readStoredPageSize,
  writePageSize,
} from "./list-state";
import {
  type ListError,
  type ListQuery,
  type ListStatus,
  PAGE_SIZES,
  type PageMode,
  type PageSize,
} from "./types";

export interface ListLabels {
  previous: string;
  next: string;
  page: (n: number, of: number) => string;
  showing: (from: number, to: number, total: number) => string;
  loadMore: string;
}

export interface ListEmptyState {
  none: ReactNode;
  noMatch: ReactNode;
  pageEmpty: ReactNode;
}

interface ListResultsBaseProps<T, TSort extends string> {
  mode: PageMode;
  /** e.g. "inventory.items" — also the page-size storage namespace. */
  storageKey: string;
  /** Initial size; a stored preference wins over this. */
  pageSize?: PageSize;
  /** Server params: page, size, q, filters and the list's own sort union. */
  query: ListQuery<TSort>;
  total: number;
  status: ListStatus;
  items: readonly T[];
  onPageChange(page: number): void;
  onSizeChange(size: PageSize): void;
  onLoadMore(): void;
  hasMore: boolean;
  /**
   * A next page is loading (load-more mode). Shows the trigger's spinner while
   * `status` stays "ready", so rows never leave the list during a scroll load.
   */
  loadingMore?: boolean;
  /**
   * Rows loaded so far for load-more mode, when the rendered items are groups
   * rather than rows (one card per operation). Defaults to `items.length`.
   */
  loadedCount?: number;
  emptyState: ListEmptyState;
  labels: ListLabels;
  /** Optional structured failure; the default copy is localized. */
  error?: ListError;
  /** Optional full replacement for the shared error state. */
  errorState?: ReactNode;
  /** Mobile-friendly pager: count and page sizes on one row, nav centred on its own row. Pages mode only. */
  compactPager?: boolean;
  /** Pages mode: omit the footer (count, page sizes, prev/next) when the list is short. */
  hidePager?: boolean;
}

/**
 * A list either renders its own rows through `renderItem`, or hands the whole
 * page to `renderItems` when the rows have a shared container (for example a
 * table with one header). The union keeps callers from passing both.
 */
export type ListResultsProps<T, TSort extends string> = ListResultsBaseProps<
  T,
  TSort
> &
  (
    | {
        renderItem(item: T, index: number): ReactNode;
        renderItems?: never;
      }
    | {
        renderItems(items: readonly T[]): ReactNode;
        renderItem?: never;
      }
  );

function errorCopy(
  error: ListError | undefined,
  t: (key: MessageKey) => string,
) {
  if (!error) {
    return t("listLoadFailed");
  }
  switch (error.kind) {
    case "offline":
      return t("listOffline");
    case "timeout":
      return t("listTimeout");
    case "permission":
      return t("listPermissionDenied");
    case "other":
      // The message is English server or client text, so it is never shown.
      return t("listLoadFailed");
  }
}

function ErrorPanel({
  error,
  t,
}: {
  error: ListError | undefined;
  t: (key: MessageKey) => string;
}) {
  const message = errorCopy(error, t);
  return (
    <div
      role="alert"
      className="flex items-start gap-3 rounded-xl border border-border bg-card p-4 text-sm text-foreground"
    >
      <AlertTriangleIcon
        className="mt-0.5 size-5 shrink-0 text-muted-foreground"
        aria-hidden="true"
      />
      <p>{message}</p>
    </div>
  );
}

export function ListResults<T, TSort extends string>({
  mode,
  storageKey,
  pageSize,
  query,
  total,
  status,
  items,
  onPageChange,
  onSizeChange,
  onLoadMore,
  hasMore,
  loadingMore = false,
  loadedCount,
  renderItem,
  renderItems,
  emptyState,
  labels,
  error,
  errorState,
  compactPager = false,
  hidePager = false,
}: ListResultsProps<T, TSort>) {
  const i18n = useOptionalI18n();
  const isPersian = i18n?.locale === "fa";
  const t = i18n?.t ?? ((key: MessageKey) => messages.en[key]);
  const intlLocale = isPersian ? "fa-IR" : "en-US";
  const loading = status === "loading";
  const failed = status === "error";
  const loaded = loadedCount ?? items.length;

  // Storage is the operator's last explicit choice and beats the caller's
  // initial size. Run once per storage namespace, not on every query change.
  // Load-more lists have no size controls, so they never restore one.
  const restoredFor = useRef<string | null>(null);
  useEffect(() => {
    if (mode !== "pages") return;
    if (restoredFor.current === storageKey) return;
    restoredFor.current = storageKey;
    const next = readStoredPageSize(storageKey) ?? pageSize ?? query.size;
    if (next !== query.size) onSizeChange(next);
  }, [mode, storageKey, pageSize, query.size, onSizeChange]);

  const safePage = clampPage(query.page, total, query.size);
  const slice = pageSlice(query.page, query.size, total);
  const variant = listEmptyVariant({
    total,
    itemCount: items.length,
    hasQuery: hasActiveListQuery(query),
  });
  const showEmpty =
    variant !== null && items.length === 0 && !loading && !failed;

  function handleSizeChange(next: PageSize) {
    if (next === query.size) return;
    writePageSize(storageKey, next);
    onSizeChange(next);
  }

  function handlePageChange(next: number) {
    const target = clampPage(next, total, query.size);
    if (target !== safePage) onPageChange(target);
  }

  return (
    <section className="space-y-4" aria-busy={loading}>
      {failed && (errorState ?? <ErrorPanel error={error} t={t} />)}

      {showEmpty ? (
        // One shared wrapper pads and centres every caller's empty state; the
        // callers own their copy and any card they draw themselves.
        <div className="px-4 py-6 text-center">{emptyState[variant]}</div>
      ) : null}

      {items.length > 0 ? (
        renderItems ? (
          renderItems(items)
        ) : (
          <div className="overflow-hidden rounded-xl border border-border bg-card max-md:border-0 max-md:rounded-none">
            {items.map((item, index) => (
              <Fragment key={index}>{renderItem?.(item, index)}</Fragment>
            ))}
          </div>
        )
      ) : null}

      <p
        role="status"
        aria-live="polite"
        aria-atomic="true"
        className="sr-only"
      >
        {status === "ready" && total > 0
          ? mode === "pages"
            ? `${labels.page(safePage, slice.lastPage)} ${labels.showing(slice.from, slice.to, total)}`
            : loaded > 0
              ? labels.showing(1, Math.min(loaded, total), total)
              : ""
          : ""}
      </p>

      {total > 0 && !(mode === "pages" && hidePager) ? (
        <footer
          className={`flex flex-col gap-3 border-t border-border pt-3 sm:flex-row sm:items-center sm:justify-between${compactPager ? " px-3 pb-3" : ""}`}
        >
          {mode === "pages" ? (
            <>
              <div
                className={
                  compactPager
                    ? "flex items-center justify-between gap-2"
                    : "flex flex-wrap items-center gap-3"
                }
              >
                <p className="text-sm text-muted-foreground">
                  {labels.showing(slice.from, slice.to, total)}
                </p>
                <fieldset className="flex items-center gap-1 border-0 p-0">
                  <legend className="sr-only">{t("rowsPerPage")}</legend>
                  {PAGE_SIZES.map((size) => (
                    <Button
                      key={size}
                      type="button"
                      variant={size === query.size ? "default" : "outline"}
                      size="sm"
                      className="min-h-11 min-w-11"
                      aria-pressed={size === query.size}
                      disabled={loading}
                      onClick={() => handleSizeChange(size)}
                    >
                      <DataValue value={size} locale={intlLocale} />
                    </Button>
                  ))}
                </fieldset>
              </div>

              <nav
                aria-label={t("listPagination")}
                className={
                  compactPager
                    ? "flex items-center justify-center gap-2"
                    : "flex items-center justify-between gap-2 sm:justify-end"
                }
              >
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  className="size-11"
                  aria-label={labels.previous}
                  title={labels.previous}
                  disabled={loading || safePage <= 1}
                  onClick={() => handlePageChange(safePage - 1)}
                >
                  <ArrowLeftIcon
                    className="size-4 rtl:-scale-x-100"
                    aria-hidden="true"
                  />
                </Button>
                <span
                  aria-current="page"
                  className="inline-flex min-h-11 items-center rounded-md border border-border bg-background px-4 text-sm font-medium text-foreground tabular-nums"
                >
                  {labels.page(safePage, slice.lastPage)}
                </span>
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  className="size-11"
                  aria-label={labels.next}
                  title={labels.next}
                  disabled={loading || safePage >= slice.lastPage}
                  onClick={() => handlePageChange(safePage + 1)}
                >
                  <ArrowRightIcon
                    className="size-4 rtl:-scale-x-100"
                    aria-hidden="true"
                  />
                </Button>
              </nav>
            </>
          ) : (
            <div className="flex w-full flex-col items-center gap-1 sm:items-end">
              <span className="text-sm text-muted-foreground tabular-nums">
                <DataValue value={loaded} locale={intlLocale} />
                {t("listOfTotal")}
                <DataValue value={total} locale={intlLocale} />
              </span>
              {/* Rows stay mounted while the next page loads; the trigger only adds a spinner. */}
              <InfiniteScrollTrigger
                hasMore={hasMore}
                loading={loading || loadingMore}
                failed={failed && items.length > 0}
                onLoadMore={onLoadMore}
                loadMoreLabel={labels.loadMore}
                retryLabel={t("retry")}
                loadingLabel={t("loading")}
              />
            </div>
          )}
        </footer>
      ) : null}
    </section>
  );
}

export default ListResults;
