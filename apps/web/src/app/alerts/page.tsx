"use client";

import { computeStockAlerts } from "@fryto/ops-core";
import Link from "next/link";
import { useMemo } from "react";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName } from "@/i18n";

export default function AlertsPage() {
  const { state, ready } = useOps();
  const t = useT();
  const { locale } = useLocale();

  const rows = useMemo(() => {
    const alerts = computeStockAlerts(state);
    const itemById = new Map(state.items.map((i) => [i.id, i]));
    const locName = new Map(state.locations.map((l) => [l.id, l.name]));
    return alerts.map((a) => {
      const item = itemById.get(a.itemId);
      return {
        alert: a,
        item: item ? displayItemName(item, locale) : a.itemId,
        imageSlug: item?.imageSlug,
        location: a.locationId
          ? (locName.get(a.locationId) ?? a.locationId)
          : null,
      };
    });
  }, [state, locale]);

  return (
    <AppShell>
      <p className="text-sm text-muted-foreground">{t("alerts.intro")}</p>

      {!ready ? (
        <p className="text-muted-foreground">{t("common.loading")}</p>
      ) : rows.length === 0 ? (
        <p className="text-muted-foreground">{t("alerts.empty")}</p>
      ) : (
        <ul className="divide-y divide-border">
          {rows.map(({ alert, item, imageSlug, location }) => (
            <li
              key={alert.id}
              className="flex items-center justify-between gap-3 py-3"
            >
              <div className="flex min-w-0 items-center gap-3">
                <ItemThumb imageSlug={imageSlug} size={40} />
                <div className="min-w-0 space-y-1">
                  <p className="font-medium text-foreground">{item}</p>
                  <p className="text-sm text-muted-foreground">
                    {alert.scope === "house"
                      ? t("alerts.scopeHouse")
                      : t("alerts.scopeLocation", {
                          location: location ?? "",
                        })}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    {t("alerts.thresholds", {
                      min:
                        alert.minQty !== undefined ? String(alert.minQty) : "—",
                      warn:
                        alert.warnQty !== undefined
                          ? String(alert.warnQty)
                          : "—",
                    })}
                  </p>
                </div>
              </div>
              <div className="shrink-0 text-end">
                <p
                  className={[
                    "text-xs font-semibold uppercase tracking-wide",
                    alert.severity === "critical"
                      ? "text-primary"
                      : "text-foreground",
                  ].join(" ")}
                >
                  {alert.severity === "critical"
                    ? t("alerts.critical")
                    : t("alerts.approaching")}
                </p>
                <p
                  className={[
                    "text-lg font-semibold tabular-nums",
                    alert.severity === "critical"
                      ? "text-primary"
                      : "text-foreground",
                  ].join(" ")}
                >
                  {alert.qty}
                </p>
              </div>
            </li>
          ))}
        </ul>
      )}

      <p className="text-sm text-muted-foreground">
        <Link href="/catalog" className="text-primary underline">
          {t("alerts.managePars")}
        </Link>
      </p>
    </AppShell>
  );
}
