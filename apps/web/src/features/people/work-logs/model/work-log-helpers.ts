import { apiErrorCode } from "@falak/core";
import type { WorkLog } from "@falak/core/api/generated";
import type { MessageKey } from "../../../../lib/i18n";

const WORK_LOG_MONTH_KEYS: readonly MessageKey[] = [
  "workLogMonth1",
  "workLogMonth2",
  "workLogMonth3",
  "workLogMonth4",
  "workLogMonth5",
  "workLogMonth6",
  "workLogMonth7",
  "workLogMonth8",
  "workLogMonth9",
  "workLogMonth10",
  "workLogMonth11",
  "workLogMonth12",
];

export type WorkLogPeriodOption = {
  value: string;
  monthKey: MessageKey;
  year: number;
};

/** Generate `count` Jalali YYYY-MM options going backwards from `currentPeriod`. */
export function workLogPeriodOptions(
  currentPeriod: string,
  count = 24,
): WorkLogPeriodOption[] {
  const match = /^(\d{4})-(\d{2})$/.exec(currentPeriod);
  let year = match ? Number(match[1]) : 1405;
  let month = match ? Number(match[2]) : 1;
  if (month < 1 || month > 12) month = 1;

  const options: WorkLogPeriodOption[] = [];
  for (let i = 0; i < count; i += 1) {
    const value = `${String(year).padStart(4, "0")}-${String(month).padStart(2, "0")}`;
    const monthKey = WORK_LOG_MONTH_KEYS[month - 1] ?? "workLogMonth1";
    options.push({ value, monthKey, year });
    month -= 1;
    if (month === 0) {
      month = 12;
      year -= 1;
    }
  }
  return options;
}

/** Parse whole-Toman input to Rial minor units (`Toman * 10`). Refuses decimals or <= 0. */
export function parseWholeTomanToMinorUnits(raw: string): string | null {
  const normalized = raw
    .trim()
    .replaceAll(",", "")
    .replaceAll("\u066c", "")
    .replace(/[\u06f0-\u06f9]/g, (d) => String(d.charCodeAt(0) - 0x06f0));
  if (!/^\d+$/.test(normalized)) return null;
  const toman = BigInt(normalized);
  if (toman <= 0n) return null;
  return (toman * 10n).toString();
}

/** Convert hours and minutes strings into integer minutes (1..1440), or null if invalid. */
export function computeMinutes(
  hoursStr: string,
  minutesStr: string,
): number | null {
  const h = hoursStr.trim() === "" ? 0 : Number(hoursStr);
  const m = minutesStr.trim() === "" ? 0 : Number(minutesStr);
  if (!Number.isInteger(h) || !Number.isInteger(m) || h < 0 || m < 0) {
    return null;
  }
  const total = h * 60 + m;
  if (total < 1 || total > 1440) return null;
  return total;
}

/** Validate daily shift count (integer 1..10). */
export function isValidShifts(shifts: number): boolean {
  return Number.isInteger(shifts) && shifts >= 1 && shifts <= 10;
}

export function workLogEngagementType(log: WorkLog): "hourly" | "daily" {
  return log.minutes !== null && log.minutes !== undefined ? "hourly" : "daily";
}

/** Format a work log's minutes or shift count without any money or rate. */
export function formatWorkLogQuantity(
  log: WorkLog,
  t: (key: MessageKey) => string,
  localizeDigits: (s: string) => string,
): string {
  if (log.minutes !== null && log.minutes !== undefined) {
    const h = Math.floor(log.minutes / 60);
    const m = log.minutes % 60;
    if (h > 0 && m > 0) {
      return localizeDigits(
        t("workLogHoursMinutes")
          .replace("{hours}", String(h))
          .replace("{minutes}", String(m)),
      );
    }
    if (h > 0) {
      return localizeDigits(
        t("workLogHoursOnly").replace("{hours}", String(h)),
      );
    }
    return localizeDigits(
      t("workLogMinutesOnly").replace("{minutes}", String(m)),
    );
  }
  return localizeDigits(
    t("workLogShifts").replace("{count}", String(log.shifts ?? 0)),
  );
}

export function groupWorkLogsByDate(
  logs: WorkLog[],
): Array<{ date: string; items: WorkLog[] }> {
  const groups = new Map<string, WorkLog[]>();
  for (const log of logs) {
    const existing = groups.get(log.log_date);
    if (existing) {
      existing.push(log);
    } else {
      groups.set(log.log_date, [log]);
    }
  }
  return Array.from(groups.entries()).map(([date, items]) => ({ date, items }));
}

/** Map work-log & engagement-rate API error codes to localized copy keys. */
export function workLogErrorKey(error: unknown): MessageKey | null {
  const code = apiErrorCode(error);
  switch (code) {
    case "work_log_day_taken":
      return "workLogRefusedDayTaken";
    case "work_log_no_rate":
      return "workLogRefusedNoRate";
    case "work_log_outside_engagement":
      return "workLogRefusedOutsideEngagement";
    case "work_log_wrong_engagement_type":
      return "workLogRefusedWrongEngagementType";
    case "engagement_rate_date_taken":
      return "workLogRefusedRateDate";
    case "fractional_toman":
      return "workLogRefusedFractionalRate";
    case "invalid_date":
      return "workLogRefusedInvalidDate";
    default:
      return null;
  }
}
