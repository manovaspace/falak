"use client";

import {
  type AlertSeverity,
  computeBalances,
  computeStockAlerts,
  parseBalanceKey,
} from "@fryto/ops-core";
import { DataValue, EmptyState } from "@manovaspace/ui";
import { useMemo } from "react";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOpsChrome } from "@/components/ops/ops-chrome";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName } from "@/i18n";
import { localeToBcp47 } from "@/lib/locale-tag";
import {
  includesNormalizedText,
  normalizeSearchText,
} from "@/lib/normalize-search-text";

export default function BalancesPage() {
  const { state, ready } = useOps();
  const { searchQuery } = useOpsChrome();
  const t = useT();
  const { locale } = useLocale();

  const rows = useMemo(() => {
    const bal = computeBalances(state);
    const alerts = computeStockAlerts(state);
    const severityByKey = new Map<string, AlertSeverity>();
    for (const a of alerts) {
      if (a.scope === "location" && a.locationId) {
        const key = `${a.itemId}:${a.locationId}`;
        const prev = severityByKey.get(key);
        if (!prev || a.severity === "critical") {
          severityByKey.set(key, a.severity);
        }
      } else if (a.scope === "house") {
        // Mark any location row for this item with house severity if no stronger loc alert
        for (const [key] of bal) {
          const { itemId } = parseBalanceKey(key);
          if (itemId !== a.itemId) continue;
          const prev = severityByKey.get(key);
          if (!prev) severityByKey.set(key, a.severity);
          else if (a.severity === "critical") {
            severityByKey.set(key, "critical");
          }
        }
      }
    }

    const itemById = new Map(state.items.map((i) => [i.id, i]));
    const locName = new Map(state.locations.map((l) => [l.id, l.name]));
    const q = normalizeSearchText(searchQuery);
    return [...bal.entries()]
      .filter(([, qty]) => qty !== 0)
      .map(([key, qty]) => {
        const { itemId, locationId } = parseBalanceKey(key);
        const item = itemById.get(itemId);
        const label = item ? displayItemName(item, locale) : itemId;
        return {
          key,
          item: label,
          searchHay: item ? `${label} ${item.name}` : itemId,
          imageSlug: item?.imageSlug,
          location: locName.get(locationId) ?? locationId,
          qty,
          severity: severityByKey.get(key),
        };
      })
      .filter((row) => {
        if (!q) return true;
        return (
          includesNormalizedText(row.searchHay, q) ||
          includesNormalizedText(row.location, q)
        );
      })
      .sort((a, b) =>
        a.item === b.item
          ? a.location.localeCompare(b.location)
          : a.item.localeCompare(b.item),
      );
  }, [state, searchQuery, locale]);

  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : rows.length === 0 ? (
        <EmptyState
          title={searchQuery.trim() ? t("balance.noMatch") : t("balance.empty")}
          description={t("balance.empty")}
          className="border-[var(--fryto-steel)]"
        />
      ) : (
        <ul className="divide-y" style={{ borderColor: "var(--fryto-steel)" }}>
          {rows.map((row) => (
            <li
              key={row.key}
              className="flex items-center justify-between gap-3 py-3"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              <div className="flex min-w-0 items-center gap-3">
                <ItemThumb imageSlug={row.imageSlug} size={40} />
                <div className="min-w-0">
                  <p
                    className="font-medium"
                    style={{ color: "var(--fryto-charcoal)" }}
                  >
                    {row.item}
                    {row.severity ? (
                      <span
                        className="ms-2 text-xs font-semibold uppercase tracking-wide"
                        style={{
                          color:
                            row.severity === "critical"
                              ? "var(--fryto-anabi)"
                              : "var(--fryto-steel)",
                        }}
                      >
                        {row.severity === "critical"
                          ? t("alerts.critical")
                          : t("alerts.approaching")}
                      </span>
                    ) : null}
                  </p>
                  <p
                    className="text-sm"
                    style={{ color: "var(--fryto-steel)" }}
                  >
                    {row.location}
                  </p>
                </div>
              </div>
              <DataValue
                value={row.qty}
                locale={localeToBcp47(locale)}
                format={{ maximumFractionDigits: 10 }}
                className="text-lg font-semibold"
                style={{
                  color:
                    row.severity === "critical"
                      ? "var(--fryto-anabi)"
                      : "var(--fryto-charcoal)",
                }}
              />
            </li>
          ))}
        </ul>
      )}
    </AppShell>
  );
}
