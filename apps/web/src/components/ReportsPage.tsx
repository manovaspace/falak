"use client";

import { Button } from "@manovaspace/ui";
import { useState } from "react";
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
  onBack?: () => void;
  onOpenTransaction?: (id: string) => void;
};

export default function ReportsPage({ onBack: _onBack }: ReportsPageProps) {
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
          <Icon name="chevron" className="-scale-x-100 rtl:scale-x-100" />
        </button>

        <strong className="text-sm font-semibold text-foreground">
          {formatPeriodTitle(selected, period.mode, locale)}
        </strong>

        <button
          type="button"
          className="touch-target p-2 rounded-lg hover:bg-surface-sunken border border-border text-foreground transition-colors cursor-pointer disabled:opacity-40 disabled:pointer-events-none disabled:hover:bg-transparent"
          disabled={!canGoNext}
          onClick={() =>
            selectPeriod(nextPeriod(selected, period.mode, locale))
          }
          aria-label={t("nextPeriod")}
          title={t("nextPeriod")}
        >
          <Icon name="chevron" className="rtl:-scale-x-100" />
        </button>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-3">
        {chartedActions.map((action) => {
          const meta = actionMeta[action];
          const count = totalCounts[action];
          return (
            <div
              key={action}
              className="min-w-0 bg-card p-3 rounded-xl border border-border flex flex-col gap-1 shadow-xs"
            >
              <div className="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground font-medium">
                <span
                  className={`size-2 shrink-0 rounded-full chart-dot chart-tone--${meta.tone}`}
                />
                <span className="truncate">{t(action)}</span>
              </div>
              <span className="text-lg font-bold text-foreground tabular-nums">
                {localizeDigits(String(count))}
              </span>
            </div>
          );
        })}
      </div>

      {grandTotal === 0 ? (
        // A compact empty state: the chart's own empty panel is a tall block.
        <section
          className="report-card"
          aria-labelledby="activity-chart-heading"
        >
          <div className="report-card__header">
            <h2 id="activity-chart-heading">{t("chartTitle")}</h2>
          </div>
          <p className="py-2 text-center text-sm text-muted-foreground">
            {t("noPeriodActivity")}
          </p>
        </section>
      ) : (
        <ActivityChart
          buckets={chartBuckets}
          labelStep={period.mode === "month" ? 5 : 1}
        />
      )}
    </div>
  );
}
