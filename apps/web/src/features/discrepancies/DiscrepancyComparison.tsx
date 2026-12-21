"use client";

import { Stat } from "@manovaspace/ui";
import { type Locale, useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { formatNumber } from "../../shared/format";
import type { DiscrepancyRecord } from "./api/types";

const WHOLE_NUMBER = /^-?\d+$/;

/**
 * A figure as the API sends it (a decimal string) in display form. Whole
 * numbers within the safe integer range are grouped; any other value is only
 * re-digited. Money values in IRR minor units are displayed in Toman.
 */
export function displayFigure(
  value: string,
  locale: Locale,
  localizeDigits: (value: string | number) => string,
  unit?: string,
): string {
  if (value === "") return "—";
  if (unit?.toUpperCase() === "IRR" && WHOLE_NUMBER.test(value)) {
    const toman = minorUnitsToToman(value);
    const num = Number(toman);
    return Number.isSafeInteger(num)
      ? formatNumber(num, locale)
      : localizeDigits(toman);
  }
  const number = Number(value);
  if (WHOLE_NUMBER.test(value) && Number.isSafeInteger(number)) {
    return formatNumber(number, locale);
  }
  return localizeDigits(value);
}

/** Expected, actual and difference as three readouts; stacked below `sm`. */
export function DiscrepancyComparison({
  record,
}: {
  record: DiscrepancyRecord;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const unitLower = record.unit.toLowerCase();
  const displayUnit =
    unitLower === "irr" || unitLower === "toman" ? t("toman") : record.unit;
  const figures = [
    { id: "expected", label: t("discrepancyExpected"), value: record.expected },
    { id: "actual", label: t("discrepancyActual"), value: record.actual },
    {
      id: "difference",
      label: t("discrepancyDifference"),
      value: record.difference,
    },
  ];

  return (
    <div
      className="grid grid-cols-1 gap-2 sm:grid-cols-3"
      data-testid="discrepancy-comparison"
    >
      {figures.map((figure) => (
        <Stat
          key={figure.id}
          label={figure.label}
          value={
            <span className="inline-flex items-baseline gap-1 tabular-nums">
              <span data-figure={figure.id}>
                {displayFigure(
                  figure.value,
                  locale,
                  localizeDigits,
                  record.unit,
                )}
              </span>
              {figure.value !== "" && displayUnit ? (
                <span className="text-xs font-normal text-muted-foreground">
                  {displayUnit}
                </span>
              ) : null}
            </span>
          }
        />
      ))}
    </div>
  );
}
