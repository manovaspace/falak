import type { Locale, MessageKey } from "../../../../lib/i18n";
import type { ReportUnit, TotalsGroupBy } from "./report-query";

export function unitLabelKey(unit: ReportUnit): MessageKey {
  switch (unit) {
    case "USD":
      return "reportsUnitUsd";
    case "GOLD_18K_GRAM":
      return "reportsUnitGold";
    default:
      return "reportsUnitToman";
  }
}

export function groupByLabelKey(groupBy: TotalsGroupBy): MessageKey {
  switch (groupBy) {
    case "category":
      return "reportsGroupByCategory";
    case "recorder":
      return "reportsGroupByRecorder";
    case "nature":
      return "reportsGroupByNature";
    default:
      return "reportsGroupBySite";
  }
}

/**
 * Formats a server-computed amount string with locale grouping and digits.
 * Never performs client-side money arithmetic.
 */
export function formatReportAmount(
  raw: string,
  locale: Locale,
  localizeDigits: (s: string) => string,
  unitLabel?: string,
): string {
  const trimmed = raw.trim();
  const negative = trimmed.startsWith("-");
  const unsigned = negative ? trimmed.slice(1) : trimmed;
  const [intPart = "0", fracPart] = unsigned.split(".");
  const groupedInt = intPart.replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  const joined = fracPart ? `${groupedInt}.${fracPart}` : groupedInt;
  const signed = negative ? `-${joined}` : joined;
  const localized = locale === "fa" ? localizeDigits(signed) : signed;
  return unitLabel ? `${localized} ${unitLabel}` : localized;
}

export function formatReportDate(
  iso: string | undefined,
  locale: Locale,
  localizeDigits: (s: string) => string,
): string {
  if (!iso) return "";
  const isDateTime = iso.includes("T");
  const instant = new Date(isDateTime ? iso : `${iso}T00:00:00.000Z`);
  if (Number.isNaN(instant.getTime())) return iso;
  const formatted = new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    {
      year: "numeric",
      month: "short",
      day: "numeric",
      timeZone: isDateTime ? "Asia/Tehran" : "UTC",
    },
  ).format(instant);
  return locale === "fa" ? localizeDigits(formatted) : formatted;
}
