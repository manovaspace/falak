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
  Pagination,
  Row,
  RowList,
  Skeleton,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { memberDisplayName } from "../../../lib/members";
import { useCan } from "../../../shared/capabilities";
import { formatDateTime } from "../../../shared/format-date";
import {
  ACCESS_REQUESTS_PAGE_SIZE,
  useIamAccessRequests,
  useIamPermissions,
  useResolveIamAccessRequest,
  useSiteOptions,
} from "../api/iam";
import { useMemberScan } from "../api/members";
import { useLocationOptions } from "./location-options";

function formatScope(
  req: AccessRequest,
  t: (key: MessageKey) => string,
  siteNames: ReadonlyMap<string, string>,
  locationNames: ReadonlyMap<string, string>,
) {
  if (!req.scope) return t("accessScopeOrg");
  const kind =
    req.scope.type === "site" ? t("accessScopeSite") : t("accessScopeLocation");
  const name =
    req.scope.type === "site"
      ? siteNames.get(req.scope.id)
      : locationNames.get(req.scope.id);
  return name ? `${kind}: ${name}` : kind;
}

export function AccessRequestsSection() {
  const can = useCan();
  if (!can("iam.assignments.manage")) return null;
  return <AccessRequestsQueue />;
}

function AccessRequestsQueue() {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const [page, setPage] = useState(1);
  const requestsQuery = useIamAccessRequests(
    true,
    page,
    ACCESS_REQUESTS_PAGE_SIZE,
  );
  const resolveMutation = useResolveIamAccessRequest();
  const [notice, setNotice] = useState<{
    tone: "success" | "error";
    text: string;
  } | null>(null);

  const roster = useMemberScan("");
  const permissionsQuery = useIamPermissions(can("iam.roles.read"));
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const { locations } = useLocationOptions(can("inventory.catalog.read"));

  const memberBySubject = useMemo(
    () =>
      new Map((roster.data ?? []).map((member) => [member.subject, member])),
    [roster.data],
  );
  const permissionByKey = useMemo(
    () =>
      new Map(
        (permissionsQuery.data ?? []).flatMap((group) =>
          group.permissions.map(
            (permission) => [permission.key, permission] as const,
          ),
        ),
      ),
    [permissionsQuery.data],
  );
  const siteNames = useMemo(
    () => new Map(sites.map((site) => [site.id, site.name])),
    [sites],
  );
  const locationNames = useMemo(
    () =>
      new Map(
        locations.map((location) => [location.id, location.name[locale]]),
      ),
    [locations, locale],
  );

  const items = requestsQuery.data?.items ?? [];
  const total = requestsQuery.data?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / ACCESS_REQUESTS_PAGE_SIZE));

  useEffect(() => {
    if (requestsQuery.isSuccess && page > pageCount) setPage(pageCount);
  }, [requestsQuery.isSuccess, page, pageCount]);

  const requesterName = (subject: string) => {
    const member = memberBySubject.get(subject);
    return member ? memberDisplayName(member, locale) : t("memberUnnamed");
  };

  const permissionText = (key: string) => {
    const permission = permissionByKey.get(key);
    if (!permission) return key;
    const title = locale === "fa" ? permission.title_fa : permission.title_en;
    return title.trim() || key;
  };

  const scopeText = (req: AccessRequest) =>
    formatScope(req, t, siteNames, locationNames);

  async function handleResolve(id: string, decision: "approved" | "dismissed") {
    setNotice(null);
    try {
      await resolveMutation.mutateAsync({ id, decision });
      setNotice({ tone: "success", text: t("accessQueueResolved") });
    } catch {
      setNotice({ tone: "error", text: t("accessQueueResolveFailed") });
    }
  }

  const tableState: EntityListQueryState = {
    isLoading: requestsQuery.isLoading,
    isError: requestsQuery.isError,
    isEmpty:
      !requestsQuery.isLoading && !requestsQuery.isError && items.length === 0,
    hasActiveFilters: false,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("accessEmptyQueue"),
  };

  return (
    <section id="access-requests">
      <Card>
        <CardHeader>
          <CardTitle>
            <span className="text-base">{t("accessQueueTitle")}</span>
          </CardTitle>
        </CardHeader>
        <CardContent>
          {notice && (
            <Alert
              className="mb-3"
              variant={notice.tone === "error" ? "destructive" : undefined}
              role={notice.tone === "error" ? "alert" : "status"}
            >
              <AlertDescription>{notice.text}</AlertDescription>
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
                <TableHeader>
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
                </TableHeader>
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
                            className="min-w-11"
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
                            className="min-w-11"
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
                          <span className="font-medium">
                            {requesterName(req.subject)}
                          </span>
                          <ToneBadge tone="warning">
                            {t("accessStatusPending")}
                          </ToneBadge>
                        </div>
                        <p className="text-xs text-muted-foreground">
                          {[
                            permissionText(req.permission),
                            scopeText(req),
                            localizeDigits(
                              formatDateTime(req.created_at, locale, {
                                time: false,
                              }),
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
                    {requesterName(req.subject)}
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    {permissionText(req.permission)}
                  </TableCell>
                  <TableCell className={entityTableCellClass}>
                    {scopeText(req)}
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
                    {localizeDigits(
                      formatDateTime(req.created_at, locale, { time: false }),
                    )}
                  </TableCell>
                  <TableCell className={entityTableEndEdgeCellClass}>
                    <div className="flex items-center justify-end gap-1.5">
                      <Button
                        type="button"
                        size="sm"
                        className="min-w-11"
                        variant="outline"
                        disabled={resolveMutation.isPending}
                        onClick={() => void handleResolve(req.id, "dismissed")}
                      >
                        {t("accessDismiss")}
                      </Button>
                      <Button
                        type="button"
                        size="sm"
                        className="min-w-11"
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

          {total > ACCESS_REQUESTS_PAGE_SIZE ? (
            <Pagination
              className="mt-4"
              page={page}
              pageSize={ACCESS_REQUESTS_PAGE_SIZE}
              total={total}
              onChange={setPage}
              locale={locale}
              aria-label={t("listPagination")}
            />
          ) : null}
        </CardContent>
      </Card>
    </section>
  );
}
