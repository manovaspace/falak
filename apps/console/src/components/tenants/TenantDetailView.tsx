"use client";

import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { getStaffTenant, listStaffPlans } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { ChangeSubscriptionDialog } from "./ChangeSubscriptionDialog";
import { OverrideLimitsDialog } from "./OverrideLimitsDialog";
import { TenantLimitsSection } from "./TenantLimitsSection";
import { TenantModulesSection } from "./TenantModulesSection";
import { TenantOwnersSection } from "./TenantOwnersSection";
import { TenantSubscriptionSection } from "./TenantSubscriptionSection";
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
      <TenantSubscriptionSection
        subscription={tenant.subscription}
        statusLabel={statusLabel}
        onChangeSubscription={() => setSubDialogOpen(true)}
      />

      {/* 3. Resource Limits & Quotas Panel */}
      <TenantLimitsSection
        usage={tenant.usage}
        effectiveLimits={tenant.effective_limits}
        overrides={tenant.overrides}
        onOverrideLimits={() => setLimitsDialogOpen(true)}
      />

      {/* 4. Module Matrix & Toggles */}
      <TenantModulesSection
        modules={tenant.modules}
        onToggleModule={setToggleModuleTarget}
      />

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
