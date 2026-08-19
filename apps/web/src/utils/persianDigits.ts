export function toPersianDigits(num: number | string): string {
  const persianMap: { [key: string]: string } = {
    "0": "۰",
    "1": "۱",
    "2": "۲",
    "3": "۳",
    "4": "۴",
    "5": "۵",
    "6": "۶",
    "7": "۷",
    "8": "۸",
    "9": "۹",
  };
  return String(num)
    .split("")
    .map((c) => persianMap[c] ?? c)
    .join("");
}

/** Format numeric UI text for the active locale (Persian digits when `fa`). */
export function formatLocaleNumber(
  value: number | string,
  locale: "en" | "fa",
): string {
  if (typeof value === "number") {
    const grouped = value.toLocaleString(locale === "fa" ? "fa-IR" : "en-US", {
      maximumFractionDigits: 10,
    });
    return locale === "fa" ? toPersianDigits(grouped) : grouped;
  }
  return locale === "fa" ? toPersianDigits(value) : value;
}
