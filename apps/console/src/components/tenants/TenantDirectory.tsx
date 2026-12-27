"use client";

import {
  Badge,
  Button,
  Card,
  CardContent,
  EmptyState,
  SearchInput,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Skeleton,
  Table,
  TableBody,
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

  const hasFilters =
    search.trim().length > 0 ||
    statusFilter !== "all" ||
    planFilter !== "all" ||
    limitFilter !== "all";

  const clearFilters = () => {
    setSearch("");
    setStatusFilter("all");
    setPlanFilter("all");
    setLimitFilter("all");
  };

  const statusVariant = (status: string) => {
    switch (status.toLowerCase()) {
      case "active":
        return "success";
      case "trial":
        return "warning";
      case "suspended":
      case "expired":
        return "danger";
      default:
        return "neutral";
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

  const moduleMeta = (mod: string) => {
    switch (mod) {
      case "inventory":
        return {
          icon: "box" as const,
          label: t("module_inventory_short"),
          title: t("module_inventory"),
        };
      case "finance":
        return {
          icon: "receipt" as const,
          label: t("module_finance_short"),
          title: t("module_finance"),
        };
      case "people":
        return {
          icon: "users" as const,
          label: t("module_people_short"),
          title: t("module_people"),
        };
      default:
        return null;
    }
  };

  const totalCount = tenantsData?.total ?? tenants.length;

  return (
    <div className="flex flex-col gap-5">
      {/* Page Header — title and primary CTA on one baseline */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-2.5">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            {t("nav_tenants")}
          </h1>
          <Badge variant="neutral" className="tabular-nums">
            {localizeDigits(totalCount)}
          </Badge>
        </div>
        <Button
          size="sm"
          onClick={() => setCreateOpen(true)}
          className="min-h-10 w-full gap-1.5 sm:w-auto"
        >
          <Icon name="plus" className="size-4" />
          {t("new_tenant")}
        </Button>
      </div>

      <CreateTenantDialog open={createOpen} onOpenChange={setCreateOpen} />

      {/* Compact Inline Filter Toolbar */}
      <div className="flex flex-col gap-2.5 lg:flex-row lg:items-center lg:justify-between">
        <div className="w-full lg:max-w-sm">
          <SearchInput
            placeholder={t("search_placeholder")}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            onClear={() => setSearch("")}
            className="w-full"
          />
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Select value={statusFilter} onValueChange={setStatusFilter}>
            <SelectTrigger className="h-9 w-auto min-w-36" size="sm">
              <SelectValue placeholder={t("all_statuses")} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{t("all_statuses")}</SelectItem>
              <SelectItem value="active">{t("status_active")}</SelectItem>
              <SelectItem value="trial">{t("status_trial")}</SelectItem>
              <SelectItem value="suspended">{t("status_suspended")}</SelectItem>
              <SelectItem value="expired">{t("status_expired")}</SelectItem>
            </SelectContent>
          </Select>

          {plans.length > 0 && (
            <Select value={planFilter} onValueChange={setPlanFilter}>
              <SelectTrigger className="h-9 w-auto min-w-36" size="sm">
                <SelectValue placeholder={t("all_plans")} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{t("all_plans")}</SelectItem>
                {plans.map((p) => (
                  <SelectItem key={p.key} value={p.key}>
                    {locale === "fa" ? p.name_fa : p.name_en}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}

          <Select
            value={limitFilter}
            onValueChange={(value) =>
              setLimitFilter(value === "attention" ? "attention" : "all")
            }
          >
            <SelectTrigger className="h-9 w-auto min-w-36" size="sm">
              <SelectValue placeholder={t("limit_status_all")} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{t("limit_status_all")}</SelectItem>
              <SelectItem value="attention">
                {t("limit_status_attention")}
              </SelectItem>
            </SelectContent>
          </Select>

          {hasFilters && (
            <Button
              variant="ghost"
              size="sm"
              onClick={clearFilters}
              className="h-9 px-2.5 text-xs text-muted-foreground"
            >
              {t("clear_filters")}
            </Button>
          )}
        </div>
      </div>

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
        <EmptyState
          title={t("empty_tenants")}
          action={
            hasFilters ? (
              <Button variant="outline" size="sm" onClick={clearFilters}>
                {t("clear_filters")}
              </Button>
            ) : undefined
          }
        />
      )}

      {/* Desktop Table (>= md) */}
      {!isLoading && displayedTenants.length > 0 && (
        <div className="hidden md:block overflow-hidden rounded-lg border border-border bg-card">
          <Table>
            <TableHeader className="bg-muted/40">
              <TableRow>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_tenant")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("plan_label")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("status_label")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_active_modules")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("created_at_label")}
                </TableHead>
                <TableHead className="px-4 text-end font-semibold text-foreground">
                  {t("col_actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {displayedTenants.map((tenant) => (
                <TableRow key={tenant.org_id}>
                  <TableCell className="px-4 py-3">
                    <div className="flex flex-col items-start gap-0.5">
                      <Link
                        href={`/tenants/${tenant.org_id}`}
                        className="font-semibold text-foreground hover:underline"
                      >
                        {tenant.name || tenant.slug || t("tenant_unnamed")}
                      </Link>
                      {tenant.slug && (
                        <span
                          className="self-start text-start text-xs text-muted-foreground"
                          dir="ltr"
                        >
                          {tenantHost(tenant.slug)}
                        </span>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <Badge variant="outline">
                        {locale === "fa"
                          ? tenant.plan_name_fa
                          : tenant.plan_name_en}
                      </Badge>
                      {(tenant.limit_status === "near" ||
                        tenant.limit_status === "over") && (
                        <Badge
                          variant={
                            tenant.limit_status === "over"
                              ? "danger"
                              : "warning"
                          }
                        >
                          {tenant.limit_status === "over"
                            ? t("limit_status_over")
                            : t("limit_status_near")}
                        </Badge>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <Badge variant={statusVariant(tenant.state)}>
                      {statusLabel(tenant.state)}
                    </Badge>
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <div className="flex flex-wrap items-center gap-1.5">
                      {tenant.active_modules?.map((mod) => {
                        const meta = moduleMeta(mod);
                        if (!meta) return null;
                        return (
                          <Badge
                            key={mod}
                            variant="neutral"
                            title={meta.title}
                            className="gap-1"
                          >
                            <Icon name={meta.icon} className="size-3" />
                            <span>{meta.label}</span>
                          </Badge>
                        );
                      })}
                    </div>
                  </TableCell>
                  <TableCell className="px-4 py-3 text-xs text-muted-foreground tabular-nums">
                    {new Date(tenant.provisioned_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )}
                  </TableCell>
                  <TableCell className="px-4 py-3 text-end">
                    <Button asChild variant="ghost" size="sm">
                      <Link href={`/tenants/${tenant.org_id}`}>
                        {t("manage")}
                      </Link>
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      {/* Adaptive Mobile Cards (< md) */}
      {!isLoading && displayedTenants.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:hidden">
          {displayedTenants.map((tenant) => (
            <Card key={tenant.org_id} className="border-border">
              <CardContent className="flex flex-col gap-3 p-4">
                <div className="flex items-start justify-between gap-2">
                  <div className="flex flex-col items-start gap-0.5 min-w-0">
                    <h2 className="truncate font-bold text-foreground">
                      {tenant.name || tenant.slug || t("tenant_unnamed")}
                    </h2>
                    {tenant.slug && (
                      <p
                        dir="ltr"
                        className="self-start text-start text-xs text-muted-foreground"
                      >
                        {tenantHost(tenant.slug)}
                      </p>
                    )}
                  </div>
                  <div className="flex flex-wrap items-center justify-end gap-1.5">
                    <Badge variant={statusVariant(tenant.state)}>
                      {statusLabel(tenant.state)}
                    </Badge>
                    {(tenant.limit_status === "near" ||
                      tenant.limit_status === "over") && (
                      <Badge
                        variant={
                          tenant.limit_status === "over" ? "danger" : "warning"
                        }
                      >
                        {tenant.limit_status === "over"
                          ? t("limit_status_over")
                          : t("limit_status_near")}
                      </Badge>
                    )}
                  </div>
                </div>

                <div className="flex items-center justify-between gap-2 border-t border-border pt-2.5">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Badge variant="outline">
                      {locale === "fa"
                        ? tenant.plan_name_fa
                        : tenant.plan_name_en}
                    </Badge>
                    {tenant.active_modules?.map((mod) => {
                      const meta = moduleMeta(mod);
                      if (!meta) return null;
                      return (
                        <Badge
                          key={mod}
                          variant="neutral"
                          title={meta.title}
                          className="gap-1"
                        >
                          <Icon name={meta.icon} className="size-3" />
                          <span>{meta.label}</span>
                        </Badge>
                      );
                    })}
                  </div>

                  <Button asChild variant="ghost" size="sm">
                    <Link href={`/tenants/${tenant.org_id}`}>
                      {t("manage")}
                    </Link>
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
