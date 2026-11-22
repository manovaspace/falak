"use client";

import { OpsApiError } from "@falak/core";
import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import {
  getStaffUser,
  listStaffUserEvents,
  type StaffUser,
  type StaffUserEvent,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { staffRequestError } from "../../lib/staff-errors";
import { UserStateDialog } from "./UserStateDialog";

interface UserDetailProps {
  userID: string;
}

const EVENTS_PAGE_SIZE = 25;

export function UserDetail({ userID }: UserDetailProps) {
  const { t, locale, localizeDigits } = useI18n();
  const [stateDialog, setStateDialog] = useState<"disable" | "enable" | null>(
    null,
  );

  const {
    data: detail,
    isPending,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: ["staff", "user", userID],
    queryFn: async () => {
      const res = await getStaffUser({ path: { id: userID } });
      if (res.error || !res.data) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    retry: false,
  });

  const dateLocale = locale === "fa" ? "fa-IR" : "en-US";
  const formatDate = (value: string) =>
    new Date(value).toLocaleDateString(dateLocale);
  const formatDateTime = (value: string) =>
    new Date(value).toLocaleString(dateLocale);

  if (isPending) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-28 w-full" />
        <Skeleton className="h-44 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (isError || !detail) {
    const notFound = error instanceof OpsApiError && error.status === 404;
    return (
      <div className="flex flex-col gap-6">
        <div>
          <Link
            href="/users"
            className="text-xs font-medium text-muted-foreground hover:text-foreground transition-colors"
          >
            {t("user_back")}
          </Link>
        </div>
        <Card className="border-border">
          <CardContent className="flex flex-col items-center justify-center gap-3 p-8 text-center">
            <p className="text-sm font-medium text-destructive">
              {notFound ? t("user_not_found_desc") : t("user_load_failed")}
            </p>
            {!notFound && (
              <Button
                variant="outline"
                size="sm"
                onClick={() => refetch()}
                className="min-h-11 px-3 text-xs"
              >
                {t("retry")}
              </Button>
            )}
          </CardContent>
        </Card>
      </div>
    );
  }

  const user: StaffUser = detail.user;
  const memberships = detail.memberships ?? [];
  const isDisabled = user.status === "disabled";
  const isPendingSignUp = user.status === "signup_pending";
  const name =
    user.display_name || user.username || user.email || user.mobile || user.id;

  const statusVariant = (status: string) => {
    switch (status) {
      case "active":
        return "default";
      case "disabled":
        return "destructive";
      case "signup_pending":
        return "secondary";
      default:
        return "outline";
    }
  };

  const statusLabel = (status: string) => {
    switch (status) {
      case "active":
        return t("status_active");
      case "disabled":
        return t("status_disabled");
      case "suspended":
        return t("status_suspended");
      case "signup_pending":
        return t("status_signup_pending");
      default:
        return status;
    }
  };

  const roleLabel = (role: string) => {
    switch (role) {
      case "owner":
        return t("tier_owner");
      case "admin":
        return t("tier_admin");
      case "member":
        return t("tier_member");
      default:
        return role;
    }
  };

  const verifiedBadge = (verified: boolean) => (
    <Badge variant={verified ? "default" : "outline"} className="text-[11px]">
      {verified ? t("verified_label") : t("not_verified_label")}
    </Badge>
  );

  return (
    <div className="flex flex-col gap-8 pb-12">
      {/* Breadcrumb / Navigation */}
      <div>
        <Link
          href="/users"
          className="text-xs font-medium text-muted-foreground hover:text-foreground transition-colors"
        >
          {t("user_back")}
        </Link>
      </div>

      {/* 1. Account Overview */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-4 p-6 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex min-w-0 flex-col gap-1.5">
            <div className="flex flex-wrap items-center gap-3">
              <h1 className="text-2xl font-bold text-foreground break-words">
                {name}
              </h1>
              <Badge
                variant={statusVariant(user.status)}
                className="text-xs font-semibold"
              >
                {statusLabel(user.status)}
              </Badge>
            </div>
            <div className="flex flex-wrap items-center gap-4 text-xs text-muted-foreground">
              <span>
                {t("tenant_uuid_label")}:{" "}
                <span dir="ltr" className="font-mono text-foreground break-all">
                  {user.id}
                </span>
              </span>
              <span>
                {t("created_at_label")}:{" "}
                <span className="font-medium text-foreground">
                  {formatDate(user.created_at)}
                </span>
              </span>
            </div>
          </div>

          <div className="flex flex-col gap-2 sm:items-end">
            {isDisabled ? (
              <Button
                variant="outline"
                size="sm"
                onClick={() => setStateDialog("enable")}
                className="min-h-11 text-xs"
              >
                {t("enable_user")}
              </Button>
            ) : (
              <Button
                variant="destructive"
                size="sm"
                disabled={isPendingSignUp}
                onClick={() => setStateDialog("disable")}
                className="min-h-11 text-xs"
              >
                {t("disable_user")}
              </Button>
            )}
            {isPendingSignUp && (
              <p className="max-w-sm text-xs text-muted-foreground sm:text-end">
                {t("user_pending_signup_hint")}
              </p>
            )}
          </div>
        </CardContent>
      </Card>

      {/* 2. Account facts */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-5 p-6">
          <h2 className="text-base font-bold text-foreground">
            {t("user_facts_title")}
          </h2>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("email_label")}
              </span>
              <span
                dir="ltr"
                className="font-mono text-sm font-medium text-foreground break-all"
              >
                {user.email || "—"}
              </span>
            </div>
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("mobile_label")}
              </span>
              <span dir="ltr" className="text-sm font-medium text-foreground">
                {user.mobile ? localizeDigits(user.mobile) : "—"}
              </span>
            </div>
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("username_label")}
              </span>
              <span
                dir="ltr"
                className="font-mono text-sm font-medium text-foreground break-all"
              >
                {user.username || "—"}
              </span>
            </div>
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("col_last_sign_in")}
              </span>
              <span className="text-sm font-medium text-foreground">
                {user.last_login_at
                  ? formatDateTime(user.last_login_at)
                  : t("never_signed_in")}
              </span>
            </div>
            {isDisabled && user.disabled_at && (
              <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
                <span className="text-xs text-muted-foreground">
                  {t("user_disabled_at_label")}
                </span>
                <span className="text-sm font-medium text-foreground">
                  {formatDateTime(user.disabled_at)}
                </span>
              </div>
            )}
            {isDisabled && user.disabled_reason && (
              <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3 sm:col-span-2 lg:col-span-3">
                <span className="text-xs text-muted-foreground">
                  {t("user_disabled_reason_label")}
                </span>
                <span className="text-sm text-foreground break-words">
                  {user.disabled_reason}
                </span>
              </div>
            )}
          </div>
        </CardContent>
      </Card>

      {/* 3. Sign-in methods */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-5 p-6">
          <h2 className="text-base font-bold text-foreground">
            {t("user_methods_title")}
          </h2>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <div className="flex items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-sm font-medium text-foreground">
                {t("sign_in_password")}
              </span>
              <Badge
                variant={user.has_password ? "default" : "outline"}
                className="text-[11px]"
              >
                {user.has_password ? t("set_label") : t("not_set_label")}
              </Badge>
            </div>
            <div className="flex items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-sm font-medium text-foreground">
                {t("sign_in_google")}
              </span>
              <Badge
                variant={user.google_linked ? "default" : "outline"}
                className="text-[11px]"
              >
                {user.google_linked
                  ? t("connected_label")
                  : t("not_connected_label")}
              </Badge>
            </div>
            <div className="flex items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-sm font-medium text-foreground">
                {t("email_label")}
              </span>
              {verifiedBadge(user.email_verified)}
            </div>
            <div className="flex items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-sm font-medium text-foreground">
                {t("mobile_label")}
              </span>
              {verifiedBadge(user.mobile_verified)}
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 4. Memberships */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-4 p-6">
          <h2 className="text-base font-bold text-foreground">
            {t("user_memberships_title")} ({localizeDigits(memberships.length)})
          </h2>
          {memberships.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {t("user_memberships_empty")}
            </p>
          ) : (
            <div className="divide-y divide-border rounded-lg border border-border">
              {memberships.map((membership) => (
                <div
                  key={membership.org_id}
                  className="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <span className="font-bold text-sm text-foreground break-words">
                      {membership.org_name}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {t("joined_at_label")}: {formatDate(membership.joined_at)}
                    </span>
                  </div>
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant="outline" className="text-xs">
                      {roleLabel(membership.role)}
                    </Badge>
                    <Badge variant="secondary" className="text-xs">
                      {statusLabel(membership.status)}
                    </Badge>
                    {membership.org_slug && (
                      <Link href={`/tenants/${membership.org_id}`}>
                        <Button
                          variant="outline"
                          size="sm"
                          className="min-h-11 px-3 text-xs"
                        >
                          {t("manage")}
                        </Button>
                      </Link>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      {/* 5. Account events */}
      <UserEvents userID={userID} />

      <UserStateDialog
        open={stateDialog !== null}
        onOpenChange={(open) => !open && setStateDialog(null)}
        userID={userID}
        userName={name}
        action={stateDialog ?? "disable"}
      />
    </div>
  );
}

function UserEvents({ userID }: { userID: string }) {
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
