"use client";

import {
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
import { type ChangeEvent, useEffect, useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import {
  LookupControls,
  useInventoryLookups,
} from "@/components/ops/inventory-lookups";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName, type MessageKey } from "@/i18n";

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
  const { recordMovement } = useOps();
  const { session } = useAuth();
  const t = useT();
  const { locale } = useLocale();
  const [itemId, setItemId] = useState("");
  const [qty, setQty] = useState("");
  const [fromLocationId, setFromLocationId] = useState("");
  const [toLocationId, setToLocationId] = useState("");
  const [reasonCode, setReasonCode] = useState<WasteReasonCode>("spoiled");
  const [error, setError] = useState<string | null>(null);

  const [itemQuery, setItemQuery] = useState("");
  const lookups = useInventoryLookups({
    itemQuery,
    itemId,
    locationIds: [fromLocationId, toLocationId],
  });
  const items = useMemo(
    () => lookups.items.filter((row) => row.active),
    [lookups.items],
  );
  const locations = useMemo(
    () => lookups.locations.filter((row) => row.active),
    [lookups.locations],
  );

  useEffect(() => {
    if (!itemId && items[0]) setItemId(items[0].id);
  }, [items, itemId]);

  useEffect(() => {
    if (!fromLocationId && locations[0]) setFromLocationId(locations[0].id);
    if (!toLocationId && locations.length > 0) {
      setToLocationId(locations[1]?.id ?? locations[0]?.id ?? "");
    }
  }, [locations, fromLocationId, toLocationId]);

  async function submit() {
    setError(null);
    const n = Number(qty);
    const actor = {
      role:
        session?.role === "staff" ? ("staff" as const) : ("manager" as const),
      label: session?.label ?? "",
    };
    try {
      await recordMovement({
        id: crypto.randomUUID(),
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
        reasonCode: type === "waste" ? reasonCode : undefined,
        actorRole: actor.role,
        actorLabel: actor.label,
        source: "manual",
        createdAt: new Date().toISOString(),
      });
      setQty("");
      toast({ title: t("move.saved"), variant: "success" });
      onSuccess?.();
    } catch (err) {
      const message = err instanceof Error ? err.message : t("move.saveFailed");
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
      <Input
        aria-label={t("wizard.searchPlaceholder")}
        placeholder={t("wizard.searchPlaceholder")}
        value={itemQuery}
        onChange={(event) => setItemQuery(event.target.value)}
      />
      <LookupControls lookup={lookups.itemLookup} label={t("move.item")} />
      <LookupControls
        lookup={lookups.locationLookup}
        label={t("move.location")}
        search={lookups.locationQuery}
        onSearch={lookups.setLocationQuery}
      />
      <div className="space-y-1">
        <Label htmlFor="movement-item">{t("move.item")}</Label>
        <Select value={itemId} onValueChange={setItemId}>
          <SelectTrigger id="movement-item" className="w-full">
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
          type="number"
          step="any"
          value={qty}
          onChange={(e: ChangeEvent<HTMLInputElement>) =>
            setQty(e.target.value)
          }
          required
        />
      </div>

      {type === "transfer" || type === "waste" || type === "issue" ? (
        <div className="space-y-1">
          <Label htmlFor="movement-from">{t("move.fromLocation")}</Label>
          <Select value={fromLocationId} onValueChange={setFromLocationId}>
            <SelectTrigger id="movement-from" className="w-full">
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
            <SelectTrigger id="movement-to" className="w-full">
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

      {type === "waste" ? (
        <div className="space-y-1">
          <Label htmlFor="movement-reason">{t("move.reason")}</Label>
          <Select
            value={reasonCode}
            onValueChange={(value: string) =>
              setReasonCode(value as WasteReasonCode)
            }
          >
            <SelectTrigger id="movement-reason" className="w-full">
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
        <p className="text-sm" role="alert">
          {error}
        </p>
      ) : null}

      <Button type="submit">
        {t("move.saveType", { type: t(MOVEMENT_KEYS[type]) })}
      </Button>
    </form>
  );
}
