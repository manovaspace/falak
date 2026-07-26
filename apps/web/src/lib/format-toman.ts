export type TomanUnit = "toman" | "hezar";

export type TomanDisplay = {
  /** Digits to show (already scaled for hezar). */
  scaled: number;
  unit: TomanUnit;
};

/**
 * Compact to هزار تومان when amount is a non-zero multiple of 1000.
 * Exact toman otherwise (including 0).
 */
export function resolveTomanDisplay(amountToman: number): TomanDisplay {
  if (!Number.isFinite(amountToman)) {
    return { scaled: 0, unit: "toman" };
  }
  const n = Math.trunc(amountToman);
  const abs = Math.abs(n);
  if (abs !== 0 && abs % 1000 === 0) {
    return { scaled: n / 1000, unit: "hezar" };
  }
  return { scaled: n, unit: "toman" };
}

export function formatTomanDigits(amount: number, locale: string): string {
  const numberLocale = locale === "fa" ? "fa-IR" : "en-US";
  const formatted = new Intl.NumberFormat(numberLocale, {
    maximumFractionDigits: 0,
  }).format(amount);
  // Estedad (and many FA fonts) give U+066C ARABIC THOUSANDS SEPARATOR
  // huge side bearings. Digikala-style prices use a plain comma instead.
  return formatted.replaceAll("\u066C", ",");
}

/** Runnable check — fails loud if compaction rules break. */
export function selfcheckFormatToman(): void {
  const assert = (cond: unknown, msg: string) => {
    if (!cond) throw new Error(`format-toman: ${msg}`);
  };

  assert(
    resolveTomanDisplay(280_000).unit === "hezar" &&
      resolveTomanDisplay(280_000).scaled === 280,
    "280000 → 280 hezar",
  );
  assert(
    resolveTomanDisplay(4_500).unit === "toman" &&
      resolveTomanDisplay(4_500).scaled === 4_500,
    "4500 stays toman",
  );
  assert(
    resolveTomanDisplay(0).unit === "toman" &&
      resolveTomanDisplay(0).scaled === 0,
    "0 stays toman",
  );
  assert(
    resolveTomanDisplay(-12_000).unit === "hezar" &&
      resolveTomanDisplay(-12_000).scaled === -12,
    "negative hezar",
  );
  assert(
    formatTomanDigits(280, "fa").includes("۲") ||
      formatTomanDigits(280, "fa") === "۲۸۰",
    "fa digits",
  );
  assert(formatTomanDigits(280, "en") === "280", "en digits");
  assert(
    !formatTomanDigits(3500, "fa").includes("\u066C"),
    "fa uses plain comma not U+066C",
  );
  assert(formatTomanDigits(3500, "fa") === "۳,۵۰۰", "fa 3500");
}
