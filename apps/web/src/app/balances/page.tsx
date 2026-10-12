"use client";

import type { OpsApiClient } from "@fryto/ops-core";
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
import { useEffect, useMemo, useState } from "react";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName } from "@/i18n";
import { localeToBcp47 } from "@/lib/locale-tag";

type InventoryBalance = Awaited<
  ReturnType<OpsApiClient["listBalances"]>
>["items"][number];

type BalanceFilter = "all" | "critical" | "approaching" | "ok";

export default function BalancesPage() {
  const { state, ready, error: providerError, listBalances } = useOps();
  const t = useT();
  const { locale } = useLocale();

  const [searchQuery, setSearchQuery] = useState("");
  const [filter, setFilter] = useState<BalanceFilter>("all");
  const [page, setPage] = useState(1);
  const [balanceRows, setBalanceRows] = useState<InventoryBalance[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setLoadError(null);
    void listBalances({
      page,
      page_size: 50,
      ...(searchQuery ? { q: searchQuery } : {}),
      ...(filter !== "all" ? { status: filter } : {}),
    })
      .then((result) => {
        if (active) {
          setBalanceRows(result.items);
          setTotal(result.total);
        }
      })
      .catch((cause: unknown) => {
        if (active) {
          setLoadError(
            cause instanceof Error ? cause.message : "Unable to load balances",
          );
          setBalanceRows([]);
          setTotal(0);
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [listBalances, page, searchQuery, filter]);

  const rows = useMemo(() => {
    const itemById = new Map(state.items.map((item) => [item.id, item]));
    const locationNames = new Map(
      state.locations.map((location) => [location.id, location.name]),
    );
    return balanceRows.map((row) => {
      const item = itemById.get(row.item_id);
      return {
        key: `${row.item_id}:${row.location_id}`,
        item: item
          ? displayItemName(item, locale)
          : row.item_name_en || row.item_id,
        imageSlug: item?.imageSlug,
        location: locationNames.get(row.location_id) ?? row.location_id,
        qty: row.current_stock,
        severity:
          row.current_stock <= row.min_threshold
            ? ("critical" as const)
            : row.warn_threshold != null &&
                row.current_stock <= row.warn_threshold
              ? ("approaching" as const)
              : undefined,
      };
    });
  }, [state.items, state.locations, balanceRows, locale]);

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
    isLoading: !ready || loading,
    isError: loadError !== null,
    isEmpty: rows.length === 0,
    hasActiveFilters,
    loadErrorMessage: loadError ?? providerError ?? "",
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
              onValueChange={(value) => {
                setPage(1);
                setSearchQuery(value);
              }}
              onClear={() => {
                setPage(1);
                setSearchQuery("");
              }}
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
                    label: t("alerts.critical"),
                  },
                  {
                    id: "approaching" as BalanceFilter,
                    label: t("alerts.approaching"),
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
                  onClick={() => {
                    setPage(1);
                    setFilter(chip.id);
                  }}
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
        <div className="flex items-center justify-between gap-3 py-3">
          <span className="text-sm text-muted-foreground">
            {page} / {Math.max(1, Math.ceil(total / 50))}
          </span>
          <div className="flex gap-2">
            <button
              type="button"
              aria-label={t("wizard.back")}
              className="rounded-md border border-border px-3 py-2 text-sm disabled:opacity-50"
              disabled={page <= 1 || loading}
              onClick={() => setPage((value) => value - 1)}
            >
              ‹
            </button>
            <button
              type="button"
              aria-label={t("wizard.next")}
              className="rounded-md border border-border px-3 py-2 text-sm disabled:opacity-50"
              disabled={page >= Math.ceil(total / 50) || loading}
              onClick={() => setPage((value) => value + 1)}
            >
              ›
            </button>
          </div>
        </div>
      </EntityBrowser>
    </AppShell>
  );
}
