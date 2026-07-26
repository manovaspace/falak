"use client";

import {
  CurrencyAmountRow,
  HezarTomanBadge,
  TomanBadge,
} from "@/components/currency/currency-badge";
import { useLocale } from "@/components/i18n/locale-provider";
import { formatTomanDigits, resolveTomanDisplay } from "@/lib/format-toman";

export function TomanAmount({
  amountToman,
  size = "0.85em",
  className,
}: {
  amountToman: number;
  /** Badge edge length; Digikala uses ~14px beside price (~0.7–0.85em). */
  size?: string;
  className?: string;
}) {
  const { locale } = useLocale();
  const { scaled, unit } = resolveTomanDisplay(amountToman);
  const digits = formatTomanDigits(scaled, locale);
  const badge =
    unit === "hezar" ? (
      <HezarTomanBadge size={size} />
    ) : (
      <TomanBadge size={size} />
    );

  return (
    <CurrencyAmountRow className={className} badge={badge}>
      {digits}
    </CurrencyAmountRow>
  );
}
