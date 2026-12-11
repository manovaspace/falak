"use client";

import { PriceValue } from "../../../components/PriceValue";
import type { Locale } from "../../../lib/i18n";
import type { EntryAmountSign } from "../model/entry-row";

/** Signed total amount with tabular alignment and unstruck unit label. */
export function MoneyAmount({
  amount,
  sign,
  locale,
  unitLabel,
  voided = false,
}: {
  amount: number;
  sign: EntryAmountSign;
  locale: Locale;
  unitLabel: string;
  voided?: boolean;
}) {
  const toneClass = voided
    ? "line-through text-muted-foreground"
    : sign === "+"
      ? "text-success-ink"
      : sign === "−"
        ? "text-destructive"
        : "text-foreground";

  return (
    <p className="m-0 shrink-0 text-base font-bold tabular-nums">
      <span dir="ltr" className={toneClass}>
        {sign ? (
          <span aria-hidden="true" className="mr-0.5">
            {sign}
          </span>
        ) : null}
        <PriceValue amount={amount} locale={locale} />
      </span>{" "}
      <span className="text-xs font-normal text-muted-foreground">
        {unitLabel}
      </span>
    </p>
  );
}
