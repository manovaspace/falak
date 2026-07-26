"use client";

import { Button } from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";

import { useOps } from "@/components/ops/ops-provider";
import {
  type MovementType,
  WASTE_REASON_CODES,
  WASTE_REASON_LABELS,
  type WasteReasonCode,
} from "@/domain/enums";
import { applyMovement, MovementError } from "@/domain/movements";
import { currentActor } from "@/domain/session";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export function MovementForm({
  type,
  onSuccess,
}: {
  type: MovementType;
  onSuccess?: () => void;
}) {
  const { state, setState } = useOps();
  const items = useMemo(
    () =>
      state.items
        .filter((i) => i.active)
        .sort((a, b) => a.name.localeCompare(b.name)),
    [state.items],
  );
  const locations = useMemo(
    () =>
      state.locations
        .filter((l) => l.active)
        .sort((a, b) => a.name.localeCompare(b.name)),
    [state.locations],
  );

  const [itemId, setItemId] = useState("");
  const [qty, setQty] = useState("");
  const [fromLocationId, setFromLocationId] = useState("");
  const [toLocationId, setToLocationId] = useState("");
  const [unitPrice, setUnitPrice] = useState("");
  const [lineTotal, setLineTotal] = useState("");
  const [reasonCode, setReasonCode] = useState<WasteReasonCode>("spoiled");
  const [error, setError] = useState<string | null>(null);
  const [ok, setOk] = useState<string | null>(null);

  useEffect(() => {
    if (!itemId && items[0]) setItemId(items[0].id);
  }, [items, itemId]);

  useEffect(() => {
    if (!fromLocationId && locations[0]) setFromLocationId(locations[0].id);
    if (!toLocationId && locations.length > 0) {
      setToLocationId(locations[1]?.id ?? locations[0]?.id ?? "");
    }
  }, [locations, fromLocationId, toLocationId]);

  function submit() {
    setError(null);
    setOk(null);
    const n = Number(qty);
    const actor = currentActor();
    try {
      const next = applyMovement(state, {
        type,
        itemId,
        qty: n,
        fromLocationId:
          type === "transfer" || type === "waste" || type === "issue"
            ? fromLocationId
            : undefined,
        toLocationId:
          type === "receive" || type === "transfer" || type === "adjust"
            ? toLocationId
            : undefined,
        unitPrice:
          type === "receive" && unitPrice.trim()
            ? Number(unitPrice)
            : undefined,
        lineTotal:
          type === "receive" && lineTotal.trim()
            ? Number(lineTotal)
            : undefined,
        reasonCode: type === "waste" ? reasonCode : undefined,
        actorRole: actor.role,
        actorLabel: actor.label,
      });
      setState(next);
      setQty("");
      setOk("Saved.");
      onSuccess?.();
    } catch (err) {
      setError(err instanceof MovementError ? err.message : "Save failed");
    }
  }

  return (
    <form
      className="space-y-4"
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
    >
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
          required
        >
          {items.map((i) => (
            <option key={i.id} value={i.id}>
              {i.name}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Quantity{type === "adjust" ? " (signed)" : ""}
        <input
          className={fieldClass}
          style={fieldStyle}
          type="number"
          step="any"
          value={qty}
          onChange={(e) => setQty(e.target.value)}
          required
        />
      </label>

      {type === "transfer" || type === "waste" || type === "issue" ? (
        <label
          className="block text-sm font-medium"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          From location
          <select
            className={fieldClass}
            style={fieldStyle}
            value={fromLocationId}
            onChange={(e) => setFromLocationId(e.target.value)}
            required
          >
            {locations.map((l) => (
              <option key={l.id} value={l.id}>
                {l.name}
              </option>
            ))}
          </select>
        </label>
      ) : null}

      {type === "receive" || type === "transfer" || type === "adjust" ? (
        <label
          className="block text-sm font-medium"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          {type === "adjust" ? "Location" : "To location"}
          <select
            className={fieldClass}
            style={fieldStyle}
            value={toLocationId}
            onChange={(e) => setToLocationId(e.target.value)}
            required
          >
            {locations.map((l) => (
              <option key={l.id} value={l.id}>
                {l.name}
              </option>
            ))}
          </select>
        </label>
      ) : null}

      {type === "receive" ? (
        <>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            Unit price (optional)
            <input
              className={fieldClass}
              style={fieldStyle}
              type="number"
              min={0}
              step="any"
              value={unitPrice}
              onChange={(e) => setUnitPrice(e.target.value)}
            />
          </label>
          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            Line total (optional)
            <input
              className={fieldClass}
              style={fieldStyle}
              type="number"
              min={0}
              step="any"
              value={lineTotal}
              onChange={(e) => setLineTotal(e.target.value)}
            />
          </label>
        </>
      ) : null}

      {type === "waste" ? (
        <label
          className="block text-sm font-medium"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          Reason
          <select
            className={fieldClass}
            style={fieldStyle}
            value={reasonCode}
            onChange={(e) => setReasonCode(e.target.value as WasteReasonCode)}
            required
          >
            {WASTE_REASON_CODES.map((code) => (
              <option key={code} value={code}>
                {WASTE_REASON_LABELS[code]}
              </option>
            ))}
          </select>
        </label>
      ) : null}

      {error ? (
        <p
          className="text-sm"
          style={{ color: "var(--fryto-anabi)" }}
          role="alert"
        >
          {error}
        </p>
      ) : null}
      {ok ? (
        <p className="text-sm" style={{ color: "var(--fryto-charcoal)" }}>
          {ok}
        </p>
      ) : null}

      <Button type="submit">Save {type}</Button>
    </form>
  );
}
