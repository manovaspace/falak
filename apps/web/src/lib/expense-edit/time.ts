const BUSINESS_TIME_ZONE = "Asia/Tehran";
const CALENDAR_DAY = /^\d{4}-\d{2}-\d{2}$/;

function tehranDateParts(date: Date) {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: BUSINESS_TIME_ZONE,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(date);
  const pick = (type: "year" | "month" | "day" | "hour" | "minute"): number =>
    Number(parts.find((part) => part.type === type)?.value ?? 0);
  return {
    year: pick("year"),
    month: pick("month"),
    day: pick("day"),
    hour: pick("hour") % 24,
    minute: pick("minute"),
  };
}

function pad2(value: number): string {
  return String(value).padStart(2, "0");
}

/** Calendar day (YYYY-MM-DD) of an instant in the business time zone. */
export function tehranCalendarDay(value: string | Date = new Date()): string {
  const date = value instanceof Date ? value : new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const parts = tehranDateParts(date);
  return `${parts.year}-${pad2(parts.month)}-${pad2(parts.day)}`;
}

/** Shifts a YYYY-MM-DD calendar day by `deltaDays` days. */
export function shiftCalendarDay(day: string, deltaDays: number): string {
  const [year = 1970, month = 1, dayNum = 1] = day.split("-").map(Number);
  const shifted = new Date(Date.UTC(year, month - 1, dayNum + deltaDays));
  return `${shifted.getUTCFullYear()}-${pad2(shifted.getUTCMonth() + 1)}-${pad2(shifted.getUTCDate())}`;
}

/** Converts wall-clock fields in Asia/Tehran to a UTC ISO-8601 instant. */
export function tehranWallTimeToInstant(
  year: number,
  month: number,
  day: number,
  hour: number,
  minute: number,
): string {
  const target = Date.UTC(year, month - 1, day, hour, minute);
  let instant = target;
  for (let attempt = 0; attempt < 3; attempt += 1) {
    const parts = tehranDateParts(new Date(instant));
    const projected = Date.UTC(
      parts.year,
      parts.month - 1,
      parts.day,
      parts.hour,
      parts.minute,
    );
    const adjustment = target - projected;
    instant += adjustment;
    if (adjustment === 0) break;
  }
  return new Date(instant).toISOString();
}

/**
 * Moves an instant to `targetDay` (YYYY-MM-DD) in Asia/Tehran while keeping
 * its Asia/Tehran hour and minute. Falls back to current time if invalid.
 */
export function shiftInstantToTehranDay(
  instant: string,
  targetDay: string,
): string {
  const parsed = new Date(instant);
  const source = Number.isNaN(parsed.getTime()) ? new Date() : parsed;
  const { hour, minute } = tehranDateParts(source);
  const [year = 1970, month = 1, day = 1] = targetDay.split("-").map(Number);
  return tehranWallTimeToInstant(year, month, day, hour, minute);
}

/**
 * Normalizes a stored purchase timestamp to an ISO-8601 UTC instant.
 * Legacy date-only values ("YYYY-MM-DD") map to noon in Asia/Tehran so the
 * calendar day stays stable. Invalid or empty values return "".
 */
export function normalizePurchaseInstant(
  value: string | null | undefined,
): string {
  const trimmed = value?.trim() ?? "";
  if (!trimmed) return "";
  if (CALENDAR_DAY.test(trimmed)) {
    const [year = 1970, month = 1, day = 1] = trimmed.split("-").map(Number);
    return tehranWallTimeToInstant(year, month, day, 12, 0);
  }
  const ms = Date.parse(trimmed);
  return Number.isNaN(ms) ? "" : new Date(ms).toISOString();
}
