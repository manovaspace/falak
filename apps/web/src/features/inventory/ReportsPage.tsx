"use client";

import { Button, SegmentedControl } from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../components/Icon";
import { ReportsSkeleton } from "../../components/loading/Skeletons";
import { useI18n } from "../../lib/i18n";
import { actionMeta } from "../../lib/operations";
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
} from "../../lib/period";
import ActivityChart, { type ChartBucket, chartToneBg } from "./ActivityChart";
import { useMovementSummary } from "./api/reports";
import { countsByColumn } from "./model/reports";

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
    <div className="pt-12 pb-8 max-[35rem]:pt-8 space-y-4 max-w-5xl mx-auto px-4">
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

      {/* min-h-11: kit segments are 28px tall until manovaspace/design-system#132 */}
      <SegmentedControl
        aria-label={t("reportPeriodMode")}
        className="h-auto [&_button]:min-h-11"
        options={periodModes.map((mode) => ({
          value: mode,
          label: t(periodModeKeys[mode]),
        }))}
        value={period.mode}
        onChange={(value) => {
          const mode = periodModes.find((m) => m === value);
          if (mode) setPeriod({ ...period, mode });
        }}
      />

      <div className="flex items-center justify-between gap-3 bg-card p-3 rounded-xl border border-border shadow-xs">
        <Button
          type="button"
          variant="outline"
          size="icon-touch"
          onClick={() =>
            selectPeriod(previousPeriod(selected, period.mode, locale))
          }
          aria-label={t("previousPeriod")}
          title={t("previousPeriod")}
        >
          <Icon name="chevron" className="-scale-x-100 rtl:scale-x-100" />
        </Button>

        <strong className="text-sm font-semibold text-foreground">
          {formatPeriodTitle(selected, period.mode, locale)}
        </strong>

        <Button
          type="button"
          variant="outline"
          size="icon-touch"
          disabled={!canGoNext}
          onClick={() =>
            selectPeriod(nextPeriod(selected, period.mode, locale))
          }
          aria-label={t("nextPeriod")}
          title={t("nextPeriod")}
        >
          <Icon name="chevron" className="rtl:-scale-x-100" />
        </Button>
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
                  className={`size-2.5 shrink-0 rounded-full ${chartToneBg[meta.tone]}`}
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
          className="mb-8 p-5 border border-border rounded-lg bg-card shadow-sm"
          aria-labelledby="activity-chart-heading"
        >
          <div className="flex items-center justify-between mb-4">
            <h2
              id="activity-chart-heading"
              className="m-0 text-base font-semibold"
            >
              {t("chartTitle")}
            </h2>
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
