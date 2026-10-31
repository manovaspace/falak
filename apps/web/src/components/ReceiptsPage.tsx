"use client";

import {
  Badge,
  Button,
  cn,
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  EntityBrowser,
} from "@manovaspace/ui";
import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { usePermissions } from "../lib/auth";
import {
  type PaymentInput,
  RECEIPT_SEARCH_DEBOUNCE_MS,
  type ReceiptListQuery,
  type ReceiptSortKey,
  type ReceiptStatusFilter,
  receiptCategoryOf,
  receiptListQueryFromSearch,
  receiptListSearch,
  receiptStatusOf,
  useReceiptDetail,
  useReceiptsList,
} from "../lib/data/receipts";
import { displayName } from "../lib/display-name";
import { formatFileSize } from "../lib/file-size";
import { useI18n } from "../lib/i18n";
import {
  asReceiptId,
  type ListLabels,
  ListResults,
  type ListStatus,
  type PageSize,
  pageForSizeChange,
  type ReceiptId,
  replaceListSearch,
} from "../lib/list";
import { formatPrice } from "../lib/price-format";
import { queryViewState } from "../lib/query-state";
import {
  formatReceiptDate as formatDate,
  formatReceiptDueDate,
} from "../lib/receipt-payments";
import {
  RECEIPT_CATEGORIES,
  type Receipt,
  type ReceiptCategory,
  type ReceiptPayment,
} from "../lib/store";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import ListToolbar, { FilterGroup } from "./ListToolbar";
import { MobileRowsSkeleton, TableRowsSkeleton } from "./loading/Skeletons";
import { PaymentSheet } from "./PaymentSheet";
import { PriceValue } from "./PriceValue";
import { ReceiptDownload, ReceiptFile } from "./ReceiptFile";
import { ReceiptLightbox } from "./ReceiptLightbox";
import { ReceiptPaymentProgress } from "./ReceiptPaymentProgress";
import { ReceiptPaymentsTimeline } from "./ReceiptPaymentsTimeline";
import { IconButton } from "./ui";
import { VoidPaymentSheet } from "./VoidPaymentSheet";

/** Semantic status tones; one badge per row, overdue first. */
const statusBadgeClass = {
  success: "bg-status-success/10 text-success-ink border-status-success/30",
  warning: "bg-status-warning/15 text-status-warning border-status-warning/30",
  muted: "bg-muted text-muted-foreground border-border",
} as const;

export type ReceiptsPageProps = {
  onOpenReceiptWizard: () => void;
  recordPayment: (
    receiptId: string,
    input: PaymentInput,
  ) => Promise<ReceiptPayment>;
  voidPayment: (
    receiptId: string,
    paymentId: string,
    reason: string,
  ) => Promise<void>;
};

