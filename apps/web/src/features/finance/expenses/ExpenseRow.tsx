"use client";

import { cn, Row } from "@manovaspace/ui";
import { formatExpenseDate } from "../../../lib/expense-payments";
import { ENTRY_STATUS_PILL_META } from "../../../lib/expense-status";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { formatPrice } from "../../../lib/price-format";
import type { Expense } from "../../../lib/store";
import { useExpenseCategories } from "../api/categories";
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
  NonNullable<Expense["type"]>,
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
 * One entry/expense row. The whole row is the single press target.
 * Leading slot: entry-type marker.
 * Line 1: title + category/route across full width.
 * Line 2+: date + attachment count at start; signed total, optional remaining, optional status pill at end.
 */
export function ExpenseRow({
  expense,
  selected,
  onOpen,
  onPrefetch,
}: {
  expense: Expense;
  selected: boolean;
  onOpen: (expense: Expense) => void;
  /** Warms the detail before the row opens: on mouse hover and on press. */
  onPrefetch?: (expense: Expense) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { data: categories = [] } = useExpenseCategories();
  const type = expense.type ?? "out";
  const voided = expense.recordStatus === "void";

  const cat = categories.find((c) => c.id === expense.categoryId);
  const historicName =
    locale === "fa" ? expense.categoryNameFA : expense.categoryNameEN;
  const categoryLabel = cat
    ? locale === "fa"
      ? cat.name_fa
      : cat.name_en
    : historicName || undefined;

  const typeLabel = t(ENTRY_TYPE_LABEL_KEYS[type]);
  const title = entryRowTitle({
    type,
    title: expense.title,
    categoryLabel,
    typeLabel,
  });
  const slot = entryRowSlot({
    type,
    title: expense.title,
    categoryLabel,
    typeLabel,
    fromAccountName: expense.moneyAccountName,
    toAccountName: expense.toMoneyAccountName,
  });

  const sign = entryAmountSign(expense);
  const pill = entryRowStatus(expense);
  const showRemaining =
    (type === "out" || type === "in") &&
    !voided &&
    expense.paid > 0 &&
    expense.remaining > 0;
  const dateText = formatExpenseDate(expense.purchaseAt, locale);
  const attachmentCount = expense.attachmentCount ?? 0;
  const unitLabel = t("toman");

  const categoryOrRouteAria =
    type === "transfer" &&
    (expense.moneyAccountName?.trim() || expense.toMoneyAccountName?.trim())
      ? t("entryRouteAria")
          .replace("{from}", expense.moneyAccountName?.trim() || "—")
          .replace("{to}", expense.toMoneyAccountName?.trim() || "—")
      : slot?.kind === "text"
        ? slot.text
        : undefined;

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
    amountLabel: `${formatPrice(String(Math.round(expense.amount)), locale)} ${unitLabel}`,
    statusLabel: pill ? t(ENTRY_STATUS_PILL_META[pill].labelKey) : undefined,
    remainingLabel: showRemaining
      ? `${t("expenseRemaining")} ${formatPrice(String(Math.round(expense.remaining)), locale)} ${unitLabel}`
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
      data-row-id={expense.id}
      selected={selected}
      gutter="sm"
      leading={<EntryTypeMarker type={type} muted={voided} />}
      onPress={() => onOpen(expense)}
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onPrefetch?.(expense);
      }}
      onPointerDown={() => onPrefetch?.(expense)}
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
          <div className="flex min-w-0 items-start justify-between gap-3">
            <div className="flex min-w-0 items-center gap-2.5 text-xs text-muted-foreground tabular-nums">
              <span>{dateText}</span>
              {attachmentCount > 0 ? (
                <AttachmentIndicator count={attachmentCount} />
              ) : null}
            </div>
            <div className="flex shrink-0 flex-col items-end gap-1 text-end">
              <MoneyAmount
                amount={expense.amount}
                sign={sign}
                locale={locale}
                unitLabel={unitLabel}
                voided={voided}
              />
              {showRemaining ? (
                <RemainingLine
                  remaining={expense.remaining}
                  locale={locale}
                  label={t("expenseRemaining")}
                  unitLabel={unitLabel}
                />
              ) : null}
              {pill ? <StatusPill status={pill} /> : null}
            </div>
          </div>
        </div>
      </div>
    </Row>
  );
}
