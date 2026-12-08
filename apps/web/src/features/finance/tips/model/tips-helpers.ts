import { apiErrorCode, OpsApiError } from "@falak/core";
import type { MessageKey } from "../../../../lib/i18n";
import { apiErrorMessageKey } from "../../../../shared/errors";

const TIPS_MONTH_KEYS: readonly MessageKey[] = [
  "tipsMonth1",
  "tipsMonth2",
  "tipsMonth3",
  "tipsMonth4",
  "tipsMonth5",
  "tipsMonth6",
  "tipsMonth7",
  "tipsMonth8",
  "tipsMonth9",
  "tipsMonth10",
  "tipsMonth11",
  "tipsMonth12",
];

export type TipsPeriodOption = {
  value: string;
  monthKey: MessageKey;
  year: number;
};

/** Generate `count` Jalali YYYY-MM options going backwards from `currentPeriod`. */
export function tipsPeriodOptions(
  currentPeriod: string,
  count = 24,
): TipsPeriodOption[] {
  const match = /^(\d{4})-(\d{2})$/.exec(currentPeriod);
  let year = match ? Number(match[1]) : 1405;
  let month = match ? Number(match[2]) : 1;
  if (month < 1 || month > 12) month = 1;

  const options: TipsPeriodOption[] = [];
  for (let i = 0; i < count; i += 1) {
    const value = `${String(year).padStart(4, "0")}-${String(month).padStart(2, "0")}`;
    const monthKey = TIPS_MONTH_KEYS[month - 1] ?? "tipsMonth1";
    options.push({ value, monthKey, year });
    month -= 1;
    if (month === 0) {
      month = 12;
      year -= 1;
    }
  }
  return options;
}

/** Map tip payout API refusals to localized copy keys. */
export function tipsErrorMessageKey(error: unknown): MessageKey {
  const code = apiErrorCode(error);
  if (code === "fractional_toman") return "tipsRefusedFractional";
  if (code === "sales_tip_box_not_found") return "tipsRefusedNoTipBox";
  if (error instanceof OpsApiError && code === "invalid_request") {
    const msg = error.message.toLowerCase();
    if (msg.includes("no hours")) return "tipsRefusedNoHours";
    if (msg.includes("no shared")) return "tipsRefusedNoShared";
    if (msg.includes("no tip balance")) return "tipsRefusedNoBalance";
  }
  return apiErrorMessageKey(error);
}
