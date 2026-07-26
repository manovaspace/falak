import { computeBalances, parseBalanceKey } from "./balances";
import type { Item, LocationPar, OpsState } from "./types";

export type AlertSeverity = "critical" | "approaching";
export type AlertScope = "house" | "location";

export interface StockAlert {
  id: string;
  scope: AlertScope;
  severity: AlertSeverity;
  itemId: string;
  locationId?: string;
  qty: number;
  minQty?: number;
  warnQty?: number;
}

function severityFor(
  qty: number,
  minQty: number | undefined,
  warnQty: number | undefined,
): AlertSeverity | null {
  if (minQty !== undefined && qty <= minQty) return "critical";
  if (warnQty !== undefined && qty <= warnQty) return "approaching";
  return null;
}

function hasThreshold(minQty?: number, warnQty?: number): boolean {
  return minQty !== undefined || warnQty !== undefined;
}

function houseTotal(balances: Map<string, number>, itemId: string): number {
  let total = 0;
  for (const [key, qty] of balances) {
    const { itemId: id } = parseBalanceKey(key);
    if (id === itemId) total += qty;
  }
  return total;
}

/** Live stock alerts from house item pars + locationPars vs derived balances. */
export function computeStockAlerts(state: OpsState): StockAlert[] {
  const balances = computeBalances(state);
  const alerts: StockAlert[] = [];
  const activeItems = new Map(
    state.items.filter((i) => i.active).map((i) => [i.id, i]),
  );
  const activeLocs = new Set(
    state.locations.filter((l) => l.active).map((l) => l.id),
  );

  for (const item of activeItems.values()) {
    if (!hasThreshold(item.minQty, item.warnQty)) continue;
    const qty = houseTotal(balances, item.id);
    const severity = severityFor(qty, item.minQty, item.warnQty);
    if (!severity) continue;
    alerts.push({
      id: `house:${item.id}`,
      scope: "house",
      severity,
      itemId: item.id,
      qty,
      minQty: item.minQty,
      warnQty: item.warnQty,
    });
  }

  for (const par of state.locationPars) {
    if (!hasThreshold(par.minQty, par.warnQty)) continue;
    if (!activeItems.has(par.itemId) || !activeLocs.has(par.locationId)) {
      continue;
    }
    const qty = balances.get(`${par.itemId}:${par.locationId}`) ?? 0;
    const severity = severityFor(qty, par.minQty, par.warnQty);
    if (!severity) continue;
    alerts.push({
      id: `loc:${par.itemId}:${par.locationId}`,
      scope: "location",
      severity,
      itemId: par.itemId,
      locationId: par.locationId,
      qty,
      minQty: par.minQty,
      warnQty: par.warnQty,
    });
  }

  const rank = (s: AlertSeverity) => (s === "critical" ? 0 : 1);
  alerts.sort((a, b) => {
    const bySev = rank(a.severity) - rank(b.severity);
    if (bySev !== 0) return bySev;
    if (a.scope !== b.scope) return a.scope === "house" ? -1 : 1;
    return a.id.localeCompare(b.id);
  });

  return alerts;
}

export function summarizeAlerts(alerts: StockAlert[]): {
  critical: number;
  approaching: number;
} {
  let critical = 0;
  let approaching = 0;
  for (const a of alerts) {
    if (a.severity === "critical") critical += 1;
    else approaching += 1;
  }
  return { critical, approaching };
}

/** Validate warn ≥ min when both present. Returns error message or null. */
export function validateParThresholds(
  minQty: number | undefined,
  warnQty: number | undefined,
): string | null {
  if (minQty !== undefined && warnQty !== undefined && warnQty < minQty) {
    return "warnQty must be ≥ minQty";
  }
  return null;
}

export function locationParKey(itemId: string, locationId: string): string {
  return `${itemId}:${locationId}`;
}

/** Normalize item house pars (drop invalid / empty). */
export function normalizeItemPars(
  item: Pick<Item, "minQty" | "warnQty">,
): Pick<Item, "minQty" | "warnQty"> {
  const minQty =
    item.minQty !== undefined &&
    Number.isFinite(item.minQty) &&
    item.minQty >= 0
      ? item.minQty
      : undefined;
  const warnQty =
    item.warnQty !== undefined &&
    Number.isFinite(item.warnQty) &&
    item.warnQty >= 0
      ? item.warnQty
      : undefined;
  return { minQty, warnQty };
}

export function normalizeLocationPar(par: LocationPar): LocationPar | null {
  if (!par.itemId || !par.locationId) return null;
  const { minQty, warnQty } = normalizeItemPars(par);
  if (!hasThreshold(minQty, warnQty)) return null;
  if (validateParThresholds(minQty, warnQty)) return null;
  return { itemId: par.itemId, locationId: par.locationId, minQty, warnQty };
}
