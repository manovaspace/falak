"use client";

import { cn, Row } from "@manovaspace/ui";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { formatPrice } from "../../../lib/price-format";
import type { Transaction } from "../../../lib/store";
import { formatTransactionDate } from "../../../lib/transaction-payments";
import { ENTRY_STATUS_PILL_META } from "../../../lib/transaction-status";
import { useTransactionCategories } from "../api/categories";
import {
  entryAmountSign,
  entryRowAriaLabel,
  entryRowSlot,
  entryRowStatus,
  entryRowTitle,
} from "../model/entry-row";
import { AttachmentIndicator } from "./AttachmentIndicator";
import { EntryTypeMarker } from "./EntryTypeMarker";
import { MoneyAmount } from "./MoneyAmount";
import { RemainingLine } from "./RemainingLine";
import { RouteText } from "./RouteText";
import { StatusPill } from "./StatusPill";

const ENTRY_TYPE_LABEL_KEYS: Record<
  NonNullable<Transaction["type"]>,
  MessageKey
> = {
  out: "entryTypeOut",
  in: "entryTypeIn",
  transfer: "entryTypeTransfer",
  opening: "entryTypeOpening",
  adjustment: "entryTypeAdjustment",
  reversal: "entryTypeReversal",
};

/**
 * One entry/transaction row. The whole row is the single press target.
 * Leading slot: entry-type marker.
 * Line 1: title + category/route across full width.
 * Line 2+: date + attachment count at start; signed total, optional remaining, optional status pill at end.
 */
export function TransactionRow({
  transaction,
  onOpen,
  onPrefetch,
}: {
  transaction: Transaction;
  onOpen: (transaction: Transaction) => void;
  /** Warms the detail before the row opens: on mouse hover and on press. */
  onPrefetch?: (transaction: Transaction) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { data: categories = [] } = useTransactionCategories();
  const type = transaction.type ?? "out";
  const voided = transaction.recordStatus === "void";

  const cat = categories.find((c) => c.id === transaction.categoryId);
  const historicName =
    locale === "fa" ? transaction.categoryNameFA : transaction.categoryNameEN;
  const categoryLabel = cat
    ? locale === "fa"
      ? cat.name_fa
      : cat.name_en
    : historicName || undefined;

  const typeLabel = t(ENTRY_TYPE_LABEL_KEYS[type]);
  const title = entryRowTitle({
    type,
    title: transaction.title,
    categoryLabel,
    typeLabel,
  });
  const slot = entryRowSlot({
    type,
    title: transaction.title,
    categoryLabel,
    typeLabel,
    fromAccountName: transaction.moneyAccountName,
    toAccountName: transaction.toMoneyAccountName,
  });

  const sign = entryAmountSign(transaction);
  const pill = entryRowStatus(transaction);
  const showRemaining =
    (type === "out" || type === "in") &&
    !voided &&
    transaction.paid > 0 &&
    transaction.remaining > 0;
  const dateText = formatTransactionDate(transaction.purchaseAt, locale);
  const attachmentCount = transaction.attachmentCount ?? 0;
  const unitLabel = t("toman");

  const categoryOrRouteAria = slot?.kind === "text" ? slot.text : undefined;

  const directionLabel =
    sign === "+"
      ? t("entryDirectionIn")
      : sign === "−"
        ? t("entryDirectionOut")
        : undefined;

  const rowLabel = entryRowAriaLabel({
    locale,
    typeLabel,
    title,
    categoryOrRoute: categoryOrRouteAria,
    directionLabel,
    amountLabel: `${formatPrice(String(Math.round(transaction.amount)), locale)} ${unitLabel}`,
    statusLabel: pill ? t(ENTRY_STATUS_PILL_META[pill].labelKey) : undefined,
    remainingLabel: showRemaining
      ? `${t("transactionRemaining")} ${formatPrice(String(Math.round(transaction.remaining)), locale)} ${unitLabel}`
      : undefined,
    dateLabel: dateText,
    attachmentLabel:
      attachmentCount > 0
        ? t("attachmentCountLabel").replace(
            "{n}",
            localizeDigits(String(attachmentCount)),
          )
        : undefined,
  });

  return (
    <Row
      data-row-id={transaction.id}
      gutter="sm"
      leading={<EntryTypeMarker type={type} muted={voided} />}
      onPress={() => onOpen(transaction)}
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onPrefetch?.(transaction);
      }}
      onPointerDown={() => onPrefetch?.(transaction)}
    >
      <span className="sr-only">{rowLabel}</span>
      <div
        aria-hidden="true"
        className="flex min-h-11 w-full min-w-0 items-start py-1.5 text-start"
      >
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <div className="flex min-w-0 items-baseline gap-1.5">
            <span
              className={cn(
                "min-w-0 truncate text-sm font-semibold md:text-base",
                voided
                  ? "line-through text-muted-foreground"
                  : "text-foreground",
              )}
            >
              {title}
            </span>
            {slot ? (
              <>
                <span
                  aria-hidden="true"
                  className="shrink-0 text-muted-foreground"
                >
                  ·
                </span>
                <span
                  className={cn(
                    "max-w-3/5 shrink-0 truncate text-xs text-muted-foreground",
                    voided && "line-through",
                  )}
                >
                  {slot.kind === "route" ? (
                    <RouteText from={slot.from} to={slot.to} />
                  ) : (
                    slot.text
                  )}
                </span>
              </>
            ) : null}
          </div>
          <div className="flex min-w-0 items-center justify-between gap-3">
            <div className="flex min-w-0 items-center gap-2.5 text-xs text-muted-foreground tabular-nums">
              <span>{dateText}</span>
              {attachmentCount > 0 ? (
                <AttachmentIndicator count={attachmentCount} />
              ) : null}
            </div>
            <div className="shrink-0 text-end">
              <MoneyAmount
                amount={transaction.amount}
                sign={sign}
                locale={locale}
                unitLabel={unitLabel}
                voided={voided}
              />
            </div>
          </div>
          <div className="flex min-h-5.5 items-center justify-end gap-2">
            {pill ? <StatusPill status={pill} className="shrink-0" /> : null}
            {showRemaining ? (
              <RemainingLine
                remaining={transaction.remaining}
                locale={locale}
                label={t("transactionRemaining")}
                unitLabel={unitLabel}
              />
            ) : null}
          </div>
        </div>
      </div>
    </Row>
  );
}
