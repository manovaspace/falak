"use client";

import type { OpsApiClient } from "@fryto/ops-core";
import { DataValue } from "@manovaspace/ui";
import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName } from "@/i18n";

type InventoryBalance = Awaited<
  ReturnType<OpsApiClient["listBalances"]>
>["items"][number];

export default function AlertsPage() {
  const { state, ready, error: providerError, listBalances } = useOps();
  const t = useT();
  const { locale } = useLocale();

  const [balances, setBalances] = useState<InventoryBalance[]>([]);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(null);
    void listBalances({ page, page_size: 50, status: "alert" })
      .then((result) => {
        if (active) {
          setBalances(result.items);
          setTotal(result.total);
        }
      })
      .catch((cause: unknown) => {
        if (active) {
          setBalances([]);
          setTotal(0);
          setError(
            cause instanceof Error ? cause.message : "Unable to load alerts",
          );
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [listBalances, page]);

  const rows = useMemo(() => {
    const itemById = new Map(state.items.map((i) => [i.id, i]));
    const locName = new Map(state.locations.map((l) => [l.id, l.name]));
    return balances.map((row) => {
      const item = itemById.get(row.item_id);
      const critical = row.current_stock <= row.min_threshold;
      return {
        id: `${row.item_id}:${row.location_id}`,
        severity: critical ? ("critical" as const) : ("approaching" as const),
        item: item
          ? displayItemName(item, locale)
          : row.item_name_en || row.item_id,
        imageSlug: item?.imageSlug,
        location: locName.get(row.location_id) ?? row.location_id,
        current: row.current_stock,
        min: row.min_threshold,
        warn: row.warn_threshold,
      };
    });
  }, [state.items, state.locations, balances, locale]);

  return (
    <AppShell>
      <p className="text-sm text-muted-foreground">{t("alerts.intro")}</p>

      {error || (providerError && !ready) ? (
        <p className="text-sm text-destructive" role="alert">
          {error ?? providerError}
        </p>
      ) : !ready || loading ? (
        <p className="text-muted-foreground">{t("common.loading")}</p>
      ) : rows.length === 0 ? (
        <p className="text-muted-foreground">{t("alerts.empty")}</p>
      ) : (
        <ul className="divide-y divide-border">
          {rows.map(
            ({
              id,
              severity,
              item,
              imageSlug,
              location,
              min,
              warn,
              current,
            }) => (
              <li
                key={id}
                className="flex items-center justify-between gap-3 py-3"
              >
                <div className="flex min-w-0 items-center gap-3">
                  <ItemThumb imageSlug={imageSlug} size={40} />
                  <div className="min-w-0 space-y-1">
                    <p className="font-medium text-foreground">{item}</p>
                    <p className="text-sm text-muted-foreground">
                      {t("alerts.scopeLocation", { location })}
                    </p>
                    <p className="text-xs text-muted-foreground">
                      {t("alerts.thresholds", {
                        min: min !== undefined ? String(min) : "—",
                        warn: warn !== undefined ? String(warn) : "—",
                      })}
                    </p>
                  </div>
                </div>
                <div className="shrink-0 text-end">
                  <p
                    className={[
                      "text-xs font-semibold uppercase tracking-wide",
                      severity === "critical"
                        ? "text-primary"
                        : "text-foreground",
                    ].join(" ")}
                  >
                    {severity === "critical"
                      ? t("alerts.critical")
                      : t("alerts.approaching")}
                  </p>
                  <p
                    className={[
                      "text-lg font-semibold tabular-nums",
                      severity === "critical"
                        ? "text-primary"
                        : "text-foreground",
                    ].join(" ")}
                  >
                    <DataValue
                      value={current}
                      locale={locale === "fa" ? "fa-IR" : "en-US"}
                    />
                  </p>
                </div>
              </li>
            ),
          )}
        </ul>
      )}

      {total > 50 ? (
        <div className="flex items-center justify-between gap-3 py-3">
          <span className="text-sm text-muted-foreground">
            {page} / {Math.ceil(total / 50)}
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
      ) : null}

      <p className="text-sm text-muted-foreground">
        <Link href="/catalog" className="text-primary underline">
          {t("alerts.managePars")}
        </Link>
      </p>
    </AppShell>
  );
}
