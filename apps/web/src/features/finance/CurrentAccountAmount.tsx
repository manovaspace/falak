"use client";

import { PriceValue } from "../../components/PriceValue";
import type { Locale } from "../../lib/i18n";

/**
 * Signed Toman readout following the RTL sign convention used by MoneyAmount
 * (U+2212 minus for negative values, plus for positive values, bare zero).
 */
export function SignedTomanValue({
  amount,
  locale,
  className,
}: {
  /** Whole Toman (signed). */
  amount: number;
  locale: Locale;
  className?: string;
}) {
  const rounded = Math.round(amount);
  const sign = rounded < 0 ? "−" : rounded > 0 ? "+" : "";
  return (
    <span dir="ltr" className={className}>
      {sign ? (
        <span aria-hidden="true" className="mr-0.5">
          {sign}
        </span>
      ) : null}
      <PriceValue amount={Math.abs(rounded)} locale={locale} />
    </span>
  );
}
