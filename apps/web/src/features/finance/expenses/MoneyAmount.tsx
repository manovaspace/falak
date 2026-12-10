"use client";

import { cn } from "@manovaspace/ui";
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
  return (
    <p className="m-0 shrink-0 text-base font-bold tabular-nums">
      <span
        className={cn(
          voided ? "line-through text-muted-foreground" : "text-foreground",
        )}
      >
        {sign ? <span aria-hidden="true">{sign}</span> : null}
        <PriceValue amount={amount} locale={locale} />
      </span>{" "}
      <span className="text-xs font-normal text-muted-foreground">
        {unitLabel}
      </span>
    </p>
  );
}
