"use client";

import { useMemo } from "react";

import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { computeBalances, parseBalanceKey } from "@/domain/balances";

export default function BalancesPage() {
  const { state, ready } = useOps();

  const rows = useMemo(() => {
    const bal = computeBalances(state);
    const itemName = new Map(state.items.map((i) => [i.id, i.name]));
    const locName = new Map(state.locations.map((l) => [l.id, l.name]));
    return [...bal.entries()]
      .filter(([, qty]) => qty !== 0)
      .map(([key, qty]) => {
        const { itemId, locationId } = parseBalanceKey(key);
        return {
          key,
          item: itemName.get(itemId) ?? itemId,
          location: locName.get(locationId) ?? locationId,
          qty,
        };
      })
      .sort((a, b) =>
        a.item === b.item
          ? a.location.localeCompare(b.location)
          : a.item.localeCompare(b.item),
      );
  }, [state]);

  return (
    <AppShell title="Balances">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      ) : rows.length === 0 ? (
        <p style={{ color: "var(--fryto-steel)" }}>
          No balances yet. Receive stock to start.
        </p>
      ) : (
        <ul className="divide-y" style={{ borderColor: "var(--fryto-steel)" }}>
          {rows.map((row) => (
            <li
              key={row.key}
              className="flex items-baseline justify-between gap-3 py-3"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              <div>
                <p
                  className="font-medium"
                  style={{ color: "var(--fryto-charcoal)" }}
                >
                  {row.item}
                </p>
                <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
                  {row.location}
                </p>
              </div>
              <p
                className="text-lg font-semibold tabular-nums"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {row.qty}
              </p>
            </li>
          ))}
        </ul>
      )}
    </AppShell>
  );
}
