"use client";

import type { NotificationListResult } from "@falak/core/api/generated";
import {
  type InfiniteData,
  useInfiniteQuery,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";
import { usePathname } from "next/navigation";
import { useEffect, useMemo, useRef } from "react";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import {
  markAllItemsRead,
  markItemRead,
  NOTIFICATION_PAGE_SIZE,
  nextNotificationPage,
  unreadCountOf,
} from "../model/notifications";

type Feed = InfiniteData<NotificationListResult>;

/** One feed per organization: switching the organization changes the key. */
export function notificationFeedKey(orgId: string) {
  return [...queryRoots.notifications, orgId, "feed"] as const;
}

/**
 * The member's notifications, unread first, one page at a time. The shell
 * badge and the bell sheet share this query, so the badge needs no second request.
 */
export function useNotificationFeed(orgId: string | null) {
  const result = useInfiniteQuery({
    queryKey: notificationFeedKey(orgId ?? ""),
    queryFn: ({ pageParam }) =>
      opsApi.listMyNotifications({
        page: pageParam,
        page_size: NOTIFICATION_PAGE_SIZE,
      }),
    initialPageParam: 1,
    getNextPageParam: nextNotificationPage,
    enabled: orgId !== null,
  });

  const pages = result.data?.pages;
  const items = useMemo(
    () => (pages ?? []).flatMap((page) => page.items),
    [pages],
  );
  const hasData = pages !== undefined;

  return {
    items,
    unreadCount: pages ? unreadCountOf(pages) : 0,
    status: hasData ? "ready" : result.isError ? "error" : "loading",
    hasMore: result.hasNextPage,
    isLoadingMore: result.isFetchingNextPage,
    loadFailed: hasData && result.isError,
    loadMore: () => void result.fetchNextPage(),
    retry: () => void result.refetch(),
  } as const;
}

/**
 * Refetches the feed on each route change, so a notification that arrived
 * while the member was on another page shows on the next navigation. The
 * first render is skipped: the feed query already loads on mount.
 */
export function useRefreshFeedOnNavigation(orgId: string | null) {
  const pathname = usePathname();
  const queryClient = useQueryClient();
  const lastPath = useRef<string | null>(null);
  useEffect(() => {
    const previous = lastPath.current;
    lastPath.current = pathname;
    if (previous === null || previous === pathname || orgId === null) return;
    void queryClient.invalidateQueries({
      queryKey: notificationFeedKey(orgId),
    });
  }, [pathname, orgId, queryClient]);
}

/** Marks one item read and patches the cache, so the row and the badge update at once. */
export function useMarkNotificationRead(orgId: string | null) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => opsApi.markMyNotificationRead(id),
    onSuccess: (item) => {
      const readAt = item.read_at ?? new Date().toISOString();
      queryClient.setQueryData<Feed>(
        notificationFeedKey(orgId ?? ""),
        (old) =>
          old && { ...old, pages: markItemRead(old.pages, item.id, readAt) },
      );
    },
  });
}

/** Marks every notification read and patches the cache to match. */
export function useMarkAllNotificationsRead(orgId: string | null) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => opsApi.markAllMyNotificationsRead(),
    onSuccess: () => {
      const readAt = new Date().toISOString();
      queryClient.setQueryData<Feed>(
        notificationFeedKey(orgId ?? ""),
        (old) => old && { ...old, pages: markAllItemsRead(old.pages, readAt) },
      );
    },
  });
}
