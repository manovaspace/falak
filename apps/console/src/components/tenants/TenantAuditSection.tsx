"use client";

import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { listStaffAudit } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface TenantAuditSectionProps {
  orgID: string;
}

export function TenantAuditSection({ orgID }: TenantAuditSectionProps) {
  const { t, locale } = useI18n();
  const [expandedRow, setExpandedRow] = useState<string | null>(null);

  const { data, isLoading } = useQuery({
    queryKey: ["staff", "audit", "tenant", orgID],
    queryFn: async () => {
      const res = await listStaffAudit({
        query: {
          org_id: orgID,
          limit: 50,
        },
      });
      return res.data;
    },
  });

  const items = data?.items ?? [];

  const actionVariant = (action: string) => {
    if (action.includes("override") || action.includes("limits")) {
      return "secondary";
    }
    if (action.includes("enable") || action.includes("approved")) {
      return "default";
    }
    if (action.includes("disable") || action.includes("declined")) {
      return "destructive";
    }
    return "outline";
  };

  if (isLoading) {
    return (
      <div className="flex flex-col gap-3">
        <Skeleton className="h-20 w-full" />
        <Skeleton className="h-20 w-full" />
      </div>
    );
  }

  if (items.length === 0) {
    return (
      <Card className="border-border">
        <CardContent className="p-10 text-center text-sm text-muted-foreground">
          {t("empty_audit")}
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="flex flex-col gap-3">
      {items.map((entry) => {
        const isExpanded = expandedRow === entry.id;
        return (
          <Card key={entry.id} className="border-border bg-card">
            <CardContent className="flex flex-col gap-3 p-4">
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge
                    variant={actionVariant(entry.action)}
                    className="font-mono text-xs"
                  >
                    {entry.action}
                  </Badge>
                  <span className="text-xs text-muted-foreground">
                    {t("audit_on_target")}{" "}
                    <span className="font-mono font-semibold text-foreground">
                      {entry.target_type}
                    </span>
                  </span>
                </div>
                <span className="text-xs text-muted-foreground">
                  {new Date(entry.created_at).toLocaleString(
                    locale === "fa" ? "fa-IR" : "en-US",
                  )}
                </span>
              </div>

              <div className="grid grid-cols-1 gap-3 border-t border-border/60 pt-2 text-xs sm:grid-cols-2">
                <div>
                  <span className="text-muted-foreground">
                    {t("audit_actor_label")}:{" "}
                  </span>
                  <span className="font-mono font-medium text-foreground">
                    {entry.actor_subject}
                  </span>
                </div>
                <div>
                  <span className="text-muted-foreground">
                    {t("audit_reason_label")}:{" "}
                  </span>
                  <span className="font-medium text-foreground">
                    {entry.reason || "—"}
                  </span>
                </div>
              </div>

              {(entry.before != null || entry.after != null) && (
                <div className="pt-1">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => setExpandedRow(isExpanded ? null : entry.id)}
                    className="min-h-11 px-2 text-xs text-muted-foreground"
                  >
                    {isExpanded
                      ? t("audit_hide_details")
                      : t("audit_show_details")}
                  </Button>

                  {isExpanded && (
                    <div className="mt-2 grid grid-cols-1 gap-3 rounded-lg border border-border bg-muted/40 p-3 font-mono text-[11px] sm:grid-cols-2">
                      <div>
                        <span className="mb-1 block font-semibold text-muted-foreground">
                          {t("audit_before_label")}:
                        </span>
                        <pre className="overflow-x-auto whitespace-pre-wrap text-foreground">
                          {entry.before
                            ? JSON.stringify(entry.before, null, 2)
                            : "null"}
                        </pre>
                      </div>
                      <div>
                        <span className="mb-1 block font-semibold text-muted-foreground">
                          {t("audit_after_label")}:
                        </span>
                        <pre className="overflow-x-auto whitespace-pre-wrap text-foreground">
                          {entry.after
                            ? JSON.stringify(entry.after, null, 2)
                            : "null"}
                        </pre>
                      </div>
                    </div>
                  )}
                </div>
              )}
            </CardContent>
          </Card>
        );
      })}
    </div>
  );
}
