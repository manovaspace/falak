import type { ActionType } from "../store";

export type MovementKind = Exclude<ActionType, "adjust">;

export type MovementRules = {
  /** Stock leaves a chosen source location. */
  needsSource: boolean;
  /** Each row names a destination location different from the source. */
  needsDestination: boolean;
  /** Each row carries a waste reason. */
  needsReason: boolean;
  /** One item may fan out into several rows, one per destination. */
  splitsItem: boolean;
};

/**
 * What each movement needs from the operator. The API takes one row per
 * selected item for transfer, waste and consume; receive may split an item.
 */
export const movementRules: Record<MovementKind, MovementRules> = {
  receive: {
    needsSource: false,
    needsDestination: true,
    needsReason: false,
    splitsItem: true,
  },
  transfer: {
    needsSource: true,
    needsDestination: true,
    needsReason: false,
    splitsItem: false,
  },
  waste: {
    needsSource: true,
    needsDestination: false,
    needsReason: true,
    splitsItem: false,
  },
  consume: {
    needsSource: true,
    needsDestination: false,
    needsReason: false,
    splitsItem: false,
  },
};

export type DraftRow = {
  quantity: string;
  destination: string;
  reason: string;
  description: string;
};

export type ItemDetailsContext = {
  /** Source location id; empty for receive. */
  source: string;
  /** Balance of this item at the source; unused when the movement has no source. */
  available: number;
  /** True when the reason requires a free-text description. */
  reasonNeedsText: (reasonId: string) => boolean;
};

export function requestedQuantity(rows: DraftRow[]): number {
  return rows.reduce((sum, row) => sum + (Number(row.quantity) || 0), 0);
}

export function exceedsBalance(
  kind: MovementKind,
  rows: DraftRow[],
  available: number,
): boolean {
  return movementRules[kind].needsSource && requestedQuantity(rows) > available;
}

/** Whether one selected item's rows can be submitted for this movement. */
export function itemDetailsValid(
  kind: MovementKind,
  rows: DraftRow[],
  context: ItemDetailsContext,
): boolean {
  const rules = movementRules[kind];
  if (rules.needsDestination) {
    const destinations = rows.map((row) => row.destination);
    if (new Set(destinations).size !== destinations.length) return false;
  }
  if (exceedsBalance(kind, rows, context.available)) return false;
  return rows.every((row) => {
    if (!(Number(row.quantity) > 0)) return false;
    if (
      rules.needsDestination &&
      (!row.destination || row.destination === context.source)
    )
      return false;
    if (rules.needsReason) {
      if (!row.reason) return false;
      if (context.reasonNeedsText(row.reason) && !row.description.trim())
        return false;
    }
    return true;
  });
}
