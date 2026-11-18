"use client";

import { Badge, CalendarIcon, cn } from "@manovaspace/ui";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import { formatExpenseDate } from "../../lib/expense-payments";
import {
  EXPENSE_ROW_STATUS_CLASSES,
  expenseRowStatus,
} from "../../lib/expense-status";
import { useI18n } from "../../lib/i18n";
import { formatPrice } from "../../lib/price-format";
import { EXPENSE_CATEGORIES, type Expense } from "../../lib/store";
import { ExpenseProgressRing } from "../ExpenseProgressRing";
import { PriceValue } from "../PriceValue";
import { IconButton } from "../ui";
import { truncateExpenseTitle } from "./title-display";

export function ExpenseRow({
  expense,
  selected,
  canRecord,
  onOpen,
  onQuickPayment,
}: {
  expense: Expense;
  selected: boolean;
  canRecord: boolean;
  onOpen: (expense: Expense) => void;
  onQuickPayment: (expense: Expense) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const category = EXPENSE_CATEGORIES.find(
    (entry) => entry.id === expense.categoryId,
  );
  const status = expenseRowStatus(expense);
  const badge = {
    label: t(status.labelKey),
    className: EXPENSE_ROW_STATUS_CLASSES[status.tone],
  };
  // Mirrors ExpensePaymentProgress so the remaining amount matches its bar.
  const remainingAmount = Math.max(expense.amount - expense.paid, 0);
  const target = expense.title || category?.name[locale] || t("expenseAction");
  const displayTarget = truncateExpenseTitle(target);
  // The category follows the title on the same line. Without a title the category is the title itself.
  const categoryName = expense.title && category ? category.name[locale] : null;
  const amount = localizeDigits(
    formatPrice(String(Math.round(expense.remaining)), locale),
  );
  // Unique per row, so screen readers and voice control can target one `+`.
  const quickLabel =
    locale === "fa"
      ? `${t("recordPayment")} برای ${target} — ${t("expenseRemaining")} ${amount} ${t("toman")}`
      : `${t("recordPayment")} for ${target} — ${amount} ${t("toman")} ${t("expenseRemaining")}`;

  const onKeyDown = (e: ReactKeyboardEvent) => {
    // Keys from the nested quick-pay button must activate it, not open the card.
    if (e.target !== e.currentTarget) return;
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      onOpen(expense);
    }
  };

  return (
    // The card is a div because it holds the quick-pay button, which a native button cannot contain.
    // biome-ignore lint/a11y/useSemanticElements: nested quick-pay button; a native button cannot wrap it.
    <div
      data-row-id={expense.id}
      role="button"
      tabIndex={0}
      aria-haspopup="dialog"
      aria-expanded={selected}
      className={cn(
        "cursor-pointer rounded-2xl border bg-card p-4 text-start transition-colors hover:bg-muted/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary",
        selected ? "border-primary ring-1 ring-primary" : "border-border",
      )}
      onClick={() => onOpen(expense)}
      onKeyDown={onKeyDown}
    >
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1">
          <p className="m-0 min-w-0 truncate text-base font-bold text-foreground">
            {displayTarget}
            {categoryName ? (
              <>
                <span
                  aria-hidden="true"
                  className="mx-1.5 font-normal text-muted-foreground"
                >
                  ·
                </span>
                <span className="text-xs font-normal text-muted-foreground">
                  {categoryName}
                </span>
              </>
            ) : null}
          </p>
          <p className="m-0 mt-1 flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground tabular-nums">
            <CalendarIcon className="size-3.5 shrink-0" />
            <span className="shrink-0">
              {formatExpenseDate(expense.purchaseAt, locale)}
            </span>
          </p>
          <Badge
            variant="outline"
            className={cn(
              "mt-2 text-[10px] py-0 px-1.5 font-semibold",
              badge.className,
            )}
          >
            {badge.label}
          </Badge>
        </div>
        <ExpenseProgressRing paid={expense.paid} total={expense.amount} />
      </div>

      <div className="mt-3 flex items-center gap-3 border-t border-border/60 pt-3">
        <div className="grid min-w-0 flex-1 grid-cols-2 divide-x divide-border rounded-xl border border-border bg-muted/30 p-3">
          <div className="min-w-0 px-3 text-start first:ps-0">
            <p className="m-0 text-[11px] text-muted-foreground">
              {t("expenseTotal")}
            </p>
            <p className="m-0 mt-0.5 text-sm font-bold text-foreground">
              <PriceValue amount={expense.amount} locale={locale} />{" "}
              <span className="text-[10px] font-normal text-muted-foreground">
                {t("toman")}
              </span>
            </p>
          </div>
          <div className="min-w-0 px-3 text-end last:pe-0">
            <p className="m-0 text-[11px] text-muted-foreground">
              {t("expenseBalanceDue")}
            </p>
            <p className="m-0 mt-0.5 text-sm font-bold text-foreground">
              <PriceValue amount={remainingAmount} locale={locale} />{" "}
              <span className="text-[10px] font-normal text-muted-foreground">
                {t("toman")}
              </span>
            </p>
          </div>
        </div>
        {canRecord && expense.remaining > 0 && (
          <IconButton
            type="button"
            icon="plus"
            label={quickLabel}
            className="size-11 shrink-0 rounded-xl"
            onClick={(event) => {
              event.stopPropagation();
              onQuickPayment(expense);
            }}
          />
        )}
      </div>
    </div>
  );
}
