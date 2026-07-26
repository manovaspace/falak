"use client";

import { computeStockAlerts, type StockAlert } from "@fryto/ops-core";
import Link from "next/link";
import { useMemo } from "react";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName } from "@/i18n";

function severityColor(severity: StockAlert["severity"]): string {
  return severity === "critical"
    ? "var(--fryto-anabi)"
    : "var(--fryto-charcoal)";
}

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
      <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
        {t("alerts.intro")}
      </p>

      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : rows.length === 0 ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("alerts.empty")}</p>
      ) : (
        <ul className="divide-y" style={{ borderColor: "var(--fryto-steel)" }}>
          {rows.map(({ alert, item, imageSlug, location }) => (
            <li
              key={alert.id}
              className="flex items-center justify-between gap-3 py-3"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              <div className="flex min-w-0 items-center gap-3">
                <ItemThumb imageSlug={imageSlug} size={40} />
                <div className="min-w-0 space-y-1">
                  <p
                    className="font-medium"
                    style={{ color: "var(--fryto-charcoal)" }}
                  >
                    {item}
                  </p>
                  <p
                    className="text-sm"
                    style={{ color: "var(--fryto-steel)" }}
                  >
                    {alert.scope === "house"
                      ? t("alerts.scopeHouse")
                      : t("alerts.scopeLocation", {
                          location: location ?? "",
                        })}
                  </p>
                  <p
                    className="text-xs"
                    style={{ color: "var(--fryto-steel)" }}
                  >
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
                  className="text-xs font-semibold uppercase tracking-wide"
                  style={{ color: severityColor(alert.severity) }}
                >
                  {alert.severity === "critical"
                    ? t("alerts.critical")
                    : t("alerts.approaching")}
                </p>
                <p
                  className="text-lg font-semibold tabular-nums"
                  style={{ color: severityColor(alert.severity) }}
                >
                  {alert.qty}
                </p>
              </div>
            </li>
          ))}
        </ul>
      )}

      <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
        <Link
          href="/catalog"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          {t("alerts.managePars")}
        </Link>
      </p>
    </AppShell>
  );
}
