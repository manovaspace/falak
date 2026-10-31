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
  EntityDataTable,
  type EntityListQueryState,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useCallback, useMemo, useRef, useState } from "react";
import { usePermissions } from "../lib/auth";
import {
  type PaymentInput,
  type ReceiptsStatus,
  useReceiptDetail,
} from "../lib/data/receipts";
import { displayName } from "../lib/display-name";
import { formatFileSize } from "../lib/file-size";
import { useI18n } from "../lib/i18n";
import { formatPrice } from "../lib/price-format";
import {
  formatReceiptDate as formatDate,
  formatReceiptDueDate,
  matchesStatus,
  type ReceiptFilterStatus,
} from "../lib/receipt-payments";
import { rowKeyActivates } from "../lib/row-key-activates";
import {
  RECEIPT_CATEGORIES,
  type Receipt,
  type ReceiptCategory,
  type ReceiptPayment,
  type Store,
  type User,
} from "../lib/store";
import Icon from "./Icon";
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

type ReceiptSort =
  | "newest"
  | "oldest"
  | "amountHigh"
  | "amountLow"
  | "remainingHigh"
  | "dueSoon";

/** Semantic status tones; one badge per row, overdue first. */
const statusBadgeClass = {
  success: "bg-status-success/10 text-success-ink border-status-success/30",
  warning: "bg-status-warning/15 text-status-warning border-status-warning/30",
  muted: "bg-muted text-muted-foreground border-border",
} as const;

export type ReceiptsPageProps = {
  store: Store;
  status: ReceiptsStatus;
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
  user?: User;
};

