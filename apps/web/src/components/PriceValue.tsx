"use client";

import { cn, DataValue } from "@manovaspace/ui";
import type { Locale } from "../lib/i18n";
import { formatPrice } from "../lib/price-format";

export type PriceValueProps = {
  /** Whole Toman. Rounded before display. */
  amount: number;
  locale: Locale;
  className?: string;
};

/**
 * Toman amount readout grouped by three. The unit label stays with the caller.
 * Proportional figures with tight tracking keep the digits close together.
 */
export function PriceValue({ amount, locale, className }: PriceValueProps) {
  return (
    <DataValue
      dir="ltr"
      locale={locale === "fa" ? "fa-IR" : "en-US"}
      className={cn(
        "inline-block proportional-nums tracking-tighter",
        className,
      )}
    >
      {formatPrice(String(Math.round(amount)), locale)}
    </DataValue>
  );
}
