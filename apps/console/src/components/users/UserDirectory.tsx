"use client";

import { OpsApiError } from "@falak/core";
import {
  Badge,
  Button,
  Card,
  CardContent,
  EmptyState,
  SearchInput,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Skeleton,
  Table,
  TableBody,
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
  const hasFilters = search.trim().length > 0 || statusFilter !== "all";

  const clearFilters = () => {
    setSearch("");
    setQuery("");
    setStatusFilter("all");
  };

  const statusVariant = (status: string) => {
    switch (status) {
      case "active":
        return "success";
      case "disabled":
        return "danger";
      case "signup_pending":
        return "warning";
      default:
        return "neutral";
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
    <div className="flex flex-col gap-5">
      {/* Page Header */}
      <div className="flex flex-col gap-1">
        <div className="flex items-center gap-2.5">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            {t("nav_users")}
          </h1>
          <Badge variant="neutral" className="tabular-nums">
            {localizeDigits(users.length)}
          </Badge>
        </div>
        <p className="text-xs text-muted-foreground">
          {t("users_description")}
        </p>
      </div>

      {/* Compact Inline Filter Toolbar */}
      <div className="flex flex-col gap-2.5 sm:flex-row sm:items-center sm:justify-between">
        <div className="w-full sm:max-w-sm">
          <SearchInput
            placeholder={t("search_users_placeholder")}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            onClear={() => setSearch("")}
            className="w-full"
          />
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Select value={statusFilter} onValueChange={setStatusFilter}>
            <SelectTrigger className="h-9 w-auto min-w-36" size="sm">
              <SelectValue placeholder={t("all_statuses")} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{t("all_statuses")}</SelectItem>
              <SelectItem value="active">{t("status_active")}</SelectItem>
              <SelectItem value="disabled">{t("status_disabled")}</SelectItem>
              <SelectItem value="signup_pending">
                {t("status_signup_pending")}
              </SelectItem>
            </SelectContent>
          </Select>

          {hasFilters && (
            <Button
              variant="ghost"
              size="sm"
              onClick={clearFilters}
              className="h-9 px-2.5 text-xs text-muted-foreground"
            >
              {t("clear_filters")}
            </Button>
          )}
        </div>
      </div>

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
        <EmptyState
          title={t(loadErrorKey)}
          action={
            <Button variant="outline" size="sm" onClick={() => refetch()}>
              {t("retry")}
            </Button>
          }
        />
      )}

      {/* Empty State */}
      {!isPending && !isError && users.length === 0 && (
        <EmptyState
          title={t("empty_users")}
          action={
            hasFilters ? (
              <Button variant="outline" size="sm" onClick={clearFilters}>
                {t("clear_filters")}
              </Button>
            ) : undefined
          }
        />
      )}

      {/* Desktop Table (>= md) */}
      {!isPending && !isError && users.length > 0 && (
        <div className="hidden md:block overflow-hidden rounded-lg border border-border bg-card">
          <Table>
            <TableHeader className="bg-muted/40">
              <TableRow>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_user_name")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_identifiers")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_sign_in_methods")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("status_label")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_tenants_count")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_last_sign_in")}
                </TableHead>
                <TableHead className="px-4 text-end font-semibold text-foreground">
                  {t("col_actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {users.map((user) => (
                <TableRow key={user.id}>
                  <TableCell className="px-4 py-3 font-semibold text-foreground">
                    <Link
                      href={`/users/${user.id}`}
                      className="hover:underline"
                    >
                      {displayName(user)}
                    </Link>
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <div className="flex flex-col items-start gap-0.5 text-xs text-muted-foreground">
                      {user.email && (
                        <span dir="ltr" className="self-start text-start">
                          {user.email}
                        </span>
                      )}
                      {user.mobile && (
                        <span
                          dir="ltr"
                          className="self-start text-start tabular-nums"
                        >
                          {localizeDigits(user.mobile)}
                        </span>
                      )}
                      {user.username && (
                        <span dir="ltr" className="self-start text-start">
                          {user.username}
                        </span>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="px-4 py-3 text-xs text-muted-foreground">
                    {signInMethods(user).join(t("list_separator")) || "—"}
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <Badge variant={statusVariant(user.status)}>
                      {statusLabel(user.status)}
                    </Badge>
                  </TableCell>
                  <TableCell className="px-4 py-3 text-xs text-foreground tabular-nums">
                    {localizeDigits(user.membership_count)}
                  </TableCell>
                  <TableCell className="px-4 py-3 text-xs text-muted-foreground tabular-nums">
                    {lastSignIn(user)}
                  </TableCell>
                  <TableCell className="px-4 py-3 text-end">
                    <Button asChild variant="ghost" size="sm">
                      <Link href={`/users/${user.id}`}>{t("view_user")}</Link>
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      {/* Adaptive Mobile Cards (< md) */}
      {!isPending && !isError && users.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:hidden">
          {users.map((user) => (
            <Card key={user.id} className="border-border">
              <CardContent className="flex flex-col gap-3 p-4">
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 flex-col items-start gap-0.5">
                    <h2 className="break-words font-bold text-foreground">
                      {displayName(user)}
                    </h2>
                    {user.email && (
                      <p
                        dir="ltr"
                        className="self-start break-all text-start text-xs text-muted-foreground"
                      >
                        {user.email}
                      </p>
                    )}
                    {user.mobile && (
                      <p
                        dir="ltr"
                        className="self-start text-start text-xs text-muted-foreground tabular-nums"
                      >
                        {localizeDigits(user.mobile)}
                      </p>
                    )}
                  </div>
                  <Badge variant={statusVariant(user.status)}>
                    {statusLabel(user.status)}
                  </Badge>
                </div>

                <div className="flex items-center justify-between gap-3 border-t border-border pt-2.5">
                  <div className="flex flex-col gap-0.5 text-xs text-muted-foreground">
                    <span>
                      {t("col_tenants_count")}:{" "}
                      <span className="font-semibold text-foreground tabular-nums">
                        {localizeDigits(user.membership_count)}
                      </span>
                    </span>
                    <span className="tabular-nums">
                      {t("col_last_sign_in")}: {lastSignIn(user)}
                    </span>
                  </div>

                  <Button asChild variant="ghost" size="sm">
                    <Link href={`/users/${user.id}`}>{t("view_user")}</Link>
                  </Button>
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
            className="min-h-10 px-4 text-xs"
          >
            {isFetchingNextPage ? t("loading_ellipsis") : t("load_more")}
          </Button>
        </div>
      )}
    </div>
  );
}
