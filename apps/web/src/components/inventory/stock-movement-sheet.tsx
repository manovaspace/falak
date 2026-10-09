"use client";

import type { Item, Location, MovementType } from "@fryto/ops-core";
import {
  Button,
  cn,
  DataValue,
  Input,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  Textarea,
  toast,
} from "@manovaspace/ui";
import { type ChangeEvent, useEffect, useState } from "react";

import { useLocale, useT } from "@/components/i18n/locale-provider";
import type { MessageKey } from "@/i18n";
import { localeToBcp47 } from "@/lib/locale-tag";

export interface StockMovementPayload {
  type: MovementType;
  itemId: string;
  qty: number;
  fromLocationId?: string;
  toLocationId?: string;
  notes?: string;
}

interface StockMovementSheetProps {
  isOpen: boolean;
  onClose: () => void;
  items: Item[];
  locations: Location[];
  initialItemId?: string;
  onSubmit: (payload: StockMovementPayload) => void;
}

type UIActionType = "INBOUND" | "OUTBOUND" | "WASTE" | "TRANSFER";

const NONE_LOCATION = "__none__";

const ACTION_TYPES: {
  key: UIActionType;
  movementType: MovementType;
  labelKey: MessageKey;
  icon: string;
  colorClass: string;
  activeBorder: string;
  activeBg: string;
}[] = [
  {
    key: "INBOUND",
    movementType: "receive",
    labelKey: "movement.receive",
    icon: "➕",
    colorClass: "text-emerald-600 dark:text-emerald-400",
    activeBorder: "border-emerald-500 ring-2 ring-emerald-500/20",
    activeBg: "bg-emerald-50 dark:bg-emerald-950/30",
  },
  {
    key: "OUTBOUND",
    movementType: "issue",
    labelKey: "movement.issue",
    icon: "➖",
    colorClass: "text-blue-600 dark:text-blue-400",
    activeBorder: "border-blue-500 ring-2 ring-blue-500/20",
    activeBg: "bg-blue-50 dark:bg-blue-950/30",
  },
  {
    key: "WASTE",
    movementType: "waste",
    labelKey: "movement.waste",
    icon: "🗑️",
    colorClass: "text-amber-600 dark:text-amber-400",
    activeBorder: "border-amber-500 ring-2 ring-amber-500/20",
    activeBg: "bg-amber-50 dark:bg-amber-950/30",
  },
  {
    key: "TRANSFER",
    movementType: "transfer",
    labelKey: "movement.transfer",
    icon: "🔄",
    colorClass: "text-purple-600 dark:text-purple-400",
    activeBorder: "border-purple-500 ring-2 ring-purple-500/20",
    activeBg: "bg-purple-50 dark:bg-purple-950/30",
  },
];

