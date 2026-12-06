import { persianizeDigits } from "@manovaspace/ui";
import type { Locale } from "../lib/i18n";
import { formatIranPhoneSpacing } from "./numerals";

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
  // The spaced form holds only ASCII digits and spaces, so the kit's
  // persianizeDigits gives the same output as the local numeral mapping.
  const spaced = formatIranPhoneSpacing(value);
  return locale === "fa" ? persianizeDigits(spaced) : spaced;
}
