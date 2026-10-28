import type { DateRange } from "./date-filter";

/** Quick ranges offered in the history filter, besides a custom range. */
export type DatePreset =
  | "today"
  | "yesterday"
  | "last7"
  | "last30"
  | "all"
  | "custom";

export const DATE_PRESETS: readonly Exclude<DatePreset, "custom">[] = [
  "today",
  "yesterday",
  "last7",
  "last30",
  "all",
];

// Calendar days are the restaurant's business days; the API applies the same
// zone to date-only bounds, so "today" must agree with it whatever the device
// clock says.
const BUSINESS_TIME_ZONE = "Asia/Tehran";

/** The current business day as YYYY-MM-DD. */
export function getBusinessToday(now: Date = new Date()): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: BUSINESS_TIME_ZONE,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(now);
}

/** Shifts a YYYY-MM-DD date by whole days without touching time zones. */
export function addDays(date: string, days: number): string {
  const [year = 0, month = 1, day = 1] = date.split("-").map(Number);
  const shifted = new Date(Date.UTC(year, month - 1, day + days));
  return shifted.toISOString().slice(0, 10);
}

/** The explicit range a preset stands for. `custom` keeps the current range. */
export function presetRange(
  preset: Exclude<DatePreset, "custom">,
  today: string,
): DateRange {
  switch (preset) {
    case "today":
      return { from: today, to: today };
    case "yesterday": {
      const yesterday = addDays(today, -1);
      return { from: yesterday, to: yesterday };
    }
    case "last7":
      return { from: addDays(today, -6), to: today };
    case "last30":
      return { from: addDays(today, -29), to: today };
    case "all":
      return { from: "", all: true };
  }
}

/**
 * The range the list actually uses. No explicit range means today, which is
 * the history's default view; `all` removes the bounds entirely.
 */
export function effectiveDateRange(range: DateRange, today: string): DateRange {
  if (range.all) return { from: "", all: true };
  if (!range.from || range.from.trim() === "") {
    return { from: today, to: today };
  }
  return { from: range.from, to: range.to?.trim() ? range.to : range.from };
}

/** Which preset (if any) the effective range matches; otherwise `custom`. */
export function activePreset(range: DateRange, today: string): DatePreset {
  const effective = effectiveDateRange(range, today);
  if (effective.all) return "all";
  for (const preset of DATE_PRESETS) {
    if (preset === "all") continue;
    const candidate = presetRange(preset, today);
    if (candidate.from === effective.from && candidate.to === effective.to) {
      return preset;
    }
  }
  return "custom";
}
