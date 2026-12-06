import { toLatinNumerals, toPersianNumerals } from "../shared/numerals";
import type { Locale } from "./i18n";

const GROUPING_MARK: Record<Locale, string> = { fa: "٬", en: "," };
const DIGIT = /[0-9۰-۹٠-٩]/;

/** Whole-Toman digits only: Persian, Arabic and grouping marks are dropped or normalized. */
export function priceDigits(value: string): string {
  return toLatinNumerals(value).replace(/\D/g, "");
}

/** Inserts a separator between every three digits, counted from the right. */
export function groupPriceDigits(digits: string, separator: string): string {
  return digits.replace(/\B(?=(\d{3})+(?!\d))/g, separator);
}

/** Display form of a whole-Toman amount: grouped by three, Persian digits in `fa`. */
export function formatPrice(value: string, locale: Locale): string {
  const grouped = groupPriceDigits(priceDigits(value), GROUPING_MARK[locale]);
  return locale === "fa" ? toPersianNumerals(grouped) : grouped;
}

/** Number of digits before `index` in a display string. Separators do not count. */
export function priceDigitsBefore(display: string, index: number): number {
  return priceDigits(display.slice(0, Math.max(0, index))).length;
}

/** Display index just after the `count`-th digit; 0 maps to the start. */
export function priceIndexAfterDigits(display: string, count: number): number {
  if (count <= 0) {
    return 0;
  }
  let seen = 0;
  for (let i = 0; i < display.length; i++) {
    if (DIGIT.test(display.charAt(i))) {
      seen += 1;
      if (seen === count) {
        return i + 1;
      }
    }
  }
  return display.length;
}

/** True for a character that is part of the grouping, not a digit. */
export function isPriceGroupingMark(char: string): boolean {
  return char !== "" && !DIGIT.test(char);
}
