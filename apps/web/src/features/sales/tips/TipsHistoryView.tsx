"use client";

import type { TipPayout } from "@falak/core/api/generated";
import { EmptyState, Row, RowList, Skeleton } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { formatDateTime } from "../../../shared/format-date";
import { useTipPayouts } from "../api/tips";

/** Recent tip payout history for one site (`sales.tips.payout`). */
export function TipsHistoryView({
  siteId,
  enabled,
}: {
  siteId: string;
  enabled: boolean;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const payouts = useTipPayouts(siteId, enabled);
  const showSkeleton = useDelayedLoading(payouts.isLoading, SKELETON_DELAY_MS);

  const splitModeLabel = (mode: TipPayout["split_mode"]) =>
    mode === "equal"
      ? t("tipsSplitEqual")
      : mode === "hours"
        ? t("tipsSplitHours")
        : t("tipsSplitDirect");

  const kindLabel = (kind: TipPayout["kind"]) =>
    kind === "food" ? t("tipsKindFood") : t("tipsKindCash");

  if (showSkeleton) {
    return (
      <div className="flex flex-col gap-3">
        <Skeleton className="w-full" />
        <Skeleton className="w-full" />
        <Skeleton className="w-full" />
      </div>
    );
  }

  if (payouts.isError) {
    return (
      <InlineLoadError
        message={t("tipsHistoryLoadError")}
        onRetry={() => void payouts.refetch()}
      />
    );
  }

  const items = payouts.data ?? [];
  if (items.length === 0) {
    return <EmptyState title={t("tipsHistoryEmpty")} />;
  }

  return (
    <RowList variant="flush">
      {items.map((item) => {
        const metaParts = [
          splitModeLabel(item.split_mode),
          kindLabel(item.kind),
          localizeDigits(
            t("tipsCount").replace("{n}", String(item.lines.length)),
          ),
        ];
        if (item.period) {
          metaParts.push(localizeDigits(item.period));
        }
        return (
          <Row
            key={item.id}
            trailing={
              <span className="inline-flex items-baseline gap-1">
                <PriceValue
                  amount={minorUnitsToToman(String(item.total_minor))}
                  locale={locale}
                />
                <span className="text-xs text-muted-foreground">
                  {t("toman")}
                </span>
              </span>
            }
          >
            <div className="flex flex-col gap-0.5">
              <span className="text-sm font-medium text-foreground">
                {formatDateTime(item.created_at, locale)}
              </span>
              <span className="text-xs text-muted-foreground">
                {metaParts.join(" · ")}
              </span>
            </div>
          </Row>
        );
      })}
    </RowList>
  );
}
