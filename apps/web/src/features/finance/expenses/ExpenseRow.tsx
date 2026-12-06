"use client";

import { Badge, cn, Row } from "@manovaspace/ui";
import { PriceValue } from "../../../components/PriceValue";
import { useExpenseCategories } from "../../../lib/data/expense-categories";
import { formatExpenseDate } from "../../../lib/expense-payments";
import {
  EXPENSE_DETAIL_STATUS_CLASSES,
  expenseDetailStatus,
} from "../../../lib/expense-status";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { truncateExpenseTitle } from "./title-display";

const ENTRY_TYPE_BADGE_KEYS: Record<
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
 * One entry/expense card. The whole card is the press target. Lines, top to
 * bottom: the title with the category (or transfer accounts) after it, badges
 * (entry type, payment status, missing-receipt badge when missing receipt, purchase date),
 * then the money line.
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
  const isTransfer = expense.type === "transfer";
  const cat = categories.find((c) => c.id === expense.categoryId);
  const historicName =
    locale === "fa" ? expense.categoryNameFA : expense.categoryNameEN;
  const categoryLabel = cat
    ? locale === "fa"
      ? cat.name_fa
      : cat.name_en
    : historicName || undefined;
  const transferRouteLabel =
    isTransfer && (expense.moneyAccountName || expense.toMoneyAccountName)
      ? `${expense.moneyAccountName ?? "—"} → ${expense.toMoneyAccountName ?? "—"}`
      : undefined;
  const title =
    expense.title ||
    (isTransfer
      ? transferRouteLabel || t("entryTypeTransfer")
      : categoryLabel) ||
    t("expenseAction");
  // A titled entry shows its category (or transfer accounts) after the title.
  const trailingCategory =
    expense.title && (isTransfer ? transferRouteLabel : categoryLabel)
      ? isTransfer
        ? transferRouteLabel
        : categoryLabel
      : null;
  const status = expenseDetailStatus(expense);
  const showNoReceipt =
    !isTransfer &&
    expense.type !== "opening" &&
    expense.type !== "adjustment" &&
    expense.type !== "reversal" &&
    expense.hasReceipt === false;
  const entryTypeKey = expense.type
    ? ENTRY_TYPE_BADGE_KEYS[expense.type]
    : undefined;

  return (
    <Row
      data-row-id={expense.id}
      selected={selected}
      className="[--ui-row-gutter:0.5rem]"
      onPress={() => onOpen(expense)}
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onPrefetch?.(expense);
      }}
      onPointerDown={() => onPrefetch?.(expense)}
    >
      <div className="flex w-full min-w-0 flex-col gap-1 py-3 text-start">
        <p className="m-0 line-clamp-2 break-words text-sm font-semibold text-foreground">
          {truncateExpenseTitle(title)}
          {trailingCategory ? (
            <>
              <span
                aria-hidden="true"
                className="mx-1.5 font-normal text-muted-foreground"
              >
                ·
              </span>
              <span className="text-xs font-normal text-muted-foreground">
                {trailingCategory}
              </span>
            </>
          ) : null}
        </p>
        <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground tabular-nums">
          {expense.recordStatus === "void" && (
            <Badge variant="destructive">{t("voidedBadge")}</Badge>
          )}
          {entryTypeKey && expense.type !== "out" && (
            <Badge variant="secondary">{t(entryTypeKey)}</Badge>
          )}
          {!isTransfer && (
            <Badge
              variant="secondary"
              className={cn(
                "text-xs font-semibold",
                EXPENSE_DETAIL_STATUS_CLASSES[status.tone],
              )}
            >
              {t(status.labelKey)}
            </Badge>
          )}
          {showNoReceipt && (
            <Badge variant="outline">{t("noReceiptBadge")}</Badge>
          )}
          {expense.attachmentCount !== undefined &&
            expense.attachmentCount > 0 && (
              <span className="text-xs text-muted-foreground">
                {t("attachmentCountLabel").replace(
                  "{n}",
                  localizeDigits(String(expense.attachmentCount)),
                )}
              </span>
            )}
          <span>{formatExpenseDate(expense.purchaseAt, locale)}</span>
        </div>
        <div className="flex items-center justify-between gap-3">
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            {!isTransfer && expense.paid > 0 && expense.remaining > 0 ? (
              <span className="text-xs text-muted-foreground tabular-nums">
                {t("expenseRemaining")}{" "}
                <PriceValue amount={expense.remaining} locale={locale} />{" "}
                {t("toman")}
              </span>
            ) : null}
          </div>
          <p className="m-0 shrink-0 text-base font-bold tabular-nums text-foreground">
            <PriceValue amount={expense.amount} locale={locale} />{" "}
            <span className="text-xs font-normal text-muted-foreground">
              {t("toman")}
            </span>
          </p>
        </div>
      </div>
    </Row>
  );
}
