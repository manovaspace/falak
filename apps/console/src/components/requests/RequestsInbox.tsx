"use client";

import {
  Badge,
  Button,
  Card,
  CardContent,
  EmptyState,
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
import {
  listStaffModuleRequests,
  type StaffModuleRequestItem,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon } from "../Icon";
import { ResolveRequestDialog } from "./ResolveRequestDialog";

export function RequestsInbox() {
  const { t, locale } = useI18n();
  const [statusFilter, setStatusFilter] = useState<
    "open" | "approved" | "declined" | "all"
  >("open");
  const [resolveTarget, setResolveTarget] = useState<{
    request: StaffModuleRequestItem;
    mode: "approved" | "declined";
  } | null>(null);

  const { data: requestsData, isLoading } = useQuery({
    queryKey: ["staff", "requests", statusFilter],
    queryFn: async () => {
      const res = await listStaffModuleRequests({
        query: {
          status: statusFilter !== "all" ? statusFilter : undefined,
        },
      });
      return res.data;
    },
  });

  const requests = requestsData?.items || [];

  const statusVariant = (status: string) => {
    switch (status.toLowerCase()) {
      case "open":
        return "warning";
      case "approved":
        return "success";
      case "declined":
        return "danger";
      default:
        return "neutral";
    }
  };

  const statusLabel = (status: string) => {
    switch (status.toLowerCase()) {
      case "open":
        return t("status_open");
      case "approved":
        return t("status_approved");
      case "declined":
        return t("status_declined");
      case "cancelled":
        return t("status_cancelled");
      default:
        return status;
    }
  };

  const moduleIcon = (moduleName: string) => {
    switch (moduleName) {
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
    <div className="flex flex-col gap-5">
      {/* Header + Filter on one baseline */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="flex flex-col gap-1">
          <h1 className="text-2xl font-bold tracking-tight text-foreground">
            {t("nav_requests")}
          </h1>
          <p className="text-xs text-muted-foreground">
            {t("requests_description")}
          </p>
        </div>

        <Select
          value={statusFilter}
          onValueChange={(value) =>
            setStatusFilter(value as "open" | "approved" | "declined" | "all")
          }
        >
          <SelectTrigger className="h-9 w-auto min-w-36 shrink-0" size="sm">
            <SelectValue placeholder={t("status_open")} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="open">{t("status_open")}</SelectItem>
            <SelectItem value="approved">{t("status_approved")}</SelectItem>
            <SelectItem value="declined">{t("status_declined")}</SelectItem>
            <SelectItem value="all">{t("all_statuses")}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Loading */}
      {isLoading && (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-14 w-full" />
          <Skeleton className="h-14 w-full" />
          <Skeleton className="h-14 w-full" />
        </div>
      )}

      {/* Empty State */}
      {!isLoading && requests.length === 0 && (
        <EmptyState title={t("empty_requests")} />
      )}

      {/* Table (>= md) */}
      {!isLoading && requests.length > 0 && (
        <div className="hidden md:block overflow-hidden rounded-lg border border-border bg-card">
          <Table>
            <TableHeader className="bg-muted/40">
              <TableRow>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_tenant")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_requested_module")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_customer_note")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("status_label")}
                </TableHead>
                <TableHead className="px-4 font-semibold text-foreground">
                  {t("col_submitted_at")}
                </TableHead>
                <TableHead className="px-4 text-end font-semibold text-foreground">
                  {t("col_actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {requests.map((r) => (
                <TableRow key={r.id}>
                  <TableCell className="px-4 py-3">
                    <div className="flex flex-col items-start gap-0.5">
                      <Link
                        href={`/tenants/${r.org_id}`}
                        className="font-semibold text-foreground hover:underline"
                      >
                        {r.org_name || r.org_slug}
                      </Link>
                      {r.org_slug && (
                        <span
                          dir="ltr"
                          className="self-start text-start text-xs text-muted-foreground"
                        >
                          {r.org_slug}
                        </span>
                      )}
                    </div>
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <Badge variant="neutral" className="gap-1">
                      {moduleIcon(r.module)}
                      <span>{r.module}</span>
                    </Badge>
                  </TableCell>
                  <TableCell className="max-w-xs truncate px-4 py-3 text-xs text-muted-foreground">
                    {r.note ? `"${r.note}"` : "—"}
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <Badge variant={statusVariant(r.status)}>
                      {statusLabel(r.status)}
                    </Badge>
                  </TableCell>
                  <TableCell className="px-4 py-3 text-xs text-muted-foreground tabular-nums">
                    {new Date(r.created_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )}
                  </TableCell>
                  <TableCell className="px-4 py-3 text-end">
                    {r.status === "open" ? (
                      <div className="flex items-center justify-end gap-1.5">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() =>
                            setResolveTarget({ request: r, mode: "declined" })
                          }
                          className="text-destructive"
                        >
                          {t("decline")}
                        </Button>
                        <Button
                          size="sm"
                          onClick={() =>
                            setResolveTarget({ request: r, mode: "approved" })
                          }
                        >
                          {t("approve")}
                        </Button>
                      </div>
                    ) : (
                      <span className="text-xs text-muted-foreground">
                        {t("requests_completed")}
                      </span>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      {/* Cards (< md) */}
      {!isLoading && requests.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:hidden">
          {requests.map((r) => (
            <Card key={r.id} className="border-border">
              <CardContent className="flex flex-col gap-3 p-4">
                <div className="flex items-start justify-between gap-2">
                  <div className="flex flex-col items-start gap-0.5">
                    <Link
                      href={`/tenants/${r.org_id}`}
                      className="font-bold text-foreground hover:underline"
                    >
                      {r.org_name || r.org_slug}
                    </Link>
                    {r.org_slug && (
                      <p
                        dir="ltr"
                        className="self-start text-start text-xs text-muted-foreground"
                      >
                        {r.org_slug}
                      </p>
                    )}
                  </div>
                  <Badge variant={statusVariant(r.status)}>
                    {statusLabel(r.status)}
                  </Badge>
                </div>

                <Badge variant="neutral" className="gap-1">
                  {moduleIcon(r.module)}
                  <span>
                    {t("module_label")} {r.module}
                  </span>
                </Badge>

                {r.note && (
                  <p className="rounded bg-muted/40 p-2 text-xs text-muted-foreground">
                    "{r.note}"
                  </p>
                )}

                <div className="flex items-center justify-between border-t border-border pt-2.5">
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {new Date(r.created_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )}
                  </span>

                  {r.status === "open" && (
                    <div className="flex items-center gap-1.5">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() =>
                          setResolveTarget({ request: r, mode: "declined" })
                        }
                        className="text-destructive"
                      >
                        {t("decline")}
                      </Button>
                      <Button
                        size="sm"
                        onClick={() =>
                          setResolveTarget({ request: r, mode: "approved" })
                        }
                      >
                        {t("approve")}
                      </Button>
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Resolve Dialog */}
      {resolveTarget && (
        <ResolveRequestDialog
          key={resolveTarget.request.id}
          open={!!resolveTarget}
          onOpenChange={(open) => !open && setResolveTarget(null)}
          request={resolveTarget.request}
          mode={resolveTarget.mode}
        />
      )}
    </div>
  );
}
