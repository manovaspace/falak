import type { Locale } from "./i18n";
import type { ActionType, InventoryTransaction } from "./store";

export type PeriodMode = "day" | "week" | "month";

// `start` is included and `end` is excluded, so adjacent periods never overlap.
export type Period = { start: Date; end: Date };

// `anchor` is any timestamp inside the selected period. Storing a timestamp
// lets the same selection be re-derived when the mode changes.
export type PeriodSelection = { mode: PeriodMode; anchor: number };

export const chartedActions = [
  "receive",
  "transfer",
  "waste",
  "consume",
] as const satisfies readonly ActionType[];

export type ChartedAction = (typeof chartedActions)[number];
export type ActionCounts = Record<ChartedAction, number>;

// Persian weeks start on Saturday; the English view keeps the usual Monday start.
const weekStartDay: Record<Locale, number> = { fa: 6, en: 1 };

// Persian month boundaries come from the Persian calendar. ASCII digits keep
// `formatToParts` values parseable.
const calendarFormatters: Record<Locale, Intl.DateTimeFormat> = {
  fa: new Intl.DateTimeFormat("fa-IR-u-ca-persian-nu-latn", {
    year: "numeric",
    month: "numeric",
    day: "numeric",
  }),
  en: new Intl.DateTimeFormat("en-US", {
    year: "numeric",
    month: "numeric",
    day: "numeric",
  }),
};

function displayLocale(locale: Locale) {
  return locale === "fa" ? "fa-IR-u-ca-persian" : "en-US";
}

function startOfDay(date: Date) {
  const day = new Date(date);
  day.setHours(0, 0, 0, 0);
  return day;
}

function addDays(date: Date, days: number) {
  const next = new Date(date);
  next.setDate(next.getDate() + days);
  return next;
}

function monthKey(date: Date, locale: Locale) {
  return calendarFormatters[locale]
    .formatToParts(date)
    .filter((part) => part.type === "year" || part.type === "month")
    .map((part) => part.value)
    .join("-");
}

function dayOfMonth(date: Date, locale: Locale) {
  const part = calendarFormatters[locale]
    .formatToParts(date)
    .find((entry) => entry.type === "day");
  return Number(part?.value ?? 1);
}

export function periodOf(date: Date, mode: PeriodMode, locale: Locale): Period {
  const day = startOfDay(date);

  if (mode === "day") return { start: day, end: addDays(day, 1) };

  if (mode === "week") {
    const offset = (day.getDay() - weekStartDay[locale] + 7) % 7;
    const start = addDays(day, -offset);
    return { start, end: addDays(start, 7) };
  }

  const start = addDays(day, 1 - dayOfMonth(day, locale));
  const key = monthKey(start, locale);
  // Every calendar month has at least 28 days, so day index 27 is still inside it.
  let end = addDays(start, 27);
  while (monthKey(end, locale) === key) end = addDays(end, 1);
  return { start, end };
}

export function previousPeriod(
  period: Period,
  mode: PeriodMode,
  locale: Locale,
) {
  return periodOf(new Date(period.start.getTime() - 1), mode, locale);
}

export function nextPeriod(period: Period, mode: PeriodMode, locale: Locale) {
  return periodOf(period.end, mode, locale);
}

// Returns `count` consecutive periods ending with `selected`, oldest first.
export function recentPeriods(
  selected: Period,
  mode: PeriodMode,
  locale: Locale,
  count: number,
): Period[] {
  const periods = [selected];
  while (periods.length < count) {
    const first = periods[0] ?? selected;
    periods.unshift(previousPeriod(first, mode, locale));
  }
  return periods;
}

// Splits a period into chart columns: 3-hour slices for a day, one column per day otherwise.
export function subPeriods(period: Period, mode: PeriodMode): Period[] {
  if (mode === "day") {
    return Array.from({ length: 8 }, (_, index) => {
      const start = new Date(period.start);
      start.setHours(index * 3, 0, 0, 0);
      const end = new Date(period.start);
      end.setHours((index + 1) * 3, 0, 0, 0);
      return { start, end };
    });
  }

  const days: Period[] = [];
  for (
    let start = period.start;
    start.getTime() < period.end.getTime();
    start = addDays(start, 1)
  ) {
    days.push({ start, end: addDays(start, 1) });
  }
  return days;
}

export function transactionsIn(
  transactions: InventoryTransaction[],
  period: Period,
) {
  const from = period.start.getTime();
  const to = period.end.getTime();
  return transactions.filter((transaction) => {
    const time = new Date(transaction.createdAt).getTime();
    return time >= from && time < to;
  });
}

function emptyCounts(): ActionCounts {
  return { receive: 0, transfer: 0, waste: 0, consume: 0 };
}

// `adjust` is a stock correction rather than a movement, so it is left out of the chart.
export function countActions(
  transactions: InventoryTransaction[],
): ActionCounts {
  const counts = emptyCounts();
  for (const transaction of transactions) {
    if (transaction.type !== "adjust") counts[transaction.type] += 1;
  }
  return counts;
}

export function totalOf(counts: ActionCounts) {
  return chartedActions.reduce((sum, action) => sum + counts[action], 0);
}

export function sumCounts(list: ActionCounts[]): ActionCounts {
  const total = emptyCounts();
  for (const counts of list) {
    for (const action of chartedActions) total[action] += counts[action];
  }
  return total;
}

export function formatPeriodTitle(
  period: Period,
  mode: PeriodMode,
  locale: Locale,
) {
  const format = (options: Intl.DateTimeFormatOptions, date: Date) =>
    new Intl.DateTimeFormat(displayLocale(locale), options).format(date);

  if (mode === "day") {
    return format(
      { weekday: "long", day: "numeric", month: "long", year: "numeric" },
      period.start,
    );
  }

  if (mode === "week") {
    const shortDay = { day: "numeric", month: "short" } as const;
    return `${format(shortDay, period.start)} – ${format(shortDay, addDays(period.end, -1))}`;
  }

  return format({ month: "long", year: "numeric" }, period.start);
}

// Two-line label for a period in the picker strip.
export function formatStripLabel(
  period: Period,
  mode: PeriodMode,
  locale: Locale,
) {
  const format = (options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat(displayLocale(locale), options).format(
      period.start,
    );

  if (mode === "day") {
    return {
      top: format({ weekday: "short" }),
      main: format({ day: "numeric" }),
    };
  }
  if (mode === "week") {
    return {
      top: format({ month: "short" }),
      main: format({ day: "numeric" }),
    };
  }
  // Full Persian month names do not fit seven narrow columns, so the number is used instead.
  const monthOptions: Intl.DateTimeFormatOptions =
    locale === "fa" ? { month: "2-digit" } : { month: "short" };
  return { top: format({ year: "numeric" }), main: format(monthOptions) };
}

export function formatSubPeriodLabel(
  period: Period,
  mode: PeriodMode,
  locale: Locale,
) {
  const format = (options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat(displayLocale(locale), options).format(
      period.start,
    );

  if (mode === "day") return format({ hour: "2-digit", hourCycle: "h23" });
  if (mode === "week") return format({ weekday: "short" });
  return format({ day: "numeric" });
}
