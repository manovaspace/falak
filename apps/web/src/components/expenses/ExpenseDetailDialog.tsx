"use client";

import {
  Badge,
  Button,
  cn,
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import {
  formatExpenseDate,
  formatExpenseDueDate,
} from "../../lib/expense-payments";
import {
  EXPENSE_DETAIL_STATUS_CLASSES,
  expenseDetailStatus,
} from "../../lib/expense-status";
import { formatFileSize } from "../../lib/file-size";
import { useI18n } from "../../lib/i18n";
import type { Expense, ExpensePayment } from "../../lib/store";
import { ExpenseDownload, ExpenseFile } from "../ExpenseFile";
import { ExpenseLightbox } from "../ExpenseLightbox";
import { ExpensePaymentProgress } from "../ExpensePaymentProgress";
import { ExpensePaymentsTimeline } from "../ExpensePaymentsTimeline";
import Icon from "../Icon";
import { PriceValue } from "../PriceValue";
import { IconButton } from "../ui";

export function ExpenseDetailDialog({
  expense,
  open,
  categoryName,
  uploaderName,
  canRecord,
  detailStatus,
  onClose,
  onClosed,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: {
  expense: Expense | null;
  open: boolean;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  onClose: () => void;
  onClosed: () => void;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ExpensePayment) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [imageOpen, setImageOpen] = useState(false);
  const detailTitleRef = useRef<HTMLHeadingElement>(null);
  const status = expense ? expenseDetailStatus(expense) : null;

  return (
    <Dialog open={open} onOpenChange={(next: boolean) => !next && onClose()}>
      <DialogContent
        showCloseButton={false}
        aria-modal="true"
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          detailTitleRef.current?.focus();
        }}
        onCloseAutoFocus={(event) => {
          event.preventDefault();
          onClosed();
        }}
        className="max-md:fixed max-md:inset-0 max-md:start-0 max-md:end-0 max-md:top-0 max-md:translate-x-0 max-md:rtl:translate-x-0 max-md:translate-y-0 max-md:max-h-dvh max-md:h-dvh max-md:w-full max-md:max-w-none max-md:rounded-none max-md:border-0 max-md:p-0 md:max-w-lg md:w-full md:max-h-[90vh] md:rounded-2xl md:p-0 bg-card text-foreground shadow-xl border border-border flex flex-col overflow-hidden"
      >
        {expense && status && (
          <>
            <DialogHeader className="flex flex-row items-center justify-between p-4 border-b border-border text-start shrink-0">
              <DialogTitle
                ref={detailTitleRef}
                id="expense-detail-title"
                tabIndex={-1}
                className="text-base font-bold text-foreground m-0 focus:outline-none"
              >
                {t("expenseDetails")}
              </DialogTitle>
              <IconButton
                type="button"
                icon="close"
                label={t("close")}
                onClick={onClose}
              />
            </DialogHeader>

            <div className="flex-1 overflow-y-auto overscroll-contain p-4 space-y-4">
              {/* Status, due date and overdue flag */}
              <div className="flex flex-wrap items-center gap-2">
                <Badge
                  variant="secondary"
                  className={cn(
                    "text-[10px] font-semibold",
                    EXPENSE_DETAIL_STATUS_CLASSES[status.tone],
                  )}
                >
                  {t(status.labelKey)}
                </Badge>
                {expense.dueOn && (
                  <span className="text-[11px] text-muted-foreground">
                    {t("dueDate")}:{" "}
                    <span className="font-semibold text-foreground tabular-nums">
                      {formatExpenseDueDate(expense.dueOn, locale)}
                    </span>
                  </span>
                )}
                {expense.isOverdue && (
                  <Badge
                    variant="destructive"
                    className="text-[10px] font-semibold"
                  >
                    {t("overdue")}
                  </Badge>
                )}
              </div>

              {/* Compact Document Preview Tile */}
              {expense.mediaType ? (
                <div className="flex items-center gap-3 p-2.5 rounded-xl border border-border bg-muted/40">
                  <div className="size-16 rounded-lg overflow-hidden bg-muted border border-border shrink-0 flex items-center justify-center">
                    <ExpenseFile
                      expense={expense}
                      alt={t("expenseDetails")}
                      className="size-full object-cover"
                      onOpen={() => setImageOpen(true)}
                    />
                  </div>
                  <div className="min-w-0 flex-1 space-y-1">
                    <p className="m-0 text-xs font-semibold text-foreground truncate">
                      {expense.originalFilename || t("expenseImage")}
                    </p>
                    <div className="flex items-center gap-2">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="h-7 px-2 text-[11px] gap-1 text-primary hover:text-primary cursor-pointer"
                        onClick={() => setImageOpen(true)}
                      >
                        <Icon name="search" className="size-3.5" />
                        <span>{t("viewFullImage")}</span>
                      </Button>
                      <ExpenseDownload
                        expense={expense}
                        className="inline-flex items-center gap-1 text-[11px] text-muted-foreground hover:text-foreground h-7 px-2 rounded-md transition-colors"
                      >
                        <Icon name="arrowIn" className="size-3.5" />
                        <span>{t("downloadImage")}</span>
                      </ExpenseDownload>
                    </div>
                  </div>
                </div>
              ) : (
                <div className="rounded-xl border border-dashed border-border p-3 text-center text-xs text-muted-foreground">
                  {t("expenseNoPhoto")}
                </div>
              )}

              {/* Financial summary: total, paid and remaining side by side, compact progress bar */}
              <div className="space-y-3 p-3.5 rounded-xl bg-muted/30 border border-border">
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xs font-medium text-muted-foreground">
                    {t("expenseTotal")}
                  </span>
                  <span className="text-base font-bold text-foreground tabular-nums">
                    <PriceValue amount={expense.amount} locale={locale} />{" "}
                    <span className="text-[10px] font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </span>
                </div>
                <div className="grid grid-cols-2 gap-2 pt-2 border-t border-border/50 text-xs">
                  <div>
                    <span className="text-[11px] text-muted-foreground block">
                      {t("paidAmount")}
                    </span>
                    <span className="text-sm font-bold text-success-ink tabular-nums">
                      <PriceValue amount={expense.paid} locale={locale} />{" "}
                      <span className="text-[10px] font-normal text-muted-foreground">
                        {t("toman")}
                      </span>
                    </span>
                  </div>
                  <div>
                    <span className="text-[11px] text-muted-foreground block">
                      {t("remainingAmount")}
                    </span>
                    <span
                      className={cn(
                        "text-sm font-bold tabular-nums",
                        expense.remaining > 0
                          ? "text-primary"
                          : "text-success-ink",
                      )}
                    >
                      <PriceValue amount={expense.remaining} locale={locale} />{" "}
                      <span className="text-[10px] font-normal text-muted-foreground">
                        {t("toman")}
                      </span>
                    </span>
                  </div>
                </div>
                <ExpensePaymentProgress
                  paid={expense.paid}
                  total={expense.amount}
                  locale={locale}
                  variant="compact"
                  hint={false}
                />
              </div>

              {/* Payment ledger */}
              <ExpensePaymentsTimeline
                expense={expense}
                canVoid={canRecord}
                onVoid={onVoid}
                loading={detailStatus === "loading"}
                error={detailStatus === "error"}
                onRetry={onRetryDetail}
              />

              {/* Metadata Key-Value Grid */}
              <div className="grid grid-cols-2 gap-3 text-xs">
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {t("expenseCategory")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block">
                    {categoryName || "—"}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {t("expenseDate")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
                    {formatExpenseDate(expense.purchaseAt, locale)}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {t("uploadedBy")}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block">
                    {uploaderName}
                  </span>
                </div>
                <div className="p-2.5 rounded-lg bg-muted/40">
                  <span className="text-muted-foreground block text-[11px]">
                    {locale === "fa" ? "حجم فایل" : "File size"}
                  </span>
                  <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
                    {expense.fileSize === undefined
                      ? "—"
                      : formatFileSize(
                          expense.fileSize,
                          locale,
                          localizeDigits,
                        )}
                  </span>
                </div>
              </div>

              {/* Title & Notes */}
              {expense.title && (
                <div>
                  <span className="text-xs font-semibold text-muted-foreground block mb-1">
                    {t("expenseTitle")}
                  </span>
                  <p className="text-xs sm:text-sm text-foreground bg-muted/30 p-2.5 rounded-lg m-0">
                    {expense.title}
                  </p>
                </div>
              )}

              {expense.notes && (
                <div>
                  <span className="text-xs font-semibold text-muted-foreground block mb-1">
                    {t("expenseNotes")}
                  </span>
                  <p className="text-xs text-foreground bg-muted/30 p-2.5 rounded-lg m-0 whitespace-pre-wrap">
                    {expense.notes}
                  </p>
                </div>
              )}
            </div>

            {/* Pinned Footer Actions outside the scroll container */}
            <div className="shrink-0 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] border-t border-border bg-card flex items-center justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={onClose}
                className="text-xs px-4"
              >
                {t("close")}
              </Button>
              {canRecord && expense.remaining > 0 && (
                <Button
                  type="button"
                  onClick={onRecordPayment}
                  className="gap-1.5 text-xs px-4"
                >
                  <Icon name="plus" />
                  <span>{t("recordPayment")}</span>
                </Button>
              )}
            </div>

            {expense.mediaType?.startsWith("image/") && (
              <ExpenseLightbox
                expense={expense}
                open={imageOpen}
                onOpenChange={setImageOpen}
              />
            )}
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
