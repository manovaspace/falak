import { toLatinNumerals } from "../shared/numerals";

/**
 * Normalizes an Iranian mobile number to E.164 (`+989121234567`), the
 * identifier Orbit Auth expects. Accepts Persian digits, spaces and the
 * `09…`, `9…`, `989…`, `+989…` and `00989…` spellings.
 * Returns null when the input is not a valid Iranian mobile number.
 */
export function toE164IranMobile(raw: string): string | null {
  const digits = toLatinNumerals(raw).replace(/[\s\-()]/g, "");
  const national = digits
    .replace(/^\+?98/, "")
    .replace(/^0098/, "")
    .replace(/^0/, "");
  return /^9\d{9}$/.test(national) ? `+98${national}` : null;
}
