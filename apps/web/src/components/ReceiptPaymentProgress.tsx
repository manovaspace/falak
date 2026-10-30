"use client";

import { cn } from "@manovaspace/ui";
import type { Locale } from "../lib/i18n";
import { useI18n } from "../lib/i18n";
import { toPersianNumerals } from "../lib/numerals";
import { progressPercent } from "../lib/receipt-payments";
import { PriceValue } from "./PriceValue";

export type ReceiptPaymentProgressProps = {
  /** Toman amount already paid, excluding voided entries. */
  paid: number;
  /** Toman amount of the receipt itself. */
  total: number;
  locale: Locale;
  /** Set false where the surrounding card already prints the outstanding amount. */
  hint?: boolean;
};

/**
 * Paid share of a receipt as a completion meter: the percentage reads above the
 * bar and the outstanding amount below it. The bar is a div rather than a
 * native `progress` so both ends keep the pill cap from the design.
 */
export function ReceiptPaymentProgress({
  paid,
  total,
  locale,
  hint = true,
}: ReceiptPaymentProgressProps) {
  const { t } = useI18n();
  const percent = progressPercent(paid, total);
  const remaining = Math.max(total - paid, 0);
  const complete = total > 0 && remaining === 0;
  const digits =
    locale === "fa" ? toPersianNumerals(String(percent)) : String(percent);
  const label = `${digits}${t("paidProgress")}`;
  const [hintLead, hintTail] = t("paidProgressHint").split("{amount}");

  return (
    <div className="grid gap-2">
      <p
        className={cn(
          "text-sm font-semibold",
          complete ? "text-status-success" : "text-foreground",
        )}
      >
        {label}
      </p>
      <div
        role="progressbar"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={percent}
        className="h-2.5 w-full overflow-hidden rounded-full bg-muted"
      >
        <div
          className={cn(
            "h-full rounded-full transition-[width] duration-300 ease-out motion-reduce:transition-none",
            complete ? "bg-status-success" : "bg-primary",
          )}
          style={{ width: `${percent}%` }}
        />
      </div>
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
