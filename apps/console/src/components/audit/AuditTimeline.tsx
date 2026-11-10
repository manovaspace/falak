"use client";

import {
  Badge,
  Button,
  Card,
  CardContent,
  SearchInput,
  Skeleton,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import { listStaffAudit } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

export function AuditTimeline() {
  const { t, locale } = useI18n();
  const [actionFilter, setActionFilter] = useState("");
  const [orgFilter, setOrgFilter] = useState("");
  const [expandedRow, setExpandedRow] = useState<string | null>(null);

  const { data: auditData, isLoading } = useQuery({
    queryKey: ["staff", "audit", actionFilter, orgFilter],
    queryFn: async () => {
      const res = await listStaffAudit({
        query: {
          action: actionFilter || undefined,
          org_id: orgFilter || undefined,
          limit: 100,
        },
      });
      return res.data;
    },
  });

  const items = auditData?.items || [];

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

  return (
    <div className="flex flex-col gap-6">
      {/* Title */}
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-foreground">
          {t("nav_audit")}
        </h1>
        <p className="text-xs text-muted-foreground mt-0.5">
          سیاهه نظارت بر تمامی عملیات مدیریتی پرسنل، شامل هویت ثبت‌کننده، دلیل
          الزامی و جزئیات تغییرات.
        </p>
      </div>

      {/* Filters */}
      <Card className="border-border">
        <CardContent className="flex flex-col sm:flex-row gap-3 p-4">
          <div className="flex-1">
            <SearchInput
              placeholder={t("audit_search_placeholder")}
              value={actionFilter}
              onChange={(e) => setActionFilter(e.target.value)}
              onClear={() => setActionFilter("")}
              className="w-full text-xs"
            />
          </div>
          <div className="w-full sm:w-72">
            <input
              type="text"
              placeholder="فیلتر بر اساس شناسه مستأجر (UUID)..."
              value={orgFilter}
              onChange={(e) => setOrgFilter(e.target.value)}
              className="h-9 w-full rounded-md border border-input bg-background px-3 text-xs placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-ring"
            />
          </div>
        </CardContent>
      </Card>

      {/* Loading */}
      {isLoading && (
        <div className="flex flex-col gap-3">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-20 w-full" />
        </div>
      )}

      {/* Empty */}
      {!isLoading && items.length === 0 && (
        <Card className="border-border">
          <CardContent className="p-12 text-center text-muted-foreground text-sm">
            {t("empty_audit")}
          </CardContent>
        </Card>
      )}

      {/* Timeline List */}
      {!isLoading && items.length > 0 && (
        <div className="flex flex-col gap-3">
          {items.map((entry) => {
            const isExpanded = expandedRow === entry.id;
            return (
              <Card
                key={entry.id}
                className="border-border bg-card transition-shadow hover:shadow-sm"
              >
                <CardContent className="flex flex-col gap-3 p-4">
                  {/* Top line: Action, Target, Time */}
                  <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <Badge
                        variant={actionVariant(entry.action)}
                        className="font-mono text-xs"
                      >
                        {entry.action}
                      </Badge>
                      <span className="text-xs text-muted-foreground">
                        روی هدف:{" "}
                        <strong className="text-foreground font-mono">
                          {entry.target_type}:{entry.target_id}
                        </strong>
                      </span>
                    </div>

                    <span className="text-xs text-muted-foreground">
                      {new Date(entry.created_at).toLocaleString(
                        locale === "fa" ? "fa-IR" : "en-US",
                      )}
                    </span>
                  </div>

                  {/* Middle line: Actor, Org, Reason */}
                  <div className="flex flex-col gap-1 text-xs">
                    <div className="flex flex-wrap items-center gap-4 text-muted-foreground">
                      <span>
                        پرسنل اقدام‌کننده:{" "}
                        <span className="font-semibold text-foreground font-mono">
                          {entry.actor_subject}
                        </span>
                      </span>
                      <span>
                        مستأجر:{" "}
                        <Link
                          href={`/tenants/${entry.org_id}`}
                          className="font-mono text-primary hover:underline"
                        >
                          {entry.org_id}
                        </Link>
                      </span>
                    </div>

                    {/* Mandatory Reason */}
                    {entry.reason && (
                      <div className="mt-1 rounded bg-muted/40 p-2 text-foreground border border-border/50">
                        <span className="font-semibold text-muted-foreground me-1.5">
                          علت ثبت‌شده:
                        </span>
                        <span>{entry.reason}</span>
                      </div>
                    )}
                  </div>

                  {/* Diff Inspector Toggle */}
                  {(entry.before || entry.after) && (
                    <div className="pt-2 border-t border-border/50 flex flex-col gap-2">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() =>
                          setExpandedRow(isExpanded ? null : entry.id)
                        }
                        className="h-7 w-fit text-[11px] px-2 text-muted-foreground hover:text-foreground"
                      >
                        {isExpanded
                          ? "بستن جزئیات تغییرات"
                          : "مشاهده جزئیات تغییرات (Before / After)"}
                      </Button>

                      {isExpanded && (
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-3 p-3 rounded-md bg-muted/60 font-mono text-[11px] overflow-x-auto">
                          <div>
                            <span className="text-muted-foreground font-sans block mb-1">
                              قبل از تغییر (Before):
                            </span>
                            <pre className="text-foreground">
                              {JSON.stringify(entry.before, null, 2) || "null"}
                            </pre>
                          </div>
                          <div>
                            <span className="text-muted-foreground font-sans block mb-1">
                              بعد از تغییر (After):
                            </span>
                            <pre className="text-foreground">
                              {JSON.stringify(entry.after, null, 2) || "null"}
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
      )}
    </div>
  );
}
