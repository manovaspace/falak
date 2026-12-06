"use client";

import { Button, Card, CardContent } from "@manovaspace/ui";
import type { StaffTenantDetail } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface TenantSubscriptionSectionProps {
  subscription: StaffTenantDetail["subscription"];
  statusLabel: (status: string) => string;
  onChangeSubscription: () => void;
}

export function TenantSubscriptionSection({
  subscription,
  statusLabel,
  onChangeSubscription,
}: TenantSubscriptionSectionProps) {
  const { t, locale } = useI18n();
  const dateLocale = locale === "fa" ? "fa-IR" : "en-US";

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-5 p-6">
        <div className="flex items-center justify-between">
          <h2 className="text-base font-bold text-foreground">
            {t("subscription_details")}
          </h2>
          <Button
            variant="outline"
            size="sm"
            onClick={onChangeSubscription}
            className="text-xs"
          >
            {t("change_subscription")}
          </Button>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4 pt-2">
          <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
            <span className="text-xs text-muted-foreground">
              {t("subscription_plan")}
            </span>
            <span className="font-bold text-foreground text-sm">
              {subscription?.plan_key}
            </span>
          </div>
          <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
            <span className="text-xs text-muted-foreground">
              {t("account_status")}
            </span>
            <span className="font-bold text-foreground text-sm">
              {statusLabel(subscription?.status)}
            </span>
          </div>
          <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
            <span className="text-xs text-muted-foreground">
              {t("started_at_label")}
            </span>
            <span className="font-medium text-foreground text-xs">
              {subscription?.started_at
                ? new Date(subscription.started_at).toLocaleDateString(
                    dateLocale,
                  )
                : "—"}
            </span>
          </div>
          <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
            <span className="text-xs text-muted-foreground">
              {t("ends_at_label")}
            </span>
            <span className="font-medium text-foreground text-xs">
              {subscription?.ends_at
                ? new Date(subscription.ends_at).toLocaleDateString(dateLocale)
                : t("unlimited")}
            </span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
