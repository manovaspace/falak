/**
 * Pure rules of the day close, in minor units. They mirror the Go functions in
 * apps/api/internal/modules/sales/day_close.go so the screen and the server
 * cannot drift apart; day_close.go is the authority when they disagree.
 */

export type Difference = "zero" | "surplus" | "shortage";

/** expected = opening + cash sales + cash in - cash out (ExpectedCash). */
export function expectedCash(
  opening: number,
  cashSales: number,
  cashIn: number,
  cashOut: number,
): number {
  return opening + cashSales + cashIn - cashOut;
}

/** counted - expected; positive is a surplus (OverOrShort). */
export function overOrShort(counted: number, expected: number): number {
  return counted - expected;
}

export function differenceKind(amount: number): Difference {
  if (amount === 0) return "zero";
  return amount > 0 ? "surplus" : "shortage";
}

export type MethodAmount = { paymentMethod: string; amountMinor: number };

/** Sum of the cash sales lines (CashSalesMinor). */
export function cashSalesMinor(lines: readonly MethodAmount[]): number {
  return sumWhere(lines, "cash");
}

/** Sum of the cash tips (CashTipsMinor). */
export function cashTipsMinor(tips: readonly MethodAmount[]): number {
  return sumWhere(tips, "cash");
}

function sumWhere(rows: readonly MethodAmount[], method: string): number {
  let total = 0;
  for (const row of rows) {
    if (row.paymentMethod.trim() === method) total += row.amountMinor;
  }
  return total;
}

export type TipSplit = "shared" | "person";

export type TipRow = {
  paymentMethod: string;
  splitMode: TipSplit;
  personPartyId: string | null;
  amountMinor: number;
};

/**
 * Why a tip row cannot be sent, or null. Shared rows carry no person; person
 * rows need one. The same method and person (or shared pool) may appear once.
 */
export function tipRowsProblem(tips: readonly TipRow[]): string | null {
  const seen = new Set<string>();
  for (const tip of tips) {
    if (tip.amountMinor < 0) return "amount";
    if (tip.splitMode === "shared" && tip.personPartyId) return "shared-person";
    if (tip.splitMode === "person" && !tip.personPartyId)
      return "person-missing";
    const key = `${tip.paymentMethod}|${tip.splitMode === "person" ? tip.personPartyId : "shared"}`;
    if (seen.has(key)) return "duplicate";
    seen.add(key);
  }
  return null;
}

/** Tips grouped by the person they belong to; the shared pool is its own total. */
export function tipsSplit(tips: readonly TipRow[]): {
  shared: number;
  persons: Map<string, number>;
  total: number;
} {
  const persons = new Map<string, number>();
  let shared = 0;
  let total = 0;
  for (const tip of tips) {
    total += tip.amountMinor;
    if (tip.splitMode === "shared" || !tip.personPartyId) {
      shared += tip.amountMinor;
    } else {
      persons.set(
        tip.personPartyId,
        (persons.get(tip.personPartyId) ?? 0) + tip.amountMinor,
      );
    }
  }
  return { shared, persons, total };
}

export type CountedDifferences = {
  /** counted - expected for the cash box; null until the cash is counted. */
  cash: number | null;
  /** tip box counted - expected; null until the tip box is counted. */
  tipBox: number | null;
};

export type FinalizeWarning = {
  /** True when a note must be written before the day can close. */
  required: boolean;
  cashDifference: number;
  tipBoxDifference: number;
};

/**
 * The finalize rules (decision 2026-12-02 items 3 and 7): a non-zero cash or
 * tip-box difference opens the warning, and the warning needs a note. A count
 * that is not entered yet is not a difference.
 */
export function finalizeWarning(
  differences: CountedDifferences,
): FinalizeWarning {
  const cashDifference = differences.cash ?? 0;
  const tipBoxDifference = differences.tipBox ?? 0;
  return {
    required: cashDifference !== 0 || tipBoxDifference !== 0,
    cashDifference,
    tipBoxDifference,
  };
}

/** Whether the typed note satisfies the warning (a blank note never does). */
export function finalizeNoteSatisfied(
  warning: FinalizeWarning,
  note: string,
): boolean {
  return !warning.required || note.trim() !== "";
}

export type MappingCandidate = {
  channelId: string | null;
  paymentMethod: string;
  moneyAccountId: string;
  moneyAccountName: string | null;
};

export type LineMapping =
  | { mapped: true; moneyAccountId: string; moneyAccountName: string | null }
  | { mapped: false };

/**
 * The money account a sales line posts to. A mapping for the line's channel
 * beats the method default (channel null), as in AggregateDayCloseByAccount.
 */
export function resolveLineMapping(
  line: { channelId: string | null; paymentMethod: string },
  mappings: readonly MappingCandidate[],
): LineMapping {
  const method = line.paymentMethod.trim();
  const byChannel =
    line.channelId === null
      ? undefined
      : mappings.find(
          (m) =>
            m.paymentMethod.trim() === method && m.channelId === line.channelId,
        );
  const match =
    byChannel ??
    mappings.find(
      (m) => m.paymentMethod.trim() === method && m.channelId === null,
    );
  if (!match) return { mapped: false };
  return {
    mapped: true,
    moneyAccountId: match.moneyAccountId,
    moneyAccountName: match.moneyAccountName,
  };
}
