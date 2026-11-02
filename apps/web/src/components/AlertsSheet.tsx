"use client";

import { useI18n } from "../lib/i18n";
import { type InventoryFilter, type Store, stockAlerts } from "../lib/store";
import Icon, { type IconName } from "./Icon";
import ResponsiveSheet from "./Sheet";
import { ClocheEmptyState } from "./ui";

const alertGroups: {
  filter: Exclude<InventoryFilter, "all">;
  title: "outOfStockItems" | "lowStockItems";
  icon: IconName;
  tone: "coral" | "gold";
}[] = [
  {
    filter: "out",
    title: "outOfStockItems",
    icon: "close",
    tone: "coral",
  },
  {
    filter: "low",
    title: "lowStockItems",
    icon: "warning",
    tone: "gold",
  },
];

type AlertsSheetProps = {
  store: Store;
  onOpenInventory: (filter: InventoryFilter) => void;
  onClose: () => void;
};

export default function AlertsSheet({
  store,
  onOpenInventory,
  onClose,
}: AlertsSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const alerts = stockAlerts(store);
  const separator = t("listSeparator");
  const groups = alertGroups.filter((group) => alerts[group.filter].length);

  return (
    <ResponsiveSheet
      title={t("alerts")}
      subtitle={t("alertsHint")}
      onClose={onClose}
    >
      {groups.length ? (
        <div className="sheet-list">
          {groups.map((group) => {
            const items = alerts[group.filter];
            return (
              <button
                key={group.filter}
                type="button"
                className="sheet-option"
                onClick={() => onOpenInventory(group.filter)}
              >
                <span
                  className={`sheet-option__icon action-card--${group.tone}`}
                >
                  <Icon name={group.icon} />
                </span>
                <span className="sheet-option__copy">
                  <strong>
                    {t(group.title)} · {localizeDigits(String(items.length))}
                  </strong>
                  <small>
                    {items.map((item) => item.name[locale]).join(separator)}
                  </small>
                </span>
              </button>
            );
          })}
        </div>
      ) : (
        <ClocheEmptyState title={t("noAlerts")} />
      )}
    </ResponsiveSheet>
  );
}
