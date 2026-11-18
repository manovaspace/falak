"use client";

import { cn } from "@manovaspace/ui";
import { progressPercent } from "../lib/expense-payments";
import { useI18n } from "../lib/i18n";

/**
 * Paid share of a expense as a donut: the arc starts at 12 o'clock and runs
 * clockwise, the centre shows the percentage. The arc uses pathLength 100 so
 * the dash offset equals the percentage left unpainted.
 */
export function ExpenseProgressRing({
  paid,
  total,
  className,
}: {
  /** Toman amount already paid, excluding voided entries. */
  paid: number;
  /** Toman amount of the expense itself. */
  total: number;
  className?: string;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const percent = progressPercent(paid, total);
  const remaining = Math.max(total - paid, 0);
  const complete = total > 0 && remaining === 0;
  const digits = localizeDigits(String(percent));
  const label = `${digits}${t("paidProgress")}`;
  const sign = locale === "fa" ? "٪" : "%";

  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className={cn("relative size-16 shrink-0", className)}
    >
      <svg
        viewBox="0 0 36 36"
        aria-hidden="true"
        focusable="false"
        className="size-full -rotate-90"
      >
        <circle
          cx="18"
          cy="18"
          r="15.9155"
          fill="none"
          strokeWidth="3"
          stroke="var(--border)"
        />
        {percent > 0 && (
          <circle
            cx="18"
            cy="18"
            r="15.9155"
            fill="none"
            strokeWidth="3"
            pathLength={100}
            strokeDasharray={100}
            strokeDashoffset={100 - percent}
            strokeLinecap="round"
            className={cn(
              "transition-[stroke-dashoffset] duration-300 ease-out motion-reduce:transition-none",
              complete ? "stroke-status-success" : "stroke-primary",
            )}
          />
        )}
      </svg>
      <span className="absolute inset-0 flex items-center justify-center text-xs font-bold tabular-nums text-foreground">
        {`${digits}${sign}`}
      </span>
    </div>
  );
}
