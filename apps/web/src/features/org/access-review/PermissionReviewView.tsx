"use client";

import type { AccessReviewPermissionResponse } from "@falak/core/api/generated";
import {
  Badge,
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
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { useI18n } from "../../../lib/i18n";
import { formatReviewExpiry, formatReviewScope } from "./model/review-query";

export function PermissionReviewView({
  permission,
  data,
  isLoading,
  isError,
  onRetry,
  siteNames,
}: {
  permission: string;
  data: AccessReviewPermissionResponse | undefined;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
  siteNames: ReadonlyMap<string, string>;
}) {
  const { t, locale, localizeDigits } = useI18n();

  if (!permission) {
    return <EmptyState title={t("accessReviewInitialPermission")} />;
  }

  if (isLoading) {
    return (
      <div className="space-y-3">
        {["p1", "p2", "p3"].map((id) => (
          <div key={id} className="h-12 w-full">
            <Skeleton className="w-full" />
          </div>
        ))}
      </div>
    );
  }

  if (isError || !data) {
    return <InlineLoadError message={t("listLoadFailed")} onRetry={onRetry} />;
  }

  if (data.members.length === 0) {
    return <EmptyState title={t("accessReviewEmpty")} />;
  }

  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    hasActiveFilters: false,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("accessReviewEmpty"),
  };

  return (
    <AdaptiveEntityTable
      colSpan={6}
      state={tableState}
      header={
        <TableRow className={entityTableHeaderRowClass}>
          <TableHead className={entityTableStartEdgeCellClass}>
            {t("accessReviewMemberColumn")}
          </TableHead>
          <TableHead className={entityTableCellClass}>
            {t("accessReviewRoleColumn")}
          </TableHead>
          <TableHead className={entityTableCellClass}>
            {t("accessReviewScopeColumn")}
          </TableHead>
          <TableHead className={entityTableCellClass}>
            {t("accessReviewSourceColumn")}
          </TableHead>
          <TableHead className={entityTableCellClass}>
            {t("accessReviewExpiryColumn")}
          </TableHead>
          <TableHead className={entityTableEndEdgeCellClass}>
            {t("accessReviewImpliesColumn")}
          </TableHead>
        </TableRow>
      }
      mobile={
        <RowList
          variant="flush"
          className="grid grid-cols-1 gap-0 md:grid-cols-2"
        >
          {data.members.map((row) => {
            const name =
              row.display_name?.trim() || t("accessReviewUnnamedMember");
            const scopeText = formatReviewScope(row.scope, t, siteNames);
            const expiryText = formatReviewExpiry(
              row.expires_at,
              locale,
              localizeDigits,
              t("accessReviewNoExpiry"),
            );
            const sourceText =
              row.source_type === "direct"
                ? t("accessReviewDirectGrant")
                : t("accessReviewInheritedGrant");
            return (
              <Row
                key={`${row.subject}-${row.role}-${row.source}`}
                trailing={
                  <Badge variant="outline">{row.role_name ?? row.role}</Badge>
                }
              >
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span>{name}</span>
                    {row.via_implies && (
                      <Badge variant="secondary">
                        {t("accessReviewViaImplies")}
                      </Badge>
                    )}
                  </div>
                  <p className="text-xs text-muted-foreground">
                    {[scopeText, sourceText, expiryText].join(" · ")}
                  </p>
                </div>
              </Row>
            );
          })}
        </RowList>
      }
    >
      {data.members.map((row) => {
        const name = row.display_name?.trim() || t("accessReviewUnnamedMember");
        return (
          <TableRow key={`${row.subject}-${row.role}-${row.source}`}>
            <TableCell className={entityTableStartEdgeCellClass}>
              {name}
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <Badge variant="outline">{row.role_name ?? row.role}</Badge>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {formatReviewScope(row.scope, t, siteNames)}
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {row.source_type === "direct"
                ? t("accessReviewDirectGrant")
                : t("accessReviewInheritedGrant")}
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {formatReviewExpiry(
                row.expires_at,
                locale,
                localizeDigits,
                t("accessReviewNoExpiry"),
              )}
            </TableCell>
            <TableCell className={entityTableEndEdgeCellClass}>
              {row.via_implies ? (
                <Badge variant="secondary">{t("accessReviewViaImplies")}</Badge>
              ) : (
                "—"
              )}
            </TableCell>
          </TableRow>
        );
      })}
    </AdaptiveEntityTable>
  );
}