export default function ReceiptsPage({
  store,
  status,
  onOpenReceiptWizard,
  recordPayment,
  voidPayment,
}: ReceiptsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState<string>("all");
  const [selectedStatus, setSelectedStatus] =
    useState<ReceiptFilterStatus>("all");
  const [sort, setSort] = useState<ReceiptSort>("newest");
  const [selectedReceiptId, setSelectedReceiptId] = useState<string | null>(
    null,
  );
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [quickPaymentId, setQuickPaymentId] = useState<string | null>(null);
  const [voidTarget, setVoidTarget] = useState<ReceiptPayment | null>(null);
  const [imageOpen, setImageOpen] = useState(false);
  const lastOpenedRowId = useRef<string | null>(null);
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

  const receipts = useMemo(() => store.receipts || [], [store.receipts]);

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
    lastOpenedRowId.current = receipt.id;
    setSelectedReceiptId(receipt.id);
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

  // Filtered receipts
  const filteredReceipts = useMemo(() => {
    const matches = receipts.filter((receipt) => {
      if (!matchesStatus(receipt, selectedStatus)) {
        return false;
      }
      if (
        selectedCategory !== "all" &&
        receipt.categoryId !== selectedCategory
      ) {
        return false;
      }
      if (searchQuery.trim()) {
        const q = searchQuery.trim().toLowerCase();
        const titleMatch = receipt.title?.toLowerCase().includes(q);
        const notesMatch = receipt.notes?.toLowerCase().includes(q);
        const fileMatch =
          receipt.originalFilename?.toLowerCase().includes(q) ?? false;
        const uploaderMatch = uploaderName(receipt).toLowerCase().includes(q);
        if (!titleMatch && !notesMatch && !fileMatch && !uploaderMatch) {
          return false;
        }
      }
      return true;
    });
    return matches.sort((a, b) => {
      switch (sort) {
        case "oldest":
          return a.purchaseAt.localeCompare(b.purchaseAt);
        case "amountHigh":
          return b.amount - a.amount;
        case "amountLow":
          return a.amount - b.amount;
        case "remainingHigh":
          return b.remaining - a.remaining;
        case "dueSoon":
          // Receipts without a due date trail the dated ones.
          if (a.dueOn && b.dueOn) return a.dueOn.localeCompare(b.dueOn);
          if (a.dueOn) return -1;
          if (b.dueOn) return 1;
          return b.purchaseAt.localeCompare(a.purchaseAt);
        default:
          return b.purchaseAt.localeCompare(a.purchaseAt);
      }
    });
  }, [
    receipts,
    selectedCategory,
    selectedStatus,
    searchQuery,
    sort,
    uploaderName,
  ]);

  // Loading rows are rendered by the table itself so they match its columns.
  const loading = status === "loading";
  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: status === "error",
    isEmpty: !loading && filteredReceipts.length === 0,
    hasActiveFilters:
      selectedCategory !== "all" ||
      selectedStatus !== "all" ||
      searchQuery !== "",
    loadErrorMessage:
      locale === "fa"
        ? "اطلاعات نیومد! یه دفه دیگه امتحان کنین."
        : "Error loading data",
    emptyMessage: t("noReceiptsFound"),
    emptyContent: (
      <span className="flex flex-col items-center gap-1 py-2">
        <span>{t("noReceiptsFound")}</span>
        <span className="text-sm">{t("noReceiptsHint")}</span>
      </span>
    ),
    emptyFilteredMessage: t("noReceiptsFound"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: () => {
      setSearchQuery("");
      setSelectedCategory("all");
      setSelectedStatus("all");
    },
  };

  const tableHeader = (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-14"></TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("receiptTitle")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("receiptCategory")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground text-end">
          {t("amount")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("receiptDate")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("uploadedBy")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground text-center w-16">
          <span className="sr-only">{locale === "fa" ? "مشاهده" : "View"}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  const mobileList = (
    <div className="divide-y divide-border">
      {filteredReceipts.map((receipt) => {
        const cat = categoryMap.get(receipt.categoryId);
        const badge = statusBadge(receipt);
        const quickLabel = quickPaymentLabel(receipt, cat?.name[locale]);
        return (
          <div
            key={receipt.id}
            className="flex items-center gap-2 p-3.5 hover:bg-surface-sunken/60 transition-colors"
          >
            <button
              type="button"
              data-row-id={receipt.id}
              className="flex min-w-0 flex-1 flex-col gap-1.5 text-start cursor-pointer"
              onClick={() => openReceipt(receipt)}
            >
              <div className="flex w-full items-center justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <div className="size-12 rounded-lg bg-muted border border-border overflow-hidden shrink-0 flex items-center justify-center">
                    <ReceiptFile
                      receipt={receipt}
                      alt={t("receiptDetails")}
                      className="size-full object-cover"
                    />
                  </div>
                  <div className="min-w-0">
                    <p className="text-xs font-semibold truncate text-foreground m-0">
                      {receipt.title || cat?.name[locale] || t("receiptAction")}
                    </p>
                    <div className="flex flex-wrap items-center gap-1.5 mt-1">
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
                    <p className="text-[10px] text-muted-foreground mt-0.5 m-0 truncate">
                      {t("uploadedBy")}: {uploaderName(receipt)}
                    </p>
                  </div>
                </div>
                <div className="text-end shrink-0">
                  <span className="text-xs font-bold tabular-nums text-primary block">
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
                  setQuickPaymentId(receipt.id);
                }}
              />
            )}
          </div>
        );
      })}
    </div>
  );

  return (
    <div className="space-y-6 pb-20 md:pb-6">
      {/* Entity Browser Standard (Title, Toolbar, Data Table, Detail Drawer) */}
      <div className="page !pt-1 !pb-4">
        <EntityBrowser
          className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:justify-end [&>div:first-child]:items-center [&>div:first-child]:mb-1 [&>div:first-child>div:first-child]:sr-only"
          title={t("receiptsTitle")}
          description={`${filteredReceipts.length} ${t("receipts")}`}
          resultMeta={
            <span className="text-xs text-muted-foreground font-medium tabular-nums">
              {filteredReceipts.length} {t("receipts")}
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
                value: searchQuery,
                onChange: setSearchQuery,
                placeholder: t("searchReceipts"),
              }}
              sort={{
                options: [
                  { value: "newest", label: t("sortNewest") },
                  { value: "oldest", label: t("sortOldest") },
                  { value: "amountHigh", label: t("sortAmountHigh") },
                  { value: "amountLow", label: t("sortAmountLow") },
                  { value: "remainingHigh", label: t("sortRemainingHigh") },
                  { value: "dueSoon", label: t("sortDueSoon") },
                ],
                value: sort,
                onChange: setSort,
              }}
              filter={{
                activeCount:
                  (selectedCategory !== "all" ? 1 : 0) +
                  (selectedStatus !== "all" ? 1 : 0),
                onReset: () => {
                  setSelectedCategory("all");
                  setSelectedStatus("all");
                },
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
                      value={selectedCategory}
                      onChange={setSelectedCategory}
                    />
                    <FilterGroup<ReceiptFilterStatus>
                      label={t("status")}
                      options={[
                        { value: "all", label: t("allStatuses") },
                        { value: "unpaid", label: t("receiptStatusUnpaid") },
                        { value: "partial", label: t("receiptStatusPartial") },
                        { value: "paid", label: t("receiptStatusPaid") },
                        { value: "overdue", label: t("receiptStatusOverdue") },
                      ]}
                      value={selectedStatus}
                      onChange={setSelectedStatus}
                    />
                  </>
                ),
              }}
            />
          }
        >
          <EntityDataTable
            colSpan={7}
            state={queryState}
            header={tableHeader}
            mobile={loading ? <MobileRowsSkeleton /> : mobileList}
          >
            {loading ? (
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
            ) : null}
            {filteredReceipts.map((receipt) => {
              const cat = categoryMap.get(receipt.categoryId);
              const badge = statusBadge(receipt);
              return (
                <TableRow
                  key={receipt.id}
                  data-row-id={receipt.id}
                  tabIndex={0}
                  role="button"
                  aria-haspopup="dialog"
                  aria-expanded={selectedReceiptId === receipt.id}
                  aria-label={`${receipt.title || cat?.name[locale] || t("receiptAction")}, ${badge.label}, ${formatDate(receipt.purchaseAt, locale)}`}
                  className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
                  onClick={() => openReceipt(receipt)}
                  onKeyDown={(event) => {
                    if (!rowKeyActivates(event)) return;
                    event.preventDefault();
                    openReceipt(receipt);
                  }}
                >
                  <TableCell className="py-3 px-4">
                    <div className="size-10 rounded-lg bg-muted border border-border overflow-hidden flex items-center justify-center shrink-0">
                      <ReceiptFile
                        receipt={receipt}
                        alt={t("receiptDetails")}
                        className="size-full object-cover"
                      />
                    </div>
                  </TableCell>
                  <TableCell className="py-3 px-4 text-xs font-medium">
                    <div className="font-semibold text-foreground truncate max-w-xs">
                      {receipt.title || cat?.name[locale] || t("receiptAction")}
                    </div>
                    {receipt.notes && (
                      <div className="text-[11px] text-muted-foreground truncate max-w-xs">
                        {receipt.notes}
                      </div>
                    )}
                  </TableCell>
                  <TableCell className="py-3 px-4 text-xs text-muted-foreground">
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
                  </TableCell>
                  <TableCell className="py-3 px-4 text-end font-bold tabular-nums text-foreground">
                    <div className="ms-auto flex w-52 max-w-full flex-col items-end gap-1">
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
                  </TableCell>
                  <TableCell className="py-3 px-4 text-xs text-muted-foreground tabular-nums">
                    {formatDate(receipt.purchaseAt, locale)}
                  </TableCell>
                  <TableCell className="py-3 px-4 text-xs text-foreground">
                    {uploaderName(receipt)}
                  </TableCell>
                  <TableCell className="py-3 px-4 text-center">
                    <IconButton
                      icon="chevron"
                      label={`${t("receiptDetails")}: ${receipt.title || cat?.name[locale] || t("receiptAction")}`}
                      className="size-7"
                      onClick={(event) => {
                        event.stopPropagation();
                        openReceipt(receipt);
                      }}
                    />
                  </TableCell>
                </TableRow>
              );
            })}
          </EntityDataTable>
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
