"use client";

import type { Item, Location, MovementType } from "@fryto/ops-core";
import { useState } from "react";

import { useT } from "@/components/i18n/locale-provider";
import type { MessageKey } from "@/i18n";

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
  const [selectedTypeKey, setSelectedTypeKey] =
    useState<UIActionType>("OUTBOUND");
  const [selectedItemId, setSelectedItemId] = useState<string>(
    initialItemId ?? (items[0]?.id || ""),
  );
  const [qty, setQty] = useState<number>(1);
  const [fromLocId, setFromLocId] = useState<string>("");
  const [toLocId, setToLocId] = useState<string>("");
  const [notes, setNotes] = useState<string>("");

  if (!isOpen) return null;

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
    onClose();
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-black/60 backdrop-blur-xs transition-opacity animate-in fade-in duration-200"
      onClick={onClose}
      onKeyDown={(e) => {
        if (e.key === "Escape") onClose();
      }}
      tabIndex={-1}
      aria-modal="true"
      role="dialog"
    >
      <div
        className="w-full max-w-md bg-white dark:bg-slate-900 rounded-t-3xl shadow-2xl border-t border-x border-slate-200 dark:border-slate-800 p-5 space-y-5 max-h-[90vh] overflow-y-auto animate-in slide-in-from-bottom duration-300"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.stopPropagation()}
        role="document"
      >
        <div className="flex justify-center -mt-2">
          <div className="w-12 h-1.5 rounded-full bg-slate-300 dark:bg-slate-700" />
        </div>

        <div className="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-slate-800">
          <div>
            <h3 className="text-lg font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
              <span>📋</span>
              <span>{t("movementSheet.title")}</span>
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {t("movementSheet.subtitle")}
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="w-8 h-8 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-500 flex items-center justify-center text-sm hover:bg-slate-200 dark:hover:bg-slate-700 transition-colors"
            aria-label={t("common.cancel")}
          >
            ✕
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <span className="block text-xs font-semibold text-slate-700 dark:text-slate-300">
              {t("movementSheet.movementType")}
            </span>
            <div className="grid grid-cols-2 gap-2">
              {ACTION_TYPES.map((action) => {
                const isSelected = selectedTypeKey === action.key;
                return (
                  <button
                    key={action.key}
                    type="button"
                    onClick={() => setSelectedTypeKey(action.key)}
                    className={`flex items-center gap-2 p-3 rounded-xl border text-xs font-bold transition-all active:scale-95 ${
                      isSelected
                        ? `${action.activeBorder} ${action.activeBg} text-slate-900 dark:text-slate-100`
                        : "border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/40 text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
                    }`}
                  >
                    <span className="text-base">{action.icon}</span>
                    <span className="truncate">{t(action.labelKey)}</span>
                  </button>
                );
              })}
            </div>
          </div>

          <div className="space-y-1.5">
            <label
              htmlFor="sheet-select-item"
              className="block text-xs font-semibold text-slate-700 dark:text-slate-300"
            >
              {t("movementSheet.selectItem")}
            </label>
            <select
              id="sheet-select-item"
              value={selectedItemId}
              onChange={(e) => setSelectedItemId(e.target.value)}
              className="w-full bg-slate-50 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 rounded-xl px-3 py-2.5 text-sm font-medium text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#B82132]"
            >
              {items.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name} ({item.unit})
                </option>
              ))}
            </select>
          </div>

          <div className="space-y-1.5">
            <div className="flex justify-between items-center">
              <label
                htmlFor="sheet-qty-input"
                className="text-xs font-semibold text-slate-700 dark:text-slate-300"
              >
                {t("movementSheet.quantity")} (
                {selectedItem?.unit || t("movementSheet.unitFallback")})
              </label>
              <span className="text-xs font-bold text-[#B82132]">
                {qty} {selectedItem?.unit || ""}
              </span>
            </div>

            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => handleStepper(-1)}
                className="w-11 h-11 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-bold text-lg flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 active:scale-95 transition-all"
              >
                -
              </button>
              <input
                id="sheet-qty-input"
                type="number"
                min="0.1"
                step="any"
                value={qty}
                onChange={(e) =>
                  setQty(Math.max(0.1, parseFloat(e.target.value) || 1))
                }
                className="flex-1 bg-slate-50 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 rounded-xl px-3 py-2.5 text-center text-lg font-bold text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#B82132]"
              />
              <button
                type="button"
                onClick={() => handleStepper(1)}
                className="w-11 h-11 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-bold text-lg flex items-center justify-center hover:bg-slate-200 dark:hover:bg-slate-700 active:scale-95 transition-all"
              >
                +
              </button>
            </div>

            <div className="flex items-center gap-2 pt-1">
              <span className="text-[11px] text-slate-400">
                {t("movementSheet.quickAdd")}:
              </span>
              {[1, 5, 10, 25].map((step) => (
                <button
                  key={step}
                  type="button"
                  onClick={() => handleStepper(step)}
                  className="px-3 py-1 bg-slate-100 dark:bg-slate-800 hover:bg-[#B82132]/10 hover:text-[#B82132] dark:hover:bg-[#B82132]/20 border border-slate-200 dark:border-slate-700 rounded-lg text-xs font-bold text-slate-700 dark:text-slate-300 transition-all"
                >
                  +{step}
                </button>
              ))}
            </div>
          </div>

          {locations.length > 0 ? (
            <div className="grid grid-cols-2 gap-2">
              <div className="space-y-1">
                <label
                  htmlFor="sheet-from-loc"
                  className="block text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {t("movementSheet.fromLocation")}
                </label>
                <select
                  id="sheet-from-loc"
                  value={fromLocId}
                  onChange={(e) => setFromLocId(e.target.value)}
                  className="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl px-2 py-1.5 text-xs text-slate-800 dark:text-slate-200"
                >
                  <option value="">{t("movementSheet.pickLocation")}</option>
                  {locations.map((loc) => (
                    <option key={loc.id} value={loc.id}>
                      {loc.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="space-y-1">
                <label
                  htmlFor="sheet-to-loc"
                  className="block text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {t("movementSheet.toLocation")}
                </label>
                <select
                  id="sheet-to-loc"
                  value={toLocId}
                  onChange={(e) => setToLocId(e.target.value)}
                  className="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl px-2 py-1.5 text-xs text-slate-800 dark:text-slate-200"
                >
                  <option value="">{t("movementSheet.pickLocation")}</option>
                  {locations.map((loc) => (
                    <option key={loc.id} value={loc.id}>
                      {loc.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>
          ) : null}

          <div className="space-y-1">
            <label
              htmlFor="sheet-notes"
              className="block text-xs font-semibold text-slate-700 dark:text-slate-300"
            >
              {t("movementSheet.notes")}
            </label>
            <input
              id="sheet-notes"
              type="text"
              placeholder={t("movementSheet.notesPlaceholder")}
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              className="w-full bg-slate-50 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 rounded-xl px-3 py-2 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#B82132]"
            />
          </div>

          <button
            type="submit"
            className="w-full py-3.5 px-4 bg-[#B82132] hover:bg-[#9E1B2B] text-white font-bold text-sm rounded-xl shadow-lg shadow-red-900/20 active:scale-98 transition-all flex items-center justify-center gap-2 mt-2"
          >
            <span>✓</span>
            <span>
              {t("movementSheet.confirm", { type: currentTypeLabel })}
            </span>
          </button>
        </form>
      </div>
    </div>
  );
}
