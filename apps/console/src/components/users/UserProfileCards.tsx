"use client";

import { Badge, Card, CardContent } from "@manovaspace/ui";
import type { StaffUser } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface UserFactsCardProps {
  user: StaffUser;
  isDisabled: boolean;
  formatDateTime: (value: string) => string;
}

export function UserFactsCard({
  user,
  isDisabled,
  formatDateTime,
}: UserFactsCardProps) {
  const { t, localizeDigits } = useI18n();

  return (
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
  );
}

interface UserSignInMethodsCardProps {
  user: StaffUser;
}

export function UserSignInMethodsCard({ user }: UserSignInMethodsCardProps) {
  const { t } = useI18n();

  const verifiedBadge = (verified: boolean) => (
    <Badge variant={verified ? "default" : "outline"} className="text-[11px]">
      {verified ? t("verified_label") : t("not_verified_label")}
    </Badge>
  );

  return (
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
  );
}
