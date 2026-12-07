"use client";

import {
  Badge,
  Button,
  Card,
  CardContent,
  DataValue,
  Skeleton,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { listStaffPlans, type StaffPlan } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon } from "../Icon";
import { PlanFormDialog } from "./PlanFormDialog";
import { RetirePlanDialog } from "./RetirePlanDialog";

export function PlansCatalog() {
  const { t, locale } = useI18n();
  const [createOpen, setCreateOpen] = useState(false);
  const [editTarget, setEditTarget] = useState<StaffPlan | null>(null);
  const [retireTarget, setRetireTarget] = useState<StaffPlan | null>(null);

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
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold text-foreground">
            {t("nav_plans")}
          </h1>
          <p className="mt-0.5 text-xs text-muted-foreground">
            {t("plans_description")}
          </p>
        </div>
        <Button
          size="sm"
          onClick={() => setCreateOpen(true)}
          className="min-h-11 w-full gap-1.5 text-sm sm:w-auto"
        >
          <Icon name="plus" className="size-4" />
          {t("create_plan")}
        </Button>
      </div>

      <PlanFormDialog
        key={createOpen ? "create-open" : "create-closed"}
        open={createOpen}
        onOpenChange={setCreateOpen}
      />

      {editTarget && (
        <PlanFormDialog
          key={`edit-${editTarget.key}`}
          open={Boolean(editTarget)}
          onOpenChange={(open) => !open && setEditTarget(null)}
          plan={editTarget}
        />
      )}

      <RetirePlanDialog
        key={retireTarget ? `retire-${retireTarget.key}` : "retire-closed"}
        open={Boolean(retireTarget)}
        onOpenChange={(open) => !open && setRetireTarget(null)}
        plan={retireTarget}
      />

      {isLoading && (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-16 w-full" />
          <Skeleton className="h-16 w-full" />
        </div>
      )}

      {!isLoading && plans.length === 0 && (
        <Card className="border-border">
          <CardContent className="p-12 text-center text-muted-foreground text-sm">
            {t("plans_empty")}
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
                  <Badge
                    variant={p.active ? "default" : "secondary"}
                    className="text-xs"
                  >
                    {p.active
                      ? t("plan_active_badge")
                      : t("plan_retired_badge")}
                  </Badge>
                </div>

                {/* Modules */}
                <div className="flex flex-col gap-2 pt-3 border-t border-border">
                  <span className="text-xs font-semibold text-foreground">
                    {t("plans_modules_label")}:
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
                    {t("plans_default_limits")}:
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

                {/* Actions */}
                <div className="flex flex-wrap items-center gap-2 border-t border-border pt-3">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => setEditTarget(p)}
                    className="min-h-11 flex-1 text-xs"
                  >
                    {t("edit_plan")}
                  </Button>
                  {p.active && (
                    <Button
                      type="button"
                      variant="destructive"
                      size="sm"
                      onClick={() => setRetireTarget(p)}
                      className="min-h-11 flex-1 text-xs"
                    >
                      {t("retire_plan")}
                    </Button>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
