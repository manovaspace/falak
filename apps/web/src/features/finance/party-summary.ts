import type { PartySummary } from "../../lib/data/expense-mappers";

/**
 * What the summary cards show for one party. Money stays in whole Toman; the
 * flags decide whether the unpaid note and the "view expenses" action appear.
 */
export type PartySummaryView = {
  expenseCount: number;
  total: number;
  remaining: number;
  unpaidCount: number;
  /** The party has at least one expense, so its expense list is worth opening. */
  hasExpenses: boolean;
  /** Some expenses are still open; the unpaid card names how many. */
  showUnpaidNote: boolean;
};

export function partySummaryView(summary: PartySummary): PartySummaryView {
  const expenseCount = nonNegative(summary.expenseCount);
  const unpaidCount = nonNegative(summary.unpaidCount);
  return {
    expenseCount,
    total: nonNegative(summary.total),
    remaining: nonNegative(summary.remaining),
    unpaidCount,
    hasExpenses: expenseCount > 0,
    showUnpaidNote: unpaidCount > 0,
  };
}

function nonNegative(value: number): number {
  return Number.isFinite(value) && value > 0 ? value : 0;
}
