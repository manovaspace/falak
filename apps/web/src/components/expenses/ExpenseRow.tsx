"use client";

import { Badge, cn, Row } from "@manovaspace/ui";
import { useExpenseCategories } from "../../lib/data/expense-categories";
import { formatExpenseDate } from "../../lib/expense-payments";
import {
  EXPENSE_DETAIL_STATUS_CLASSES,
  expenseDetailStatus,
} from "../../lib/expense-status";
import { useI18n } from "../../lib/i18n";
import type { Expense } from "../../lib/store";
import { PriceValue } from "../PriceValue";
import { truncateExpenseTitle } from "./title-display";

/**
 * One expense card. The whole card is the press target. Lines, top to bottom:
 * the title with the category after it on the same line (a titled expense),
 * the status badge with the purchase date after it, then the money line: any
 * remaining amount at the start and the total at the end.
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
  const { locale, t } = useI18n();
  const { data: categories = [] } = useExpenseCategories();
  const cat = categories.find((c) => c.id === expense.categoryId);
  const historicName =
    locale === "fa" ? expense.categoryNameFA : expense.categoryNameEN;
  const categoryLabel = cat
    ? locale === "fa"
      ? cat.name_fa
      : cat.name_en
    : historicName || undefined;
  const title = expense.title || categoryLabel || t("expenseAction");
  // A titled expense shows its category after the title. Without a title the
  // category is the title itself, so it is not repeated.
  const trailingCategory =
    expense.title && categoryLabel ? categoryLabel : null;
  const status = expenseDetailStatus(expense);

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
          <Badge
            variant="secondary"
            className={cn(
              "text-xs font-semibold",
              EXPENSE_DETAIL_STATUS_CLASSES[status.tone],
            )}
          >
            {t(status.labelKey)}
          </Badge>
          <span>{formatExpenseDate(expense.purchaseAt, locale)}</span>
        </div>
        <div className="flex items-center justify-between gap-3">
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            {expense.paid > 0 && expense.remaining > 0 ? (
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
