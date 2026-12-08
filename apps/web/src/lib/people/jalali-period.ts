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

function jalaliToGregorian(
  jy: number,
  jm: number,
  jd: number,
): { year: number; month: number; day: number } {
  const jy2 = jy + 1595;
  let days =
    -355668 +
    365 * jy2 +
    Math.floor(jy2 / 33) * 8 +
    Math.floor(((jy2 % 33) + 3) / 4) +
    jd +
    (jm < 7 ? (jm - 1) * 31 : (jm - 7) * 30 + 186);
  let gy = 400 * Math.floor(days / 146097);
  days %= 146097;
  if (days > 36524) {
    gy += 100 * Math.floor(--days / 36524);
    days %= 36524;
    if (days >= 365) days++;
  }
  gy += 4 * Math.floor(days / 1461);
  days %= 1461;
  if (days > 365) {
    gy += Math.floor((days - 1) / 365);
    days = (days - 1) % 365;
  }
  const gdm = [
    0,
    31,
    (gy % 4 === 0 && gy % 100 !== 0) || gy % 400 === 0 ? 29 : 28,
    31,
    30,
    31,
    30,
    31,
    31,
    30,
    31,
    30,
    31,
  ];
  let gm = 0;
  for (let i = 1; i <= 12; i++) {
    const dim = gdm[i]!;
    if (days < dim) {
      gm = i;
      break;
    }
    days -= dim;
  }
  return { year: gy, month: gm, day: days + 1 };
}

function formatIsoDate(d: {
  year: number;
  month: number;
  day: number;
}): string {
  return `${String(d.year).padStart(4, "0")}-${String(d.month).padStart(2, "0")}-${String(d.day).padStart(2, "0")}`;
}

/**
 * Returns the Gregorian `YYYY-MM-DD` `[from, to]` bounds of the current Jalali month
 * in `Asia/Tehran`.
 */
export function currentJalaliMonthRange(now: Date = new Date()): {
  from: string;
  to: string;
} {
  const tehran = new Date(now.getTime() + TEHRAN_OFFSET_MS);
  const { year, month } = gregorianToJalali(
    tehran.getUTCFullYear(),
    tehran.getUTCMonth() + 1,
    tehran.getUTCDate(),
  );
  const start = jalaliToGregorian(year, month, 1);
  const nextMonth =
    month === 12 ? { year: year + 1, month: 1 } : { year, month: month + 1 };
  const nextStart = jalaliToGregorian(nextMonth.year, nextMonth.month, 1);
  const endDate = new Date(
    Date.UTC(nextStart.year, nextStart.month - 1, nextStart.day) - 86_400_000,
  );
  return {
    from: formatIsoDate(start),
    to: formatIsoDate({
      year: endDate.getUTCFullYear(),
      month: endDate.getUTCMonth() + 1,
      day: endDate.getUTCDate(),
    }),
  };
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
