"use client";

import { Button } from "@manovaspace/ui";
import { useState } from "react";
import { countLabel } from "../lib/count-label";
import { countsByColumn, useMovementSummary } from "../lib/data/reports";
import { useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import {
  type ActionCounts,
  chartedActions,
  formatPeriodTitle,
  formatSubPeriodLabel,
  nextPeriod,
  type Period,
  type PeriodMode,
  type PeriodSelection,
  periodOf,
  previousPeriod,
  subPeriods,
  sumCounts,
  totalOf,
} from "../lib/period";
import type { Store } from "../lib/store";
import ActivityChart, { type ChartBucket } from "./ActivityChart";
import Icon from "./Icon";
import { ReportsSkeleton } from "./loading/Skeletons";

const periodModes: PeriodMode[] = ["day", "week", "month"];

const periodModeKeys = {
  day: "daily",
  week: "weekly",
  month: "monthly",
} as const;

export type ReportsPageProps = {
  store: Store;
  onBack?: () => void;
  onOpenTransaction?: (id: string) => void;
};

export default function ReportsPage({
  store: _store,
  onBack: _onBack,
}: ReportsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [period, setPeriod] = useState<PeriodSelection>(() => ({
    mode: "week",
    anchor: Date.now(),
  }));

  const selected = periodOf(new Date(period.anchor), period.mode, locale);
  const canGoNext = selected.end.getTime() <= Date.now();
  const columns = subPeriods(selected, period.mode);
  const summary = useMovementSummary(
    selected,
    period.mode === "day" ? "3h" : "day",
  );
  const columnCounts = countsByColumn(summary.data, columns);

  const selectPeriod = (next: Period) =>
    setPeriod({ mode: period.mode, anchor: next.start.getTime() });

  const chartBuckets: ChartBucket[] = columns.map((bucket, index) => ({
    label: formatSubPeriodLabel(bucket, period.mode, locale),
    counts: columnCounts[index] as ActionCounts,
  }));

  const totalCounts: ActionCounts = sumCounts(columnCounts);
  const grandTotal = totalOf(totalCounts);

  if (summary.isLoading && !summary.data) {
    return <ReportsSkeleton />;
  }

  return (
    <div className="page space-y-4 max-w-5xl mx-auto px-4 py-6">
      <div className="flex items-center justify-between text-xs text-muted-foreground font-medium">
        <span>
          {localizeDigits(String(grandTotal))}{" "}
          {countLabel("operation", grandTotal, t)}
        </span>
      </div>

      {summary.isError ? (
        <div
          role="alert"
          className="flex items-center justify-between gap-3 rounded-xl border border-border bg-card p-3 text-sm"
        >
          <span>{t("reportLoadFailed")}</span>
          <Button variant="outline" onClick={() => void summary.refetch()}>
            {t("retry")}
          </Button>
        </div>
      ) : null}

      <div className="segmented-control">
        {periodModes.map((mode) => (
          <button
            key={mode}
            type="button"
            className={mode === period.mode ? "is-active" : ""}
            aria-pressed={mode === period.mode}
            onClick={() => setPeriod({ ...period, mode })}
          >
            {t(periodModeKeys[mode])}
          </button>
        ))}
      </div>

      <div className="flex items-center justify-between gap-3 bg-card p-3 rounded-xl border border-border shadow-xs">
        <button
          type="button"
          className="touch-target p-2 rounded-lg hover:bg-surface-sunken border border-border text-foreground transition-colors cursor-pointer"
          onClick={() =>
            selectPeriod(previousPeriod(selected, period.mode, locale))
          }
          aria-label={t("previousPeriod")}
          title={t("previousPeriod")}
        >
          <Icon name="back" />
        </button>

        <strong className="text-sm font-semibold text-foreground">
          {formatPeriodTitle(selected, period.mode, locale)}
        </strong>

        <button
          type="button"
          className="touch-target p-2 rounded-lg hover:bg-surface-sunken border border-border text-foreground transition-colors cursor-pointer disabled:opacity-30 disabled:pointer-events-none"
          disabled={!canGoNext}
          onClick={() =>
            selectPeriod(nextPeriod(selected, period.mode, locale))
          }
          aria-label={t("nextPeriod")}
          title={t("nextPeriod")}
        >
          <Icon name="chevron" />
        </button>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-3">
        {chartedActions.map((action) => {
          const meta = actionMeta[action];
          const count = totalCounts[action];
          return (
            <div
              key={action}
              className="bg-card p-3 rounded-xl border border-border flex flex-col gap-1 shadow-xs"
            >
              <div className="flex items-center gap-1.5 text-xs text-muted-foreground font-medium">
                <span
                  className={`size-2 rounded-full chart-dot chart-tone--${meta.tone}`}
                />
                <span>{t(action)}</span>
              </div>
              <span className="text-lg font-bold text-foreground tabular-nums">
                {localizeDigits(String(count))}
              </span>
            </div>
          );
        })}
      </div>

      <ActivityChart
        buckets={chartBuckets}
        labelStep={period.mode === "month" ? 5 : 1}
      />
    </div>
  );
}
