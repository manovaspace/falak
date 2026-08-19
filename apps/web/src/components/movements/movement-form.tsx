"use client";

import {
  applyMovement,
  currentActor,
  MovementError,
  type MovementType,
  WASTE_REASON_CODES,
  type WasteReasonCode,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName, type MessageKey } from "@/i18n";
import { toast } from "@/lib/toast";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

const MOVEMENT_KEYS: Record<MovementType, MessageKey> = {
  receive: "movement.receive",
  transfer: "movement.transfer",
  waste: "movement.waste",
  adjust: "movement.adjust",
  issue: "movement.issue",
};

const WASTE_KEYS: Record<WasteReasonCode, MessageKey> = {
  spoiled: "wasteReason.spoiled",
  damaged: "wasteReason.damaged",
  prep_error: "wasteReason.prep_error",
  other: "wasteReason.other",
};

export function MovementForm({
  type,
  onSuccess,
}: {
  type: MovementType;
  onSuccess?: () => void;
}) {
  const { state, setState } = useOps();
  const t = useT();
  const { locale } = useLocale();
  const items = useMemo(
    () =>
      state.items
        .filter((i) => i.active)
        .sort((a, b) =>
          displayItemName(a, locale).localeCompare(
            displayItemName(b, locale),
            locale,
          ),
        ),
    [state.items, locale],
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
      toast({ title: t("move.saved"), variant: "success" });
      onSuccess?.();
    } catch (err) {
      setError(
        err instanceof MovementError ? err.message : t("move.saveFailed"),
      );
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
        {t("move.item")}
        <select
          className={fieldClass}
          style={fieldStyle}
          value={itemId}
          onChange={(e) => setItemId(e.target.value)}
          required
        >
          {items.map((i) => (
            <option key={i.id} value={i.id}>
              {displayItemName(i, locale)}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        {type === "adjust" ? t("move.quantitySigned") : t("move.quantity")}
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
          {t("move.fromLocation")}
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
          {type === "adjust" ? t("move.location") : t("move.toLocation")}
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
            {t("move.unitPrice")}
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
            {t("move.lineTotal")}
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
          {t("move.reason")}
          <select
            className={fieldClass}
            style={fieldStyle}
            value={reasonCode}
            onChange={(e) => setReasonCode(e.target.value as WasteReasonCode)}
            required
          >
            {WASTE_REASON_CODES.map((code) => (
              <option key={code} value={code}>
                {t(WASTE_KEYS[code])}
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

      <Button type="submit">
        {t("move.saveType", { type: t(MOVEMENT_KEYS[type]) })}
      </Button>
    </form>
  );
}
