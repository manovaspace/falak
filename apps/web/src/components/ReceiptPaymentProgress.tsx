"use client";

import { cn } from "@manovaspace/ui";
import type { Locale } from "../lib/i18n";
import { useI18n } from "../lib/i18n";
import { toPersianNumerals } from "../lib/numerals";
import { progressPercent } from "../lib/receipt-payments";

export type ReceiptPaymentProgressProps = {
  /** Toman amount already paid, excluding voided entries. */
  paid: number;
  /** Toman amount of the receipt itself. */
  total: number;
  locale: Locale;
};

const tone = {
  success: {
    fill: "accent-status-success [&::-webkit-progress-value]:bg-status-success [&::-moz-progress-bar]:bg-status-success",
    label: "text-status-success",
  },
  warning: {
    fill: "accent-status-warning [&::-webkit-progress-value]:bg-status-warning [&::-moz-progress-bar]:bg-status-warning",
    label: "text-foreground",
  },
} as const;

/**
 * Paid share of a receipt as a 2px bar with a "۲۰٪ پرداخت شده" readout.
 * A native progress element keeps the fill on the inline-start edge in RTL.
 */
export function ReceiptPaymentProgress({
  paid,
  total,
  locale,
}: ReceiptPaymentProgressProps) {
  const { t } = useI18n();
  const percent = progressPercent(paid, total);
  const complete = total > 0 && paid >= total;
  const digits =
    locale === "fa" ? toPersianNumerals(String(percent)) : String(percent);
  const label = `${digits}${t("paidProgress")}`;
  const colors = tone[complete ? "success" : "warning"];

  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between gap-2 text-[11px]">
        <span className="text-muted-foreground">{t("paidAmount")}</span>
        <span className={cn("font-semibold tabular-nums", colors.label)}>
          {label}
        </span>
      </div>
      <progress
        value={percent}
        max={100}
        aria-label={label}
        className={cn(
          "block h-0.5 w-full appearance-none overflow-hidden rounded-full border-0 bg-muted",
          "[&::-webkit-progress-bar]:bg-muted",
          colors.fill,
        )}
      />
    </div>
  );
}
