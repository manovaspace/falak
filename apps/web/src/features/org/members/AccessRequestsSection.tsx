"use client";

import type { AccessRequest } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  EmptyState,
  type EntityListQueryState,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  Row,
  RowList,
  Skeleton,
  TableCell,
  TableHead,
  TableRow,
} from "@manovaspace/ui";
import { useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { useIamAccessRequests, useResolveIamAccessRequest } from "../api/iam";

function formatRequestDate(
  iso: string,
  locale: "fa" | "en",
  localizeDigits: (s: string) => string,
) {
  const instant = new Date(iso);
  if (Number.isNaN(instant.getTime())) return iso;
  const formatted = new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    {
      year: "numeric",
      month: "short",
      day: "numeric",
      timeZone: "Asia/Tehran",
    },
  ).format(instant);
  return locale === "fa" ? localizeDigits(formatted) : formatted;
}

function formatScope(req: AccessRequest, orgLabel: string) {
  if (!req.scope) return orgLabel;
  return req.scope.id ? `${req.scope.type}: ${req.scope.id}` : req.scope.type;
}

export function AccessRequestsSection() {
  const can = useCan();
  if (!can("iam.assignments.manage")) return null;
  return <AccessRequestsQueue />;
}

function AccessRequestsQueue() {
  const { t, locale, localizeDigits } = useI18n();
  const requestsQuery = useIamAccessRequests(true);
  const resolveMutation = useResolveIamAccessRequest();
  const [notice, setNotice] = useState<string | null>(null);

  const items = requestsQuery.data?.items ?? [];

  async function handleResolve(id: string, decision: "approved" | "dismissed") {
    setNotice(null);
    await resolveMutation.mutateAsync({ id, decision });
    setNotice(t("accessQueueResolved"));
  }

  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    hasActiveFilters: false,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("accessEmptyQueue"),
  };

  return (
    <section id="access-requests" className="mt-6">
      <Card>
        <CardHeader>
          <CardTitle>
            <span className="text-base">{t("accessQueueTitle")}</span>
          </CardTitle>
        </CardHeader>
        <CardContent>
          {notice && (
            <Alert className="mb-3">
              <AlertDescription>{notice}</AlertDescription>
            </Alert>
          )}

          {requestsQuery.isLoading ? (
            <div className="space-y-3">
              {["r1", "r2"].map((id) => (
                <div key={id} className="h-12 w-full">
                  <Skeleton className="w-full" />
                </div>
              ))}
            </div>
          ) : requestsQuery.isError ? (
            <InlineLoadError
              message={t("listLoadFailed")}
              onRetry={() => void requestsQuery.refetch()}
            />
          ) : items.length === 0 ? (
            <EmptyState title={t("accessEmptyQueue")} />
          ) : (
            <AdaptiveEntityTable
              colSpan={7}
              state={tableState}
              header={
                <TableRow className={entityTableHeaderRowClass}>
                  <TableHead className={entityTableStartEdgeCellClass}>
                    {t("accessRequesterColumn")}
                  </TableHead>
                  <TableHead className={entityTableCellClass}>
                    {t("accessPermissionColumn")}
                  </TableHead>
                  <TableHead className={entityTableCellClass}>
                    {t("accessScopeColumn")}
                  </TableHead>
                  <TableHead className={entityTableCellClass}>
                    {t("accessStatusColumn")}
                  </TableHead>
                  <TableHead className={entityTableCellClass}>
                    {t("accessNoteColumn")}
                  </TableHead>
                  <TableHead className={entityTableCellClass}>
                    {t("accessCreatedAtColumn")}
                  </TableHead>
                  <TableHead className={entityTableEndEdgeCellClass}>
                    <span className="sr-only">{t("accessApprove")}</span>
                  </TableHead>
                </TableRow>
              }
              mobile={
                <RowList variant="flush">
                  {items.map((req) => (
                    <Row
                      key={req.id}
                      trailing={
                        <div className="flex items-center gap-1.5">
                          <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            disabled={resolveMutation.isPending}
                            onClick={() =>
                              void handleResolve(req.id, "dismissed")
                            }
                          >
                            {t("accessDismiss")}
                          </Button>
                          <Button
                            type="button"
                            size="sm"
                            disabled={resolveMutation.isPending}
                            onClick={() =>
                              void handleResolve(req.id, "approved")
                            }
                          >
                            {t("accessApprove")}
                          </Button>
                        </div>
                      }
                    >
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="font-medium">{req.subject}</span>
                          <ToneBadge tone="warning">
                            {t("accessStatusPending")}
                          </ToneBadge>
                        </div>
                        <p className="text-xs text-muted-foreground">
                          {[
                            req.permission,
                            formatScope(req, t("orgActive")),
                            formatRequestDate(
                              req.created_at,
                              locale,
                              localizeDigits,
                            ),
                          ].join(" · ")}
                        </p>
                      </div>
                    </Row>
                  ))}
                </RowList>
              }
            >
              {items.map((req) => (
                <TableRow key={req.id}>
                  <TableCell className={entityTableStartEdgeCellClass}>
                    {req.subject}
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    {req.permission}
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    {formatScope(req, t("orgActive"))}
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    <ToneBadge tone="warning">
                      {t("accessStatusPending")}
                    </ToneBadge>
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    {req.note || "—"}
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    {formatRequestDate(req.created_at, locale, localizeDigits)}
                  </TableCell>
                  <TableCell className={entityTableEndEdgeCellClass}>
                    <div className="flex items-center justify-end gap-1.5">
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={resolveMutation.isPending}
                        onClick={() => void handleResolve(req.id, "dismissed")}
                      >
                        {t("accessDismiss")}
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        disabled={resolveMutation.isPending}
                        onClick={() => void handleResolve(req.id, "approved")}
                      >
                        {t("accessApprove")}
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </AdaptiveEntityTable>
          )}
        </CardContent>
      </Card>
    </section>
  );
}
