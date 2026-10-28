"use client";

import {
  Badge,
  Button,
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
import { useCallback, useMemo, useState } from "react";
import type { ReceiptsStatus } from "../lib/data/receipts";
import { displayName } from "../lib/display-name";
import { type Locale, useI18n } from "../lib/i18n";
import {
  RECEIPT_CATEGORIES,
  type Receipt,
  type ReceiptCategory,
  type Store,
  type User,
} from "../lib/store";
import Icon from "./Icon";
import ListToolbar, { FilterGroup } from "./ListToolbar";
import {
  MetricSkeleton,
  MobileRowsSkeleton,
  TableRowsSkeleton,
} from "./loading/Skeletons";
import { PriceValue } from "./PriceValue";
import { ReceiptDownload, ReceiptFile } from "./ReceiptFile";
import { ReceiptLightbox } from "./ReceiptLightbox";
import { IconButton } from "./ui";

function formatCount(count: number, locale: Locale): string {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 0,
  }).format(count);
}

function formatDate(dateString: string, locale: Locale): string {
  try {
    return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
    }).format(new Date(dateString));
  } catch {
    return dateString;
  }
}

function formatFileSize(
  bytes: number,
  locale: Locale,
  localizeDigits: (s: string) => string,
): string {
  if (locale === "fa") {
    if (bytes < 1024) return `${localizeDigits(String(bytes))} بایت`;
    if (bytes < 1024 * 1024)
      return `${localizeDigits(String(Math.round(bytes / 1024)))} کیلوبایت`;
    return `${localizeDigits((bytes / (1024 * 1024)).toFixed(1))} مگابایت`;
  }
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

type ReceiptSort = "newest" | "oldest" | "amountHigh" | "amountLow";

export type ReceiptsPageProps = {
  store: Store;
  status: ReceiptsStatus;
  onOpenReceiptWizard: () => void;
  user?: User;
};

export default function ReceiptsPage({
  store,
  status,
  onOpenReceiptWizard,
}: ReceiptsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState<string>("all");
  const [sort, setSort] = useState<ReceiptSort>("newest");
  const [selectedReceipt, setSelectedReceipt] = useState<Receipt | null>(null);
  const [imageOpen, setImageOpen] = useState(false);

  const receipts = useMemo(() => store.receipts || [], [store.receipts]);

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
        default:
          return b.purchaseAt.localeCompare(a.purchaseAt);
      }
    });
  }, [receipts, selectedCategory, searchQuery, sort, uploaderName]);

  // Aggregate Metrics
  const totalAmount = useMemo(
    () => receipts.reduce((sum, r) => sum + r.amount, 0),
    [receipts],
  );
  const averageAmount = useMemo(
    () => (receipts.length > 0 ? Math.round(totalAmount / receipts.length) : 0),
    [receipts.length, totalAmount],
  );

  // Loading rows are rendered by the table itself so they match its columns.
  const loading = status === "loading";
  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: status === "error",
    isEmpty: !loading && filteredReceipts.length === 0,
    hasActiveFilters: selectedCategory !== "all" || searchQuery !== "",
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
        return (
          <button
            key={receipt.id}
            type="button"
            className="flex w-full items-center justify-between gap-3 p-3.5 text-start hover:bg-surface-sunken/60 transition-colors cursor-pointer"
            onClick={() => setSelectedReceipt(receipt)}
          >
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
                <div className="flex items-center gap-1.5 mt-1">
                  <Badge
                    variant="secondary"
                    className="text-[10px] py-0 px-1.5"
                  >
                    {cat ? cat.name[locale] : t("receiptCategory")}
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
          </button>
        );
      })}
    </div>
  );

  return (
    <div className="space-y-6 pb-20 md:pb-6">
      {/* Financial Metrics Summary Banner */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
        <div className="p-4 rounded-xl bg-card border border-border shadow-2xs">
          <div className="flex items-center justify-between text-muted-foreground text-xs font-medium">
            <span>{t("totalReceipts")}</span>
            <Icon name="receipt" />
          </div>
          {loading ? (
            <MetricSkeleton />
          ) : (
            <div className="mt-2 text-2xl font-bold tracking-tight text-foreground">
              {formatCount(receipts.length, locale)}
            </div>
          )}
        </div>

        <div className="p-4 rounded-xl bg-card border border-border shadow-2xs">
          <div className="flex items-center justify-between text-muted-foreground text-xs font-medium">
            <span>{t("totalExpenses")}</span>
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </div>
          {loading ? (
            <MetricSkeleton />
          ) : (
            <div className="mt-2 text-2xl font-bold tracking-tight text-primary">
              <PriceValue amount={totalAmount} locale={locale} />{" "}
              <span className="text-xs font-normal text-muted-foreground">
                {t("toman")}
              </span>
            </div>
          )}
        </div>

        <div className="p-4 rounded-xl bg-card border border-border shadow-2xs">
          <div className="flex items-center justify-between text-muted-foreground text-xs font-medium">
            <span>{t("averageReceipt")}</span>
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </div>
          {loading ? (
            <MetricSkeleton />
          ) : (
            <div className="mt-2 text-2xl font-bold tracking-tight text-foreground">
              <PriceValue amount={averageAmount} locale={locale} />{" "}
              <span className="text-xs font-normal text-muted-foreground">
                {t("toman")}
              </span>
            </div>
          )}
        </div>
      </div>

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
                ],
                value: sort,
                onChange: setSort,
              }}
              filter={{
                activeCount: selectedCategory !== "all" ? 1 : 0,
                onReset: () => setSelectedCategory("all"),
                children: (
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
              return (
                <TableRow
                  key={receipt.id}
                  className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                  onClick={() => setSelectedReceipt(receipt)}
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
                    <Badge variant="secondary" className="text-[10px]">
                      {cat ? cat.name[locale] : t("receiptCategory")}
                    </Badge>
                  </TableCell>
                  <TableCell className="py-3 px-4 text-end font-bold tabular-nums text-foreground">
                    <PriceValue amount={receipt.amount} locale={locale} />{" "}
                    <span className="text-[10px] font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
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
                      label={t("receiptDetails")}
                      className="size-7"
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
        onOpenChange={(open: boolean) => !open && setSelectedReceipt(null)}
      >
        <DialogContent
          showCloseButton={false}
          className="max-w-lg w-full max-h-[90vh] overflow-y-auto overscroll-contain p-5 sm:p-6 bg-card text-foreground rounded-2xl shadow-xl border border-border"
        >
          {selectedReceipt && (
            <div className="space-y-4">
              <DialogHeader className="flex flex-row items-center justify-between pb-3 border-b border-border text-start">
                <DialogTitle
                  id="receipt-detail-title"
                  className="text-base font-bold text-foreground m-0"
                >
                  {t("receiptDetails")}
                </DialogTitle>
                <IconButton
                  type="button"
                  icon="close"
                  label={t("close")}
                  onClick={() => setSelectedReceipt(null)}
                />
              </DialogHeader>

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

              {/* Amount Highlight */}
              <div className="p-3.5 rounded-xl bg-primary/5 border border-primary/20 flex items-center justify-between">
                <span className="text-xs font-medium text-muted-foreground">
                  {t("amount")}
                </span>
                <span className="text-xl font-black text-primary tabular-nums">
                  <PriceValue amount={selectedReceipt.amount} locale={locale} />{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </div>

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
              <div className="pt-3 border-t border-border flex items-center justify-end">
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setSelectedReceipt(null)}
                  className="text-xs px-4"
                >
                  {t("close")}
                </Button>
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
    </div>
  );
}
