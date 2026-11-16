"use client";

import { Badge, Button, cn } from "@manovaspace/ui";
import { useState } from "react";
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

export type ReceiptDetailViewProps = {
  receipt: Receipt;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  /** Inline confirmation of the last save or restore; null when none is showing. */
  notice: string | null;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ReceiptPayment) => void;
};

/** Read-only receipt: status, photo, money, ledger, metadata and notes, with the payment action. */
export function ReceiptDetailView({
  receipt,
  categoryName,
  uploaderName,
  canRecord,
  detailStatus,
  notice,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: ReceiptDetailViewProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [imageOpen, setImageOpen] = useState(false);
  const status = receiptDetailStatus(receipt);

  return (
    <>
      <div className="flex-1 overflow-y-auto overscroll-contain p-4 space-y-4">
        {notice && (
          <p
            role="status"
            aria-live="polite"
            className="m-0 text-xs font-medium text-success-ink"
          >
            <span className="inline-flex items-center gap-1.5">
              <Icon name="check" className="size-4" />
              {notice}
            </span>
          </p>
        )}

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
            <Badge variant="destructive" className="text-[10px] font-semibold">
              {t("overdue")}
            </Badge>
          )}
        </div>

        {/* Compact Document Preview Tile */}
        {receipt.mediaType ? (
          <div className="flex items-center gap-3 p-2.5 rounded-xl border border-border bg-muted/40">
            <div className="size-16 rounded-lg overflow-hidden bg-muted border border-border shrink-0 flex items-center justify-center">
              <ReceiptFile
                receipt={receipt}
                alt={t("receiptDetails")}
                className="size-full object-cover"
                onOpen={() => setImageOpen(true)}
              />
            </div>
            <div className="min-w-0 flex-1 space-y-1">
              <p className="m-0 text-xs font-semibold text-foreground truncate">
                {receipt.originalFilename || t("receiptImage")}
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
                <ReceiptDownload
                  receipt={receipt}
                  className="inline-flex items-center gap-1 text-[11px] text-muted-foreground hover:text-foreground h-7 px-2 rounded-md transition-colors"
                >
                  <Icon name="arrowIn" className="size-3.5" />
                  <span>{t("downloadImage")}</span>
                </ReceiptDownload>
              </div>
            </div>
          </div>
        ) : (
          <div className="rounded-xl border border-dashed border-border p-3 text-center text-xs text-muted-foreground">
            {t("receiptNoPhoto")}
          </div>
        )}

        {/* Financial summary: total, paid and remaining side by side, compact progress bar */}
        <div className="space-y-3 p-3.5 rounded-xl bg-muted/30 border border-border">
          <div className="flex items-baseline justify-between gap-2">
            <span className="text-xs font-medium text-muted-foreground">
              {t("receiptTotal")}
            </span>
            <span className="text-base font-bold text-foreground tabular-nums">
              <PriceValue amount={receipt.amount} locale={locale} />{" "}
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
                <PriceValue amount={receipt.paid} locale={locale} />{" "}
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
                  receipt.remaining > 0 ? "text-primary" : "text-success-ink",
                )}
              >
                <PriceValue amount={receipt.remaining} locale={locale} />{" "}
                <span className="text-[10px] font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </span>
            </div>
          </div>
          <ReceiptPaymentProgress
            paid={receipt.paid}
            total={receipt.amount}
            locale={locale}
            variant="compact"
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
              {t("receiptFileSize")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
              {receipt.fileSize === undefined
                ? "—"
                : formatFileSize(receipt.fileSize, locale, localizeDigits, t)}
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
      </div>

      {/* Footer holds only the receipt's action; with nothing to do there is no footer */}
      {canRecord && receipt.remaining > 0 && (
        <div className="shrink-0 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] border-t border-border bg-card flex items-center justify-end gap-2">
          <Button
            type="button"
            onClick={onRecordPayment}
            className="min-h-11 gap-1.5 text-xs px-4"
          >
            <Icon name="plus" />
            <span>{t("recordPayment")}</span>
          </Button>
        </div>
      )}

      {receipt.mediaType?.startsWith("image/") && (
        <ReceiptLightbox
          receipt={receipt}
          open={imageOpen}
          onOpenChange={setImageOpen}
        />
      )}
    </>
  );
}
