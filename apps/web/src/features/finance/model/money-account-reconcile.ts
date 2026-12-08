import type {
  ReconcileMoneyAccountInput,
  Reconciliation,
} from "@falak/core/api/generated";

/** Day thresholds of the "not reconciled for N days" filter (owner answer 26). */
export const STALE_DAYS_PRESETS = [3, 7, 14, 30] as const;
export type StaleDays = (typeof STALE_DAYS_PRESETS)[number];

/** Parses `?staleDays=`. Only the preset thresholds count; anything else means no filter. */
export function staleDaysFromParam(
  value: string | null,
): StaleDays | undefined {
  if (value === null || !/^\d+$/.test(value)) return undefined;
  const days = Number(value);
  return STALE_DAYS_PRESETS.find((preset) => preset === days);
}

/** Sort of the accounts list: by name (default) or oldest reconciliation first. */
export type AccountSort = "name" | "oldest_reconciled";

/** Parses `?sort=`; unknown values fall back to the default name sort. */
export function accountSortFromParam(value: string | null): AccountSort {
  return value === "oldest_reconciled" ? "oldest_reconciled" : "name";
}

/** The `sort` query value the API takes; the default name sort sends nothing. */
export function accountSortToApi(
  sort: AccountSort,
): "oldest_reconciled" | undefined {
  return sort === "oldest_reconciled" ? "oldest_reconciled" : undefined;
}

/** IRR amounts are shown in toman, so one toman is ten minor units (rials). */
function isTomanCurrency(currency: string): boolean {
  return (currency.trim().toUpperCase() || "IRR") === "IRR";
}

/**
 * Counted balance in minor units from the amount field's ASCII digits.
 * An empty field is `null`, never 0: a zero-balance account must not look
 * reconciled before anything is typed.
 */
export function countedMinorFromDigits(
  digits: string,
  currency: string,
): number | null {
  const trimmed = digits.trim();
  if (trimmed === "") return null;
  const amount = Number(trimmed);
  const minor = isTomanCurrency(currency) ? amount * 10 : amount;
  return Number.isSafeInteger(minor) ? minor : null;
}

/** Counted minus system balance, in minor units. */
export type ReconcileDifference = {
  minor: number;
  tone: "clean" | "surplus" | "shortage";
};

/** Difference of a counted balance against the system balance; `null` until a counted balance exists. */
export function reconcileDifference(
  countedMinor: number | null,
  systemMinor: number,
): ReconcileDifference | null {
  if (countedMinor === null) return null;
  const minor = countedMinor - systemMinor;
  let tone: ReconcileDifference["tone"] = "clean";
  if (minor > 0) tone = "surplus";
  if (minor < 0) tone = "shortage";
  return { minor, tone };
}

/** The reason is shown and required only when the difference is not zero (owner answers 27 and 28). */
export function reasonRequired(
  difference: ReconcileDifference | null,
): boolean {
  return difference !== null && difference.minor !== 0;
}

/** Submit is allowed once a counted balance exists and, when a difference exists, a reason is written. */
export function canSubmitReconcile(
  countedMinor: number | null,
  difference: ReconcileDifference | null,
  reason: string,
): boolean {
  if (countedMinor === null) return false;
  return !reasonRequired(difference) || reason.trim() !== "";
}

/** Request body. `reason` is sent only when the difference is not zero, so text typed earlier and then hidden never goes out. */
export function reconcileRequestBody(
  countedMinor: number,
  difference: ReconcileDifference | null,
  reason: string,
): ReconcileMoneyAccountInput {
  return {
    counted_balance_minor: countedMinor,
    reason: reasonRequired(difference) ? reason.trim() : null,
  };
}

/** One insert-only reconciliation row, in the UI shape. */
export type AccountReconciliation = {
  id: string;
  reconciledAt: string;
  reconciledByName: string;
  countedMinor: number;
  systemMinor: number;
  differenceMinor: number;
  reason?: string;
  discrepancyId?: string;
  /** True when the discrepancy was closed by the system once missing entries were recorded. */
  autoClosed: boolean;
};

/** Maps an API reconciliation row to the UI shape. */
export function reconciliationFromApi(
  row: Reconciliation,
): AccountReconciliation {
  return {
    id: row.id,
    reconciledAt: row.reconciled_at,
    reconciledByName: row.reconciled_by_name,
    countedMinor: row.counted_balance_minor,
    systemMinor: row.system_balance_minor,
    differenceMinor: row.difference_minor,
    reason: row.reason ?? undefined,
    discrepancyId: row.discrepancy_id ?? undefined,
    autoClosed: row.discrepancy_resolution_kind === "auto_closed",
  };
}
