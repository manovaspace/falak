"use client";

import { InfiniteScrollTrigger, Row, RowList } from "@manovaspace/ui";
import Icon, { type IconName } from "../components/Icon";
import { InlineLoadError } from "../components/InlineLoadError";
import { LoadingSpinner } from "../components/loading/LoadingSpinner";
import { ToneIcon } from "../components/ToneIcon";
import type { AlertStatus, useStockAlertItems } from "../features/inventory";
import { useI18n } from "../lib/i18n";
import type { InventoryFilter } from "../lib/store";
import { formatNumber } from "../shared/format";

type StockSource = ReturnType<typeof useStockAlertItems>;

const alertGroups: {
  filter: AlertStatus;
  title: "outOfStockItems" | "lowStockItems";
  icon: IconName;
  tone: "coral" | "gold";
}[] = [
  {
    filter: "out",
    title: "outOfStockItems",
    icon: "close",
    tone: "coral",
  },
  {
    filter: "low",
    title: "lowStockItems",
    icon: "warning",
    tone: "gold",
  },
];

type StockAlertsSectionProps = {
  /** Out-of-stock and low-stock queries, owned by the caller so it can count them. */
  sources: Record<AlertStatus, StockSource>;
  onOpenInventory: (filter: InventoryFilter) => void;
};

/**
 * Out-of-stock items first, then low-stock items, one page at a time. Each
 * group header opens the inventory list with its filter. Renders nothing
 * when both groups are empty; the caller shows the empty state.
 */
export default function StockAlertsSection({
  sources,
  onOpenInventory,
}: StockAlertsSectionProps) {
  const { locale, t, localizeDigits } = useI18n();
  const groups = alertGroups.map((group) => ({
    ...group,
    source: sources[group.filter],
  }));

  const loading = groups.some(({ source }) => source.status === "loading");
  const failed = groups.some(({ source }) => source.status === "error");
  const loadMoreFailed = groups.some(({ source }) => source.loadFailed);
  const hasMore = groups.some(({ source }) => source.hasMore);
  const loadingMore = groups.some(({ source }) => source.isLoadingMore);

  const retry = () => {
    for (const { source } of groups) {
      if (source.status === "error") source.retry();
    }
  };
  const loadMore = () => {
    const next = groups.find(({ source }) => source.hasMore);
    next?.source.loadMore();
  };

  return (
    <section className="space-y-4">
      {failed && (
        <InlineLoadError message={t("listLoadFailed")} onRetry={retry} />
      )}

      {loading && (
        <div className="flex justify-center py-6">
          <LoadingSpinner />
        </div>
      )}

      {groups.map(({ filter, title, icon, tone, source }) => {
        if (source.total === 0) return null;
        return (
          <RowList key={filter} variant="inset">
            <Row
              chevron
              className="cursor-pointer"
              onPress={() => onOpenInventory(filter)}
              leading={
                <ToneIcon tone={tone}>
                  <Icon name={icon} />
                </ToneIcon>
              }
            >
              <strong className="block truncate text-sm font-semibold">
                {t(title)} · {localizeDigits(String(source.total))}
              </strong>
            </Row>
            {source.items.map((item) => (
              <Row key={item.id}>
                <div className="flex min-w-0 items-center justify-between gap-3">
                  <span className="min-w-0 truncate text-sm text-foreground">
                    {item.name[locale]}
                  </span>
                  {item.stock !== undefined && (
                    <span className="shrink-0 text-sm font-semibold tabular-nums text-foreground">
                      {formatNumber(item.stock, locale)}
                    </span>
                  )}
                </div>
              </Row>
            ))}
          </RowList>
        );
      })}

      {hasMore && (
        <InfiniteScrollTrigger
          hasMore={hasMore}
          loading={loadingMore}
          failed={loadMoreFailed}
          onLoadMore={loadMore}
          loadMoreLabel={t("showMore")}
          retryLabel={t("retry")}
          loadingLabel={t("loading")}
        />
      )}
    </section>
  );
}
