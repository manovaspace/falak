import type { Locale } from "../lib/i18n";

/** The business time zone; every displayed date is cut in this zone. */
export const BUSINESS_TIME_ZONE = "Asia/Tehran";

// Persian dates use the Persian calendar (digits follow the locale default,
// which is Persian digits for fa-IR); English keeps the Gregorian en-US style.
const localeTag: Record<Locale, string> = {
  fa: "fa-IR-u-ca-persian",
  en: "en-US",
};

const dateFields = { month: "short", day: "numeric" } as const;
const timeFields = { hour: "2-digit", minute: "2-digit" } as const;

export type FormatDateTimeOptions = {
  /** Include the day (default true). */
  date?: boolean;
  /** Include the time of day (default true). */
  time?: boolean;
  /**
   * Use the locale's short date and short time styles (for example
   * 11/15/26, 3:45 PM in English) instead of the day, month and time fields.
   * Ignores `date` and `time`.
   */
  short?: boolean;
};

/**
 * Formats an instant for display in the business time zone, in the calendar
 * of the locale. Asking for neither date nor time gives both.
 */
export function formatDateTime(
  value: string | Date,
  locale: Locale,
  options: FormatDateTimeOptions = {},
): string {
  const instant = value instanceof Date ? value : new Date(value);
  if (Number.isNaN(instant.getTime())) {
    return typeof value === "string" ? value : "";
  }

  if (options.short) {
    return new Intl.DateTimeFormat(localeTag[locale], {
      timeZone: BUSINESS_TIME_ZONE,
      dateStyle: "short",
      timeStyle: "short",
    }).format(instant);
  }

  const wantsDate = options.date ?? true;
  const wantsTime = options.time ?? true;
  const showDate = wantsDate || !wantsTime;
  const showTime = wantsTime || !wantsDate;

  return new Intl.DateTimeFormat(localeTag[locale], {
    timeZone: BUSINESS_TIME_ZONE,
    ...(showDate ? dateFields : {}),
    ...(showTime ? timeFields : {}),
  }).format(instant);
}
