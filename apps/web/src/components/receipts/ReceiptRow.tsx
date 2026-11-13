"use client";

import { Badge, cn, Row } from "@manovaspace/ui";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import { displayName } from "../../lib/display-name";
import { useI18n } from "../../lib/i18n";
import { formatPrice } from "../../lib/price-format";
import { formatReceiptDate } from "../../lib/receipt-payments";
import {
  RECEIPT_ROW_STATUS_CLASSES,
  receiptRowStatus,
} from "../../lib/receipt-status";
import { RECEIPT_CATEGORIES, type Receipt } from "../../lib/store";
import { PriceValue } from "../PriceValue";
import { ReceiptFile } from "../ReceiptFile";
import { ReceiptPaymentProgress } from "../ReceiptPaymentProgress";
import { IconButton } from "../ui";

export function ReceiptRow({
  receipt,
  selected,
  canRecord,
  onOpen,
  onQuickPayment,
}: {
  receipt: Receipt;
  selected: boolean;
  canRecord: boolean;
  onOpen: (receipt: Receipt) => void;
  onQuickPayment: (receipt: Receipt) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const category = RECEIPT_CATEGORIES.find(
    (entry) => entry.id === receipt.categoryId,
  );
  const status = receiptRowStatus(receipt);
  const badge = {
    label: t(status.labelKey),
    className: RECEIPT_ROW_STATUS_CLASSES[status.tone],
  };
  const uploader = displayName(receipt.uploaderName)[locale];
  const target = receipt.title || category?.name[locale] || t("receiptAction");
  const amount = localizeDigits(
    formatPrice(String(Math.round(receipt.remaining)), locale),
  );
  // Unique per row, so screen readers and voice control can target one `+`.
  const quickLabel =
    locale === "fa"
      ? `${t("recordPayment")} برای ${target} — ${t("receiptRemaining")} ${amount} ${t("toman")}`
      : `${t("recordPayment")} for ${target} — ${amount} ${t("toman")} ${t("receiptRemaining")}`;

  const onKeyDown = (e: ReactKeyboardEvent) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      onOpen(receipt);
    }
  };

  return (
    <Row
      data-row-id={receipt.id}
      role="button"
      tabIndex={0}
      aria-haspopup="dialog"
      aria-expanded={selected}
      chevron
      selected={selected}
      className="cursor-pointer"
      onClick={() => onOpen(receipt)}
      onKeyDown={onKeyDown}
      leading={
        <div className="size-10 rounded-lg bg-muted border border-border overflow-hidden flex items-center justify-center shrink-0">
          <ReceiptFile
            receipt={receipt}
            alt={t("receiptDetails")}
            className="size-full object-cover"
          />
        </div>
      }
    >
      {/* Desktop layout: aligned with ReceiptListHeader */}
      <div className="hidden md:grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_10rem_9rem_7rem_7rem] items-center gap-3 text-start">
        <div className="min-w-0">
          <div className="font-semibold text-foreground truncate">
            {receipt.title || category?.name[locale] || t("receiptAction")}
          </div>
          {receipt.notes && (
            <div className="text-[11px] text-muted-foreground truncate">
              {receipt.notes}
            </div>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-1.5">
          <Badge variant="secondary" className="text-[10px]">
            {category ? category.name[locale] : t("receiptCategory")}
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
          {formatReceiptDate(receipt.purchaseAt, locale)}
        </div>
        <div className="text-xs text-foreground truncate">{uploader}</div>
      </div>

      {/* Mobile layout */}
      <div className="flex md:hidden min-w-0 flex-1 items-center justify-between gap-3 text-start">
        <div className="min-w-0 flex-1">
          <p className="m-0 truncate text-xs font-semibold text-foreground">
            {receipt.title || category?.name[locale] || t("receiptAction")}
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-1.5">
            <Badge variant="secondary" className="text-[10px] py-0 px-1.5">
              {category ? category.name[locale] : t("receiptCategory")}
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
              {formatReceiptDate(receipt.purchaseAt, locale)}
            </span>
          </div>
          <p className="m-0 mt-0.5 truncate text-[10px] text-muted-foreground">
            {t("uploadedBy")}: {uploader}
          </p>
        </div>
        <div className="shrink-0 text-end">
          <span className="block text-xs font-bold tabular-nums text-primary">
            <PriceValue amount={receipt.amount} locale={locale} />
          </span>
          <span className="text-[10px] text-muted-foreground">
            {t("toman")}
          </span>
          <ReceiptPaymentProgress
            paid={receipt.paid}
            total={receipt.amount}
            locale={locale}
          />
        </div>
        {canRecord && receipt.remaining > 0 && (
          <IconButton
            type="button"
            icon="plus"
            label={quickLabel}
            className="size-11 shrink-0 rounded-xl"
            onClick={(event) => {
              event.stopPropagation();
              onQuickPayment(receipt);
            }}
          />
        )}
      </div>
    </Row>
  );
}
