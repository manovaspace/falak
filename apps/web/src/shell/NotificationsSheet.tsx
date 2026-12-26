"use client";

import type { Notification } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  cn,
  EmptyState,
  InfiniteScrollTrigger,
  Row,
  RowList,
} from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../components/InlineLoadError";
import { LoadingSpinner } from "../components/loading/LoadingSpinner";
import ResponsiveSheet from "../components/Sheet";
import { useStockAlertItems } from "../features/inventory";
import {
  kindMessageKey,
  notificationDiscrepancyId,
  notificationHref,
  titleMessageKey,
  useMarkAllNotificationsRead,
  useMarkNotificationRead,
  useNotificationFeed,
} from "../features/notifications";
import { useI18n } from "../lib/i18n";
import type { InventoryFilter } from "../lib/store";
import { formatDateTime } from "../shared/format-date";
import StockAlertsSection from "./StockAlertsSection";

type NotificationsSheetProps = {
  orgId: string | null;
  /** Phone and tablet slide up from the bottom; the desktop header opens a side drawer. */
  variant: "bottom" | "drawer";
  /** Inventory is enabled and the member holds `inventory.balance.read`. */
  stockEnabled: boolean;
  onClose: () => void;
  onOpenInventory: (filter: InventoryFilter) => void;
  onOpenDiscrepancy?: (id: string) => void;
  onNavigate: (href: string) => void;
};

/**
 * The bell's unified feed. Member notifications come first, then stock alerts
 * when permitted. Tapping a row marks it read and opens its target.
 */
export default function NotificationsSheet({
  orgId,
  variant,
  stockEnabled,
  onClose,
  onOpenInventory,
  onOpenDiscrepancy,
  onNavigate,
}: NotificationsSheetProps) {
  const { t } = useI18n();
  const feed = useNotificationFeed(orgId);
  const markRead = useMarkNotificationRead(orgId);
  const markAll = useMarkAllNotificationsRead(orgId);
  const out = useStockAlertItems("out", stockEnabled);
  const low = useStockAlertItems("low", stockEnabled);
  const [markFailed, setMarkFailed] = useState(false);
  const [allMarked, setAllMarked] = useState(false);

  const stockTotal = out.total + low.total;
  const stockReady = out.status === "ready" && low.status === "ready";
  const stockEmpty = !stockEnabled || (stockReady && stockTotal === 0);
  const showEmpty =
    feed.status === "ready" &&
    feed.items.length === 0 &&
    !feed.hasMore &&
    stockEmpty;

  const openItem = async (item: Notification) => {
    setMarkFailed(false);
    setAllMarked(false);
    if (item.read_at === null) {
      try {
        await markRead.mutateAsync(item.id);
      } catch {
        // The row stays unread and the sheet stays open with the notice.
        setMarkFailed(true);
        return;
      }
    }
    const discrepancyId = notificationDiscrepancyId(item);
    if (discrepancyId !== null && onOpenDiscrepancy) {
      onClose();
      onOpenDiscrepancy(discrepancyId);
      return;
    }
    const href = notificationHref(item);
    if (href === null) return;
    onClose();
    onNavigate(href);
  };

  const markEverythingRead = async () => {
    setMarkFailed(false);
    setAllMarked(false);
    try {
      await markAll.mutateAsync();
      setAllMarked(true);
    } catch {
      setMarkFailed(true);
    }
  };

  return (
    <ResponsiveSheet
      title={t("notificationTitle")}
      onClose={onClose}
      variant={variant}
    >
      {feed.unreadCount > 0 && (
        <div className="mb-3 flex justify-end">
          <Button
            type="button"
            variant="ghost"
            onClick={() => void markEverythingRead()}
            disabled={markAll.isPending}
          >
            {t("notificationMarkAllRead")}
          </Button>
        </div>
      )}

      {markFailed && (
        <Alert variant="destructive" role="alert" className="mb-3">
          <AlertDescription>{t("notificationMarkReadFailed")}</AlertDescription>
        </Alert>
      )}
      {allMarked && (
        <p role="status" className="mb-3 text-sm text-muted-foreground">
          {t("notificationAllMarkedRead")}
        </p>
      )}

      {feed.status === "error" && (
        <InlineLoadError message={t("listLoadFailed")} onRetry={feed.retry} />
      )}

      {feed.status === "loading" && (
        <div className="flex justify-center py-6">
          <LoadingSpinner />
        </div>
      )}

      {feed.status === "ready" && feed.items.length > 0 && (
        <RowList variant="inset" className="mb-4">
          {feed.items.map((item) => (
            <NotificationRow
              key={item.id}
              item={item}
              onOpen={() => void openItem(item)}
            />
          ))}
        </RowList>
      )}

      {feed.status === "ready" && feed.hasMore && (
        <InfiniteScrollTrigger
          hasMore={feed.hasMore}
          loading={feed.isLoadingMore}
          failed={feed.loadFailed}
          onLoadMore={feed.loadMore}
          loadMoreLabel={t("showMore")}
          retryLabel={t("retry")}
          loadingLabel={t("loading")}
        />
      )}

      {stockEnabled && (!stockReady || stockTotal > 0) && (
        <div className="mt-2">
          <p className="mb-2 text-sm font-semibold text-muted-foreground">
            {t("notificationStockAlertsSection")}
          </p>
          <StockAlertsSection
            sources={{ out, low }}
            onOpenInventory={onOpenInventory}
          />
        </div>
      )}

      {showEmpty && (
        <EmptyState
          title={t("notificationEmptyTitle")}
          description={t("notificationEmptyHint")}
        />
      )}
    </ResponsiveSheet>
  );
}

function NotificationRow({
  item,
  onOpen,
}: {
  item: Notification;
  onOpen: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const unread = item.read_at === null;
  const kindKey = kindMessageKey(item.kind);
  const linked =
    notificationHref(item) !== null || notificationDiscrepancyId(item) !== null;
  return (
    <Row
      chevron={linked}
      onPress={onOpen}
      leading={
        unread ? (
          <span
            role="img"
            aria-label={t("notificationUnreadLabel")}
            className="size-2.5 shrink-0 rounded-full bg-primary"
          />
        ) : undefined
      }
    >
      <div className="flex min-w-0 flex-col gap-1">
        {kindKey && (
          <span>
            <Badge variant="outline">{t(kindKey)}</Badge>
          </span>
        )}
        <span
          className={cn(
            "truncate text-sm",
            unread ? "font-semibold text-foreground" : "text-muted-foreground",
          )}
        >
          {t(titleMessageKey(item.title_key))}
        </span>
        <span className="text-xs tabular-nums text-muted-foreground">
          {localizeDigits(formatDateTime(item.created_at, locale))}
        </span>
      </div>
    </Row>
  );
}
