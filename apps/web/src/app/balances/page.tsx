"use client";

import {
  type AlertSeverity,
  computeBalances,
  computeStockAlerts,
  parseBalanceKey,
} from "@fryto/ops-core";
import {
  DataValue,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  EntitySearchField,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName } from "@/i18n";
import { localeToBcp47 } from "@/lib/locale-tag";
import {
  includesNormalizedText,
  normalizeSearchText,
} from "@/lib/normalize-search-text";

type BalanceFilter = "all" | "critical" | "approaching" | "ok";

export default function BalancesPage() {
  const { state, ready } = useOps();
  const t = useT();
  const { locale } = useLocale();

  const [searchQuery, setSearchQuery] = useState("");
  const [filter, setFilter] = useState<BalanceFilter>("all");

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
        if (q) {
          const matchesSearch =
            includesNormalizedText(row.searchHay, q) ||
            includesNormalizedText(row.location, q);
          if (!matchesSearch) return false;
        }
        if (filter === "critical") return row.severity === "critical";
        if (filter === "approaching") return row.severity === "approaching";
        if (filter === "ok") return !row.severity;
        return true;
      })
      .sort((a, b) =>
        a.item === b.item
          ? a.location.localeCompare(b.location)
          : a.item.localeCompare(b.item),
      );
  }, [state, searchQuery, locale, filter]);

  const allRows = useMemo(() => {
    const bal = computeBalances(state);
    const alerts = computeStockAlerts(state);
    const severityByKey = new Map<string, AlertSeverity>();
    for (const a of alerts) {
      if (a.scope === "location" && a.locationId) {
        const key = `${a.itemId}:${a.locationId}`;
        const prev = severityByKey.get(key);
        if (!prev || a.severity === "critical")
          severityByKey.set(key, a.severity);
      } else if (a.scope === "house") {
        for (const [key] of bal) {
          const { itemId } = parseBalanceKey(key);
          if (itemId !== a.itemId) continue;
          const prev = severityByKey.get(key);
          if (!prev) severityByKey.set(key, a.severity);
          else if (a.severity === "critical")
            severityByKey.set(key, "critical");
        }
      }
    }
    return [...bal.entries()]
      .filter(([, qty]) => qty !== 0)
      .map(([key]) => severityByKey.get(key));
  }, [state]);

  const criticalCount = allRows.filter((s) => s === "critical").length;
  const approachingCount = allRows.filter((s) => s === "approaching").length;

  const hasActiveFilters = filter !== "all" || searchQuery.length > 0;

  const activeChips: EntityFilterChip[] = [
    ...(filter !== "all"
      ? [
          {
            key: `filter-${filter}`,
            label:
              filter === "critical"
                ? t("alerts.critical")
                : filter === "approaching"
                  ? t("alerts.approaching")
                  : "در موجودی",
            onRemove: () => setFilter("all"),
          },
        ]
      : []),
    ...(searchQuery
      ? [
          {
            key: "q",
            label: searchQuery,
            onRemove: () => setSearchQuery(""),
          },
        ]
      : []),
  ];

  const listState = {
    isLoading: !ready,
    isError: false,
    isEmpty: rows.length === 0,
    hasActiveFilters,
    loadErrorMessage: "",
    emptyMessage: t("balance.empty"),
    emptyFilteredMessage: t("balance.noMatch"),
    clearFiltersLabel: t("common.all"),
    onClearFilters: () => {
      setFilter("all");
      setSearchQuery("");
    },
  };

  const mobileList = (
    <ul className="divide-y divide-border">
      {rows.map((row) => (
        <li
          key={row.key}
          className="flex items-center justify-between gap-3 py-3"
        >
          <div className="flex min-w-0 items-center gap-3">
            <ItemThumb imageSlug={row.imageSlug} size={40} />
            <div className="min-w-0">
              <p className="font-medium text-foreground">
                {row.item}
                {row.severity ? (
                  <span
                    className={[
                      "ms-2 text-xs font-semibold uppercase tracking-wide",
                      row.severity === "critical"
                        ? "text-destructive"
                        : "text-muted-foreground",
                    ].join(" ")}
                  >
                    {row.severity === "critical"
                      ? t("alerts.critical")
                      : t("alerts.approaching")}
                  </span>
                ) : null}
              </p>
              <p className="text-sm text-muted-foreground">{row.location}</p>
            </div>
          </div>
          <DataValue
            value={row.qty}
            locale={localeToBcp47(locale)}
            format={{ maximumFractionDigits: 10 }}
            className={`text-lg font-semibold ${
              row.severity === "critical" ? "text-primary" : "text-foreground"
            }`}
          />
        </li>
      ))}
    </ul>
  );

  return (
    <AppShell>
      <EntityBrowser
        title={t("nav.balance")}
        toolbar={
          <EntityFilterBar
            chips={activeChips}
            clearAllLabel={t("common.all")}
            removeChipLabel={t("common.all")}
            onClearAll={() => {
              setFilter("all");
              setSearchQuery("");
            }}
          >
            <EntitySearchField
              id="balance-search"
              label={t("header.searchBalances")}
              placeholder={t("header.searchPlaceholder")}
              value={searchQuery}
              onValueChange={setSearchQuery}
              onClear={() => setSearchQuery("")}
              clearLabel={t("common.all")}
            />
            <div className="flex flex-wrap gap-2">
              {(
                [
                  {
                    id: "all" as BalanceFilter,
                    label: t("common.all"),
                  },
                  {
                    id: "critical" as BalanceFilter,
                    label: `${t("alerts.critical")}${criticalCount > 0 ? ` (${criticalCount})` : ""}`,
                  },
                  {
                    id: "approaching" as BalanceFilter,
                    label: `${t("alerts.approaching")}${approachingCount > 0 ? ` (${approachingCount})` : ""}`,
                  },
                  {
                    id: "ok" as BalanceFilter,
                    label: "در موجودی",
                  },
                ] as { id: BalanceFilter; label: string }[]
              ).map((chip) => (
                <button
                  key={chip.id}
                  type="button"
                  onClick={() => setFilter(chip.id)}
                  className={`rounded-full px-3 py-1 text-sm font-medium transition-colors ${
                    filter === chip.id
                      ? "bg-primary text-primary-foreground"
                      : "bg-muted text-muted-foreground hover:bg-muted/80"
                  }`}
                >
                  {chip.label}
                </button>
              ))}
            </div>
          </EntityFilterBar>
        }
      >
        <EntityDataTable
          colSpan={4}
          state={listState}
          mobile={mobileList}
          header={
            <TableHeader>
              <TableRow className={entityTableHeaderRowClass}>
                <TableHead
                  className={`${entityTableCellClass} ${entityTableStartEdgeCellClass}`}
                >
                  {t("move.item")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("move.location")}
                </TableHead>
                <TableHead className={entityTableCellClass}>
                  {t("move.quantity")}
                </TableHead>
                <TableHead
                  className={`${entityTableCellClass} ${entityTableEndEdgeCellClass}`}
                >
                  {t("nav.alerts")}
                </TableHead>
              </TableRow>
            </TableHeader>
          }
        >
          {rows.map((row) => (
            <TableRow key={row.key}>
              <TableCell
                className={`${entityTableCellClass} ${entityTableStartEdgeCellClass}`}
              >
                <div className="flex items-center gap-3">
                  <ItemThumb imageSlug={row.imageSlug} size={32} />
                  <span className="font-medium text-foreground">
                    {row.item}
                  </span>
                </div>
              </TableCell>
              <TableCell
                className={`${entityTableCellClass} text-muted-foreground`}
              >
                {row.location}
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <DataValue
                  value={row.qty}
                  locale={localeToBcp47(locale)}
                  format={{ maximumFractionDigits: 10 }}
                  className={`font-semibold tabular-nums ${
                    row.severity === "critical"
                      ? "text-primary"
                      : "text-foreground"
                  }`}
                />
              </TableCell>
              <TableCell
                className={`${entityTableCellClass} ${entityTableEndEdgeCellClass}`}
              >
                {row.severity ? (
                  <span
                    className={`text-xs font-semibold uppercase tracking-wide ${
                      row.severity === "critical"
                        ? "text-destructive"
                        : "text-muted-foreground"
                    }`}
                  >
                    {row.severity === "critical"
                      ? t("alerts.critical")
                      : t("alerts.approaching")}
                  </span>
                ) : (
                  <span className="text-xs text-muted-foreground">—</span>
                )}
              </TableCell>
            </TableRow>
          ))}
        </EntityDataTable>
      </EntityBrowser>
    </AppShell>
  );
}
