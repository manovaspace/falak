"use client";

import { EmptyState } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import { actionMeta } from "../../lib/operations";
import {
  type ActionCounts,
  chartedActions,
  sumCounts,
  totalOf,
} from "../../lib/period";

export type ChartBucket = { label: string; counts: ActionCounts };

type ActionTone = (typeof actionMeta)[keyof typeof actionMeta]["tone"];

export const chartToneBg: Record<ActionTone, string> = {
  brand: "bg-primary",
  blue: "bg-tone-blue",
  coral: "bg-tone-coral",
  gold: "bg-tone-gold",
  slate: "bg-tone-slate",
};

type ActivityChartProps = {
  buckets: ChartBucket[];
  /** Shows every Nth label so dense charts stay readable */
  labelStep?: number;
};

export default function ActivityChart({
  buckets,
  labelStep = 1,
}: ActivityChartProps) {
  const { t, localizeDigits } = useI18n();
  const totals = sumCounts(buckets.map((bucket) => bucket.counts));
  const maxTotal = Math.max(
    0,
    ...buckets.map((bucket) => totalOf(bucket.counts)),
  );

  return (
    <section
      className="mb-8 p-5 border border-border rounded-lg bg-card shadow-sm"
      aria-labelledby="activity-chart-heading"
    >
      <div className="flex items-center justify-between mb-4">
        <h2 id="activity-chart-heading" className="m-0 text-base font-semibold">
          {t("chartTitle")}
        </h2>
      </div>
      {maxTotal === 0 ? (
        <EmptyState title={t("noPeriodActivity")} />
      ) : (
        <>
          <p className="-mt-1.5 mb-4 text-xs text-muted-foreground">
            {t("chartHint")}
          </p>
          <ul className="m-0 mb-5 flex list-none flex-wrap gap-x-4 gap-y-2.5 p-0">
            {chartedActions.map((action) => (
              <li
                key={action}
                className="flex items-center gap-2 text-sm font-semibold text-muted-foreground"
              >
                <span
                  className={`size-2.5 shrink-0 rounded-full ${chartToneBg[actionMeta[action].tone]}`}
                />
                <span>{t(action)}</span>
                <strong className="font-extrabold text-foreground">
                  {localizeDigits(String(totals[action]))}
                </strong>
              </li>
            ))}
          </ul>
          <div className="flex h-44 gap-1.5 border-b border-border">
            {buckets.map((bucket, index) => {
              const total = totalOf(bucket.counts);
              const tooltip = chartedActions
                .map(
                  (action) =>
                    `${t(action)}: ${localizeDigits(String(bucket.counts[action]))}`,
                )
                .join(" · ");
              return (
                <div
                  className="flex h-full min-w-0 flex-1 flex-col justify-end"
                  key={index}
                  title={tooltip}
                >
                  <div
                    className="flex w-full flex-col overflow-hidden rounded-t-sm rounded-b-xs"
                    style={{ height: `${(total / maxTotal) * 100}%` }}
                  >
                    {chartedActions.map((action) => (
                      <span
                        key={action}
                        className={`min-h-0 grow-0 shrink-0 basis-0 ${chartToneBg[actionMeta[action].tone]}`}
                        style={{ flexGrow: bucket.counts[action] }}
                      />
                    ))}
                  </div>
                </div>
              );
            })}
          </div>
          <div className="mt-2 flex gap-1.5" aria-hidden="true">
            {buckets.map((bucket, index) => (
              <span
                key={index}
                className="min-w-0 flex-1 whitespace-nowrap text-center text-xs font-semibold text-muted-foreground"
              >
                {index % labelStep === 0 ? bucket.label : ""}
              </span>
            ))}
          </div>
        </>
      )}
    </section>
  );
}
