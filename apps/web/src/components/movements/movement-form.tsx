"use client";

import {
  applyMovement,
  currentActor,
  MovementError,
  type MovementType,
  WASTE_REASON_CODES,
  type WasteReasonCode,
} from "@fryto/ops-core";
import {
  Button,
  Input,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  toast,
} from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName, type MessageKey } from "@/i18n";

const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

const MOVEMENT_KEYS: Record<MovementType, MessageKey> = {
  receive: "movement.receive",
  intake: "movement.intake",
  transfer: "movement.transfer",
  waste: "movement.waste",
  adjust: "movement.adjust",
  issue: "movement.issue",
  usage: "movement.usage",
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
      const message =
        err instanceof MovementError ? err.message : t("move.saveFailed");
      setError(message);
      toast({ title: message, variant: "destructive" });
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
      <div className="space-y-1">
        <Label htmlFor="movement-item">{t("move.item")}</Label>
        <Select value={itemId} onValueChange={setItemId}>
          <SelectTrigger
            id="movement-item"
            className="w-full"
            style={fieldStyle}
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {items.map((i) => (
              <SelectItem key={i.id} value={i.id}>
                {displayItemName(i, locale)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="space-y-1">
        <Label htmlFor="movement-quantity">
          {type === "adjust" ? t("move.quantitySigned") : t("move.quantity")}
        </Label>
        <Input
          id="movement-quantity"
          style={fieldStyle}
          type="number"
          step="any"
          value={qty}
          onChange={(e) => setQty(e.target.value)}
          required
        />
      </div>

      {type === "transfer" || type === "waste" || type === "issue" ? (
        <div className="space-y-1">
          <Label htmlFor="movement-from">{t("move.fromLocation")}</Label>
          <Select value={fromLocationId} onValueChange={setFromLocationId}>
            <SelectTrigger
              id="movement-from"
              className="w-full"
              style={fieldStyle}
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {locations.map((l) => (
                <SelectItem key={l.id} value={l.id}>
                  {l.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      ) : null}

      {type === "receive" || type === "transfer" || type === "adjust" ? (
        <div className="space-y-1">
          <Label htmlFor="movement-to">
            {type === "adjust" ? t("move.location") : t("move.toLocation")}
          </Label>
          <Select value={toLocationId} onValueChange={setToLocationId}>
            <SelectTrigger
              id="movement-to"
              className="w-full"
              style={fieldStyle}
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {locations.map((l) => (
                <SelectItem key={l.id} value={l.id}>
                  {l.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      ) : null}

      {type === "receive" ? (
        <>
          <div className="space-y-1">
            <Label htmlFor="movement-unit-price">{t("move.unitPrice")}</Label>
            <Input
              id="movement-unit-price"
              style={fieldStyle}
              type="number"
              min={0}
              step="any"
              value={unitPrice}
              onChange={(e) => setUnitPrice(e.target.value)}
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="movement-line-total">{t("move.lineTotal")}</Label>
            <Input
              id="movement-line-total"
              style={fieldStyle}
              type="number"
              min={0}
              step="any"
              value={lineTotal}
              onChange={(e) => setLineTotal(e.target.value)}
            />
          </div>
        </>
      ) : null}

      {type === "waste" ? (
        <div className="space-y-1">
          <Label htmlFor="movement-reason">{t("move.reason")}</Label>
          <Select
            value={reasonCode}
            onValueChange={(value) => setReasonCode(value as WasteReasonCode)}
          >
            <SelectTrigger
              id="movement-reason"
              className="w-full"
              style={fieldStyle}
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {WASTE_REASON_CODES.map((code) => (
                <SelectItem key={code} value={code}>
                  {t(WASTE_KEYS[code])}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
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
