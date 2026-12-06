"use client";

import { Badge, Button, Card, CardContent, DataValue } from "@manovaspace/ui";
import type { StaffTenantDetail } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface TenantLimitsSectionProps {
  usage: StaffTenantDetail["usage"];
  effectiveLimits: StaffTenantDetail["effective_limits"];
  overrides: StaffTenantDetail["overrides"];
  onOverrideLimits: () => void;
}

const LIMIT_ITEMS = [
  { key: "seats", labelKey: "seats" },
  { key: "active_items", labelKey: "active_items" },
  { key: "expenses_per_month", labelKey: "expenses_per_month" },
  { key: "storage_bytes", labelKey: "storage_bytes" },
] as const;

export function TenantLimitsSection({
  usage,
  effectiveLimits,
  overrides,
  onOverrideLimits,
}: TenantLimitsSectionProps) {
  const { t } = useI18n();

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-5 p-6">
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
          <div>
            <h2 className="text-base font-bold text-foreground">
              {t("limits_details")}
            </h2>
            <p className="text-xs text-muted-foreground mt-0.5">
              {t("limits_not_enforced_note")}
            </p>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={onOverrideLimits}
            className="text-xs"
          >
            {t("override_limits")}
          </Button>
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4 pt-2">
          {LIMIT_ITEMS.map(({ key, labelKey }) => {
            const used = usage?.[key] ?? 0;
            const limit = effectiveLimits?.[key];
            const isOverridden = overrides?.[key] != null;

            return (
              <div
                key={key}
                className="flex flex-col gap-2 rounded-lg border border-border bg-muted/30 p-4"
              >
                <span className="text-xs font-semibold text-muted-foreground">
                  {t(labelKey)}
                </span>
                <div className="flex items-baseline justify-between">
                  <span className="text-xl font-bold text-foreground">
                    <DataValue value={used} />
                  </span>
                  <span className="text-xs text-muted-foreground">
                    /{" "}
                    {limit != null ? (
                      <DataValue value={limit} />
                    ) : (
                      t("unlimited")
                    )}
                  </span>
                </div>
                {isOverridden && (
                  <Badge
                    variant="secondary"
                    className="w-fit text-[10px] py-0 px-1"
                  >
                    {t("custom_limit_badge")}
                  </Badge>
                )}
              </div>
            );
          })}
        </div>
      </CardContent>
    </Card>
  );
}
