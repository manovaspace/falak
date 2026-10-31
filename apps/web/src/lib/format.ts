import type { Locale } from "./i18n";
import { formatIranPhoneDisplay } from "./numerals";

/**
 * Display form of a number: grouped by three, at most two fraction digits,
 * Persian digits in `fa` and Latin digits in `en`. Values stay numeric in
 * state and API calls; this is presentation only.
 */
export function formatNumber(value: number, locale: Locale): string {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

/**
 * Display form of an Iranian mobile number: 4-3-4 spacing with Persian digits
 * in `fa` and Latin digits in `en`.
 */
export function formatPhone(value: string, locale: Locale): string {
  return formatIranPhoneDisplay(value, locale === "fa");
}
