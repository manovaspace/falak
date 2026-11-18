"use client";

import { Badge, Card, CardContent, DataValue, Skeleton } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { listStaffPlans } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon } from "../Icon";

export function PlansCatalog() {
  const { t, locale } = useI18n();

  const { data: plansData, isLoading } = useQuery({
    queryKey: ["staff", "plans"],
    queryFn: async () => {
      const res = await listStaffPlans();
      return res.data;
    },
  });

  const plans = plansData?.items || [];

  const moduleIcon = (mod: string) => {
    switch (mod) {
      case "inventory":
        return <Icon name="box" className="size-3.5" />;
      case "finance":
        return <Icon name="receipt" className="size-3.5" />;
      case "people":
        return <Icon name="users" className="size-3.5" />;
      default:
        return <Icon name="box" className="size-3.5" />;
    }
  };

  return (
    <div className="flex flex-col gap-6">
      {/* Title */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          {t("nav_plans")}
        </h1>
        <p className="text-xs text-muted-foreground mt-0.5">
          کاتالوگ سیستمی پلن‌های قیمت‌گذاری و سقف منابع مجاز. پلن‌ها صرفاً از طریق
          مهاجرت دیتابیس تعریف می‌شوند.
        </p>
      </div>

      {isLoading && (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-16 w-full" />
          <Skeleton className="h-16 w-full" />
        </div>
      )}

      {!isLoading && plans.length === 0 && (
        <Card className="border-border">
          <CardContent className="p-12 text-center text-muted-foreground text-sm">
            پلنی در سیستم تعریف نشده است.
          </CardContent>
        </Card>
      )}

      {!isLoading && plans.length > 0 && (
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
          {plans.map((p) => (
            <Card
              key={p.key}
              className="border-border bg-card flex flex-col justify-between"
            >
              <CardContent className="flex flex-col gap-5 p-6">
                {/* Header */}
                <div className="flex items-start justify-between">
                  <div>
                    <h2 className="text-lg font-bold text-foreground">
                      {locale === "fa" ? p.name_fa : p.name_en}
                    </h2>
                    <span className="font-mono text-xs text-muted-foreground">
                      {p.key}
                    </span>
                  </div>
                  <Badge variant="outline" className="text-xs">
                    سیستمی
                  </Badge>
                </div>

                <p className="text-xs text-muted-foreground leading-relaxed">
                  {locale === "fa" ? p.description_fa : p.description_en}
                </p>

                {/* Modules */}
                <div className="flex flex-col gap-2 pt-3 border-t border-border">
                  <span className="text-xs font-semibold text-foreground">
                    ماژول‌های مجاز:
                  </span>
                  <div className="flex flex-wrap gap-1.5">
                    {p.modules?.map((m) => (
                      <div
                        key={m}
                        className="flex items-center gap-1.5 rounded bg-muted/60 px-2 py-1 text-xs font-medium text-foreground"
                      >
                        {moduleIcon(m)}
                        <span>{m}</span>
                      </div>
                    ))}
                  </div>
                </div>

                {/* Limits */}
                <div className="flex flex-col gap-2 pt-3 border-t border-border">
                  <span className="text-xs font-semibold text-foreground">
                    سقف منابع پیش‌فرض:
                  </span>
                  <div className="grid grid-cols-2 gap-2 text-xs">
                    <div className="flex flex-col rounded bg-muted/30 p-2">
                      <span className="text-[10px] text-muted-foreground">
                        {t("seats")}
                      </span>
                      <span className="font-bold text-foreground mt-0.5">
                        {p.limits?.seats != null ? (
                          <DataValue value={p.limits.seats} />
                        ) : (
                          t("unlimited")
                        )}
                      </span>
                    </div>

                    <div className="flex flex-col rounded bg-muted/30 p-2">
                      <span className="text-[10px] text-muted-foreground">
                        {t("active_items")}
                      </span>
                      <span className="font-bold text-foreground mt-0.5">
                        {p.limits?.active_items != null ? (
                          <DataValue value={p.limits.active_items} />
                        ) : (
                          t("unlimited")
                        )}
                      </span>
                    </div>

                    <div className="flex flex-col rounded bg-muted/30 p-2">
                      <span className="text-[10px] text-muted-foreground">
                        {t("expenses_per_month")}
                      </span>
                      <span className="font-bold text-foreground mt-0.5">
                        {p.limits?.expenses_per_month != null ? (
                          <DataValue value={p.limits.expenses_per_month} />
                        ) : (
                          t("unlimited")
                        )}
                      </span>
                    </div>

                    <div className="flex flex-col rounded bg-muted/30 p-2">
                      <span className="text-[10px] text-muted-foreground">
                        {t("storage_bytes")}
                      </span>
                      <span className="font-bold text-foreground mt-0.5">
                        {p.limits?.storage_bytes != null ? (
                          <DataValue value={p.limits.storage_bytes} />
                        ) : (
                          t("unlimited")
                        )}
                      </span>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
