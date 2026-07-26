"use client";

import { MOVEMENT_TYPES, type MovementType } from "@fryto/ops-core";
import { useMemo, useState } from "react";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export default function AuditPage() {
  const { state, ready } = useOps();
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [type, setType] = useState<"" | MovementType>("");
  const [itemId, setItemId] = useState("");
  const [actor, setActor] = useState("");

  const items = useMemo(
    () => [...state.items].sort((a, b) => a.name.localeCompare(b.name)),
    [state.items],
  );
  const itemName = useMemo(
    () => new Map(state.items.map((i) => [i.id, i.name])),
    [state.items],
  );
  const locName = useMemo(
    () => new Map(state.locations.map((l) => [l.id, l.name])),
    [state.locations],
  );

  const filtered = useMemo(() => {
    return [...state.movements]
      .filter((m) => {
        if (type && m.type !== type) return false;
        if (itemId && m.itemId !== itemId) return false;
        if (actor) {
          const q = actor.toLowerCase();
          if (
            !m.actorLabel.toLowerCase().includes(q) &&
            !m.actorRole.toLowerCase().includes(q)
          ) {
            return false;
          }
        }
        if (dateFrom) {
          if (m.createdAt.slice(0, 10) < dateFrom) return false;
        }
        if (dateTo) {
          if (m.createdAt.slice(0, 10) > dateTo) return false;
        }
        return true;
      })
      .sort((a, b) => b.createdAt.localeCompare(a.createdAt));
  }, [state.movements, type, itemId, actor, dateFrom, dateTo]);

  return (
    <AppShell title="Audit">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      ) : (
        <>
          <div className="grid gap-3 sm:grid-cols-2">
            <label
              className="block text-sm font-medium"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              From date
              <input
                className={fieldClass}
                style={fieldStyle}
                type="date"
                value={dateFrom}
                onChange={(e) => setDateFrom(e.target.value)}
              />
            </label>
            <label
              className="block text-sm font-medium"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              To date
              <input
                className={fieldClass}
                style={fieldStyle}
                type="date"
                value={dateTo}
                onChange={(e) => setDateTo(e.target.value)}
              />
            </label>
            <label
              className="block text-sm font-medium"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              Type
              <select
                className={fieldClass}
                style={fieldStyle}
                value={type}
                onChange={(e) => setType(e.target.value as "" | MovementType)}
              >
                <option value="">All</option>
                {MOVEMENT_TYPES.map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </select>
            </label>
            <label
              className="block text-sm font-medium"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              Item
              <select
                className={fieldClass}
                style={fieldStyle}
                value={itemId}
                onChange={(e) => setItemId(e.target.value)}
              >
                <option value="">All</option>
                {items.map((i) => (
                  <option key={i.id} value={i.id}>
                    {i.name}
                  </option>
                ))}
              </select>
            </label>
            <label
              className="block text-sm font-medium sm:col-span-2"
              style={{ color: "var(--fryto-charcoal)" }}
            >
              Actor (role / label)
              <input
                className={fieldClass}
                style={fieldStyle}
                value={actor}
                onChange={(e) => setActor(e.target.value)}
                placeholder="manager, staff…"
              />
            </label>
          </div>

          {filtered.length === 0 ? (
            <p style={{ color: "var(--fryto-steel)" }}>No movements match.</p>
          ) : (
            <ul
              className="divide-y"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              {filtered.map((m) => (
                <li
                  key={m.id}
                  className="space-y-1 py-3"
                  style={{ borderColor: "var(--fryto-steel)" }}
                >
                  <p
                    className="font-medium"
                    style={{ color: "var(--fryto-charcoal)" }}
                  >
                    {m.type} · {itemName.get(m.itemId) ?? m.itemId} · qty{" "}
                    {m.qty}
                  </p>
                  <p
                    className="text-sm"
                    style={{ color: "var(--fryto-steel)" }}
                  >
                    {m.fromLocationId
                      ? `from ${locName.get(m.fromLocationId) ?? m.fromLocationId}`
                      : null}
                    {m.fromLocationId && m.toLocationId ? " → " : null}
                    {m.toLocationId
                      ? `to ${locName.get(m.toLocationId) ?? m.toLocationId}`
                      : null}
                    {m.reasonCode ? ` · ${m.reasonCode}` : ""}
                  </p>
                  <p
                    className="text-xs"
                    style={{ color: "var(--fryto-steel)" }}
                  >
                    {new Date(m.createdAt).toLocaleString()} · {m.actorLabel} (
                    {m.actorRole})
                  </p>
                </li>
              ))}
            </ul>
          )}
        </>
      )}
    </AppShell>
  );
}
