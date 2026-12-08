/** Today's business date in Asia/Tehran (YYYY-MM-DD). The summary's site date wins; this is the fallback. */
export function tehranDate(now: Date = new Date()): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Tehran",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(now);
}
