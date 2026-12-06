"use client";

import { cn } from "@manovaspace/ui";
import { Progress } from "@manovaspace/ui/experimental";
import { PriceValue } from "../../../components/PriceValue";
import { progressPercent } from "../../../lib/expense-payments";
import type { Locale } from "../../../lib/i18n";
import { useI18n } from "../../../lib/i18n";
import { toPersianNumerals } from "../../../shared/numerals";

export type ExpensePaymentProgressProps = {
  /** Toman amount already paid, excluding voided entries. */
  paid: number;
  /** Toman amount of the expense itself. */
  total: number;
  locale: Locale;
  /** Set false where the surrounding card already prints the outstanding amount. */
  hint?: boolean;
  /** "compact" renders a thinner bar (h-1.5) with percentage and remaining on one line, no hint paragraph. */
  variant?: "default" | "compact";
  className?: string;
};

/**
 * Paid share of a expense as a completion meter: the percentage reads above the
 * bar and the outstanding amount below it. The bar is a div rather than a
 * native `progress` so both ends keep the pill cap from the design.
 */
export function ExpensePaymentProgress({
  paid,
  total,
  locale,
  hint = true,
  variant = "default",
  className,
}: ExpensePaymentProgressProps) {
  const { t } = useI18n();
  const percent = progressPercent(paid, total);
  const remaining = Math.max(total - paid, 0);
  const complete = total > 0 && remaining === 0;
  const digits =
    locale === "fa" ? toPersianNumerals(String(percent)) : String(percent);
  const label = `${digits}${t("paidProgress")}`;
  const [hintLead, hintTail] = t("paidProgressHint").split("{amount}");

  if (variant === "compact") {
    return (
      <div className={cn("grid gap-1.5 w-full", className)}>
        <Progress
          value={percent}
          aria-label={label}
          className={cn(
            "h-1.5 bg-muted [&>[data-slot=progress-indicator]]:motion-reduce:transition-none",
            complete && "[&>[data-slot=progress-indicator]]:bg-status-success",
          )}
        />
        {hint && (
          <div className="flex items-center justify-between gap-1 text-xs whitespace-nowrap text-muted-foreground">
            <span
              className={cn(
                "font-semibold",
                complete ? "text-success-ink" : "text-foreground",
              )}
            >
              {label}
            </span>
            {remaining > 0 ? (
              <span className="tabular-nums">
                <PriceValue amount={remaining} locale={locale} />
                {` ${t("toman")} ${t("expenseRemaining")}`}
              </span>
            ) : (
              <span className="font-semibold text-success-ink">
                {t("paidCompleteHint")}
              </span>
            )}
          </div>
        )}
      </div>
    );
  }

  return (
    <div className={cn("grid gap-2", className)}>
      <p
        className={cn(
          "text-sm font-semibold",
          complete ? "text-success-ink" : "text-foreground",
        )}
      >
        {label}
      </p>
      <Progress
        value={percent}
        aria-label={label}
        className={cn(
          "h-2.5 bg-muted [&>[data-slot=progress-indicator]]:motion-reduce:transition-none",
          complete && "[&>[data-slot=progress-indicator]]:bg-status-success",
        )}
      />
      {hint && (
        <p className="text-xs leading-relaxed text-muted-foreground">
          {remaining > 0 ? (
            <>
              {hintLead}
              <PriceValue
                amount={remaining}
                locale={locale}
                className="tabular-nums"
              />
              {` ${t("toman")}`}
              {hintTail}
            </>
          ) : (
            t("paidCompleteHint")
          )}
        </p>
      )}
    </div>
  );
}
