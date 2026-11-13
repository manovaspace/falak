"use client";

import { Row, RowList } from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";
import { type InventoryFilter, type Store, stockAlerts } from "../lib/store";
import Icon, { type IconName } from "./Icon";
import ResponsiveSheet from "./Sheet";
import { EmptyPanel } from "./ui";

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
        <RowList variant="inset">
          {groups.map((group) => {
            const items = alerts[group.filter];
            return (
              <Row
                key={group.filter}
                role="button"
                tabIndex={0}
                chevron
                className="cursor-pointer"
                onClick={() => onOpenInventory(group.filter)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    onOpenInventory(group.filter);
                  }
                }}
                leading={
                  <span
                    className={`sheet-option__icon action-card--${group.tone}`}
                  >
                    <Icon name={group.icon} />
                  </span>
                }
              >
                <div className="min-w-0 space-y-0.5">
                  <strong className="block truncate text-sm font-semibold">
                    {t(group.title)} · {localizeDigits(String(items.length))}
                  </strong>
                  <small className="block truncate text-xs text-muted-foreground">
                    {items.map((item) => item.name[locale]).join(separator)}
                  </small>
                </div>
              </Row>
            );
          })}
        </RowList>
      ) : (
        <EmptyPanel title={t("noAlerts")} />
      )}
    </ResponsiveSheet>
  );
}
