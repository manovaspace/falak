"use client";

import {
  Badge,
  Button,
  Card,
  CardContent,
  SearchInput,
  Skeleton,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { listStaffPlans, listStaffTenants } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { tenantHost } from "../../lib/tenant-invites";
import { Icon } from "../Icon";
import { CreateTenantDialog } from "./CreateTenantDialog";

export function TenantDirectory() {
  const { t, locale, localizeDigits } = useI18n();
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState<string>("all");
  const [planFilter, setPlanFilter] = useState<string>("all");
  const [limitFilter, setLimitFilter] = useState<"all" | "attention">("all");
  const [createOpen, setCreateOpen] = useState(false);

  const { data: plansData } = useQuery({
    queryKey: ["staff", "plans"],
    queryFn: async () => {
      const res = await listStaffPlans();
      return res.data;
    },
  });

  const { data: tenantsData, isLoading } = useQuery({
    queryKey: ["staff", "tenants", search, statusFilter, planFilter],
    queryFn: async () => {
      const res = await listStaffTenants({
        query: {
          search: search || undefined,
          status:
            statusFilter !== "all"
              ? (statusFilter as "active" | "trial" | "suspended" | "expired")
              : undefined,
          plan: planFilter !== "all" ? planFilter : undefined,
          page_size: 100,
        },
      });
      return res.data;
    },
  });

  const plans = plansData?.items || [];
  const tenants = tenantsData?.items || [];
  const displayedTenants =
    limitFilter === "attention"
      ? tenants.filter(
          (item) =>
            item.limit_status === "near" || item.limit_status === "over",
        )
      : tenants;

  const statusVariant = (status: string) => {
    switch (status.toLowerCase()) {
      case "active":
        return "default";
      case "trial":
        return "secondary";
      case "suspended":
      case "expired":
        return "destructive";
      default:
        return "outline";
    }
  };

  const statusLabel = (status: string) => {
    switch (status.toLowerCase()) {
      case "active":
        return t("status_active");
      case "trial":
        return t("status_trial");
      case "suspended":
        return t("status_suspended");
      case "expired":
        return t("status_expired");
      default:
        return status;
    }
  };

  return (
    <div className="flex flex-col gap-6">
      {/* Title & Stats */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            {t("nav_tenants")}
          </h1>
          <p className="text-xs text-muted-foreground mt-0.5">
            {t("total_count")}:{" "}
            {localizeDigits(tenantsData?.total ?? tenants.length)}
          </p>
        </div>
        <Button
          size="sm"
          onClick={() => setCreateOpen(true)}
          className="min-h-11 w-full gap-1.5 text-sm sm:w-auto"
        >
          <Icon name="plus" className="size-4" />
          {t("new_tenant")}
        </Button>
      </div>

      <CreateTenantDialog open={createOpen} onOpenChange={setCreateOpen} />

      {/* Filter Toolbar */}
      <Card className="border-border">
        <CardContent className="flex flex-col gap-4 p-4">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="w-full sm:max-w-md">
              <SearchInput
                placeholder={t("search_placeholder")}
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                onClear={() => setSearch("")}
                className="w-full"
              />
            </div>
          </div>

          {/* Filter Chips */}
          <div className="flex flex-wrap items-center gap-2 pt-2 border-t border-border">
            {/* Status Chips */}
            <div className="flex flex-wrap items-center gap-1.5 me-4">
              <span className="text-xs font-semibold text-muted-foreground me-1">
                {t("status_label")}:
              </span>
              {(
                ["all", "active", "trial", "suspended", "expired"] as const
              ).map((s) => (
                <Button
                  key={s}
                  variant={statusFilter === s ? "default" : "outline"}
                  size="sm"
                  onClick={() => setStatusFilter(s)}
                  className="h-7 px-2.5 text-xs rounded-full font-medium"
                >
                  {s === "all" ? t("status_all") : statusLabel(s)}
                </Button>
              ))}
            </div>

            {/* Plan Chips (Loaded from catalog) */}
            {plans.length > 0 && (
              <div className="flex flex-wrap items-center gap-1.5 me-4">
                <span className="text-xs font-semibold text-muted-foreground me-1">
                  {t("plan_label")}:
                </span>
                <Button
                  variant={planFilter === "all" ? "default" : "outline"}
                  size="sm"
                  onClick={() => setPlanFilter("all")}
                  className="h-7 px-2.5 text-xs rounded-full font-medium"
                >
                  {t("status_all")}
                </Button>
                {plans.map((p) => (
                  <Button
                    key={p.key}
                    variant={planFilter === p.key ? "default" : "outline"}
                    size="sm"
                    onClick={() => setPlanFilter(p.key)}
                    className="h-7 px-2.5 text-xs rounded-full font-medium"
                  >
                    {locale === "fa" ? p.name_fa : p.name_en}
                  </Button>
                ))}
              </div>
            )}

            {/* Limit Attention Filter */}
            <div className="flex flex-wrap items-center gap-1.5">
              <Button
                variant={limitFilter === "all" ? "default" : "outline"}
                size="sm"
                onClick={() => setLimitFilter("all")}
                className="h-7 px-2.5 text-xs rounded-full font-medium"
              >
                {t("limit_status_all")}
              </Button>
              <Button
                variant={
                  limitFilter === "attention" ? "destructive" : "outline"
                }
                size="sm"
                onClick={() => setLimitFilter("attention")}
                className="h-7 px-2.5 text-xs rounded-full font-medium"
              >
                {t("limit_status_attention")}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Loading Skeletons */}
      {isLoading && (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
        </div>
      )}

      {/* Empty State */}
      {!isLoading && displayedTenants.length === 0 && (
        <Card className="border-border">
          <CardContent className="flex flex-col items-center justify-center p-12 text-center">
            <p className="text-sm font-medium text-muted-foreground">
              {t("empty_tenants")}
            </p>
          </CardContent>
        </Card>
      )}

      {/* Desktop Table (>= md) */}
      {!isLoading && displayedTenants.length > 0 && (
        <div className="hidden md:block overflow-hidden rounded-lg border border-border bg-card">
          <table className="w-full text-start text-sm">
            <TableHeader className="bg-muted/50 border-b border-border">
              <TableRow>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_tenant")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("plan_label")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("status_label")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_active_modules")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("created_at_label")}
                </TableHead>
                <TableHead className="py-3 px-4 text-end font-semibold text-foreground">
                  {t("col_actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <tbody className="divide-y divide-border">
              {displayedTenants.map((tenant) => (
                <TableRow
                  key={tenant.org_id}
                  className="hover:bg-muted/30 transition-colors"
                >
                  <TableCell className="py-3.5 px-4">
                    <div className="flex flex-col">
                      <span className="font-semibold text-foreground">
                        {tenant.name || tenant.slug || t("tenant_unnamed")}
                      </span>
                      {tenant.slug && (
                        <span
                          className="font-mono text-xs text-muted-foreground"
                          dir="ltr"
                        >
                          {tenantHost(tenant.slug)}
                        </span>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <Badge variant="outline" className="text-xs">
                        {locale === "fa"
                          ? tenant.plan_name_fa
                          : tenant.plan_name_en}
                      </Badge>
                      {(tenant.limit_status === "near" ||
                        tenant.limit_status === "over") && (
                        <Badge
                          variant={
                            tenant.limit_status === "over"
                              ? "destructive"
                              : "secondary"
                          }
                          className="text-[11px]"
                        >
                          {tenant.limit_status === "over"
                            ? t("limit_status_over")
                            : t("limit_status_near")}
                        </Badge>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <Badge
                      variant={statusVariant(tenant.state)}
                      className="text-xs font-semibold"
                    >
                      {statusLabel(tenant.state)}
                    </Badge>
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <div className="flex items-center gap-1.5">
                      {tenant.active_modules?.includes("inventory") && (
                        <div
                          title={t("module_inventory")}
                          className="flex size-7 items-center justify-center rounded bg-muted text-foreground"
                        >
                          <Icon name="box" className="size-4" />
                        </div>
                      )}
                      {tenant.active_modules?.includes("finance") && (
                        <div
                          title={t("module_finance")}
                          className="flex size-7 items-center justify-center rounded bg-muted text-foreground"
                        >
                          <Icon name="receipt" className="size-4" />
                        </div>
                      )}
                      {tenant.active_modules?.includes("people") && (
                        <div
                          title={t("module_people")}
                          className="flex size-7 items-center justify-center rounded bg-muted text-foreground"
                        >
                          <Icon name="users" className="size-4" />
                        </div>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-xs text-muted-foreground">
                    {new Date(tenant.provisioned_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )}
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-end">
                    <Link href={`/tenants/${tenant.org_id}`}>
                      <Button
                        variant="outline"
                        size="sm"
                        className="min-h-11 px-3 text-xs"
                      >
                        {t("manage")}
                      </Button>
                    </Link>
                  </TableCell>
                </TableRow>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Adaptive Mobile Cards (< md) */}
      {!isLoading && displayedTenants.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:hidden">
          {displayedTenants.map((tenant) => (
            <Card key={tenant.org_id} className="border-border">
              <CardContent className="flex flex-col gap-3 p-4">
                <div className="flex items-start justify-between">
                  <div>
                    <h2 className="font-bold text-foreground">
                      {tenant.name || tenant.slug || t("tenant_unnamed")}
                    </h2>
                    {tenant.slug && (
                      <p className="font-mono text-xs text-muted-foreground">
                        {tenant.slug}
                      </p>
                    )}
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Badge
                      variant={statusVariant(tenant.state)}
                      className="text-xs font-semibold"
                    >
                      {statusLabel(tenant.state)}
                    </Badge>
                    {(tenant.limit_status === "near" ||
                      tenant.limit_status === "over") && (
                      <Badge
                        variant={
                          tenant.limit_status === "over"
                            ? "destructive"
                            : "secondary"
                        }
                        className="text-[11px]"
                      >
                        {tenant.limit_status === "over"
                          ? t("limit_status_over")
                          : t("limit_status_near")}
                      </Badge>
                    )}
                  </div>
                </div>

                <div className="flex items-center justify-between pt-2 border-t border-border">
                  <div className="flex items-center gap-1.5">
                    <Badge variant="outline" className="text-xs">
                      {locale === "fa"
                        ? tenant.plan_name_fa
                        : tenant.plan_name_en}
                    </Badge>
                    <div className="flex items-center gap-1 ms-2">
                      {tenant.active_modules?.includes("inventory") && (
                        <Icon
                          name="box"
                          className="size-3.5 text-muted-foreground"
                        />
                      )}
                      {tenant.active_modules?.includes("finance") && (
                        <Icon
                          name="receipt"
                          className="size-3.5 text-muted-foreground"
                        />
                      )}
                      {tenant.active_modules?.includes("people") && (
                        <Icon
                          name="users"
                          className="size-3.5 text-muted-foreground"
                        />
                      )}
                    </div>
                  </div>

                  <Link href={`/tenants/${tenant.org_id}`}>
                    <Button
                      variant="outline"
                      size="sm"
                      className="min-h-11 px-3 text-xs"
                    >
                      {t("manage")}
                    </Button>
                  </Link>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
