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
