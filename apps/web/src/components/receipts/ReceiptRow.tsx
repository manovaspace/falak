"use client";

import { Badge, CalendarIcon, cn, Row } from "@manovaspace/ui";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import { displayName } from "../../lib/display-name";
import { useI18n } from "../../lib/i18n";
import { formatPrice } from "../../lib/price-format";
import { formatReceiptDate, progressPercent } from "../../lib/receipt-payments";
import {
  RECEIPT_ROW_STATUS_CLASSES,
  receiptRowStatus,
} from "../../lib/receipt-status";
import { RECEIPT_CATEGORIES, type Receipt } from "../../lib/store";
import Icon from "../Icon";
import { PriceValue } from "../PriceValue";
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
  // Mirrors ReceiptPaymentProgress so the mobile percentage line matches its bar.
  const remainingAmount = Math.max(receipt.amount - receipt.paid, 0);
  const progressComplete = receipt.amount > 0 && remainingAmount === 0;
  const percentLabel = `${localizeDigits(String(progressPercent(receipt.paid, receipt.amount)))}${t("paidProgress")}`;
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
      className="cursor-pointer max-lg:[&_[data-slot=row-leading]]:hidden"
      onClick={() => onOpen(receipt)}
      onKeyDown={onKeyDown}
      leading={
        <div className="size-10 rounded-lg bg-muted/60 border border-border flex items-center justify-center shrink-0 text-muted-foreground">
          <Icon name="receipt" className="size-5" />
        </div>
      }
    >
      {/* Desktop layout: aligned with ReceiptListHeader */}
      <div className="hidden lg:grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_10rem_12rem_7rem_7rem] items-center gap-3 text-start">
        <div className="min-w-0">
          <div className="text-sm font-semibold text-foreground truncate">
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
            <div className="text-primary font-bold">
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
                variant="compact"
              />
            </div>
          </div>
        </div>
        <div className="text-xs text-muted-foreground tabular-nums flex items-center gap-1">
          <CalendarIcon className="size-3.5 text-muted-foreground shrink-0" />
          <span>{formatReceiptDate(receipt.purchaseAt, locale)}</span>
        </div>
        <div className="text-xs text-foreground truncate">{uploader}</div>
      </div>

      {/* Mobile layout: stacked card; the title gets the full card width */}
      <div className="flex lg:hidden min-w-0 flex-1 items-center gap-3 text-start">
        <div className="min-w-0 flex-1 space-y-2">
          <p className="m-0 min-w-0 truncate text-sm font-semibold text-foreground">
            {receipt.title || category?.name[locale] || t("receiptAction")}
          </p>
          <div className="flex flex-wrap items-center gap-1.5">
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
          </div>
          <div className="flex items-center gap-1 text-[10px] text-muted-foreground tabular-nums">
            <CalendarIcon className="size-3 text-muted-foreground shrink-0" />
            <span>{formatReceiptDate(receipt.purchaseAt, locale)}</span>
          </div>
          <div className="flex flex-col gap-1.5">
            <div className="flex items-baseline justify-between gap-2">
              <div className="text-xs font-bold tabular-nums text-primary">
                <PriceValue amount={receipt.amount} locale={locale} />{" "}
                <span className="text-[10px] font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </div>
            </div>
            <div className="w-full">
              <ReceiptPaymentProgress
                paid={receipt.paid}
                total={receipt.amount}
                locale={locale}
                variant="compact"
                hint={false}
              />
            </div>
            <div className="flex items-center justify-between gap-2 text-[10px] whitespace-nowrap">
              <span
                className={cn(
                  "font-semibold tabular-nums",
                  progressComplete ? "text-success-ink" : "text-foreground",
                )}
              >
                {percentLabel}
              </span>
              {remainingAmount > 0 ? (
                <span className="tabular-nums">
                  <PriceValue amount={remainingAmount} locale={locale} />
                  {` ${t("toman")} ${locale === "fa" ? "مانده" : "left"}`}
                </span>
              ) : (
                <span className="font-semibold text-success-ink">
                  {t("paidCompleteHint")}
                </span>
              )}
            </div>
          </div>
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
