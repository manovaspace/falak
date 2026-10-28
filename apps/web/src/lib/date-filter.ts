export type DateRange = {
  from: string; // "YYYY-MM-DD"
  to?: string; // "YYYY-MM-DD"
  /** Explicit "all time"; an empty `from` otherwise falls back to today. */
  all?: boolean;
};

/**
 * Returns today's date formatted as YYYY-MM-DD.
 */
export function getTodayDateString(now: Date = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

/**
 * Updates the 'from' value according to the user specification:
 * - 'from' is required.
 * - 'to' is optional and if it doesn't have a value it should automatically be set to the 'from' value.
 * - 'to' should also be updated if the user changes 'from' to a date that is after the current 'to'.
 * - Don't touch 'to' if 'from' is changed to something in the past.
 */
export function updateDateRangeFrom(
  current: DateRange,
  newFrom: string,
): DateRange {
  // If 'to' is not set or empty string, automatically set to newFrom.
  if (!current.to || current.to.trim() === "") {
    return { from: newFrom, to: newFrom };
  }

  // If user changed 'from' to a date after current 'to', update 'to' to newFrom.
  if (newFrom > current.to) {
    return { from: newFrom, to: newFrom };
  }

  // Don't touch 'to' if 'from' is changed to something in the past or <= to.
  return { from: newFrom, to: current.to };
}

/**
 * Updates the 'to' value.
 * - 'to' is optional.
 * - If provided and before 'from', clamped to 'from'.
 */
export function updateDateRangeTo(
  current: DateRange,
  newTo?: string,
): DateRange {
  if (!newTo || newTo.trim() === "") {
    return { from: current.from, to: undefined };
  }

  const clampedTo = newTo < current.from ? current.from : newTo;
  return { from: current.from, to: clampedTo };
}

/**
 * Checks if a transaction falls within the [from, to] date range.
 * If 'to' is not specified, it tests for transactions on the 'from' day.
 */
export function isTransactionInDateRange(
  txDate: string | Date,
  range: DateRange,
): boolean {
  if (!range.from) return true;

  const date = typeof txDate === "string" ? new Date(txDate) : txDate;
  if (Number.isNaN(date.getTime())) return false;

  const txDay = date.toISOString().slice(0, 10);
  const fromDay = range.from;
  const toDay = range.to && range.to.trim() !== "" ? range.to : range.from;

  return txDay >= fromDay && txDay <= toDay;
}