export default function ReceiptsPage({
  onOpenReceiptWizard,
  recordPayment,
  voidPayment,
}: ReceiptsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const searchParams = useSearchParams();
  // The URL owns page, size, search, filter and sort state. Reading it once is
  // enough: every change writes back through replaceListSearch below.
  const [query, setQuery] = useState<ReceiptListQuery>(() =>
    receiptListQueryFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(query.q);
  const [selectedReceiptId, setSelectedReceiptId] = useState<ReceiptId | null>(
    null,
  );
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [quickPaymentId, setQuickPaymentId] = useState<ReceiptId | null>(null);
  const [voidTarget, setVoidTarget] = useState<ReceiptPayment | null>(null);
  const [imageOpen, setImageOpen] = useState(false);
  const lastOpenedRowId = useRef<ReceiptId | null>(null);
  const detailTitleRef = useRef<HTMLHeadingElement>(null);

  const focusRow = useCallback((rowId: string | null) => {
    if (!rowId) return;
    const candidates = Array.from(
      document.querySelectorAll<HTMLElement>("[data-row-id]"),
    ).filter((row) => row.dataset.rowId === rowId);
    const target =
      candidates.find((row) => row.offsetParent !== null) ?? candidates[0];
    target?.focus();
  }, []);

  // Wait for a pause in typing, then reset the page and ask the server once.
  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => {
      setQuery((current) =>
        current.q === next ? current : { ...current, page: 1, q: next },
      );
    }, RECEIPT_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  // Filters, sort and page changes all land in the URL with replace, never
  // push, so browser back does not replay every keystroke or page.
  useEffect(() => {
    replaceListSearch(receiptListSearch(query));
  }, [query]);

  const list = useReceiptsList(query, permissions.has("receipts.read"));
  const receipts = list.items;
  const statusFilter = receiptStatusOf(query);
  const categoryFilter = receiptCategoryOf(query);

  const patchFilters = useCallback(
    (next: Record<string, string | undefined>) => {
      setQuery((current) => {
        const filters = { ...current.filters };
        for (const [key, value] of Object.entries(next)) {
          if (value) filters[key] = value;
          else delete filters[key];
        }
        return { ...current, page: 1, filters };
      });
    },
    [],
  );

  const changePage = useCallback((page: number) => {
    setQuery((current) => ({ ...current, page }));
  }, []);

  const changeSize = useCallback((size: PageSize) => {
    setQuery((current) => ({
      ...current,
      size,
      page: pageForSizeChange(current.page, current.size, size),
    }));
  }, []);

  // The row-level quick action opens the sheet without the detail dialog.
  const quickPaymentReceipt = useMemo(
    () => receipts.find((receipt) => receipt.id === quickPaymentId) ?? null,
    [receipts, quickPaymentId],
  );

  const statusBadge = useCallback(
    (receipt: Receipt) => {
      if (receipt.isOverdue) {
        return {
          label: t("receiptStatusOverdue"),
          className: statusBadgeClass.warning,
        };
      }
      if (receipt.status === "paid") {
        return {
          label: t("receiptStatusPaid"),
          className: statusBadgeClass.success,
        };
      }
      if (receipt.status === "partial") {
        return {
          label: t("receiptStatusPartial"),
          className: statusBadgeClass.warning,
        };
      }
      return {
        label: t("receiptStatusUnpaid"),
        className: statusBadgeClass.muted,
      };
    },
    [t],
  );

  // Unique per row, so screen readers and voice control can target one `+`.
  const quickPaymentLabel = useCallback(
    (receipt: Receipt, categoryName?: string) => {
      const target = receipt.title || categoryName || t("receiptAction");
      const amount = localizeDigits(
        formatPrice(String(Math.round(receipt.remaining)), locale),
      );
      return locale === "fa"
        ? `${t("recordPayment")} برای ${target} — ${t("receiptRemaining")} ${amount} ${t("toman")}`
        : `${t("recordPayment")} for ${target} — ${amount} ${t("toman")} ${t("receiptRemaining")}`;
    },
    [t, locale, localizeDigits],
  );

  // The list row renders the dialog immediately; the detail query adds the ledger.
  const selectedRow = useMemo(
    () => receipts.find((receipt) => receipt.id === selectedReceiptId) ?? null,
    [receipts, selectedReceiptId],
  );
  const detail = useReceiptDetail(selectedReceiptId ?? undefined);
  const selectedReceipt = detail.receipt ?? selectedRow;
  const canRecord = permissions.has("receipts.payments.record");
  const statusTone =
    selectedReceipt?.status === "paid"
      ? "bg-status-success/10 text-success-ink"
      : selectedReceipt?.status === "partial"
        ? "bg-status-warning/10 text-status-warning"
        : "bg-muted text-muted-foreground";
  const statusLabel =
    selectedReceipt?.status === "paid"
      ? t("statusPaid")
      : selectedReceipt?.status === "partial"
        ? t("statusPartial")
        : t("statusUnpaid");

  const openReceipt = useCallback((receipt: Receipt) => {
    const id = asReceiptId(receipt.id);
    lastOpenedRowId.current = id;
    setSelectedReceiptId(id);
    setQuickPaymentId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const closeReceipt = useCallback(() => {
    setSelectedReceiptId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  // Category map for quick lookup
  const categoryMap = useMemo(() => {
    const map = new Map<string, ReceiptCategory>();
    for (const cat of RECEIPT_CATEGORIES) {
      map.set(cat.id, cat);
    }
    return map;
  }, []);

  const uploaderName = useCallback(
    (receipt: Receipt) => displayName(receipt.uploaderName)[locale],
    [locale],
  );

  const setStatus = useCallback(
    (next: ReceiptStatusFilter) => {
      patchFilters({ status: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const setCategory = useCallback(
    (next: string) => {
      patchFilters({ category: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const clearFilters = useCallback(() => {
    setSearchInput("");
    setQuery((current) => ({ ...current, page: 1, q: "", filters: {} }));
  }, []);

  const listStatus: ListStatus = list.status;
  const loading = listStatus === "loading";
  const listView = queryViewState({
    isError: listStatus === "error",
    isPending: loading,
    isEmpty: list.total === 0 && receipts.length === 0,
  });
  const initialLoading = listView === "loading" && receipts.length === 0;

  // A failed page load must not read as "0 receipts on the server".
  const countOnServer =
    listView === "error"
      ? "—"
      : locale === "fa"
        ? `${localizeDigits(String(list.total))} ${t("receipts")} در سرور`
        : `${list.total} ${t("receipts")} on the server`;

  const labels: ListLabels = {
    previous: locale === "fa" ? "قبلی" : "Previous",
    next: locale === "fa" ? "بعدی" : "Next",
    page: (page, of) =>
      locale === "fa"
        ? `صفحه ${localizeDigits(String(page))} از ${localizeDigits(String(of))}`
        : `Page ${page} of ${of}`,
    showing: (from, to, total) =>
      locale === "fa"
        ? `${localizeDigits(String(from))}–${localizeDigits(String(to))} از ${localizeDigits(String(total))} ${t("receipts")} در سرور`
        : `${from}–${to} of ${total} ${t("receipts")} on the server`,
    loadMore: locale === "fa" ? "بیشتر" : "Load more",
  };

  const emptyState = {
    none: (
      <div className="flex flex-col items-center gap-1 rounded-xl border border-border bg-card px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {locale === "fa" ? "هنوز فاکتوری ثبت نشده." : "No receipts yet."}
        </p>
        <p className="m-0 text-sm text-muted-foreground">
          {t("noReceiptsHint")}
        </p>
      </div>
    ),
    noMatch: (
      <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-card px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {t("noReceiptsFound")}
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={clearFilters}
        >
          {t("clearAllFilters")}
        </Button>
      </div>
    ),
    pageEmpty: (
      <div className="flex flex-col items-center gap-3 rounded-xl border border-border bg-card px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {locale === "fa"
            ? "این صفحه خالی است؛ شاید فاکتورهایش حذف شده‌اند."
            : "This page is empty; its receipts may have been deleted."}
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => changePage(1)}
        >
          {locale === "fa" ? "رفتن به صفحه اول" : "Go to the first page"}
        </Button>
      </div>
    ),
  };

  const listHeader = (
    <div className="hidden md:grid grid-cols-[2.5rem_minmax(0,1fr)_10rem_9rem_7rem_7rem_2.5rem] items-center gap-3 px-4 pb-2 text-xs font-semibold text-muted-foreground">
      <span aria-hidden="true" />
      <span>{t("receiptTitle")}</span>
      <span>{t("receiptCategory")}</span>
      <span className="text-end">{t("amount")}</span>
      <span>{t("receiptDate")}</span>
      <span>{t("uploadedBy")}</span>
      <span className="sr-only">{locale === "fa" ? "مشاهده" : "View"}</span>
    </div>
  );

  function renderReceiptRow(receipt: Receipt) {
    const cat = categoryMap.get(receipt.categoryId);
    const badge = statusBadge(receipt);
    const quickLabel = quickPaymentLabel(receipt, cat?.name[locale]);
    const label = `${receipt.title || cat?.name[locale] || t("receiptAction")}, ${badge.label}, ${formatDate(receipt.purchaseAt, locale)}`;
    return (
      <>
        <button
          type="button"
          data-row-id={receipt.id}
          aria-haspopup="dialog"
          aria-expanded={selectedReceiptId === receipt.id}
          aria-label={label}
          className="hidden md:grid w-full grid-cols-[2.5rem_minmax(0,1fr)_10rem_9rem_7rem_7rem_2.5rem] items-center gap-3 border-b border-border px-4 py-3 text-start transition-colors last:border-b-0 hover:bg-surface-sunken/60 focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2 cursor-pointer"
          onClick={() => openReceipt(receipt)}
        >
          <div className="size-10 rounded-lg bg-muted border border-border overflow-hidden flex items-center justify-center shrink-0">
            <ReceiptFile
              receipt={receipt}
              alt={t("receiptDetails")}
              className="size-full object-cover"
            />
          </div>
          <div className="min-w-0">
            <div className="font-semibold text-foreground truncate">
              {receipt.title || cat?.name[locale] || t("receiptAction")}
            </div>
            {receipt.notes && (
              <div className="text-[11px] text-muted-foreground truncate">
                {receipt.notes}
              </div>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-1.5">
            <Badge variant="secondary" className="text-[10px]">
              {cat ? cat.name[locale] : t("receiptCategory")}
            </Badge>
            <Badge
              variant="outline"
              className={cn(
                "text-[10px] py-0 px-1.5 font-semibold",
                badge.className,
              )}
            >
              {badge.label}
            </Badge>
          </div>
          <div className="text-end font-bold tabular-nums text-foreground">
            <div className="ms-auto flex w-full flex-col items-end gap-1">
              <div>
                <PriceValue amount={receipt.amount} locale={locale} />{" "}
                <span className="text-[10px] font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </div>
              <div className="w-full font-normal">
                <ReceiptPaymentProgress
                  paid={receipt.paid}
                  total={receipt.amount}
                  locale={locale}
                />
              </div>
            </div>
          </div>
          <div className="text-xs text-muted-foreground tabular-nums">
            {formatDate(receipt.purchaseAt, locale)}
          </div>
          <div className="text-xs text-foreground truncate">
            {uploaderName(receipt)}
          </div>
          <div className="text-center">
            <Icon name="chevron" className="size-4 text-muted-foreground" />
          </div>
        </button>

        <div className="flex items-center gap-2 border-b border-border p-3.5 transition-colors last:border-b-0 hover:bg-surface-sunken/60 md:hidden">
          <button
            type="button"
            data-row-id={receipt.id}
            className="flex min-w-0 flex-1 cursor-pointer flex-col gap-1.5 text-start"
            onClick={() => openReceipt(receipt)}
          >
            <div className="flex w-full items-center justify-between gap-3">
              <div className="flex min-w-0 items-center gap-3">
                <div className="flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border bg-muted">
                  <ReceiptFile
                    receipt={receipt}
                    alt={t("receiptDetails")}
                    className="size-full object-cover"
                  />
                </div>
                <div className="min-w-0">
                  <p className="m-0 truncate text-xs font-semibold text-foreground">
                    {receipt.title || cat?.name[locale] || t("receiptAction")}
                  </p>
                  <div className="mt-1 flex flex-wrap items-center gap-1.5">
                    <Badge
                      variant="secondary"
                      className="text-[10px] py-0 px-1.5"
                    >
                      {cat ? cat.name[locale] : t("receiptCategory")}
                    </Badge>
                    <Badge
                      variant="outline"
                      className={cn(
                        "text-[10px] py-0 px-1.5 font-semibold",
                        badge.className,
                      )}
                    >
                      {badge.label}
                    </Badge>
                    <span className="text-[10px] text-muted-foreground">
                      {formatDate(receipt.purchaseAt, locale)}
                    </span>
                  </div>
                  <p className="m-0 mt-0.5 truncate text-[10px] text-muted-foreground">
                    {t("uploadedBy")}: {uploaderName(receipt)}
                  </p>
                </div>
              </div>
              <div className="shrink-0 text-end">
                <span className="block text-xs font-bold tabular-nums text-primary">
                  <PriceValue amount={receipt.amount} locale={locale} />
                </span>
                <span className="text-[10px] text-muted-foreground">
                  {t("toman")}
                </span>
              </div>
            </div>
            <ReceiptPaymentProgress
              paid={receipt.paid}
              total={receipt.amount}
              locale={locale}
            />
          </button>
          {canRecord && receipt.remaining > 0 && (
            <IconButton
              type="button"
              icon="plus"
              label={quickLabel}
              className="size-11 shrink-0 rounded-xl"
              onClick={(event) => {
                event.stopPropagation();
                setQuickPaymentId(asReceiptId(receipt.id));
              }}
            />
          )}
        </div>
      </>
    );
  }

  return (
    <div className="space-y-6 pb-20 md:pb-6">
      {/* Entity Browser Standard (Title, Toolbar, Data Table, Detail Drawer) */}
      <div className="page !pt-1 !pb-4">
        <EntityBrowser
          className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:justify-end [&>div:first-child]:items-center [&>div:first-child]:mb-1 [&>div:first-child>div:first-child]:sr-only"
          title={t("receiptsTitle")}
          description={countOnServer}
          resultMeta={
            <span className="text-xs text-muted-foreground font-medium tabular-nums">
              {countOnServer}
            </span>
          }
          primaryAction={
            <Button
              size="sm"
              className="h-8 gap-1.5 text-xs rounded-lg bg-primary text-primary-foreground font-semibold shadow-xs hover:bg-primary/90"
              onClick={onOpenReceiptWizard}
            >
              <Icon name="plus" />
              <span>{t("addReceipt")}</span>
            </Button>
          }
          toolbar={
            <ListToolbar
              id="receipts"
              search={{
                value: searchInput,
                onChange: setSearchInput,
                placeholder: t("searchReceipts"),
              }}
              sort={{
                options: [
                  { value: "newest", label: t("sortNewest") },
                  { value: "oldest", label: t("sortOldest") },
                  { value: "amount_desc", label: t("sortAmountHigh") },
                  { value: "amount_asc", label: t("sortAmountLow") },
                  { value: "remaining_desc", label: t("sortRemainingHigh") },
                  { value: "due_asc", label: t("sortDueSoon") },
                ],
                value: query.sort,
                onChange: (next: ReceiptSortKey) =>
                  setQuery((current) => ({ ...current, page: 1, sort: next })),
              }}
              filter={{
                activeCount:
                  (categoryFilter ? 1 : 0) + (statusFilter !== "all" ? 1 : 0),
                onReset: clearFilters,
                children: (
                  <>
                    <FilterGroup
                      label={t("receiptCategory")}
                      options={[
                        { value: "all", label: t("allCategories") },
                        ...RECEIPT_CATEGORIES.map((cat: ReceiptCategory) => ({
                          value: cat.id,
                          label: cat.name[locale],
                        })),
                      ]}
                      value={categoryFilter ?? "all"}
                      onChange={setCategory}
                    />
                    <FilterGroup<ReceiptStatusFilter>
                      label={t("status")}
                      options={[
                        { value: "all", label: t("allStatuses") },
                        { value: "unpaid", label: t("receiptStatusUnpaid") },
                        { value: "partial", label: t("receiptStatusPartial") },
                        { value: "paid", label: t("receiptStatusPaid") },
                        { value: "overdue", label: t("receiptStatusOverdue") },
                      ]}
                      value={statusFilter}
                      onChange={setStatus}
                    />
                  </>
                ),
              }}
            />
          }
        >
          {initialLoading ? (
            <div className="overflow-hidden rounded-xl border border-border bg-card">
              <div className="hidden md:block">
                <TableRowsSkeleton
                  widths={[
                    "w-10",
                    "w-3/5",
                    "w-20",
                    "w-24",
                    "w-20",
                    "w-28",
                    "w-6",
                  ]}
                />
              </div>
              <div className="md:hidden">
                <MobileRowsSkeleton />
              </div>
            </div>
          ) : null}

          {receipts.length > 0 ? listHeader : null}

          <ListResults
            mode="pages"
            storageKey="receipts"
            pageSize={query.size}
            query={query}
            total={list.total}
            status={listStatus}
            items={receipts}
            onPageChange={changePage}
            onSizeChange={changeSize}
            onLoadMore={() => undefined}
            hasMore={false}
            renderItem={renderReceiptRow}
            emptyState={emptyState}
            errorState={
              <InlineLoadError
                message={t("receiptsLoadFailed")}
                onRetry={list.refetch}
              />
            }
            labels={labels}
          />
        </EntityBrowser>
      </div>

      {/* Receipt Details Modal Dialog */}
      <Dialog
        open={Boolean(selectedReceipt)}
        onOpenChange={(open: boolean) => !open && closeReceipt()}
      >
        <DialogContent
          showCloseButton={false}
          aria-modal="true"
          onOpenAutoFocus={(event) => {
            event.preventDefault();
            detailTitleRef.current?.focus();
          }}
          onCloseAutoFocus={(event) => {
            event.preventDefault();
            focusRow(lastOpenedRowId.current);
          }}
          className="max-w-lg w-full max-h-[90vh] overflow-y-auto overscroll-contain p-5 sm:p-6 bg-card text-foreground rounded-2xl shadow-xl border border-border"
        >
          {selectedReceipt && (
            <div className="space-y-4">
              <DialogHeader className="flex flex-row items-center justify-between pb-3 border-b border-border text-start">
                <DialogTitle
                  ref={detailTitleRef}
                  id="receipt-detail-title"
                  tabIndex={-1}
                  className="text-base font-bold text-foreground m-0 focus:outline-none"
                >
                  {t("receiptDetails")}
                </DialogTitle>
                <IconButton
                  type="button"
                  icon="close"
                  label={t("close")}
                  onClick={closeReceipt}
                />
              </DialogHeader>

              {/* Status, due date and overdue flag */}
              <div className="flex flex-wrap items-center gap-2">
                <Badge
                  variant="secondary"
                  className={cn("text-[10px] font-semibold", statusTone)}
                >
                  {statusLabel}
                </Badge>
                {selectedReceipt.dueOn && (
                  <span className="text-[11px] text-muted-foreground">
                    {t("dueDate")}:{" "}
                    <span className="font-semibold text-foreground tabular-nums">
                      {formatReceiptDueDate(selectedReceipt.dueOn, locale)}
                    </span>
                  </span>
                )}
                {selectedReceipt.isOverdue && (
                  <Badge
                    variant="destructive"
                    className="text-[10px] font-semibold"
                  >
                    {t("overdue")}
                  </Badge>
                )}
              </div>

              {/* Receipt Image Display */}
              <div className="relative rounded-xl border border-border overflow-hidden bg-muted flex items-center justify-center max-h-72 min-h-32">
                {selectedReceipt.mediaType ? (
                  <>
                    <ReceiptFile
                      receipt={selectedReceipt}
                      alt={t("receiptDetails")}
                      className="max-h-72 w-auto object-contain"
                      onOpen={() => setImageOpen(true)}
                    />
                    <ReceiptDownload
                      receipt={selectedReceipt}
                      className="absolute top-2 end-2 p-1.5 bg-black/60 hover:bg-black/80 text-white rounded-lg text-xs flex items-center gap-1 backdrop-blur-xs transition-colors"
                    >
                      <span>{t("downloadImage")}</span>
                    </ReceiptDownload>
                  </>
                ) : (
                  <span className="p-6 text-xs text-muted-foreground">
                    {t("receiptNoPhoto")}
                  </span>
                )}
              </div>

              {/* Balance: total, paid, remaining, progress */}
              <div className="space-y-2.5 p-3.5 rounded-xl bg-muted/30 border border-border">
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xs font-medium text-muted-foreground">
                    {t("receiptTotal")}
                  </span>
                  <span className="text-sm font-bold text-foreground tabular-nums">
                    <PriceValue
                      amount={selectedReceipt.amount}
                      locale={locale}
                    />{" "}
                    <span className="text-[10px] font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </span>
                </div>
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xs font-medium text-muted-foreground">
                    {t("paidAmount")}
                  </span>
                  <span className="text-sm font-bold text-success-ink tabular-nums">
                    <PriceValue amount={selectedReceipt.paid} locale={locale} />
                  </span>
                </div>
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xs font-medium text-muted-foreground">
                    {t("remainingAmount")}
                  </span>
                  <span
                    className={cn(
                      "text-lg font-black tabular-nums",
                      selectedReceipt.remaining > 0
                        ? "text-primary"
                        : "text-success-ink",
                    )}
                  >
                    <PriceValue
                      amount={selectedReceipt.remaining}
                      locale={locale}
                    />{" "}
                    <span className="text-[10px] font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </span>
                </div>
                <ReceiptPaymentProgress
                  paid={selectedReceipt.paid}
                  total={selectedReceipt.amount}
                  locale={locale}
                  hint={false}
                />
              </div>

              {/* Payment ledger */}
              <ReceiptPaymentsTimeline
                receipt={selectedReceipt}
                canVoid={canRecord}
                onVoid={setVoidTarget}
                loading={detail.status === "loading"}
                error={detail.status === "error"}
                onRetry={() => {
                  void detail.refetch();
                }}
              />

              {/* Metadata Key-Value Grid */}
              <div className="grid grid-cols-2 gap-3 text-xs">
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {t("receiptCategory")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block">
                    {categoryMap.get(selectedReceipt.categoryId)?.name[
                      locale
                    ] || "—"}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {t("receiptDate")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
                    {formatDate(selectedReceipt.purchaseAt, locale)}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {t("uploadedBy")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block">
                    {uploaderName(selectedReceipt)}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {locale === "fa" ? "حجم فایل" : "File size"}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
                    {selectedReceipt.fileSize === undefined
                      ? "—"
                      : formatFileSize(
                          selectedReceipt.fileSize,
                          locale,
                          localizeDigits,
                        )}
                  </span>
                </div>
              </div>

              {/* Title & Notes */}
              {selectedReceipt.title && (
                <div>
                  <span className="text-xs font-semibold text-muted-foreground block mb-1">
                    {t("receiptTitle")}
                  </span>
                  <p className="text-xs sm:text-sm text-foreground bg-muted/30 p-2.5 rounded-lg m-0">
                    {selectedReceipt.title}
                  </p>
                </div>
              )}

              {selectedReceipt.notes && (
                <div>
                  <span className="text-xs font-semibold text-muted-foreground block mb-1">
                    {t("receiptNotes")}
                  </span>
                  <p className="text-xs text-foreground bg-muted/30 p-2.5 rounded-lg m-0 whitespace-pre-wrap">
                    {selectedReceipt.notes}
                  </p>
                </div>
              )}

              {/* Footer Actions */}
              <div className="pt-3 border-t border-border flex items-center justify-end gap-2">
                <Button
                  type="button"
                  variant="outline"
                  onClick={closeReceipt}
                  className="text-xs px-4"
                >
                  {t("close")}
                </Button>
                {canRecord && selectedReceipt.remaining > 0 && (
                  <Button
                    type="button"
                    onClick={() => setPaymentOpen(true)}
                    className="gap-1.5 text-xs px-4"
                  >
                    <Icon name="plus" />
                    <span>{t("recordPayment")}</span>
                  </Button>
                )}
              </div>

              {selectedReceipt.mediaType?.startsWith("image/") && (
                <ReceiptLightbox
                  receipt={selectedReceipt}
                  open={imageOpen}
                  onOpenChange={setImageOpen}
                />
              )}
            </div>
          )}
        </DialogContent>
      </Dialog>

      {/* Payment sheets open over the detail dialog */}
      {selectedReceipt && (
        <PaymentSheet
          receipt={selectedReceipt}
          open={paymentOpen}
          onOpenChange={setPaymentOpen}
          onSubmit={async (input) => {
            await recordPayment(selectedReceipt.id, input);
          }}
        />
      )}

      {quickPaymentReceipt && (
        <PaymentSheet
          receipt={quickPaymentReceipt}
          open
          onOpenChange={(open) => {
            if (!open) setQuickPaymentId(null);
          }}
          onSubmit={async (input) => {
            await recordPayment(quickPaymentReceipt.id, input);
          }}
        />
      )}

      {selectedReceipt && voidTarget && (
        <VoidPaymentSheet
          key={voidTarget.id}
          payment={voidTarget}
          onClose={() => setVoidTarget(null)}
          onSubmit={async (reason) => {
            await voidPayment(selectedReceipt.id, voidTarget.id, reason);
          }}
        />
      )}
    </div>
  );
}
