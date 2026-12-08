"use client";

import { useStockAlerts } from "../../inventory";
import { badgeTotal } from "../model/notifications";
import {
  useNotificationFeed,
  useRefreshFeedOnNavigation,
} from "./notifications";

/**
 * The bell badge: unread notifications plus stock alerts when that source is
 * enabled. Null hides the badge. The feed refreshes on each route change.
 */
export function useNotificationBadge(
  orgId: string | null,
  stockEnabled: boolean,
): number | null {
  const feed = useNotificationFeed(orgId);
  const stock = useStockAlerts(stockEnabled);
  useRefreshFeedOnNavigation(orgId);
  return badgeTotal(feed, {
    enabled: stockEnabled,
    status: stock.status,
    total: stock.total,
  });
}
