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
    <section className="report-card" aria-labelledby="activity-chart-heading">
      <div className="report-card__header">
        <h2 id="activity-chart-heading">{t("chartTitle")}</h2>
      </div>
      {maxTotal === 0 ? (
        <EmptyState title={t("noPeriodActivity")} />
      ) : (
        <>
          <p className="chart-hint">{t("chartHint")}</p>
          <ul className="chart-legend">
            {chartedActions.map((action) => (
              <li key={action}>
                <span
                  className={`chart-dot chart-tone--${actionMeta[action].tone}`}
                />
                <span>{t(action)}</span>
                <strong>{localizeDigits(String(totals[action]))}</strong>
              </li>
            ))}
          </ul>
          <div className="chart-plot">
            {buckets.map((bucket, index) => {
              const total = totalOf(bucket.counts);
              const tooltip = chartedActions
                .map(
                  (action) =>
                    `${t(action)}: ${localizeDigits(String(bucket.counts[action]))}`,
                )
                .join(" · ");
              return (
                <div className="chart-column" key={index} title={tooltip}>
                  <div
                    className="chart-stack"
                    style={{ height: `${(total / maxTotal) * 100}%` }}
                  >
                    {chartedActions.map((action) => (
                      <span
                        key={action}
                        className={`chart-segment chart-tone--${actionMeta[action].tone}`}
                        style={{ flexGrow: bucket.counts[action] }}
                      />
                    ))}
                  </div>
                </div>
              );
            })}
          </div>
          <div className="chart-labels" aria-hidden="true">
            {buckets.map((bucket, index) => (
              <span key={index}>
                {index % labelStep === 0 ? bucket.label : ""}
              </span>
            ))}
          </div>
        </>
      )}
    </section>
  );
}
