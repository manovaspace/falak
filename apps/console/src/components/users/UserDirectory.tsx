"use client";

import { OpsApiError } from "@falak/core";
import {
  Badge,
  Button,
  Card,
  CardContent,
  SearchInput,
  Skeleton,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useInfiniteQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useEffect, useState } from "react";
import { listStaffUsers, type StaffUser } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { staffRequestError } from "../../lib/staff-errors";

const PAGE_SIZE = 25;
const SEARCH_DEBOUNCE_MS = 300;
const STATUS_FILTERS = ["all", "active", "disabled", "signup_pending"] as const;

type StatusFilter = "active" | "disabled" | "signup_pending";

export function UserDirectory() {
  const { t, locale, localizeDigits } = useI18n();
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState<string>("all");

  // The query waits for the typing to stop, so each pause makes one request.
  useEffect(() => {
    const timer = setTimeout(() => setQuery(search.trim()), SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [search]);

  const {
    data,
    isPending,
    isError,
    error,
    refetch,
    hasNextPage,
    fetchNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery({
    queryKey: ["staff", "users", query, statusFilter],
    initialPageParam: "",
    queryFn: async ({ pageParam }) => {
      const res = await listStaffUsers({
        query: {
          q: query || undefined,
          status:
            statusFilter !== "all" ? (statusFilter as StatusFilter) : undefined,
          page_token: pageParam || undefined,
          page_size: PAGE_SIZE,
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

  const users: StaffUser[] = data?.pages.flatMap((page) => page.users) ?? [];
  const dateLocale = locale === "fa" ? "fa-IR" : "en-US";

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
      case "signup_pending":
        return t("status_signup_pending");
      default:
        return status;
    }
  };

  const displayName = (user: StaffUser) =>
    user.display_name || user.username || user.email || user.mobile || user.id;

  const signInMethods = (user: StaffUser) => {
    const methods: string[] = [];
    if (user.has_password) methods.push(t("sign_in_password"));
    if (user.google_linked) methods.push(t("sign_in_google"));
    return methods;
  };

  const lastSignIn = (user: StaffUser) =>
    user.last_login_at
      ? new Date(user.last_login_at).toLocaleDateString(dateLocale)
      : t("never_signed_in");

  const loadErrorKey =
    error instanceof OpsApiError && error.status === 503
      ? "users_service_unavailable"
      : "users_load_failed";

  return (
    <div className="flex flex-col gap-6">
      {/* Title & Count */}
      <div>
        <h1 className="text-2xl font-bold text-foreground">{t("nav_users")}</h1>
        <p className="text-xs text-muted-foreground mt-0.5">
          {t("users_description")}
        </p>
        <p className="text-xs text-muted-foreground mt-0.5">
          {t("shown_count")}: {localizeDigits(users.length)}
        </p>
      </div>

      {/* Filter Toolbar */}
      <Card className="border-border">
        <CardContent className="flex flex-col gap-4 p-4">
          <div className="w-full sm:max-w-md">
            <SearchInput
              placeholder={t("search_users_placeholder")}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              onClear={() => setSearch("")}
              className="w-full"
            />
          </div>

          <div className="flex flex-wrap items-center gap-2 pt-2 border-t border-border">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-xs font-semibold text-muted-foreground me-1">
                {t("status_label")}:
              </span>
              {STATUS_FILTERS.map((s) => (
                <Button
                  key={s}
                  variant={statusFilter === s ? "default" : "outline"}
                  size="sm"
                  onClick={() => setStatusFilter(s)}
                  className="h-7 px-2.5 text-xs rounded-full font-medium"
                >
                  {s === "all" ? t("status_all") : statusLabel(s)}
                </Button>
              ))}
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Loading Skeletons */}
      {isPending && (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
        </div>
      )}

      {/* Error with retry */}
      {isError && (
        <Card className="border-border">
          <CardContent className="flex flex-col items-center justify-center gap-3 p-8 text-center">
            <p className="text-sm font-medium text-destructive">
              {t(loadErrorKey)}
            </p>
            <Button
              variant="outline"
              size="sm"
              onClick={() => refetch()}
              className="min-h-11 px-3 text-xs"
            >
              {t("retry")}
            </Button>
          </CardContent>
        </Card>
      )}

      {/* Empty State */}
      {!isPending && !isError && users.length === 0 && (
        <Card className="border-border">
          <CardContent className="flex flex-col items-center justify-center p-12 text-center">
            <p className="text-sm font-medium text-muted-foreground">
              {t("empty_users")}
            </p>
          </CardContent>
        </Card>
      )}

      {/* Desktop Table (>= md) */}
      {!isPending && !isError && users.length > 0 && (
        <div className="hidden md:block overflow-hidden rounded-lg border border-border bg-card">
          <table className="w-full text-start text-sm">
            <TableHeader className="bg-muted/50 border-b border-border">
              <TableRow>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_user_name")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_identifiers")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_sign_in_methods")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("status_label")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_tenants_count")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_last_sign_in")}
                </TableHead>
                <TableHead className="py-3 px-4 text-end font-semibold text-foreground">
                  {t("col_actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <tbody className="divide-y divide-border">
              {users.map((user) => (
                <TableRow
                  key={user.id}
                  className="hover:bg-muted/30 transition-colors"
                >
                  <TableCell className="py-3.5 px-4 font-semibold text-foreground">
                    {displayName(user)}
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <div className="flex flex-col gap-0.5 text-xs text-muted-foreground">
                      {user.email && (
                        <span dir="ltr" className="font-mono">
                          {user.email}
                        </span>
                      )}
                      {user.mobile && (
                        <span dir="ltr">{localizeDigits(user.mobile)}</span>
                      )}
                      {user.username && (
                        <span dir="ltr" className="font-mono">
                          {user.username}
                        </span>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-xs text-muted-foreground">
                    {signInMethods(user).join(t("list_separator")) || "—"}
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <Badge
                      variant={statusVariant(user.status)}
                      className="text-xs font-semibold"
                    >
                      {statusLabel(user.status)}
                    </Badge>
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-xs text-foreground">
                    {localizeDigits(user.membership_count)}
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-xs text-muted-foreground">
                    {lastSignIn(user)}
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-end">
                    <Link href={`/users/${user.id}`}>
                      <Button
                        variant="outline"
                        size="sm"
                        className="min-h-11 px-3 text-xs"
                      >
                        {t("view_user")}
                      </Button>
                    </Link>
                  </TableCell>
                </TableRow>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Adaptive Mobile Cards (< md) */}
      {!isPending && !isError && users.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:hidden">
          {users.map((user) => (
            <Card key={user.id} className="border-border">
              <CardContent className="flex flex-col gap-3 p-4">
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <h2 className="font-bold text-foreground break-words">
                      {displayName(user)}
                    </h2>
                    {user.email && (
                      <p
                        dir="ltr"
                        className="font-mono text-xs text-muted-foreground break-all"
                      >
                        {user.email}
                      </p>
                    )}
                    {user.mobile && (
                      <p dir="ltr" className="text-xs text-muted-foreground">
                        {localizeDigits(user.mobile)}
                      </p>
                    )}
                  </div>
                  <Badge
                    variant={statusVariant(user.status)}
                    className="shrink-0 text-xs font-semibold"
                  >
                    {statusLabel(user.status)}
                  </Badge>
                </div>

                <div className="flex items-center justify-between gap-3 pt-2 border-t border-border">
                  <div className="flex flex-col gap-0.5 text-xs text-muted-foreground">
                    <span>
                      {t("col_tenants_count")}:{" "}
                      <span className="font-semibold text-foreground">
                        {localizeDigits(user.membership_count)}
                      </span>
                    </span>
                    <span>
                      {t("col_last_sign_in")}: {lastSignIn(user)}
                    </span>
                  </div>

                  <Link href={`/users/${user.id}`}>
                    <Button
                      variant="outline"
                      size="sm"
                      className="min-h-11 px-3 text-xs"
                    >
                      {t("view_user")}
                    </Button>
                  </Link>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Load more */}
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
    </div>
  );
}
