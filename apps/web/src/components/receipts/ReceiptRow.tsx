"use client";

import { Row } from "@manovaspace/ui";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import { useReceiptCategories } from "../../lib/data/receipt-categories";
import { useI18n } from "../../lib/i18n";
import { formatPrice } from "../../lib/price-format";
import type { Receipt } from "../../lib/store";
import Icon from "../Icon";
import { PriceValue } from "../PriceValue";
import { IconButton } from "../ui";

/** One receipt card: title, total and paid. The whole card opens the detail. */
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
  const { data: categories = [] } = useReceiptCategories();
  const category = categories.find((entry) => entry.id === receipt.categoryId);
  const categoryLabel = category
    ? locale === "fa"
      ? category.name_fa
      : category.name_en
    : receipt.categoryNameFA && receipt.categoryNameEN
      ? locale === "fa"
        ? receipt.categoryNameFA
        : receipt.categoryNameEN
      : undefined;
  const target = receipt.title || categoryLabel || t("receiptAction");
  const remaining = localizeDigits(
    formatPrice(String(Math.round(receipt.remaining)), locale),
  );
  // Unique per row, so screen readers and voice control can target one `+`.
  const quickLabel =
    locale === "fa"
      ? `${t("recordPayment")} برای ${target} — ${t("receiptRemaining")} ${remaining} ${t("toman")}`
      : `${t("recordPayment")} for ${target} — ${remaining} ${t("toman")} ${t("receiptRemaining")}`;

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
      className="cursor-pointer [--ui-row-gutter:0.5rem]"
      onClick={() => onOpen(receipt)}
      onKeyDown={onKeyDown}
      leading={
        <div className="size-11 rounded-xl bg-primary/10 flex items-center justify-center shrink-0 text-primary">
          <Icon name="receipt" className="size-5" />
        </div>
      }
    >
      <div className="flex min-w-0 flex-1 items-center gap-3 text-start">
        <div className="min-w-0 flex-1">
          <p className="m-0 truncate text-sm font-semibold text-foreground">
            {target}
          </p>
          <p className="m-0 mt-0.5 text-xs text-muted-foreground tabular-nums">
            {t("receiptPaid")}{" "}
            <PriceValue amount={receipt.paid} locale={locale} /> {t("toman")}
          </p>
        </div>
        <p className="m-0 shrink-0 text-end text-sm font-bold tabular-nums text-foreground">
          <PriceValue amount={receipt.amount} locale={locale} />{" "}
          <span className="text-[11px] font-normal text-muted-foreground">
            {t("toman")}
          </span>
        </p>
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
