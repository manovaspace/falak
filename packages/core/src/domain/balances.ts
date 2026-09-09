import type { OpsState } from "./types";

/** Balance key: `${itemId}:${locationId}` */
export type BalanceKey = string;

export function balanceKey(itemId: string, locationId: string): BalanceKey {
  return `${itemId}:${locationId}`;
}

export function parseBalanceKey(key: BalanceKey): {
  itemId: string;
  locationId: string;
} {
  const idx = key.indexOf(":");
  if (idx < 0) {
    return { itemId: key, locationId: "" };
  }
  return { itemId: key.slice(0, idx), locationId: key.slice(idx + 1) };
}

/** Derive qty per item × location from movements only. */
export function computeBalances(state: OpsState): Map<BalanceKey, number> {
  const balances = new Map<BalanceKey, number>();

  const add = (itemId: string, locationId: string, delta: number) => {
    const key = balanceKey(itemId, locationId);
    balances.set(key, (balances.get(key) ?? 0) + delta);
  };

  for (const m of state.movements) {
    switch (m.type) {
      case "intake":
      case "receive":
        if (m.toLocationId) add(m.itemId, m.toLocationId, m.qty);
        break;
      case "transfer":
        if (m.fromLocationId) add(m.itemId, m.fromLocationId, -m.qty);
        if (m.toLocationId) add(m.itemId, m.toLocationId, m.qty);
        break;
      case "waste":
      case "usage":
      case "issue":
        if (m.fromLocationId) add(m.itemId, m.fromLocationId, -m.qty);
        break;
      case "adjust":
        if (m.toLocationId) add(m.itemId, m.toLocationId, m.qty);
        else if (m.fromLocationId) add(m.itemId, m.fromLocationId, m.qty);
        break;
      default:
        break;
    }
  }

  return balances;
}

export function getBalance(
  balances: Map<BalanceKey, number>,
  itemId: string,
  locationId: string,
): number {
  return balances.get(balanceKey(itemId, locationId)) ?? 0;
}
