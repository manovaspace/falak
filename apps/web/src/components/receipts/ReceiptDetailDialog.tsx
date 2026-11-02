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
import { formatFileSize } from "../../lib/file-size";
import { useI18n } from "../../lib/i18n";
import {
  formatReceiptDate,
  formatReceiptDueDate,
} from "../../lib/receipt-payments";
import {
  RECEIPT_DETAIL_STATUS_CLASSES,
  receiptDetailStatus,
} from "../../lib/receipt-status";
import type { Receipt, ReceiptPayment } from "../../lib/store";
import Icon from "../Icon";
import { PriceValue } from "../PriceValue";
import { ReceiptDownload, ReceiptFile } from "../ReceiptFile";
import { ReceiptLightbox } from "../ReceiptLightbox";
import { ReceiptPaymentProgress } from "../ReceiptPaymentProgress";
import { ReceiptPaymentsTimeline } from "../ReceiptPaymentsTimeline";
import { IconButton } from "../ui";

export function ReceiptDetailDialog({
  receipt,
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
  receipt: Receipt | null;
  open: boolean;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  onClose: () => void;
  onClosed: () => void;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ReceiptPayment) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [imageOpen, setImageOpen] = useState(false);
  const detailTitleRef = useRef<HTMLHeadingElement>(null);
  const status = receipt ? receiptDetailStatus(receipt) : null;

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
        className="max-w-lg w-full max-h-[90vh] overflow-y-auto overscroll-contain p-5 sm:p-6 bg-card text-foreground rounded-2xl shadow-xl border border-border"
      >
        {receipt && status && (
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
                onClick={onClose}
              />
            </DialogHeader>

            {/* Status, due date and overdue flag */}
            <div className="flex flex-wrap items-center gap-2">
              <Badge
                variant="secondary"
                className={cn(
                  "text-[10px] font-semibold",
                  RECEIPT_DETAIL_STATUS_CLASSES[status.tone],
                )}
              >
                {t(status.labelKey)}
              </Badge>
              {receipt.dueOn && (
                <span className="text-[11px] text-muted-foreground">
                  {t("dueDate")}:{" "}
                  <span className="font-semibold text-foreground tabular-nums">
                    {formatReceiptDueDate(receipt.dueOn, locale)}
                  </span>
                </span>
              )}
              {receipt.isOverdue && (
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
              {receipt.mediaType ? (
                <>
                  <ReceiptFile
                    receipt={receipt}
                    alt={t("receiptDetails")}
                    className="max-h-72 w-auto object-contain"
                    onOpen={() => setImageOpen(true)}
                  />
                  <ReceiptDownload
                    receipt={receipt}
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
                  <PriceValue amount={receipt.amount} locale={locale} />{" "}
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
                  <PriceValue amount={receipt.paid} locale={locale} />
                </span>
              </div>
              <div className="flex items-baseline justify-between gap-2">
                <span className="text-xs font-medium text-muted-foreground">
                  {t("remainingAmount")}
                </span>
                <span
                  className={cn(
                    "text-lg font-black tabular-nums",
                    receipt.remaining > 0 ? "text-primary" : "text-success-ink",
                  )}
                >
                  <PriceValue amount={receipt.remaining} locale={locale} />{" "}
                  <span className="text-[10px] font-normal text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </div>
              <ReceiptPaymentProgress
                paid={receipt.paid}
                total={receipt.amount}
                locale={locale}
                hint={false}
              />
            </div>

            {/* Payment ledger */}
            <ReceiptPaymentsTimeline
              receipt={receipt}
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
                  {t("receiptCategory")}
                </span>
                <span className="font-semibold text-foreground mt-0.5 block">
                  {categoryName || "—"}
                </span>
              </div>
              <div className="p-2.5 rounded-lg bg-muted/40">
                <span className="text-muted-foreground block text-[11px]">
                  {t("receiptDate")}
                </span>
                <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
                  {formatReceiptDate(receipt.purchaseAt, locale)}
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
                  {receipt.fileSize === undefined
                    ? "—"
                    : formatFileSize(receipt.fileSize, locale, localizeDigits)}
                </span>
              </div>
            </div>

            {/* Title & Notes */}
            {receipt.title && (
              <div>
                <span className="text-xs font-semibold text-muted-foreground block mb-1">
                  {t("receiptTitle")}
                </span>
                <p className="text-xs sm:text-sm text-foreground bg-muted/30 p-2.5 rounded-lg m-0">
                  {receipt.title}
                </p>
              </div>
            )}

            {receipt.notes && (
              <div>
                <span className="text-xs font-semibold text-muted-foreground block mb-1">
                  {t("receiptNotes")}
                </span>
                <p className="text-xs text-foreground bg-muted/30 p-2.5 rounded-lg m-0 whitespace-pre-wrap">
                  {receipt.notes}
                </p>
              </div>
            )}

            {/* Footer Actions */}
            <div className="pt-3 border-t border-border flex items-center justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={onClose}
                className="text-xs px-4"
              >
                {t("close")}
              </Button>
              {canRecord && receipt.remaining > 0 && (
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

            {receipt.mediaType?.startsWith("image/") && (
              <ReceiptLightbox
                receipt={receipt}
                open={imageOpen}
                onOpenChange={setImageOpen}
              />
            )}
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
