"use client";

import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { getStaffTenant, listStaffPlans } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { tenantHost } from "../../lib/tenant-invites";
import { ChangeSubscriptionDialog } from "./ChangeSubscriptionDialog";
import { OverrideLimitsDialog } from "./OverrideLimitsDialog";
import { RetryDomainDialog } from "./RetryDomainDialog";
import { SuspendTenantDialog } from "./SuspendTenantDialog";
import { TenantAuditSection } from "./TenantAuditSection";
import { TenantBrandingSection } from "./TenantBrandingSection";
import { TenantDataSection } from "./TenantDataSection";
import { TenantLimitsSection } from "./TenantLimitsSection";
import { TenantModulesSection } from "./TenantModulesSection";
import { TenantOwnersSection } from "./TenantOwnersSection";
import { TenantSubscriptionSection } from "./TenantSubscriptionSection";
import { TenantUsageSection } from "./TenantUsageSection";
import { ToggleModuleDialog } from "./ToggleModuleDialog";

interface TenantDetailViewProps {
  orgID: string;
}

type DetailTab = "overview" | "usage" | "branding" | "audit";

export function TenantDetailView({ orgID }: TenantDetailViewProps) {
  const { t, locale, localizeDigits } = useI18n();

  const [activeTab, setActiveTab] = useState<DetailTab>("overview");
  const [subDialogOpen, setSubDialogOpen] = useState(false);
  const [suspendDialogOpen, setSuspendDialogOpen] = useState(false);
  const [limitsDialogOpen, setLimitsDialogOpen] = useState(false);
  const [domainDialogOpen, setDomainDialogOpen] = useState(false);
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
        return "success";
      case "trial":
        return "warning";
      case "suspended":
        return "danger";
      default:
        return "neutral";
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
            <div className="flex flex-wrap items-center gap-3">
              <h1 className="text-2xl font-bold text-foreground">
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
                  <span className="font-medium text-primary" dir="ltr">
                    {tenantHost(tenant.slug)}
                  </span>
                </span>
              )}
              {tenant.domain && (
                <span className="flex flex-wrap items-center gap-2">
                  {t("domain_status_label")}:
                  <Badge
                    variant={
                      tenant.domain.status === "registered"
                        ? "success"
                        : tenant.domain.status === "failed"
                          ? "danger"
                          : "neutral"
                    }
                  >
                    {tenant.domain.status === "registered"
                      ? t("domain_status_registered")
                      : tenant.domain.status === "failed"
                        ? t("domain_status_failed")
                        : t("domain_status_skipped")}
                  </Badge>
                  {tenant.domain.error_code && (
                    <span className="font-mono text-[11px]" dir="ltr">
                      {tenant.domain.error_code}
                    </span>
                  )}
                  {tenant.domain.status === "failed" && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => setDomainDialogOpen(true)}
                      className="min-h-11 text-xs"
                    >
                      {t("domain_retry")}
                    </Button>
                  )}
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
          <div className="flex shrink-0 items-center gap-2">
            <Button
              type="button"
              variant={
                tenant.subscription?.status === "suspended"
                  ? "default"
                  : "destructive"
              }
              size="sm"
              onClick={() => setSuspendDialogOpen(true)}
              className="min-h-11 text-xs"
            >
              {tenant.subscription?.status === "suspended"
                ? t("reactivate_tenant")
                : t("suspend_tenant")}
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Tabs */}
      <div
        role="tablist"
        className="flex flex-wrap gap-1 border-b border-border"
      >
        {(
          [
            { key: "overview", label: t("tab_overview") },
            { key: "usage", label: t("tab_usage") },
            { key: "branding", label: t("tab_branding") },
            { key: "audit", label: t("tab_audit") },
          ] as const
        ).map((tab) => {
          const isActive = activeTab === tab.key;
          return (
            <button
              key={tab.key}
              type="button"
              role="tab"
              aria-selected={isActive}
              onClick={() => setActiveTab(tab.key)}
              className={`min-h-11 border-b-2 px-4 text-sm font-medium transition-colors cursor-pointer ${
                isActive
                  ? "border-primary text-foreground"
                  : "border-transparent text-muted-foreground hover:border-border hover:text-foreground"
              }`}
            >
              {tab.label}
            </button>
          );
        })}
      </div>

      {activeTab === "overview" && (
        <div className="flex flex-col gap-8">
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

          {/* 4c. Factory Reset & Time-Relative Seeding */}
          <TenantDataSection orgID={orgID} />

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
                        <Button
                          variant="outline"
                          size="sm"
                          className="min-h-11 text-xs"
                        >
                          {t("review_in_requests")}
                        </Button>
                      </Link>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          )}
        </div>
      )}

      {activeTab === "usage" && (
        <TenantUsageSection orgID={orgID} limits={tenant.effective_limits} />
      )}

      {activeTab === "branding" && (
        <TenantBrandingSection
          branding={tenant.branding}
          tenantName={tenant.name || tenant.slug}
        />
      )}

      {activeTab === "audit" && <TenantAuditSection orgID={orgID} />}

      {/* Dialogs */}
      <SuspendTenantDialog
        key={`suspend:${orgID}:${tenant.subscription?.status || "active"}`}
        open={suspendDialogOpen}
        onOpenChange={setSuspendDialogOpen}
        orgID={orgID}
        tenantName={tenant.name || tenant.slug}
        currentPlanKey={tenant.subscription?.plan_key || "pilot"}
        isSuspended={tenant.subscription?.status === "suspended"}
      />

      <ChangeSubscriptionDialog
        key={`${orgID}:${tenant.subscription?.status || "active"}`}
        open={subDialogOpen}
        onOpenChange={setSubDialogOpen}
        orgID={orgID}
        currentPlanKey={tenant.subscription?.plan_key || "pilot"}
        currentStatus={tenant.subscription?.status || "active"}
        currentEndsAt={tenant.subscription?.ends_at}
        availablePlans={plans}
        currentModules={tenant.modules}
      />

      <RetryDomainDialog
        open={domainDialogOpen}
        onOpenChange={setDomainDialogOpen}
        orgID={orgID}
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
