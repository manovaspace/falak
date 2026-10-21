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