export function StockMovementSheet({
  isOpen,
  onClose,
  items,
  locations,
  initialItemId,
  onSubmit,
}: StockMovementSheetProps) {
  const t = useT();
  const { locale } = useLocale();
  const bcp47 = localeToBcp47(locale);
  const [selectedTypeKey, setSelectedTypeKey] =
    useState<UIActionType>("OUTBOUND");
  const [selectedItemId, setSelectedItemId] = useState<string>(
    initialItemId ?? (items[0]?.id || ""),
  );
  const [qty, setQty] = useState<number>(1);
  const [fromLocId, setFromLocId] = useState<string>("");
  const [toLocId, setToLocId] = useState<string>("");
  const [notes, setNotes] = useState<string>("");

  useEffect(() => {
    if (isOpen && initialItemId) {
      setSelectedItemId(initialItemId);
    }
  }, [isOpen, initialItemId]);

  const currentAction = ACTION_TYPES.find((a) => a.key === selectedTypeKey)!;
  const selectedItem = items.find((i) => i.id === selectedItemId);
  const currentTypeLabel = t(currentAction.labelKey);

  const handleStepper = (delta: number) => {
    setQty((prev) => Math.max(1, prev + delta));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedItemId || qty <= 0) return;

    onSubmit({
      type: currentAction.movementType,
      itemId: selectedItemId,
      qty,
      fromLocationId: fromLocId || undefined,
      toLocationId: toLocId || undefined,
      notes: notes.trim() || undefined,
    });

    setNotes("");
    setQty(1);
    toast({ title: t("move.saved"), variant: "success" });
    onClose();
  };

  return (
    <Sheet
      open={isOpen}
      onOpenChange={(open: boolean) => {
        if (!open) onClose();
      }}
    >
      <SheetContent
        side="bottom"
        showCloseButton={false}
        className="w-full max-w-md rounded-t-3xl border-x border-t border-slate-200 bg-white p-5 shadow-2xl dark:border-slate-800 dark:bg-slate-900 max-h-[90vh] overflow-y-auto gap-5"
      >
        <div className="flex justify-center -mt-2">
          <div className="h-1.5 w-12 rounded-full bg-slate-300 dark:bg-slate-700" />
        </div>

        <SheetHeader className="flex-row items-start justify-between space-y-0 border-b border-slate-100 pb-2 dark:border-slate-800">
          <div className="text-start">
            <SheetTitle className="flex items-center gap-2 text-lg font-bold text-slate-900 dark:text-slate-100">
              <span>📋</span>
              <span>{t("movementSheet.title")}</span>
            </SheetTitle>
            <SheetDescription className="text-xs text-slate-500 dark:text-slate-400">
              {t("movementSheet.subtitle")}
            </SheetDescription>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={onClose}
            className="h-8 w-8 shrink-0 rounded-full bg-slate-100 text-sm text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700"
            aria-label={t("common.cancel")}
          >
            ✕
          </Button>
        </SheetHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <Label className="text-xs font-semibold text-slate-700 dark:text-slate-300">
              {t("movementSheet.movementType")}
            </Label>
            <div className="grid grid-cols-2 gap-2">
              {ACTION_TYPES.map((action) => {
                const isSelected = selectedTypeKey === action.key;
                return (
                  <Button
                    key={action.key}
                    type="button"
                    variant="outline"
                    onClick={() => setSelectedTypeKey(action.key)}
                    className={cn(
                      "flex h-auto items-center justify-start gap-2 rounded-xl border p-3 text-xs font-bold transition-all active:scale-95",
                      isSelected
                        ? `${action.activeBorder} ${action.activeBg} text-slate-900 dark:text-slate-100`
                        : "border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100 dark:border-slate-800 dark:bg-slate-800/40 dark:text-slate-400 dark:hover:bg-slate-800",
                    )}
                  >
                    <span className="text-base">{action.icon}</span>
                    <span className="truncate">{t(action.labelKey)}</span>
                  </Button>
                );
              })}
            </div>
          </div>

          <div className="space-y-1.5">
            <Label
              htmlFor="movement-item"
              className="text-xs font-semibold text-slate-700 dark:text-slate-300"
            >
              {t("movementSheet.selectItem")}
            </Label>
            <Select value={selectedItemId} onValueChange={setSelectedItemId}>
              <SelectTrigger
                id="movement-item"
                className="w-full rounded-xl border-slate-200 bg-slate-50 py-2.5 text-sm font-medium text-slate-900 dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-100"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {items.map((item) => (
                  <SelectItem key={item.id} value={item.id}>
                    {item.name} ({item.unit})
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-1.5">
            <div className="flex items-center justify-between">
              <Label
                htmlFor="movement-qty"
                className="text-xs font-semibold text-slate-700 dark:text-slate-300"
              >
                {t("movementSheet.quantity")} (
                {selectedItem?.unit || t("movementSheet.unitFallback")})
              </Label>
              <span className="text-xs font-bold text-[#B82132]">
                <DataValue
                  value={qty}
                  locale={bcp47}
                  format={{ maximumFractionDigits: 10 }}
                />{" "}
                {selectedItem?.unit || ""}
              </span>
            </div>

            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => handleStepper(-1)}
                className="h-11 w-11 shrink-0 rounded-xl bg-slate-100 text-lg font-bold text-slate-700 hover:bg-slate-200 active:scale-95 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
              >
                -
              </Button>
              <Input
                id="movement-qty"
                type="number"
                min="0.1"
                step="any"
                value={qty}
                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                  setQty(Math.max(0.1, parseFloat(e.target.value) || 1))
                }
                className="flex-1 rounded-xl border-slate-200 bg-slate-50 py-2.5 text-center text-lg font-bold text-slate-900 focus-visible:ring-[#B82132] dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-100"
              />
              <Button
                type="button"
                variant="outline"
                onClick={() => handleStepper(1)}
                className="h-11 w-11 shrink-0 rounded-xl bg-slate-100 text-lg font-bold text-slate-700 hover:bg-slate-200 active:scale-95 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
              >
                +
              </Button>
            </div>

            <div className="flex items-center gap-2 pt-1">
              <span className="text-[11px] text-slate-400">
                {t("movementSheet.quickAdd")}:
              </span>
              {[1, 5, 10, 25].map((step) => (
                <Button
                  key={step}
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => handleStepper(step)}
                  className="rounded-lg border-slate-200 bg-slate-100 px-3 py-1 text-xs font-bold text-slate-700 hover:border-[#B82132]/30 hover:bg-[#B82132]/10 hover:text-[#B82132] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-[#B82132]/20"
                >
                  +{step}
                </Button>
              ))}
            </div>
          </div>

          {locations.length > 0 ? (
            <div className="grid grid-cols-2 gap-2">
              <div className="space-y-1">
                <Label
                  htmlFor="movement-from"
                  className="text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {t("movementSheet.fromLocation")}
                </Label>
                <Select
                  value={fromLocId || NONE_LOCATION}
                  onValueChange={(value: string) =>
                    setFromLocId(value === NONE_LOCATION ? "" : value)
                  }
                >
                  <SelectTrigger
                    id="movement-from"
                    className="h-auto w-full rounded-xl border-slate-200 bg-slate-50 px-2 py-1.5 text-xs text-slate-800 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                  >
                    <SelectValue
                      placeholder={t("movementSheet.pickLocation")}
                    />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={NONE_LOCATION}>
                      {t("movementSheet.pickLocation")}
                    </SelectItem>
                    {locations.map((loc) => (
                      <SelectItem key={loc.id} value={loc.id}>
                        {loc.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1">
                <Label
                  htmlFor="movement-to"
                  className="text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {t("movementSheet.toLocation")}
                </Label>
                <Select
                  value={toLocId || NONE_LOCATION}
                  onValueChange={(value: string) =>
                    setToLocId(value === NONE_LOCATION ? "" : value)
                  }
                >
                  <SelectTrigger
                    id="movement-to"
                    className="h-auto w-full rounded-xl border-slate-200 bg-slate-50 px-2 py-1.5 text-xs text-slate-800 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                  >
                    <SelectValue
                      placeholder={t("movementSheet.pickLocation")}
                    />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={NONE_LOCATION}>
                      {t("movementSheet.pickLocation")}
                    </SelectItem>
                    {locations.map((loc) => (
                      <SelectItem key={loc.id} value={loc.id}>
                        {loc.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
          ) : null}

          <div className="space-y-1">
            <Label
              htmlFor="movement-notes"
              className="text-xs font-semibold text-slate-700 dark:text-slate-300"
            >
              {t("movementSheet.notes")}
            </Label>
            <Textarea
              id="movement-notes"
              placeholder={t("movementSheet.notesPlaceholder")}
              value={notes}
              onChange={(e: ChangeEvent<HTMLTextAreaElement>) =>
                setNotes(e.target.value)
              }
              rows={2}
              className="min-h-0 rounded-xl border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-900 focus-visible:ring-[#B82132] dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-100"
            />
          </div>

          <Button
            type="submit"
            className="mt-2 flex w-full items-center justify-center gap-2 rounded-xl bg-[#B82132] py-3.5 text-sm font-bold text-white shadow-lg shadow-red-900/20 hover:bg-[#9E1B2B] active:scale-98"
          >
            <span>✓</span>
            <span>
              {t("movementSheet.confirm", { type: currentTypeLabel })}
            </span>
          </Button>
        </form>
      </SheetContent>
    </Sheet>
  );
}
