"use client";

import { PriceValue } from "../../../components/PriceValue";
import type { Locale } from "../../../lib/i18n";

/** Remaining balance line shown below the total for partially paid entries. */
export function RemainingLine({
  remaining,
  locale,
  label,
  unitLabel,
}: {
  remaining: number;
  locale: Locale;
  label: string;
  unitLabel: string;
}) {
  return (
    <span className="shrink-0 whitespace-nowrap text-xs text-muted-foreground tabular-nums">
      {label}{" "}
      <PriceValue
        amount={remaining}
        locale={locale}
        className="font-semibold text-foreground"
      />{" "}
      {unitLabel}
    </span>
  );
}
