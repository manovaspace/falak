"use client";

import type { DayClose } from "@falak/core/api/generated";
import { AmountInput, Field } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { PriceValue } from "../../components/PriceValue";
import { useI18n } from "../../lib/i18n";
import { DayCloseDifference } from "./DayCloseRow";
import type { DayCloseDraft } from "./model/day-close-draft";
import {
  draftLineAmounts,
  liveExpectedCash,
  minorFromDraftField,
} from "./model/day-close-live";
import { cashSalesMinor } from "./model/day-close-math";
import { minorToToman } from "./model/money";

export type DayCloseCashBoxProps = {
  draft: DayCloseDraft;
  onChange: (next: DayCloseDraft) => void;
  editable: boolean;
  record: DayClose | null;
};

/** Cash box: opening, system movements, expected, counted and the over or short readout. */
export default function DayCloseCashBox({
  draft,
  onChange,
  editable,
  record,
}: DayCloseCashBoxProps) {
  const { t, locale } = useI18n();
  const salesMinor = cashSalesMinor(draftLineAmounts(draft));
  const expected = liveExpectedCash(record, draft);
  const counted = minorFromDraftField(draft.countedCash);
  const difference =
    counted === null || expected === null ? null : counted - expected;

  return (
    <section
      className="flex flex-col gap-3 rounded-xl border border-border bg-card p-3"
      aria-labelledby="day-close-cash"
    >
      <h3 id="day-close-cash" className="text-sm font-bold text-foreground">
        {t("dayCloseCashSection")}
      </h3>
      <Field label={t("dayCloseOpeningCash")} htmlFor="cash-opening">
        <AmountInput
          id="cash-opening"
          mode="digits"
          value={draft.openingCash}
          disabled={!editable}
          onValueChange={(digits) =>
            onChange({ ...draft, openingCash: digits })
          }
          unit={t("toman")}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
          words={false}
          size="touch"
        />
      </Field>
      <dl className="grid grid-cols-2 gap-2 text-sm">
        <Readout label={t("dayCloseCashSales")}>
          <PriceValue amount={minorToToman(salesMinor)} locale={locale} />
        </Readout>
        <Readout label={t("dayCloseCashIn")}>
          {record?.cash_in_minor != null ? (
            <PriceValue
              amount={minorToToman(record.cash_in_minor)}
              locale={locale}
            />
          ) : (
            "—"
          )}
        </Readout>
        <Readout label={t("dayCloseCashOut")}>
          {record?.cash_out_minor != null ? (
            <PriceValue
              amount={minorToToman(record.cash_out_minor)}
              locale={locale}
            />
          ) : (
            "—"
          )}
        </Readout>
        <Readout label={t("dayCloseExpectedCash")}>
          {expected === null ? (
            "—"
          ) : (
            <PriceValue amount={minorToToman(expected)} locale={locale} />
          )}
        </Readout>
      </dl>
      <Field label={t("dayCloseCountedCash")} htmlFor="cash-counted">
        <AmountInput
          id="cash-counted"
          mode="digits"
          value={draft.countedCash}
          disabled={!editable}
          onValueChange={(digits) =>
            onChange({ ...draft, countedCash: digits })
          }
          unit={t("toman")}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
          words={false}
          size="touch"
        />
      </Field>
      <div className="flex items-center justify-between gap-3 border-t border-border pt-3 text-sm">
        <span className="font-semibold">{t("dayCloseOverShort")}</span>
        <DayCloseDifference amount={difference} />
      </div>
    </section>
  );
}

function Readout({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-0.5">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="tabular-nums">{children}</dd>
    </div>
  );
}
