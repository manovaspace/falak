const persianDigits = "۰۱۲۳۴۵۶۷۸۹";
const arabicIndicDigits = "٠١٢٣٤٥٦٧٨٩";

// Values are stored with ASCII digits so Persian, Arabic and English keyboards
// all produce the same data.
export function toLatinNumerals(value: string) {
  return value
    .replace(/[۰-۹]/g, (digit) => String(persianDigits.indexOf(digit)))
    .replace(/[٠-٩]/g, (digit) => String(arabicIndicDigits.indexOf(digit)))
    .replace(/٫/g, ".");
}

// Presentation only: converts ASCII digits to Persian digits.
export function toPersianNumerals(value: string) {
  return value
    .replace(/[0-9]/g, (digit) => persianDigits[Number(digit)] ?? digit)
    .replace(/\./g, "٫");
}

// Decimal quantities: ASCII digits and a single dot, nothing else.
export function sanitizeDecimal(value: string) {
  return toLatinNumerals(value).replace(/[^0-9.]/g, "");
}

/**
 * Formats Iranian mobile digits (up to 11 digits) into spaced 4-3-4 pattern:
 * e.g. "09120000001" -> "0912 000 0001"
 */
export function formatIranPhoneSpacing(raw: string): string {
  const digits = toLatinNumerals(raw).replace(/\D/g, "").slice(0, 11);
  if (digits.length <= 4) return digits;
  if (digits.length <= 7) return `${digits.slice(0, 4)} ${digits.slice(4)}`;
  return `${digits.slice(0, 4)} ${digits.slice(4, 7)} ${digits.slice(7)}`;
}

/**
 * Formats Iranian mobile number for display with 4-3-4 spacing and optional Persian localization.
 */
export function formatIranPhoneDisplay(raw: string, isPersian = true): string {
  const formatted = formatIranPhoneSpacing(raw);
  return isPersian ? toPersianNumerals(formatted) : formatted;
}
