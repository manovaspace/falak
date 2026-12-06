"use client";

import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useInfiniteQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { listStaffUserEvents, type StaffUserEvent } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { staffRequestError } from "../../lib/staff-errors";

const EVENTS_PAGE_SIZE = 25;

interface UserEventsProps {
  userID: string;
}

export function UserEvents({ userID }: UserEventsProps) {
  const { t, locale, localizeDigits } = useI18n();
  const [expandedRow, setExpandedRow] = useState<number | null>(null);
  const dateLocale = locale === "fa" ? "fa-IR" : "en-US";

  const {
    data,
    isPending,
    isError,
    refetch,
    hasNextPage,
    fetchNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery({
    queryKey: ["staff", "user", userID, "events"],
    initialPageParam: "",
    queryFn: async ({ pageParam }) => {
      const res = await listStaffUserEvents({
        path: { id: userID },
        query: {
          page_token: pageParam || undefined,
          page_size: EVENTS_PAGE_SIZE,
        },
      });
      if (res.error || !res.data) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    getNextPageParam: (lastPage) => lastPage.next_page_token || undefined,
    retry: false,
  });

  const events: StaffUserEvent[] =
    data?.pages.flatMap((page) => page.events) ?? [];

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-4 p-6">
        <h2 className="text-base font-bold text-foreground">
          {t("user_events_title")}
        </h2>

        {isPending && (
          <div className="flex flex-col gap-3">
            <Skeleton className="h-20 w-full" />
            <Skeleton className="h-20 w-full" />
          </div>
        )}

        {isError && (
          <div className="flex flex-col items-center gap-3 p-6 text-center">
            <p className="text-sm font-medium text-destructive">
              {t("users_load_failed")}
            </p>
            <Button
              variant="outline"
              size="sm"
              onClick={() => refetch()}
              className="min-h-11 px-3 text-xs"
            >
              {t("retry")}
            </Button>
          </div>
        )}

        {!isPending && !isError && events.length === 0 && (
          <p className="text-sm text-muted-foreground">
            {t("user_events_empty")}
          </p>
        )}

        {!isPending &&
          !isError &&
          events.map((entry) => {
            const isExpanded = expandedRow === entry.id;
            const hasDetails = Object.keys(entry.details ?? {}).length > 0;
            return (
              <div
                key={entry.id}
                className="flex flex-col gap-2 rounded-lg border border-border p-4"
              >
                <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant="outline" className="font-mono text-xs">
                      {entry.action}
                    </Badge>
                    <span className="text-xs text-muted-foreground">
                      {t("audit_actor_label")}:{" "}
                      <span className="font-semibold text-foreground font-mono">
                        {entry.actor_id
                          ? `${entry.actor_kind}:${entry.actor_id}`
                          : entry.actor_kind}
                      </span>
                    </span>
                  </div>
                  <span className="text-xs text-muted-foreground">
                    {new Date(entry.occurred_at).toLocaleString(dateLocale)}
                  </span>
                </div>

                {entry.org_id && (
                  <span className="text-xs text-muted-foreground">
                    {t("col_tenant")}:{" "}
                    <Link
                      href={`/tenants/${entry.org_id}`}
                      className="font-mono text-primary hover:underline"
                    >
                      {entry.org_id}
                    </Link>
                  </span>
                )}

                {entry.reason && (
                  <div className="rounded bg-muted/40 p-2 text-xs text-foreground border border-border/50">
                    <span className="font-semibold text-muted-foreground me-1.5">
                      {t("audit_reason_label")}:
                    </span>
                    <span>{entry.reason}</span>
                  </div>
                )}

                {hasDetails && (
                  <div className="flex flex-col gap-2 pt-2 border-t border-border/50">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() =>
                        setExpandedRow(isExpanded ? null : entry.id)
                      }
                      className="h-7 w-fit text-[11px] px-2 text-muted-foreground hover:text-foreground"
                    >
                      {isExpanded
                        ? t("audit_hide_details")
                        : t("audit_show_details")}
                    </Button>
                    {isExpanded && (
                      <pre className="overflow-x-auto rounded-md bg-muted/60 p-3 font-mono text-[11px] text-foreground">
                        {JSON.stringify(entry.details, null, 2)}
                      </pre>
                    )}
                  </div>
                )}
              </div>
            );
          })}

        {!isPending && !isError && hasNextPage && (
          <div className="flex justify-center">
            <Button
              variant="outline"
              size="sm"
              disabled={isFetchingNextPage}
              onClick={() => fetchNextPage()}
              className="min-h-11 px-4 text-xs"
            >
              {isFetchingNextPage ? t("loading_ellipsis") : t("load_more")}
            </Button>
          </div>
        )}

        {!isPending && !isError && events.length > 0 && (
          <p className="text-xs text-muted-foreground">
            {t("shown_count")}: {localizeDigits(events.length)}
          </p>
        )}
      </CardContent>
    </Card>
  );
}
