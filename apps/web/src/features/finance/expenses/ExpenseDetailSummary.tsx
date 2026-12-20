"use client";

import { Button, cn } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { ExpensePaymentProgress } from "./ExpensePaymentProgress";

export type ExpenseDetailSummaryProps = {
  expense: Expense;
  isTransfer: boolean;
  accountText: string | undefined;
  toAccountText: string | undefined;
  canRecordPayment?: boolean;
  onRecordPayment?: () => void;
};

/** Financial summary of the detail view: transfer accounts, or total, paid and remaining. */
export function ExpenseDetailSummary({
  expense,
  isTransfer,
  accountText,
  toAccountText,
  canRecordPayment = false,
  onRecordPayment,
}: ExpenseDetailSummaryProps) {
  const { locale, t } = useI18n();
  const reduction = Math.max(
    0,
    expense.amount - expense.paid - expense.remaining,
  );
  return (
    <>
      {isTransfer ? (
        <div className="space-y-3 p-3.5 rounded-xl bg-muted/30 border border-border">
          <div className="flex items-baseline justify-between gap-2">
            <span className="text-xs font-medium text-muted-foreground">
              {t("amount")}
            </span>
            <span className="text-base font-bold text-foreground tabular-nums">
              <PriceValue amount={expense.amount} locale={locale} />{" "}
              <span className="text-xs font-normal text-muted-foreground">
                {t("toman")}
              </span>
            </span>
          </div>
          <div className="grid grid-cols-1 gap-2 pt-2 border-t border-border/50 text-xs">
            <div>
              <span className="text-xs text-muted-foreground block">
                {t("entryFromAccount")}
              </span>
              <span className="text-sm font-semibold text-foreground block break-words">
                {accountText || "—"}
              </span>
            </div>
            <div>
              <span className="text-xs text-muted-foreground block">
                {t("entryToAccount")}
              </span>
              <span className="text-sm font-semibold text-foreground block break-words">
                {toAccountText || "—"}
              </span>
            </div>
          </div>
        </div>
      ) : (
        <div className="space-y-3 p-3.5 rounded-xl bg-muted/30 border border-border">
          <div className="flex items-baseline justify-between gap-2">
            <span className="text-xs font-medium text-muted-foreground">
              {t("expenseTotal")}
            </span>
            <span className="text-base font-bold text-foreground tabular-nums">
              <PriceValue amount={expense.amount} locale={locale} />{" "}
              <span className="text-xs font-normal text-muted-foreground">
                {t("toman")}
              </span>
            </span>
          </div>
          {reduction > 0 && (
            <div className="flex items-baseline justify-between gap-2 text-xs">
              <span className="text-muted-foreground">
                {t("payableReductionLabel")}
              </span>
              <span className="font-medium text-foreground tabular-nums">
                −<PriceValue amount={reduction} locale={locale} />{" "}
                <span className="font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </span>
            </div>
          )}
          <div className="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-border/50 text-xs">
            <div className="grid grid-cols-2 gap-4 flex-1 min-w-0">
              <div>
                <span className="text-xs text-muted-foreground block">
                  {t("paidAmount")}
                </span>
                <span className="text-sm font-bold text-success-ink tabular-nums">
                  <PriceValue amount={expense.paid} locale={locale} />{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </div>
              <div>
                <span className="text-xs text-muted-foreground block">
                  {t("remainingAmount")}
                </span>
                <span
                  className={cn(
                    "text-sm font-bold tabular-nums",
                    expense.remaining > 0 ? "text-primary" : "text-success-ink",
                  )}
                >
                  <PriceValue amount={expense.remaining} locale={locale} />{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </div>
            </div>
            {canRecordPayment && onRecordPayment && (
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={onRecordPayment}
                className="shrink-0 gap-1.5"
              >
                <Icon name="plus" className="size-4" />
                <span>{t("recordPayment")}</span>
              </Button>
            )}
          </div>
          <ExpensePaymentProgress
            paid={expense.paid}
            total={expense.amount}
            locale={locale}
            variant="compact"
            hint={false}
          />
        </div>
      )}
    </>
  );
}
