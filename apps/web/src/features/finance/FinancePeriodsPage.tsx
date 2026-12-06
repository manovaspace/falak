"use client";

import { Alert, AlertDescription, Button, Field, Input } from "@manovaspace/ui";
import { useState } from "react";
import { PageTitle } from "../../components/ui";
import { usePermissions } from "../../lib/auth";
import {
  type FiscalPeriodRef,
  useCloseFiscalPeriod,
  useReopenFiscalPeriod,
} from "../../lib/data/finance-periods";
import { useI18n } from "../../lib/i18n";
import { apiErrorMessageKey } from "../../shared/errors";

const JALALI_YEAR = { min: 1300, max: 1700 };
const JALALI_MONTH = { min: 1, max: 12 };

/** Persian and Arabic-Indic digits to ASCII, so the API receives Latin digits. */
function toLatinDigits(text: string): string {
  return text
    .replace(/[\u06F0-\u06F9]/g, (d) => String(d.charCodeAt(0) - 0x06f0))
    .replace(/[\u0660-\u0669]/g, (d) => String(d.charCodeAt(0) - 0x0660));
}

function parseJalaliPart(
  raw: string,
  range: { min: number; max: number },
): number | null {
  const text = toLatinDigits(raw.trim());
  if (!/^\d{1,4}$/.test(text)) return null;
  const value = Number(text);
  return value >= range.min && value <= range.max ? value : null;
}

type Outcome = FiscalPeriodRef & {
  kind: "closed" | "reopened";
  openDiscrepancies: number;
};

/** Close and reopen Jalali fiscal months (ADR-088). There is no list endpoint, so the page takes a year and month. */
export default function FinancePeriodsPage() {
  const { t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canClose = permissions.has("finance.periods.close");
  const canReopen = permissions.has("finance.periods.reopen");
  const [yearText, setYearText] = useState("");
  const [monthText, setMonthText] = useState("");
  const [outcome, setOutcome] = useState<Outcome | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const closeMutation = useCloseFiscalPeriod();
  const reopenMutation = useReopenFiscalPeriod();
  const busy = closeMutation.isPending || reopenMutation.isPending;

  const year = parseJalaliPart(yearText, JALALI_YEAR);
  const month = parseJalaliPart(monthText, JALALI_MONTH);
  const period: FiscalPeriodRef | null =
    year !== null && month !== null ? { year, month } : null;

  async function run(kind: "closed" | "reopened") {
    if (!period || busy) return;
    setOutcome(null);
    setFailure(null);
    try {
      if (kind === "closed") {
        const result = await closeMutation.mutateAsync(period);
        const open =
          result.warnings.find((w) => w.code === "open_discrepancies")?.count ??
          0;
        setOutcome({ kind, ...period, openDiscrepancies: open });
      } else {
        await reopenMutation.mutateAsync(period);
        setOutcome({ kind, ...period, openDiscrepancies: 0 });
      }
    } catch (error) {
      setFailure(t(apiErrorMessageKey(error)));
    }
  }

  const periodLabel = outcome
    ? localizeDigits(
        `${outcome.year}/${String(outcome.month).padStart(2, "0")}`,
      )
    : "";

  return (
    <div className="mx-auto w-full max-w-7xl space-y-6">
      <PageTitle title={t("financePeriods")} />
      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label={t("periodJalaliYear")}
          htmlFor="finance-period-year"
          required
        >
          <Input
            id="finance-period-year"
            type="text"
            inputMode="numeric"
            size="touch"
            autoComplete="off"
            value={yearText}
            onChange={(event) => setYearText(event.target.value)}
          />
        </Field>
        <Field
          label={t("periodJalaliMonth")}
          htmlFor="finance-period-month"
          required
        >
          <Input
            id="finance-period-month"
            type="text"
            inputMode="numeric"
            size="touch"
            autoComplete="off"
            value={monthText}
            onChange={(event) => setMonthText(event.target.value)}
          />
        </Field>
      </div>
      <div className="flex flex-wrap gap-2">
        {canReopen ? (
          <Button
            type="button"
            variant="outline"
            size="touch"
            disabled={!period || busy}
            onClick={() => void run("reopened")}
          >
            {t("reopenPeriodAction")}
          </Button>
        ) : null}
        {canClose ? (
          <Button
            type="button"
            size="touch"
            disabled={!period || busy}
            onClick={() => void run("closed")}
          >
            {t("closePeriodAction")}
          </Button>
        ) : null}
      </div>
      {outcome ? (
        <Alert role="status">
          <AlertDescription>
            {`${outcome.kind === "closed" ? t("periodClosedNotice") : t("periodReopenedNotice")}: ${periodLabel}`}
            {outcome.kind === "closed" && outcome.openDiscrepancies > 0
              ? ` ${t("periodOpenDiscrepancies").replace("{n}", localizeDigits(String(outcome.openDiscrepancies)))}`
              : null}
          </AlertDescription>
        </Alert>
      ) : null}
      {failure ? (
        <Alert variant="destructive" role="alert">
          <AlertDescription>{failure}</AlertDescription>
        </Alert>
      ) : null}
    </div>
  );
}
