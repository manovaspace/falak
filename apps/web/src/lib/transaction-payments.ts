import type { Locale } from "./i18n";

/**
 * Paid share of the transaction amount as a whole percent (0–100).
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

const dateWithoutYearOptions = {
  month: "short",
  day: "numeric",
} as const;

export type FormatTransactionDateOptions = {
  /** Omit the year when the date falls in the current year in Asia/Tehran. Defaults to `true`. */
  omitCurrentYear?: boolean;
  /** Reference instant used for the current-year comparison. Defaults to `new Date()`. */
  now?: Date;
};

function displayLocale(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}

function tehranYearPart(date: Date, localeTag: string): string | undefined {
  return new Intl.DateTimeFormat(localeTag, {
    year: "numeric",
    timeZone: "Asia/Tehran",
  })
    .formatToParts(date)
    .find((part) => part.type === "year")?.value;
}

/** Display form of an instant (purchase or paid-at) in the active locale calendar.
 * Tehran keeps the day stable for the business timezone instead of the
 * runner's local clock. Current-year dates omit the year by default. */
export function formatTransactionDate(
  value: string,
  locale: Locale,
  options?: FormatTransactionDateOptions,
): string {
  try {
    const date = new Date(value);
    const localeTag = displayLocale(locale);
    const omitCurrentYear = options?.omitCurrentYear ?? true;
    const isSameYear =
      omitCurrentYear &&
      tehranYearPart(date, localeTag) ===
        tehranYearPart(options?.now ?? new Date(), localeTag);
    return new Intl.DateTimeFormat(localeTag, {
      ...(isSameYear ? dateWithoutYearOptions : dateFormatOptions),
      timeZone: "Asia/Tehran",
    }).format(date);
  } catch {
    return "—";
  }
}

/**
 * Display form of a calendar due date (`YYYY-MM-DD`). Parsed at UTC midnight so
 * the day never shifts with the viewer's timezone.
 */
export function formatTransactionDueDate(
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

/** i18n key for each payment method label (both legacy and closed M1 methods). */
export const paymentMethodLabelKeys = {
  cash: "paymentMethodCash",
  card: "paymentMethodCard",
  transfer: "paymentMethodTransfer",
  card_on_pos: "paymentMethodCardOnPos",
  card_to_card: "paymentMethodCardToCard",
  bank_transfer: "paymentMethodBankTransfer",
  online_gateway: "paymentMethodOnlineGateway",
  marketplace: "paymentMethodMarketplace",
  wallet: "paymentMethodWallet",
  cheque: "paymentMethodCheque",
  other: "paymentMethodOther",
} as const;
