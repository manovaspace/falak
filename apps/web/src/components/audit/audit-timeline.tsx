"use client";

import type { Item, Location, Movement, MovementType } from "@fryto/ops-core";
import { useMemo, useState } from "react";

import { useLocale } from "@/components/i18n/locale-provider";

interface AuditTimelineProps {
  movements: Movement[];
  items: Item[];
  locations: Location[];
}

const TYPE_CONFIG: Record<
  MovementType,
  { icon: string; bg: string; text: string; sign: string }
> = {
  intake: {
    icon: "📥",
    bg: "bg-emerald-100 dark:bg-emerald-950/80",
    text: "text-emerald-700 dark:text-emerald-400",
    sign: "+",
  },
  receive: {
    icon: "➕",
    bg: "bg-emerald-100 dark:bg-emerald-950/80",
    text: "text-emerald-700 dark:text-emerald-400",
    sign: "+",
  },
  usage: {
    icon: "📤",
    bg: "bg-blue-100 dark:bg-blue-950/80",
    text: "text-blue-700 dark:text-blue-400",
    sign: "-",
  },
  issue: {
    icon: "➖",
    bg: "bg-blue-100 dark:bg-blue-950/80",
    text: "text-blue-700 dark:text-blue-400",
    sign: "-",
  },
  waste: {
    icon: "🗑️",
    bg: "bg-amber-100 dark:bg-amber-950/80",
    text: "text-amber-700 dark:text-amber-400",
    sign: "-",
  },
  transfer: {
    icon: "🔄",
    bg: "bg-purple-100 dark:bg-purple-950/80",
    text: "text-purple-700 dark:text-purple-400",
    sign: "⇄",
  },
  adjust: {
    icon: "⚖️",
    bg: "bg-slate-100 dark:bg-slate-800",
    text: "text-slate-700 dark:text-slate-300",
    sign: "±",
  },
};

const MOVEMENT_LABEL_KEYS = {
  intake: "movement.intake",
  receive: "movement.receive",
  usage: "movement.usage",
  issue: "movement.issue",
  waste: "movement.waste",
  transfer: "movement.transfer",
  adjust: "movement.adjust",
} as const;

export function AuditTimeline({
  movements,
  items,
  locations,
}: AuditTimelineProps) {
  const { t, locale } = useLocale();
  const [filterQuery, setFilterQuery] = useState("");

  const itemsMap = useMemo(() => new Map(items.map((i) => [i.id, i])), [items]);
  const locsMap = useMemo(
    () => new Map(locations.map((l) => [l.id, l])),
    [locations],
  );

  const sortedMovements = useMemo(() => {
    return [...movements].sort(
      (a, b) =>
        new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime(),
    );
  }, [movements]);

  const filteredMovements = useMemo(() => {
    if (!filterQuery.trim()) return sortedMovements;
    const q = filterQuery.toLowerCase();
    return sortedMovements.filter((m) => {
      const item = itemsMap.get(m.itemId);
      const itemName = item?.name.toLowerCase() || "";
      const actor = m.actorLabel.toLowerCase();
      return itemName.includes(q) || actor.includes(q);
    });
  }, [sortedMovements, filterQuery, itemsMap]);

  const timeLocale = locale === "fa" ? "fa-IR" : "en-US";

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-base font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
            <span>📜</span>
            <span>{t("audit.title")}</span>
          </h3>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            {t("audit.subtitle")}
          </p>
        </div>
        <span className="text-xs font-bold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 px-2.5 py-1 rounded-full border border-slate-200 dark:border-slate-700">
          {t("audit.recordCount", { n: filteredMovements.length })}
        </span>
      </div>

      <div className="relative">
        <span className="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 text-xs">
          🔎
        </span>
        <input
          type="text"
          placeholder={t("audit.filterPlaceholder")}
          value={filterQuery}
          onChange={(e) => setFilterQuery(e.target.value)}
          className="w-full bg-white dark:bg-slate-800/90 border border-slate-200 dark:border-slate-700 rounded-xl pr-9 pl-4 py-2 text-xs font-medium text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#B82132]"
        />
      </div>

      <div className="relative pr-4 border-r-2 border-slate-200 dark:border-slate-800 space-y-4 mr-2">
        {filteredMovements.length === 0 ? (
          <div className="p-6 text-center text-slate-500 dark:text-slate-400 text-xs">
            {t("audit.empty")}
          </div>
        ) : (
          filteredMovements.map((mov) => {
            const item = itemsMap.get(mov.itemId);
            const cfg = TYPE_CONFIG[mov.type] || TYPE_CONFIG.adjust;
            const fromLoc = mov.fromLocationId
              ? locsMap.get(mov.fromLocationId)
              : null;
            const toLoc = mov.toLocationId
              ? locsMap.get(mov.toLocationId)
              : null;

            const actorInitial = mov.actorLabel
              ? mov.actorLabel.slice(0, 1).toUpperCase()
              : "O";

            const formattedTime = new Date(mov.createdAt).toLocaleTimeString(
              timeLocale,
              {
                hour: "2-digit",
                minute: "2-digit",
              },
            );

            return (
              <div key={mov.id} className="relative group">
                <div className="absolute -right-[23px] top-1.5 w-4 h-4 rounded-full bg-white dark:bg-slate-900 border-2 border-[#B82132] flex items-center justify-center shadow-xs">
                  <div className="w-1.5 h-1.5 rounded-full bg-[#B82132]" />
                </div>

                <div className="p-3.5 bg-white dark:bg-slate-800/90 rounded-2xl border border-slate-200 dark:border-slate-700/80 shadow-xs hover:border-[#B82132]/40 transition-all space-y-2">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <div className="w-7 h-7 rounded-full bg-red-100 dark:bg-red-950 text-[#B82132] border border-[#B82132]/30 flex items-center justify-center text-xs font-bold">
                        {actorInitial}
                      </div>
                      <div>
                        <span className="text-xs font-bold text-slate-800 dark:text-slate-200">
                          {mov.actorLabel || t("audit.defaultActor")}
                        </span>
                        <span className="text-[10px] text-slate-400 block">
                          {mov.actorRole === "manager"
                            ? t("audit.shiftManager")
                            : t("audit.operator")}
                        </span>
                      </div>
                    </div>

                    <span
                      className={`inline-flex items-center gap-1 text-[11px] font-bold px-2.5 py-1 rounded-full ${cfg.bg} ${cfg.text}`}
                    >
                      <span>{cfg.icon}</span>
                      <span>{t(MOVEMENT_LABEL_KEYS[mov.type])}</span>
                    </span>
                  </div>

                  <div className="flex items-center justify-between pt-1 border-t border-slate-100 dark:border-slate-800">
                    <div>
                      <span className="text-sm font-bold text-slate-900 dark:text-slate-100">
                        {item ? item.name : mov.itemId}
                      </span>
                      {fromLoc || toLoc ? (
                        <p className="text-[11px] text-slate-400 mt-0.5">
                          {fromLoc
                            ? t("audit.from", { name: fromLoc.name })
                            : ""}
                          {fromLoc && toLoc ? " · " : ""}
                          {toLoc ? t("audit.to", { name: toLoc.name }) : ""}
                        </p>
                      ) : null}
                    </div>

                    <div className="text-left">
                      <span
                        className={`text-base font-extrabold font-mono ${cfg.text}`}
                      >
                        {cfg.sign}
                        {mov.qty}{" "}
                        {item?.unit || t("movementSheet.unitFallback")}
                      </span>
                      <span className="text-[10px] text-slate-400 block dir-ltr text-right">
                        ⏰ {formattedTime}
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
