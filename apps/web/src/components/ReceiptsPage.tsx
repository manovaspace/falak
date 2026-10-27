"use client";

import {
  Badge,
  Button,
  ConfirmDialog,
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  type EntityListQueryState,
  EntitySearchField,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { type Locale, useI18n } from "../lib/i18n";
import {
  RECEIPT_CATEGORIES,
  type Receipt,
  type ReceiptCategory,
  type Store,
  type User,
} from "../lib/store";
import Icon from "./Icon";
import { IconButton } from "./ui";

function formatCurrency(amount: number, locale: Locale): string {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 0,
  }).format(amount);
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

export type ReceiptsPageProps = {
  store: Store;
  update: (updater: (current: Store) => Store) => void;
  onOpenReceiptWizard: () => void;
  user?: User;
};

export default function ReceiptsPage({
  store,
  update,
  onOpenReceiptWizard,
}: ReceiptsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState<string>("all");
  const [selectedReceipt, setSelectedReceipt] = useState<Receipt | null>(null);
  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);

  const receipts = useMemo(() => store.receipts || [], [store.receipts]);

  // Category map for quick lookup
  const categoryMap = useMemo(() => {
    const map = new Map<string, ReceiptCategory>();
    for (const cat of RECEIPT_CATEGORIES) {
      map.set(cat.id, cat);
    }
    return map;
  }, []);

  // Filtered receipts
  const filteredReceipts = useMemo(() => {
    return receipts.filter((receipt) => {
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
        const fileMatch = receipt.originalFilename.toLowerCase().includes(q);
        const payerUser = store.users.find((u) => u.id === receipt.payerId);
        const payerMatch = payerUser?.name[locale]?.toLowerCase().includes(q);
        if (!titleMatch && !notesMatch && !fileMatch && !payerMatch) {
          return false;
        }
      }
      return true;
    });
  }, [receipts, selectedCategory, searchQuery, store.users, locale]);

  // Aggregate Metrics
  const totalAmount = useMemo(
    () => receipts.reduce((sum, r) => sum + r.amount, 0),
    [receipts],
  );
  const averageAmount = useMemo(
    () => (receipts.length > 0 ? Math.round(totalAmount / receipts.length) : 0),
    [receipts.length, totalAmount],
  );

  // Filter chips for EntityFilterBar
  const filterChips: EntityFilterChip[] = [];
  if (searchQuery.trim() !== "") {
    filterChips.push({
      key: "q",
      label: `${t("search")}: ${searchQuery.trim()}`,
      onRemove: () => setSearchQuery(""),
    });
  }
  if (selectedCategory !== "all") {
    const cat = categoryMap.get(selectedCategory);
    filterChips.push({
      key: "cat",
      label: `${t("receiptCategory")}: ${cat ? cat.name[locale] : selectedCategory}`,
      onRemove: () => setSelectedCategory("all"),
    });
  }

  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: filteredReceipts.length === 0,
    hasActiveFilters: selectedCategory !== "all" || searchQuery !== "",
    loadErrorMessage:
      locale === "fa" ? "خطا در بارگذاری اطلاعات" : "Error loading data",
    emptyMessage: t("noReceiptsFound"),
    emptyFilteredMessage: t("noReceiptsFound"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: () => {
      setSearchQuery("");
      setSelectedCategory("all");
    },
  };

  const handleDeleteReceipt = (id: string) => {
    update((current) => ({
      ...current,
      receipts: (current.receipts || []).filter((r) => r.id !== id),
    }));
    if (selectedReceipt?.id === id) {
      setSelectedReceipt(null);
    }
    setDeleteConfirmId(null);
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
          {t("payer")}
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
        const payer = store.users.find((u) => u.id === receipt.payerId);
        return (
          <button
            key={receipt.id}
            type="button"
            className="flex w-full items-center justify-between gap-3 p-3.5 text-start hover:bg-surface-sunken/60 transition-colors cursor-pointer"
            onClick={() => setSelectedReceipt(receipt)}
          >
            <div className="flex items-center gap-3 min-w-0">
              <div className="size-12 rounded-lg bg-muted border border-border overflow-hidden shrink-0 flex items-center justify-center">
                {receipt.imageData ? (
                  <img
                    src={receipt.imageData}
                    alt="Receipt thumbnail"
                    className="size-full object-cover"
                  />
                ) : (
                  <Icon name="receipt" />
                )}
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
                {payer && (
                  <p className="text-[10px] text-muted-foreground mt-0.5 m-0 truncate">
                    {t("payer")}: {payer.name[locale]}
                  </p>
                )}
              </div>
            </div>
            <div className="text-end shrink-0">
              <span className="text-xs font-bold tabular-nums text-primary block">
                {formatCurrency(receipt.amount, locale)}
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
          <div className="mt-2 text-2xl font-bold tracking-tight text-foreground">
            {formatCurrency(receipts.length, locale)}
          </div>
        </div>

        <div className="p-4 rounded-xl bg-card border border-border shadow-2xs">
          <div className="flex items-center justify-between text-muted-foreground text-xs font-medium">
            <span>{t("totalExpenses")}</span>
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </div>
          <div className="mt-2 text-2xl font-bold tracking-tight text-primary">
            {formatCurrency(totalAmount, locale)}{" "}
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </div>
        </div>

        <div className="p-4 rounded-xl bg-card border border-border shadow-2xs">
          <div className="flex items-center justify-between text-muted-foreground text-xs font-medium">
            <span>{t("averageReceipt")}</span>
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </div>
          <div className="mt-2 text-2xl font-bold tracking-tight text-foreground">
            {formatCurrency(averageAmount, locale)}{" "}
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </div>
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
            <EntityFilterBar
              chips={filterChips}
              clearAllLabel={t("clearAllFilters")}
              onClearAll={() => {
                setSearchQuery("");
                setSelectedCategory("all");
              }}
              removeChipLabel={t("clearFilter")}
              filtersLabel={t("filters")}
              filtersSheetTitle={t("filters")}
              showResultsLabel={t("showResults")}
              className="text-xs"
            >
              <EntitySearchField
                id="receipts-search"
                label={t("search")}
                placeholder={t("searchReceipts")}
                value={searchQuery}
                onValueChange={setSearchQuery}
                onClear={() => setSearchQuery("")}
                clearLabel={t("clearFilter")}
              />

              <div className="flex flex-col gap-1 w-full sm:w-auto">
                <span className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                  {t("receiptCategory")}
                </span>
                <div className="flex flex-wrap items-center gap-1.5">
                  <Button
                    type="button"
                    variant={selectedCategory === "all" ? "default" : "outline"}
                    size="sm"
                    className="h-8 text-xs rounded-lg"
                    onClick={() => setSelectedCategory("all")}
                  >
                    {t("allCategories")}
                  </Button>
                  {RECEIPT_CATEGORIES.map((cat: ReceiptCategory) => (
                    <Button
                      key={cat.id}
                      type="button"
                      variant={
                        selectedCategory === cat.id ? "default" : "outline"
                      }
                      size="sm"
                      className="h-8 text-xs rounded-lg"
                      onClick={() => setSelectedCategory(cat.id)}
                    >
                      {cat.name[locale]}
                    </Button>
                  ))}
                </div>
              </div>
            </EntityFilterBar>
          }
        >
          <EntityDataTable
            colSpan={7}
            state={queryState}
            header={tableHeader}
            mobile={mobileList}
          >
            {filteredReceipts.map((receipt) => {
              const cat = categoryMap.get(receipt.categoryId);
              const payer = store.users.find((u) => u.id === receipt.payerId);
              return (
                <TableRow
                  key={receipt.id}
                  className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                  onClick={() => setSelectedReceipt(receipt)}
                >
                  <TableCell className="py-3 px-4">
                    <div className="size-10 rounded-lg bg-muted border border-border overflow-hidden flex items-center justify-center shrink-0">
                      {receipt.imageData ? (
                        <img
                          src={receipt.imageData}
                          alt="Thumb"
                          className="size-full object-cover"
                        />
                      ) : (
                        <Icon name="receipt" />
                      )}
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
                    {formatCurrency(receipt.amount, locale)}{" "}
                    <span className="text-[10px] font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </TableCell>
                  <TableCell className="py-3 px-4 text-xs text-muted-foreground tabular-nums">
                    {formatDate(receipt.purchaseAt, locale)}
                  </TableCell>
                  <TableCell className="py-3 px-4 text-xs text-foreground">
                    {payer ? payer.name[locale] : "—"}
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
              {selectedReceipt.imageData ? (
                <div className="relative rounded-xl border border-border overflow-hidden bg-muted flex items-center justify-center max-h-72">
                  <img
                    src={selectedReceipt.imageData}
                    alt="Receipt Document"
                    className="max-h-72 w-auto object-contain"
                  />
                  <a
                    href={selectedReceipt.imageData}
                    download={selectedReceipt.originalFilename}
                    className="absolute top-2 end-2 p-1.5 bg-black/60 hover:bg-black/80 text-white rounded-lg text-xs flex items-center gap-1 backdrop-blur-xs transition-colors"
                  >
                    <span>{t("downloadImage")}</span>
                  </a>
                </div>
              ) : (
                <div className="rounded-xl border border-dashed border-border bg-muted/30 p-6 flex flex-col items-center justify-center text-center gap-2">
                  <div className="size-12 rounded-full bg-muted flex items-center justify-center text-muted-foreground">
                    <Icon name="receipt" />
                  </div>
                  <p className="text-xs font-semibold text-foreground m-0">
                    {locale === "fa"
                      ? "تصویر فاکتور ضمیمه نشده است"
                      : "No receipt image attached"}
                  </p>
                  <p className="text-[11px] text-muted-foreground m-0">
                    {selectedReceipt.originalFilename}
                  </p>
                </div>
              )}

              {/* Amount Highlight */}
              <div className="p-3.5 rounded-xl bg-primary/5 border border-primary/20 flex items-center justify-between">
                <span className="text-xs font-medium text-muted-foreground">
                  {t("amount")}
                </span>
                <span className="text-xl font-black text-primary tabular-nums">
                  {formatCurrency(selectedReceipt.amount, locale)}{" "}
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
                    {t("payer")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block">
                    {store.users.find((u) => u.id === selectedReceipt.payerId)
                      ?.name[locale] || "—"}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {locale === "fa" ? "حجم فایل" : "File size"}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
                    {formatFileSize(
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
              <div className="pt-3 border-t border-border flex items-center justify-between">
                <Button
                  type="button"
                  variant="ghost"
                  onClick={() => setDeleteConfirmId(selectedReceipt.id)}
                  className="text-xs text-destructive hover:bg-destructive/10 hover:text-destructive font-medium cursor-pointer"
                >
                  {t("deleteReceipt")}
                </Button>

                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setSelectedReceipt(null)}
                  className="text-xs px-4"
                >
                  {t("close")}
                </Button>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>

      {/* Unified ConfirmDialog for Receipt Deletion */}
      <ConfirmDialog
        open={Boolean(deleteConfirmId)}
        onOpenChange={(open: boolean) => {
          if (!open) setDeleteConfirmId(null);
        }}
        title={locale === "fa" ? "حذف فاکتور" : "Delete Receipt"}
        description={
          locale === "fa"
            ? "آیا از حذف این فاکتور اطمینان دارید؟ این عملیات غیرقابل بازگشت است."
            : "Are you sure you want to delete this receipt? This action cannot be undone."
        }
        confirmLabel={locale === "fa" ? "بله، حذف شود" : "Delete"}
        cancelLabel={t("cancel")}
        variant="destructive"
        onConfirm={() => {
          if (deleteConfirmId) {
            handleDeleteReceipt(deleteConfirmId);
          }
        }}
      />
    </div>
  );
}
