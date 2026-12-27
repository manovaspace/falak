"use client";

import { OpsApiError } from "@falak/core";
import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { getStaffUser, type StaffUser } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { staffRequestError } from "../../lib/staff-errors";
import { UserEvents } from "./UserEvents";
import { UserMembershipsSection } from "./UserMembershipsSection";
import { UserFactsCard, UserSignInMethodsCard } from "./UserProfileCards";
import { UserStateDialog } from "./UserStateDialog";

interface UserDetailProps {
  userID: string;
}

export function UserDetail({ userID }: UserDetailProps) {
  const { t, locale } = useI18n();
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
      case "suspended":
        return t("status_suspended");
      case "signup_pending":
        return t("status_signup_pending");
      default:
        return status;
    }
  };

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
                <span
                  dir="ltr"
                  className="text-foreground break-all tabular-nums"
                >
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
      <UserFactsCard
        user={user}
        isDisabled={isDisabled}
        formatDateTime={formatDateTime}
      />

      {/* 3. Sign-in methods */}
      <UserSignInMethodsCard user={user} />

      {/* 4. Memberships */}
      <UserMembershipsSection
        memberships={memberships}
        formatDate={formatDate}
        statusLabel={statusLabel}
      />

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
