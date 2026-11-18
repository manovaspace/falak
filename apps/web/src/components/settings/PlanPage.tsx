"use client";

import { DataValue, Skeleton } from "@manovaspace/ui";
import { Progress } from "@manovaspace/ui/experimental";
import { useSessionPlan } from "../../lib/auth";
import {
  formatStorage,
  type MeterLevel,
  meterLevel,
  meterRatio,
  type PlanMeter,
  usePlanStatus,
} from "../../lib/data/plan";
import { formatNumber } from "../../lib/format";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { planName } from "../../lib/plan";
import { InlineLoadError } from "../InlineLoadError";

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

export function PlanPage() {
  const { locale, t } = useI18n();
  const name = planName(useSessionPlan(), locale);
  const status = usePlanStatus();

  return (
    <section className="mx-auto max-w-2xl space-y-3">
      <p className="text-base font-medium text-foreground">
        {name ? t("planCurrent").replace("{plan}", name) : t("planNone")}
      </p>

      {status.isError ? (
        <InlineLoadError
          message={t("planLoadFailed")}
          onRetry={() => void status.refetch()}
        />
      ) : status.isPending ? (
        <ul className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          {[0, 1, 2, 3].map((key) => (
            <li key={key}>
              <Skeleton className="h-24 w-full rounded-xl" />
            </li>
          ))}
        </ul>
      ) : (
        <ul className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          {status.data.meters.map((meter) => (
            <li key={meter.meter}>
              <MeterCard meter={meter} />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

function MeterCard({ meter }: { meter: PlanMeter }) {
  const { locale, t } = useI18n();
  const level = meterLevel(meter.used, meter.limit);
  const label = t(METER_LABEL_KEY[meter.meter]);
  const dir = locale === "fa" ? "rtl" : "ltr";

  const formatAmount = (value: number): string => {
    if (meter.meter !== "storage_bytes") return formatNumber(value, locale);
    const { amount, unit } = formatStorage(value, locale);
    return `${amount} ${t(unit === "GB" ? "planUnitGb" : "planUnitMb")}`;
  };

  const usage =
    meter.limit === null
      ? formatAmount(meter.used)
      : t("planUsage")
          .replace("{used}", formatAmount(meter.used))
          .replace("{limit}", formatAmount(meter.limit));

  return (
    <div className="space-y-1.5 rounded-xl border border-border bg-card p-4">
      <p className="text-sm font-medium text-foreground">{label}</p>
      <DataValue
        locale={locale === "fa" ? "fa-IR" : "en-US"}
        dir={dir}
        className="block text-base font-semibold text-foreground"
      >
        {usage}
      </DataValue>

      {level === "unlimited" ? (
        <p className="text-xs text-muted-foreground">{t("planUnlimited")}</p>
      ) : (
        <>
          <Progress
            aria-label={label}
            value={meterRatio(meter.used, meter.limit) * 100}
            className={`mt-2 ${BAR_TONE[level]}`}
          />
          {level === "near" ? (
            <p className="text-xs text-status-warning">{t("planNearLimit")}</p>
          ) : null}
          {level === "full" ? (
            <p className="text-xs text-destructive">{t("planLimitReached")}</p>
          ) : null}
        </>
      )}
    </div>
  );
}
