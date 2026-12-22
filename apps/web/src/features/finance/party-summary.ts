import type { PartySummary } from "./model/mappers";

/**
 * What the summary cards show for one party. Money stays in whole Toman; the
 * flags decide whether the unpaid note and the "view transactions" action appear.
 */
export type PartySummaryView = {
  transactionCount: number;
  total: number;
  remaining: number;
  unpaidCount: number;
  /** The party has at least one transaction, so its transaction list is worth opening. */
  hasTransactions: boolean;
  /** Some transactions are still open; the unpaid card names how many. */
  showUnpaidNote: boolean;
};

export function partySummaryView(summary: PartySummary): PartySummaryView {
  const transactionCount = nonNegative(summary.transactionCount);
  const unpaidCount = nonNegative(summary.unpaidCount);
  return {
    transactionCount,
    total: nonNegative(summary.total),
    remaining: nonNegative(summary.remaining),
    unpaidCount,
    hasTransactions: transactionCount > 0,
    showUnpaidNote: unpaidCount > 0,
  };
}

function nonNegative(value: number): number {
  return Number.isFinite(value) && value > 0 ? value : 0;
}
