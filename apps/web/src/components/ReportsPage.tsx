"use client";

import { useState } from "react";
import { useI18n } from "../lib/i18n";
import { actionMeta } from "../lib/operations";
import {
  type ActionCounts,
  chartedActions,
  countActions,
  formatPeriodTitle,
  formatSubPeriodLabel,
  nextPeriod,
  type Period,
  type PeriodMode,
  type PeriodSelection,
  periodOf,
  previousPeriod,
  subPeriods,
  totalOf,
  transactionsIn,
} from "../lib/period";
import type { Store } from "../lib/store";
import ActivityChart, { type ChartBucket } from "./ActivityChart";
import Icon from "./Icon";
import { IconButton, PageTitle } from "./ui";

const periodModes: PeriodMode[] = ["day", "week", "month"];

const periodModeKeys = {
  day: "daily",
  week: "weekly",
  month: "monthly",
} as const;

export type ReportsPageProps = {
  store: Store;
  onBack: () => void;
  onOpenTransaction?: (id: string) => void;
};

export default function ReportsPage({ store, onBack }: ReportsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [period, setPeriod] = useState<PeriodSelection>(() => ({
    mode: "week",
    anchor: Date.now(),
  }));

  const selected = periodOf(new Date(period.anchor), period.mode, locale);
  const canGoNext = selected.end.getTime() <= Date.now();
  const inPeriod = transactionsIn(store.transactions, selected);

  const selectPeriod = (next: Period) =>
    setPeriod({ mode: period.mode, anchor: next.start.getTime() });

  const chartBuckets: ChartBucket[] = subPeriods(selected, period.mode).map(
    (bucket) => ({
      label: formatSubPeriodLabel(bucket, period.mode, locale),
      counts: countActions(transactionsIn(inPeriod, bucket)),
    }),
  );

  const totalCounts: ActionCounts = countActions(inPeriod);
  const grandTotal = totalOf(totalCounts);

  return (
    <div className="page space-y-4 max-w-5xl mx-auto px-4 py-6">
      <PageTitle
        title={t("reports")}
        subtitle={`${localizeDigits(String(grandTotal))} ${t("transactions")}`}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />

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
          className="p-2 rounded-lg hover:bg-surface-sunken border border-border text-foreground transition-colors cursor-pointer"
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
          className="p-2 rounded-lg hover:bg-surface-sunken border border-border text-foreground transition-colors cursor-pointer disabled:opacity-30 disabled:pointer-events-none"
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
              <span className="text-lg font-bold text-foreground font-mono">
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
