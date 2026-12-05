// Tehran has no daylight saving time since 2022, so its offset is a fixed +03:30.
const TEHRAN_OFFSET_MS = (3 * 60 + 30) * 60 * 1000;

// Mirrors GregorianToJalali in apps/api/internal/platform/jalali/jalali.go.
function gregorianToJalali(
  gy: number,
  gm: number,
  gd: number,
): { year: number; month: number } {
  const gdm = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334];
  const gy2 = gm > 2 ? gy + 1 : gy;
  let days =
    355666 +
    365 * gy +
    Math.floor((gy2 + 3) / 4) -
    Math.floor((gy2 + 99) / 100) +
    Math.floor((gy2 + 399) / 400) +
    gd +
    gdm[gm - 1]!;
  let jy = -1595 + 33 * Math.floor(days / 12053);
  days %= 12053;
  jy += 4 * Math.floor(days / 1461);
  days %= 1461;
  if (days > 365) {
    jy += Math.floor((days - 1) / 365);
    days = (days - 1) % 365;
  }
  let jm: number;
  if (days < 186) {
    jm = 1 + Math.floor(days / 31);
  } else {
    jm = 7 + Math.floor((days - 186) / 30);
  }
  return { year: jy, month: jm };
}

/**
 * Returns the Jalali `YYYY-MM` payroll period key for the Tehran civil date of `now`.
 */
export function currentJalaliPeriodKey(now: Date = new Date()): string {
  const tehran = new Date(now.getTime() + TEHRAN_OFFSET_MS);
  const { year, month } = gregorianToJalali(
    tehran.getUTCFullYear(),
    tehran.getUTCMonth() + 1,
    tehran.getUTCDate(),
  );
  return `${String(year).padStart(4, "0")}-${String(month).padStart(2, "0")}`;
}
