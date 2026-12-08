"use client";

import type { AccessReviewMemberResponse } from "@falak/core/api/generated";
import {
  Badge,
  Card,
  CardContent,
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
import Link from "next/link";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import {
  formatAmountLimitToman,
  formatReviewExpiry,
  formatReviewScope,
  memberStatusLabelKey,
  memberStatusTone,
} from "./model/review-query";

export function MemberReviewView({
  subject,
  data,
  isLoading,
  isError,
  onRetry,
  siteNames,
}: {
  subject: string;
  data: AccessReviewMemberResponse | undefined;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
  siteNames: ReadonlyMap<string, string>;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const canManageAssignments = can("iam.assignments.manage");

  if (!subject) {
    return <EmptyState title={t("accessReviewInitialMember")} />;
  }

  if (isLoading) {
    return (
      <div className="space-y-3">
        <div className="h-16 w-full">
          <Skeleton className="w-full" />
        </div>
        {["m1", "m2", "m3"].map((id) => (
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

  const displayName =
    data.display_name?.trim() || t("accessReviewUnnamedMember");
  const tomanLabel = t("toman");

  const tableState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: false,
    hasActiveFilters: false,
    loadErrorMessage: t("listLoadFailed"),
    emptyMessage: t("accessReviewEmpty"),
  };

  return (
    <div className="space-y-4">
      <Card>
        <CardContent>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-base font-semibold">{displayName}</span>
              <ToneBadge tone={memberStatusTone(data.status)}>
                {t(memberStatusLabelKey(data.status))}
              </ToneBadge>
            </div>
            {canManageAssignments && (
              <Link
                href="/org/members"
                className="text-sm font-medium text-primary underline-offset-4 hover:underline"
              >
                {t("accessReviewEditAssignment")}
              </Link>
            )}
          </div>
        </CardContent>
      </Card>

      {data.permissions.length === 0 ? (
        <EmptyState title={t("accessReviewEmpty")} />
      ) : (
        <AdaptiveEntityTable
          colSpan={7}
          state={tableState}
          header={
            <TableRow className={entityTableHeaderRowClass}>
              <TableHead className={entityTableStartEdgeCellClass}>
                {t("accessReviewPermissionColumn")}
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
                {t("accessReviewMaxAmountColumn")}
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
              {data.permissions.map((grant) => {
                const scopeText = formatReviewScope(grant.scope, t, siteNames);
                const expiryText = formatReviewExpiry(
                  grant.expires_at,
                  locale,
                  localizeDigits,
                  t("accessReviewNoExpiry"),
                );
                const amountText = formatAmountLimitToman(
                  grant.max_amount_minor_units,
                  locale,
                  localizeDigits,
                  tomanLabel,
                );
                return (
                  <Row
                    key={`${grant.permission}-${grant.role}-${grant.source}`}
                    trailing={
                      <Badge variant="outline">
                        {grant.role_name ?? grant.role}
                      </Badge>
                    }
                  >
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span className="font-medium">{grant.permission}</span>
                        {grant.via_implies && (
                          <Badge variant="secondary">
                            {t("accessReviewViaImplies")}
                          </Badge>
                        )}
                      </div>
                      <p className="text-xs text-muted-foreground">
                        {[
                          scopeText,
                          grant.max_amount_minor_units !== undefined
                            ? amountText
                            : null,
                          expiryText,
                        ]
                          .filter(Boolean)
                          .join(" · ")}
                      </p>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          }
        >
          {data.permissions.map((grant) => (
            <TableRow key={`${grant.permission}-${grant.role}-${grant.source}`}>
              <TableCell className={entityTableStartEdgeCellClass}>
                {grant.permission}
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <Badge variant="outline">{grant.role_name ?? grant.role}</Badge>
              </TableCell>
              <TableCell className={entityTableCellClass}>
                {formatReviewScope(grant.scope, t, siteNames)}
              </TableCell>
              <TableCell className={entityTableCellClass}>
                {grant.source_type === "direct"
                  ? t("accessReviewDirectGrant")
                  : t("accessReviewInheritedGrant")}
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <span className="tabular-nums">
                  {formatAmountLimitToman(
                    grant.max_amount_minor_units,
                    locale,
                    localizeDigits,
                    tomanLabel,
                  )}
                </span>
              </TableCell>
              <TableCell className={entityTableCellClass}>
                {formatReviewExpiry(
                  grant.expires_at,
                  locale,
                  localizeDigits,
                  t("accessReviewNoExpiry"),
                )}
              </TableCell>
              <TableCell className={entityTableEndEdgeCellClass}>
                {grant.via_implies ? (
                  <Badge variant="secondary">
                    {t("accessReviewViaImplies")}
                  </Badge>
                ) : (
                  "—"
                )}
              </TableCell>
            </TableRow>
          ))}
        </AdaptiveEntityTable>
      )}
    </div>
  );
}
