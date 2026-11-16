"use client";

import { Badge, cn, Row } from "@manovaspace/ui";
import { useReceiptCategories } from "../../lib/data/receipt-categories";
import { useI18n } from "../../lib/i18n";
import { formatReceiptDate } from "../../lib/receipt-payments";
import {
  RECEIPT_DETAIL_STATUS_CLASSES,
  receiptDetailStatus,
} from "../../lib/receipt-status";
import type { Receipt } from "../../lib/store";
import { PriceValue } from "../PriceValue";

/**
 * One receipt card. The whole card is the press target. Lines, top to bottom:
 * the title (clamped to two lines), the purchase date and category, then the
 * status with any remaining amount at the start and the total at the end.
 */
export function ReceiptRow({
  receipt,
  selected,
  onOpen,
}: {
  receipt: Receipt;
  selected: boolean;
  onOpen: (receipt: Receipt) => void;
}) {
  const { locale, t } = useI18n();
  const { data: categories = [] } = useReceiptCategories();
  const cat = categories.find((c) => c.id === receipt.categoryId);
  const historicName =
    locale === "fa" ? receipt.categoryNameFA : receipt.categoryNameEN;
  const categoryLabel = cat
    ? locale === "fa"
      ? cat.name_fa
      : cat.name_en
    : historicName || undefined;
  const title = receipt.title || categoryLabel || t("receiptAction");
  const status = receiptDetailStatus(receipt);

  return (
    <Row
      data-row-id={receipt.id}
      selected={selected}
      className="[--ui-row-gutter:0.5rem]"
      onPress={() => onOpen(receipt)}
    >
      <div className="flex w-full min-w-0 flex-col gap-1.5 py-2.5 text-start">
        <p className="m-0 line-clamp-2 break-words text-sm font-semibold text-foreground">
          {title}
        </p>
        <p className="m-0 flex min-w-0 flex-wrap items-center gap-x-1.5 text-xs text-muted-foreground tabular-nums">
          <span>{formatReceiptDate(receipt.purchaseAt, locale)}</span>
          {categoryLabel ? (
            <>
              <span aria-hidden="true">·</span>
              <span className="min-w-0 break-words">{categoryLabel}</span>
            </>
          ) : null}
        </p>
        <div className="flex items-center justify-between gap-3">
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            <Badge
              variant="secondary"
              className={cn(
                "text-xs font-semibold",
                RECEIPT_DETAIL_STATUS_CLASSES[status.tone],
              )}
            >
              {t(status.labelKey)}
            </Badge>
            {receipt.paid > 0 && receipt.remaining > 0 ? (
              <span className="text-xs text-muted-foreground tabular-nums">
                {t("receiptRemaining")}{" "}
                <PriceValue amount={receipt.remaining} locale={locale} />{" "}
                {t("toman")}
              </span>
            ) : null}
          </div>
          <p className="m-0 shrink-0 text-sm font-bold tabular-nums text-foreground">
            <PriceValue amount={receipt.amount} locale={locale} />{" "}
            <span className="text-[11px] font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </p>
        </div>
      </div>
    </Row>
  );
}
