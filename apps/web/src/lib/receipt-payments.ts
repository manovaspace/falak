import type { Locale } from "./i18n";

/**
 * Paid share of the receipt amount as a whole percent (0–100).
 * Overpayment shows as fully paid; a zero amount has no progress.
 */
export function progressPercent(paid: number, total: number): number {
  if (total <= 0) return 0;
  return Math.min(100, Math.max(0, Math.round((paid / total) * 100)));
}

const dateFormatOptions = {
  year: "numeric",
  month: "short",
  day: "numeric",
} as const;

function displayLocale(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}

/** Display form of an instant (purchase or paid-at) in the active locale calendar.
 * Tehran keeps the day stable for the business timezone instead of the
 * runner's local clock. */
export function formatReceiptDate(value: string, locale: Locale): string {
  try {
    return new Intl.DateTimeFormat(displayLocale(locale), {
      ...dateFormatOptions,
      timeZone: "Asia/Tehran",
    }).format(new Date(value));
  } catch {
    return value;
  }
}

/**
 * Display form of a calendar due date (`YYYY-MM-DD`). Parsed at UTC midnight so
 * the day never shifts with the viewer's timezone.
 */
export function formatReceiptDueDate(
  dueOn: string | undefined,
  locale: Locale,
): string {
  if (!dueOn) return "";
  try {
    return new Intl.DateTimeFormat(displayLocale(locale), {
      ...dateFormatOptions,
      timeZone: "UTC",
    }).format(new Date(`${dueOn}T00:00:00.000Z`));
  } catch {
    return dueOn;
  }
}

/** i18n key for each payment method label. */
export const paymentMethodLabelKeys = {
  cash: "paymentMethodCash",
  card: "paymentMethodCard",
  transfer: "paymentMethodTransfer",
  cheque: "paymentMethodCheque",
  other: "paymentMethodOther",
} as const;
