"use client";

import { DataValue, Skeleton } from "@manovaspace/ui";
import { Progress } from "@manovaspace/ui/experimental";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { useSessionPlan } from "../../../lib/auth";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { planName } from "../../../lib/plan";
import { formatNumber } from "../../../shared/format";
import { usePlanStatus } from "../api/plan";
import {
  formatStorage,
  type MeterLevel,
  meterLevel,
  meterRatio,
  type PlanMeter,
} from "../model/plan";
import { ModulesSection } from "./ModulesSection";

const METER_LABEL_KEY = {
  seats: "planMeterSeats",
  active_items: "planMeterActiveItems",
  expenses_per_month: "planMeterExpenses",
  storage_bytes: "planMeterStorage",
} as const satisfies Record<PlanMeter["meter"], MessageKey>;

/** Bar fill colour per level; the indicator is a descendant of the root. */
const BAR_TONE: Record<MeterLevel, string> = {
  unlimited: "",
  ok: "",
  near: "[&_[data-slot=progress-indicator]]:bg-status-warning",
  full: "[&_[data-slot=progress-indicator]]:bg-destructive",
};

/** The plan page: the current plan as a section heading, then one card with a row per meter. */
export function PlanPage() {
  const { locale, t } = useI18n();
  const name = planName(useSessionPlan(), locale);
  const status = usePlanStatus();
  const cardClass = "overflow-hidden rounded-xl border border-border bg-card";

  return (
    <div className="page !pt-1 !pb-28 lg:!pb-4">
      <section className="mx-auto grid max-w-2xl gap-3">
        <h2 className="m-0 text-sm font-semibold text-foreground">
          {name ? t("planCurrent").replace("{plan}", name) : t("planNone")}
        </h2>

        {status.isError ? (
          <InlineLoadError
            message={t("planLoadFailed")}
            onRetry={() => void status.refetch()}
          />
        ) : status.isPending ? (
          <ul className={`${cardClass} divide-y divide-border`}>
            {[0, 1, 2, 3].map((key) => (
              <li key={key} className="px-4 py-3">
                <Skeleton className="h-12 w-full" />
              </li>
            ))}
          </ul>
        ) : (
          <ul className={`${cardClass} divide-y divide-border`}>
            {status.data.meters.map((meter) => (
              <li key={meter.meter}>
                <MeterRow meter={meter} />
              </li>
            ))}
          </ul>
        )}
      </section>

      <ModulesSection />
    </div>
  );
}

function MeterRow({ meter }: { meter: PlanMeter }) {
  const { locale, t } = useI18n();
  const level = meterLevel(meter.used, meter.limit);
  const label = t(METER_LABEL_KEY[meter.meter]);
  const dir = locale === "fa" ? "rtl" : "ltr";

  const formatAmount = (value: number): string => {
    if (meter.meter !== "storage_bytes") return formatNumber(value, locale);
    const { amount, unit } = formatStorage(value, locale);
    return `${amount} ${t(unit === "GB" ? "planUnitGb" : "planUnitMb")}`;
  };

  return (
    <div className="grid gap-2 px-4 py-3">
      <div className="flex items-start justify-between gap-3">
        <p className="m-0 min-w-0 text-sm font-medium text-foreground">
          {label}
        </p>
        <div className="shrink-0 text-end">
          <DataValue
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            dir={dir}
            className="block text-sm font-semibold text-foreground"
          >
            {formatAmount(meter.used)}
          </DataValue>
          <p className="m-0 text-xs text-muted-foreground">
            {meter.limit === null
              ? t("planUnlimited")
              : t("planLimitOf").replace("{limit}", formatAmount(meter.limit))}
          </p>
        </div>
      </div>

      {level !== "unlimited" && (
        <>
          <Progress
            aria-label={label}
            value={meterRatio(meter.used, meter.limit) * 100}
            className={BAR_TONE[level]}
          />
          {level === "near" ? (
            <p className="m-0 text-xs text-status-warning">
              {t("planNearLimit")}
            </p>
          ) : null}
          {level === "full" ? (
            <p className="m-0 text-xs text-destructive">
              {t("planLimitReached")}
            </p>
          ) : null}
        </>
      )}
    </div>
  );
}
