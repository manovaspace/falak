"use client";

import {
  EmptyState,
  InfiniteScrollTrigger,
  Row,
  RowList,
} from "@manovaspace/ui";
import Icon, { type IconName } from "../components/Icon";
import { InlineLoadError } from "../components/InlineLoadError";
import { LoadingSpinner } from "../components/loading/LoadingSpinner";
import ResponsiveSheet from "../components/Sheet";
import { ToneIcon } from "../components/ToneIcon";
import { type AlertStatus, useStockAlertItems } from "../features/inventory";
import { useI18n } from "../lib/i18n";
import type { InventoryFilter } from "../lib/store";
import { formatNumber } from "../shared/format";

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

type AlertsSheetProps = {
  onOpenInventory: (filter: InventoryFilter) => void;
  onClose: () => void;
};

/**
 * Out-of-stock items first, then low-stock items, read from the server one
 * page at a time. Each group header opens the inventory list with its filter.
 */
export default function AlertsSheet({
  onOpenInventory,
  onClose,
}: AlertsSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const sources = {
    out: useStockAlertItems("out"),
    low: useStockAlertItems("low"),
  };
  const groups = alertGroups.map((group) => ({
    ...group,
    source: sources[group.filter],
  }));

  const loading = groups.some(({ source }) => source.status === "loading");
  const failed = groups.some(({ source }) => source.status === "error");
  const loadMoreFailed = groups.some(({ source }) => source.loadFailed);
  const total = groups.reduce((sum, { source }) => sum + source.total, 0);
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
    <ResponsiveSheet
      title={t("alerts")}
      subtitle={t("alertsHint")}
      onClose={onClose}
    >
      {failed && (
        <InlineLoadError message={t("listLoadFailed")} onRetry={retry} />
      )}

      {loading && (
        <div className="flex justify-center py-6">
          <LoadingSpinner />
        </div>
      )}

      {!loading && !failed && total === 0 && (
        <EmptyState title={t("noAlerts")} />
      )}

      {groups.map(({ filter, title, icon, tone, source }) => {
        if (source.total === 0) return null;
        return (
          <RowList key={filter} variant="inset" className="mb-4">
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
    </ResponsiveSheet>
  );
}
