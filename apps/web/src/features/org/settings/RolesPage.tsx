"use client";

import type { IamRole } from "@falak/core/api/generated";
import {
  Button,
  EmptyState,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import Icon from "../../../components/Icon";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import { IconButton, ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import { normalizeSearchText } from "../../../lib/search-text";
import { useCan } from "../../../shared/capabilities";
import { formatNumber } from "../../../shared/format";
import { useIamRoles } from "../api/iam";
import { ROLE_KEY_PATTERN, visibleTenantRoles } from "../model/iam";
import { DeleteRoleSheet } from "./DeleteRoleSheet";
import { type EditorTarget, RoleEditor } from "./RoleEditor";

export { ROLE_KEY_PATTERN, visibleTenantRoles };

/** A role's name: the translated label for a system role, its own name otherwise. */
export function RoleName({
  role,
  className,
}: {
  role: IamRole;
  className?: string;
}) {
  const { t } = useI18n();
  const labelKey = systemRoleLabelKey(role.key);
  return (
    <strong className={className}>{labelKey ? t(labelKey) : role.name}</strong>
  );
}

/** Settings → Roles: the system and custom roles, with a custom-role editor. */
export function RolesPage() {
  const { locale, localizeDigits, t } = useI18n();
  const can = useCan();
  const canRead = can("iam.roles.read");
  const canManage = can("iam.roles.manage");
  const canReview = can("iam.review.read");
  const roles = useIamRoles(canRead);
  const [query, setQuery] = useState("");
  const [editing, setEditing] = useState<EditorTarget | null>(null);
  const [deleting, setDeleting] = useState<IamRole | null>(null);

  const visibleRoles = useMemo(
    () => visibleTenantRoles(roles.data ?? []),
    [roles.data],
  );
  const normalizedQuery = normalizeSearchText(query);
  const items = useMemo(() => {
    if (!normalizedQuery) return visibleRoles;
    return visibleRoles.filter((role) =>
      normalizeSearchText(`${role.name} ${role.key}`).includes(normalizedQuery),
    );
  }, [visibleRoles, normalizedQuery]);

  if (!canRead) return <NotAllowed />;

  const tableState = {
    isLoading: roles.isPending,
    isError: roles.isError,
    isEmpty: items.length === 0,
    hasActiveFilters: Boolean(normalizedQuery),
    loadErrorMessage: t("iamRolesLoadFailed"),
    emptyMessage: t("iamRolesEmpty"),
    emptyFilteredMessage: t("iamRolesNoMatch"),
    clearFiltersLabel: t("clearFilter"),
    onClearFilters: () => setQuery(""),
    emptyContent: <EmptyState title={t("iamRolesEmpty")} />,
    loadingRows: 4,
  };
  const headLabelClass =
    "block px-2 text-xs font-semibold text-muted-foreground";

  return (
    <>
      <AppListPage
        aria-label={t("iamRolesTitle")}
        description={t("iamRolesHint")}
        addAction={
          canManage
            ? {
                label: t("iamRoleNew"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setEditing({ mode: "create" }),
              }
            : undefined
        }
        search={{
          id: "iam-roles",
          value: query,
          onValueChange: setQuery,
          placeholder: roles.isSuccess
            ? t("iamRolesSearchCount").replace(
                "{n}",
                localizeDigits(String(visibleRoles.length)),
              )
            : t("iamRoleSearchPlaceholder"),
        }}
        footer={
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="m-0 text-sm text-muted-foreground">
              {t("iamRolesTierNote")}
            </p>
            {canReview && (
              <Link
                href="/org/access-review?mode=permission"
                className="text-sm font-medium text-primary underline-offset-4 hover:underline"
              >
                {t("accessReviewWhoHasPermission")}
              </Link>
            )}
          </div>
        }
      >
        <AdaptiveEntityTable
          colSpan={4}
          state={tableState}
          header={
            <TableHeader>
              <TableRow className="bg-muted/30">
                <TableHead>
                  <span className={headLabelClass}>{t("iamRoleName")}</span>
                </TableHead>
                <TableHead>
                  <span className={headLabelClass}>{t("iamRoleKey")}</span>
                </TableHead>
                <TableHead>
                  <span className={headLabelClass}>
                    {t("iamRolePermissions")}
                  </span>
                </TableHead>
                <TableHead>
                  <span className={`${headLabelClass} text-end`}>
                    {t("status")}
                  </span>
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <RowList variant="flush">
              {items.map((role) => (
                <Row
                  key={role.key}
                  trailing={
                    <div className="flex flex-wrap items-center gap-1.5">
                      {(!canManage || role.system) && (
                        <IconButton
                          icon="eye"
                          label={t("iamRoleView")}
                          className="max-lg:min-h-11 max-lg:min-w-11"
                          onClick={() => setEditing({ mode: "view", role })}
                        />
                      )}
                      {canManage && (
                        <Button
                          type="button"
                          variant="outline"
                          size="touch"
                          onClick={() =>
                            setEditing({ mode: "clone", source: role })
                          }
                        >
                          {t("iamRoleClone")}
                        </Button>
                      )}
                      {canManage && !role.system && (
                        <>
                          <Button
                            type="button"
                            variant="secondary"
                            size="touch"
                            className="px-2.5"
                            onClick={() => setEditing({ mode: "edit", role })}
                          >
                            <span className="text-xs">{t("edit")}</span>
                          </Button>
                          <Button
                            type="button"
                            variant="outline"
                            size="touch"
                            className="px-2.5 text-destructive"
                            onClick={() => setDeleting(role)}
                          >
                            <span className="text-xs">{t("delete")}</span>
                          </Button>
                        </>
                      )}
                    </div>
                  }
                >
                  <div className="min-w-0 space-y-1.5">
                    <RoleName role={role} className="block truncate" />
                    <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                      <ToneBadge tone={role.system ? "neutral" : "success"}>
                        {role.system ? t("iamRoleSystem") : t("iamRoleCustom")}
                      </ToneBadge>
                      <span dir="ltr" className="min-w-0 truncate">
                        {role.key}
                      </span>
                      <span aria-hidden="true">·</span>
                      <span className="shrink-0 tabular-nums">
                        {t("iamRolePermissions")}:{" "}
                        {formatNumber(role.permissions.length, locale)}
                      </span>
                    </div>
                  </div>
                </Row>
              ))}
            </RowList>
          }
        >
          {items.map((role) => (
            <TableRow key={role.key}>
              <TableCell>
                <div className="px-2 py-1">
                  <RoleName role={role} className="block truncate text-sm" />
                </div>
              </TableCell>
              <TableCell dir="ltr">
                <div className="truncate px-2 py-1 text-xs text-muted-foreground">
                  {role.key}
                </div>
              </TableCell>
              <TableCell>
                <div className="px-2 py-1 text-xs tabular-nums text-muted-foreground">
                  {formatNumber(role.permissions.length, locale)}
                </div>
              </TableCell>
              <TableCell>
                <div className="flex items-center justify-end gap-2 px-2 py-1">
                  <ToneBadge tone={role.system ? "neutral" : "success"}>
                    {role.system ? t("iamRoleSystem") : t("iamRoleCustom")}
                  </ToneBadge>
                  {(!canManage || role.system) && (
                    <IconButton
                      icon="eye"
                      label={t("iamRoleView")}
                      className="max-lg:min-h-11 max-lg:min-w-11"
                      onClick={() => setEditing({ mode: "view", role })}
                    />
                  )}
                  {canManage && (
                    <Button
                      type="button"
                      variant="outline"
                      size="touch"
                      onClick={() =>
                        setEditing({ mode: "clone", source: role })
                      }
                    >
                      {t("iamRoleClone")}
                    </Button>
                  )}
                  {canManage && !role.system && (
                    <>
                      <IconButton
                        icon="settings"
                        label={t("iamRoleEdit")}
                        className="max-lg:min-h-11 max-lg:min-w-11"
                        onClick={() => setEditing({ mode: "edit", role })}
                      />
                      <IconButton
                        icon="waste"
                        label={t("iamRoleDelete")}
                        className="max-lg:min-h-11 max-lg:min-w-11 text-destructive"
                        onClick={() => setDeleting(role)}
                      />
                    </>
                  )}
                </div>
              </TableCell>
            </TableRow>
          ))}
        </AdaptiveEntityTable>
      </AppListPage>

      {editing && (
        <RoleEditor target={editing} onClose={() => setEditing(null)} />
      )}
      {deleting && (
        <DeleteRoleSheet
          role={deleting}
          replacementRoles={visibleRoles.filter(
            (candidate) => candidate.key !== deleting.key,
          )}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  );
}

export default RolesPage;
