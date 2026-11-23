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
import Link from "next/link";
import { useState } from "react";
import { getStaffTenant, listStaffPlans } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon } from "../Icon";
import { ChangeSubscriptionDialog } from "./ChangeSubscriptionDialog";
import { OverrideLimitsDialog } from "./OverrideLimitsDialog";
import { TenantOwnersSection } from "./TenantOwnersSection";
import { ToggleModuleDialog } from "./ToggleModuleDialog";

interface TenantDetailViewProps {
  orgID: string;
}

export function TenantDetailView({ orgID }: TenantDetailViewProps) {
  const { t, locale, localizeDigits } = useI18n();

  const [subDialogOpen, setSubDialogOpen] = useState(false);
  const [limitsDialogOpen, setLimitsDialogOpen] = useState(false);
  const [toggleModuleTarget, setToggleModuleTarget] = useState<{
    key: string;
    name: string;
    state: string;
  } | null>(null);

  const { data: plansData } = useQuery({
    queryKey: ["staff", "plans"],
    queryFn: async () => {
      const res = await listStaffPlans();
      return res.data;
    },
  });

  const { data: tenant, isLoading } = useQuery({
    queryKey: ["staff", "tenant", orgID],
    queryFn: async () => {
      const res = await getStaffTenant({
        path: { id: orgID },
      });
      return res.data;
    },
  });

  if (isLoading) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-28 w-full" />
        <Skeleton className="h-44 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (!tenant) {
    return (
      <Card className="border-border">
        <CardContent className="p-8 text-center text-muted-foreground">
          {t("empty_tenants")}
        </CardContent>
      </Card>
    );
  }

  const plans = plansData?.items || [];

  const statusVariant = (status: string) => {
    switch (status?.toLowerCase()) {
      case "active":
        return "default";
      case "trial":
        return "secondary";
      case "suspended":
        return "destructive";
      default:
        return "outline";
    }
  };

  const statusLabel = (status: string) => {
    switch (status?.toLowerCase()) {
      case "active":
        return t("status_active");
      case "trial":
        return t("status_trial");
      case "suspended":
        return t("status_suspended");
      default:
        return status;
    }
  };

  const moduleIcon = (key: string) => {
    switch (key) {
      case "inventory":
        return <Icon name="box" className="size-5" />;
      case "finance":
        return <Icon name="receipt" className="size-5" />;
      case "people":
        return <Icon name="users" className="size-5" />;
      default:
        return <Icon name="box" className="size-5" />;
    }
  };

  return (
    <div className="flex flex-col gap-8 pb-12">
      {/* Breadcrumb / Navigation */}
      <div>
        <Link
          href="/tenants"
          className="text-xs font-medium text-muted-foreground hover:text-foreground transition-colors"
        >
          {t("back_to_tenants")}
        </Link>
      </div>

      {/* 1. Tenant Overview Card */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-4 p-6 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-col gap-1.5">
            <div className="flex items-center gap-3">
              <h1 className="text-2xl font-bold tracking-tight text-foreground">
                {tenant.name || tenant.slug || t("tenant_unnamed")}
              </h1>
              <Badge
                variant={statusVariant(tenant.subscription?.status)}
                className="text-xs font-semibold"
              >
                {statusLabel(tenant.subscription?.status)}
              </Badge>
            </div>
            <div className="flex flex-wrap items-center gap-4 text-xs text-muted-foreground">
              <span>
                {t("tenant_uuid_label")}:{" "}
                <span className="font-mono text-foreground">
                  {tenant.org_id}
                </span>
              </span>
              {tenant.slug && (
                <span>
                  {t("login_address_label")}:{" "}
                  <span className="font-mono font-medium text-primary">
                    {tenant.slug}.falak.manova.space
                  </span>
                </span>
              )}
              <span>
                {t("created_at_label")}:{" "}
                <span className="font-medium text-foreground">
                  {new Date(tenant.provisioned_at).toLocaleDateString(
                    locale === "fa" ? "fa-IR" : "en-US",
                  )}
                </span>
              </span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 2. Subscription & Plan Panel */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-5 p-6">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-bold text-foreground">
              {t("subscription_details")}
            </h2>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setSubDialogOpen(true)}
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
                {tenant.subscription?.plan_key}
              </span>
            </div>
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("account_status")}
              </span>
              <span className="font-bold text-foreground text-sm">
                {statusLabel(tenant.subscription?.status)}
              </span>
            </div>
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("started_at_label")}
              </span>
              <span className="font-medium text-foreground text-xs">
                {tenant.subscription?.started_at
                  ? new Date(tenant.subscription.started_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )
                  : "—"}
              </span>
            </div>
            <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
              <span className="text-xs text-muted-foreground">
                {t("ends_at_label")}
              </span>
              <span className="font-medium text-foreground text-xs">
                {tenant.subscription?.ends_at
                  ? new Date(tenant.subscription.ends_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )
                  : t("unlimited")}
              </span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 3. Resource Limits & Quotas Panel */}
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
              onClick={() => setLimitsDialogOpen(true)}
              className="text-xs"
            >
              {t("override_limits")}
            </Button>
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4 pt-2">
            {/* Seats */}
            <div className="flex flex-col gap-2 rounded-lg border border-border bg-muted/30 p-4">
              <span className="text-xs font-semibold text-muted-foreground">
                {t("seats")}
              </span>
              <div className="flex items-baseline justify-between">
                <span className="text-xl font-bold text-foreground">
                  <DataValue value={tenant.usage?.seats ?? 0} />
                </span>
                <span className="text-xs text-muted-foreground">
                  /{" "}
                  {tenant.effective_limits?.seats != null ? (
                    <DataValue value={tenant.effective_limits.seats} />
                  ) : (
                    t("unlimited")
                  )}
                </span>
              </div>
              {tenant.overrides?.seats != null && (
                <Badge
                  variant="secondary"
                  className="w-fit text-[10px] py-0 px-1"
                >
                  {t("custom_limit_badge")}
                </Badge>
              )}
            </div>

            {/* Active Items */}
            <div className="flex flex-col gap-2 rounded-lg border border-border bg-muted/30 p-4">
              <span className="text-xs font-semibold text-muted-foreground">
                {t("active_items")}
              </span>
              <div className="flex items-baseline justify-between">
                <span className="text-xl font-bold text-foreground">
                  <DataValue value={tenant.usage?.active_items ?? 0} />
                </span>
                <span className="text-xs text-muted-foreground">
                  /{" "}
                  {tenant.effective_limits?.active_items != null ? (
                    <DataValue value={tenant.effective_limits.active_items} />
                  ) : (
                    t("unlimited")
                  )}
                </span>
              </div>
              {tenant.overrides?.active_items != null && (
                <Badge
                  variant="secondary"
                  className="w-fit text-[10px] py-0 px-1"
                >
                  {t("custom_limit_badge")}
                </Badge>
              )}
            </div>

            {/* Expenses Per Month */}
            <div className="flex flex-col gap-2 rounded-lg border border-border bg-muted/30 p-4">
              <span className="text-xs font-semibold text-muted-foreground">
                {t("expenses_per_month")}
              </span>
              <div className="flex items-baseline justify-between">
                <span className="text-xl font-bold text-foreground">
                  <DataValue value={tenant.usage?.expenses_per_month ?? 0} />
                </span>
                <span className="text-xs text-muted-foreground">
                  /{" "}
                  {tenant.effective_limits?.expenses_per_month != null ? (
                    <DataValue
                      value={tenant.effective_limits.expenses_per_month}
                    />
                  ) : (
                    t("unlimited")
                  )}
                </span>
              </div>
              {tenant.overrides?.expenses_per_month != null && (
                <Badge
                  variant="secondary"
                  className="w-fit text-[10px] py-0 px-1"
                >
                  {t("custom_limit_badge")}
                </Badge>
              )}
            </div>

            {/* Storage Bytes */}
            <div className="flex flex-col gap-2 rounded-lg border border-border bg-muted/30 p-4">
              <span className="text-xs font-semibold text-muted-foreground">
                {t("storage_bytes")}
              </span>
              <div className="flex items-baseline justify-between">
                <span className="text-xl font-bold text-foreground">
                  <DataValue value={tenant.usage?.storage_bytes ?? 0} />
                </span>
                <span className="text-xs text-muted-foreground">
                  /{" "}
                  {tenant.effective_limits?.storage_bytes != null ? (
                    <DataValue value={tenant.effective_limits.storage_bytes} />
                  ) : (
                    t("unlimited")
                  )}
                </span>
              </div>
              {tenant.overrides?.storage_bytes != null && (
                <Badge
                  variant="secondary"
                  className="w-fit text-[10px] py-0 px-1"
                >
                  {t("custom_limit_badge")}
                </Badge>
              )}
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 4. Module Matrix & Toggles */}
      <Card className="border-border bg-card">
        <CardContent className="flex flex-col gap-5 p-6">
          <div>
            <h2 className="text-base font-bold text-foreground">
              {t("modules_details")}
            </h2>
            <p className="text-xs text-muted-foreground mt-0.5">
              {t("modules_hint")}
            </p>
          </div>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-3 pt-2">
            {tenant.modules?.map((mod) => (
              <div
                key={mod.key}
                className="flex flex-col justify-between rounded-lg border border-border bg-muted/30 p-4"
              >
                <div className="flex flex-col gap-3">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2.5">
                      <div className="flex size-9 items-center justify-center rounded-lg bg-card border border-border text-foreground">
                        {moduleIcon(mod.key)}
                      </div>
                      <span className="font-bold text-foreground text-sm">
                        {locale === "fa" ? mod.name_fa : mod.name_en}
                      </span>
                    </div>
                    <Badge
                      variant={
                        mod.state === "enabled"
                          ? "default"
                          : mod.state === "available"
                            ? "secondary"
                            : "outline"
                      }
                      className="text-[11px]"
                    >
                      {mod.state === "enabled"
                        ? t("state_enabled")
                        : mod.state === "available"
                          ? t("state_available")
                          : t("state_not_in_plan")}
                    </Badge>
                  </div>

                  <p className="text-xs text-muted-foreground leading-relaxed">
                    {locale === "fa" ? mod.description_fa : mod.description_en}
                  </p>
                </div>

                <div className="pt-4 border-t border-border/50 mt-4">
                  <Button
                    variant={
                      mod.state === "enabled" ? "destructive" : "outline"
                    }
                    size="sm"
                    disabled={mod.state === "not_in_plan"}
                    onClick={() =>
                      setToggleModuleTarget({
                        key: mod.key,
                        name: locale === "fa" ? mod.name_fa : mod.name_en,
                        state: mod.state,
                      })
                    }
                    className="w-full text-xs"
                  >
                    {mod.state === "enabled"
                      ? t("disable_module")
                      : t("enable_module")}
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 4b. Owners and admins, pending owner invitations */}
      <TenantOwnersSection orgID={orgID} />

      {/* 5. Open Upgrade Requests for this Tenant */}
      {tenant.open_requests && tenant.open_requests.length > 0 && (
        <Card className="border-border bg-card">
          <CardContent className="flex flex-col gap-4 p-6">
            <h2 className="text-base font-bold text-foreground">
              {t("open_requests_details")} (
              {localizeDigits(tenant.open_requests.length)})
            </h2>

            <div className="divide-y divide-border rounded-lg border border-border">
              {tenant.open_requests.map((req) => (
                <div
                  key={req.id}
                  className="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="flex flex-col gap-1">
                    <div className="flex items-center gap-2">
                      <span className="font-bold text-sm text-foreground">
                        {t("module_label")} {req.module}
                      </span>
                      <span className="text-xs text-muted-foreground">
                        {new Date(req.created_at).toLocaleDateString(
                          locale === "fa" ? "fa-IR" : "en-US",
                        )}
                      </span>
                    </div>
                    {req.note && (
                      <p className="text-xs text-muted-foreground italic">
                        "{req.note}"
                      </p>
                    )}
                  </div>

                  <Link href="/requests">
                    <Button variant="outline" size="sm" className="text-xs">
                      {t("review_in_requests")}
                    </Button>
                  </Link>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Dialogs */}
      <ChangeSubscriptionDialog
        key={`${orgID}:${tenant.subscription?.status || "active"}`}
        open={subDialogOpen}
        onOpenChange={setSubDialogOpen}
        orgID={orgID}
        currentPlanKey={tenant.subscription?.plan_key || "pilot"}
        currentStatus={tenant.subscription?.status || "active"}
        currentEndsAt={tenant.subscription?.ends_at}
        availablePlans={plans}
      />

      <OverrideLimitsDialog
        open={limitsDialogOpen}
        onOpenChange={setLimitsDialogOpen}
        orgID={orgID}
        currentOverrides={tenant.overrides}
      />

      {toggleModuleTarget && (
        <ToggleModuleDialog
          open={!!toggleModuleTarget}
          onOpenChange={(open) => !open && setToggleModuleTarget(null)}
          orgID={orgID}
          moduleKey={toggleModuleTarget.key}
          moduleName={toggleModuleTarget.name}
          currentState={toggleModuleTarget.state}
        />
      )}
    </div>
  );
}
