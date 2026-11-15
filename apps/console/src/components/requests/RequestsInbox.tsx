"use client";

import {
  Badge,
  Button,
  Card,
  CardContent,
  Skeleton,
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
        return "secondary";
      case "approved":
        return "default";
      case "declined":
        return "destructive";
      default:
        return "outline";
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
        return <Icon name="box" className="size-4" />;
      case "finance":
        return <Icon name="receipt" className="size-4" />;
      case "people":
        return <Icon name="users" className="size-4" />;
      default:
        return <Icon name="box" className="size-4" />;
    }
  };

  return (
    <div className="flex flex-col gap-6">
      {/* Title */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          {t("nav_requests")}
        </h1>
        <p className="text-xs text-muted-foreground mt-0.5">
          {t("requests_description")}
        </p>
      </div>

      {/* Filter Chips */}
      <div className="flex flex-wrap items-center gap-2">
        {(["open", "approved", "declined", "all"] as const).map((s) => (
          <Button
            key={s}
            variant={statusFilter === s ? "default" : "outline"}
            size="sm"
            onClick={() => setStatusFilter(s)}
            className="h-8 px-3 text-xs rounded-full font-medium"
          >
            {s === "all" ? t("status_all") : statusLabel(s)}
          </Button>
        ))}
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
        <Card className="border-border">
          <CardContent className="flex flex-col items-center justify-center p-12 text-center">
            <p className="text-sm font-medium text-muted-foreground">
              {t("empty_requests")}
            </p>
          </CardContent>
        </Card>
      )}

      {/* Table (>= md) */}
      {!isLoading && requests.length > 0 && (
        <div className="hidden md:block overflow-hidden rounded-lg border border-border bg-card">
          <table className="w-full text-start text-sm">
            <TableHeader className="bg-muted/50 border-b border-border">
              <TableRow>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_tenant")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_requested_module")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_customer_note")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("status_label")}
                </TableHead>
                <TableHead className="py-3 px-4 font-semibold text-foreground">
                  {t("col_submitted_at")}
                </TableHead>
                <TableHead className="py-3 px-4 text-end font-semibold text-foreground">
                  {t("col_actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <tbody className="divide-y divide-border">
              {requests.map((r) => (
                <TableRow
                  key={r.id}
                  className="hover:bg-muted/30 transition-colors"
                >
                  <TableCell className="py-3.5 px-4">
                    <div className="flex flex-col">
                      <Link
                        href={`/tenants/${r.org_id}`}
                        className="font-bold text-foreground hover:underline"
                      >
                        {r.org_name || r.org_slug}
                      </Link>
                      <span className="font-mono text-xs text-muted-foreground">
                        {r.org_slug}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <div className="flex items-center gap-2">
                      <div className="flex size-7 items-center justify-center rounded bg-muted text-foreground">
                        {moduleIcon(r.module)}
                      </div>
                      <span className="font-semibold text-foreground text-xs">
                        {r.module}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-xs text-muted-foreground max-w-xs truncate">
                    {r.note ? `"${r.note}"` : "—"}
                  </TableCell>
                  <TableCell className="py-3.5 px-4">
                    <Badge
                      variant={statusVariant(r.status)}
                      className="text-xs font-semibold"
                    >
                      {statusLabel(r.status)}
                    </Badge>
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-xs text-muted-foreground">
                    {new Date(r.created_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )}
                  </TableCell>
                  <TableCell className="py-3.5 px-4 text-end">
                    {r.status === "open" ? (
                      <div className="flex items-center justify-end gap-1.5">
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() =>
                            setResolveTarget({ request: r, mode: "declined" })
                          }
                          className="h-8 px-2.5 text-xs text-destructive hover:bg-destructive/10"
                        >
                          {t("decline")}
                        </Button>
                        <Button
                          size="sm"
                          onClick={() =>
                            setResolveTarget({ request: r, mode: "approved" })
                          }
                          className="h-8 px-2.5 text-xs"
                        >
                          {t("approve")}
                        </Button>
                      </div>
                    ) : (
                      <span className="text-xs text-muted-foreground italic">
                        {t("requests_completed")}
                      </span>
                    )}
                  </TableCell>
                </TableRow>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Cards (< md) */}
      {!isLoading && requests.length > 0 && (
        <div className="grid grid-cols-1 gap-3 md:hidden">
          {requests.map((r) => (
            <Card key={r.id} className="border-border">
              <CardContent className="flex flex-col gap-3 p-4">
                <div className="flex items-start justify-between">
                  <div>
                    <Link
                      href={`/tenants/${r.org_id}`}
                      className="font-bold text-foreground hover:underline"
                    >
                      {r.org_name || r.org_slug}
                    </Link>
                    <p className="font-mono text-xs text-muted-foreground">
                      {r.org_slug}
                    </p>
                  </div>
                  <Badge
                    variant={statusVariant(r.status)}
                    className="text-xs font-semibold"
                  >
                    {statusLabel(r.status)}
                  </Badge>
                </div>

                <div className="flex items-center gap-2 py-1">
                  <div className="flex size-7 items-center justify-center rounded bg-muted text-foreground">
                    {moduleIcon(r.module)}
                  </div>
                  <span className="font-semibold text-xs text-foreground">
                    {t("module_label")} {r.module}
                  </span>
                </div>

                {r.note && (
                  <p className="text-xs text-muted-foreground italic bg-muted/30 p-2 rounded">
                    "{r.note}"
                  </p>
                )}

                <div className="flex items-center justify-between pt-2 border-t border-border">
                  <span className="text-xs text-muted-foreground">
                    {new Date(r.created_at).toLocaleDateString(
                      locale === "fa" ? "fa-IR" : "en-US",
                    )}
                  </span>

                  {r.status === "open" && (
                    <div className="flex items-center gap-1.5">
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() =>
                          setResolveTarget({ request: r, mode: "declined" })
                        }
                        className="h-8 px-2.5 text-xs text-destructive hover:bg-destructive/10"
                      >
                        {t("decline")}
                      </Button>
                      <Button
                        size="sm"
                        onClick={() =>
                          setResolveTarget({ request: r, mode: "approved" })
                        }
                        className="h-8 px-2.5 text-xs"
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
