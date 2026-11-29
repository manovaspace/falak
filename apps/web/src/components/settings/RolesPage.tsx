"use client";

import type { IamRole } from "@falak/core/api/generated";
import {
  Button,
  Checkbox,
  EmptyState,
  FieldMessage,
  Input,
  Label,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { type FormEvent, useMemo, useState } from "react";
import { usePermissions } from "../../lib/auth";
import {
  groupPermissions,
  iamErrorKey,
  permissionModuleLabelKey,
  useCreateIamRole,
  useDeleteIamRole,
  useIamPermissions,
  useIamRoles,
  useUpdateIamRole,
} from "../../lib/data/iam";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import { systemRoleLabelKey } from "../../lib/members";
import {
  permissionDescription,
  permissionLabel,
} from "../../lib/permission-labels";
import { normalizeSearchText } from "../../lib/search-text";
import AdaptiveEntityTable from "../AdaptiveEntityTable";
import { useDialog } from "../Dialog";
import Icon from "../Icon";
import { InlineLoadError } from "../InlineLoadError";
import NotAllowed from "../NotAllowed";
import { AppListPage } from "../page/AppListPage";
import ResponsiveSheet from "../Sheet";
import { IconButton, ToneBadge } from "../ui";

/** Role keys follow the API's identifier rule: a letter, then a-z, 0-9, dot, dash, underscore. */
export const ROLE_KEY_PATTERN = /^[a-z][a-z0-9_.-]*$/;

type EditorTarget = { mode: "create" } | { mode: "edit"; role: IamRole };

/** A role's name: the translated label for a system role, its own name otherwise. */
function RoleName({ role, className }: { role: IamRole; className: string }) {
  const { t } = useI18n();
  const labelKey = systemRoleLabelKey(role.key);
  return (
    <strong className={className}>{labelKey ? t(labelKey) : role.name}</strong>
  );
}

function RoleEditor({
  target,
  onClose,
}: {
  target: EditorTarget;
  onClose: () => void;
}) {
  const { locale, t } = useI18n();
  const catalog = useIamPermissions();
  const createRole = useCreateIamRole();
  const updateRole = useUpdateIamRole();
  const editing = target.mode === "edit" ? target.role : null;
  const [name, setName] = useState(editing?.name ?? "");
  const [key, setKey] = useState(editing?.key ?? "");
  const [selected, setSelected] = useState<string[]>(
    editing ? [...editing.permissions] : [],
  );
  const [nameError, setNameError] = useState<string | null>(null);
  const [keyError, setKeyError] = useState<string | null>(null);
  const [saveError, setSaveError] = useState<string | null>(null);
  const groups = useMemo(
    () => groupPermissions(catalog.data ?? []),
    [catalog.data],
  );
  const pending = createRole.isPending || updateRole.isPending;

  const togglePermission = (permission: string) => {
    setSelected((current) =>
      current.includes(permission)
        ? current.filter((entry) => entry !== permission)
        : [...current, permission],
    );
    setSaveError(null);
  };

  const save = async (event: FormEvent) => {
    event.preventDefault();
    const trimmedName = name.trim();
    const trimmedKey = key.trim();
    const nextNameError = trimmedName ? null : t("iamRoleNameRequired");
    const nextKeyError =
      editing || ROLE_KEY_PATTERN.test(trimmedKey)
        ? null
        : t("iamRoleKeyInvalid");
    setNameError(nextNameError);
    setKeyError(nextKeyError);
    setSaveError(null);
    if (nextNameError || nextKeyError) return;

    const permissions = [...new Set(selected)].sort();
    try {
      if (editing) {
        await updateRole.mutateAsync({
          key: editing.key,
          input: { key: editing.key, name: trimmedName, permissions },
        });
      } else {
        await createRole.mutateAsync({
          key: trimmedKey,
          name: trimmedName,
          permissions,
        });
      }
      onClose();
    } catch (cause) {
      setSaveError(t(iamErrorKey(cause)));
    }
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={editing ? t("iamRoleEdit") : t("iamRoleCreate")}
      subtitle={editing ? editing.key : t("iamRolesHint")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            className="flex-1 touch-target"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="iam-role-form"
            className="flex-2 touch-target"
            disabled={pending}
          >
            {editing ? t("save") : t("iamRoleCreate")}
          </Button>
        </>
      }
    >
      <form id="iam-role-form" onSubmit={save} className="grid gap-5">
        <div className="grid gap-1.5">
          <Label htmlFor="iam-role-name">{t("iamRoleName")}</Label>
          <Input
            id="iam-role-name"
            value={name}
            maxLength={120}
            autoFocus
            placeholder={t("iamRoleNamePlaceholder")}
            aria-invalid={nameError ? true : undefined}
            aria-describedby={nameError ? "iam-role-name-error" : undefined}
            onChange={(event) => {
              setName(event.target.value);
              setNameError(null);
            }}
          />
          {nameError && (
            <FieldMessage id="iam-role-name-error">{nameError}</FieldMessage>
          )}
        </div>

        <div className="grid gap-1.5">
          {editing ? (
            <span className="text-sm font-medium leading-none text-foreground">
              {t("iamRoleKey")}
            </span>
          ) : (
            <Label htmlFor="iam-role-key">{t("iamRoleKey")}</Label>
          )}
          {editing ? (
            <p
              id="iam-role-key"
              dir="ltr"
              className="m-0 rounded-lg border border-border bg-surface-sunken px-3 py-2 text-sm text-muted-foreground"
            >
              {editing.key}
            </p>
          ) : (
            <Input
              id="iam-role-key"
              value={key}
              dir="ltr"
              maxLength={64}
              placeholder="branch-accountant"
              aria-invalid={keyError ? true : undefined}
              aria-describedby={`iam-role-key-hint${keyError ? " iam-role-key-error" : ""}`}
              onChange={(event) => {
                setKey(event.target.value.toLowerCase());
                setKeyError(null);
              }}
            />
          )}
          <p
            id="iam-role-key-hint"
            className="m-0 text-xs text-muted-foreground"
          >
            {t("iamRoleKeyHint")}
          </p>
          {keyError && (
            <FieldMessage id="iam-role-key-error">{keyError}</FieldMessage>
          )}
        </div>

        <fieldset className="m-0 grid gap-4 border-0 p-0">
          <legend className="mb-1 p-0 text-sm font-semibold text-foreground">
            {t("iamRolePermissions")}
          </legend>
          <p className="m-0 text-xs text-muted-foreground">
            {t("iamRolePermissionsHint")}
          </p>
          {catalog.isPending ? (
            <p className="m-0 text-sm text-muted-foreground">{t("loading")}</p>
          ) : catalog.isError ? (
            <InlineLoadError
              message={t("iamRolesLoadFailed")}
              onRetry={() => void catalog.refetch()}
            />
          ) : groups.length === 0 ? (
            <p className="m-0 text-sm text-muted-foreground">
              {t("iamRoleNoPermissions")}
            </p>
          ) : (
            groups.map((group) => {
              const labelKey = permissionModuleLabelKey(group.module);
              return (
                <section
                  key={group.module}
                  aria-label={labelKey ? t(labelKey) : group.module}
                  className="grid gap-1 rounded-xl border border-border p-3"
                >
                  <h3 className="m-0 text-xs font-bold uppercase tracking-wide text-muted-foreground">
                    {labelKey ? t(labelKey) : group.module}
                  </h3>
                  {group.permissions.map((permission) => {
                    const id = `iam-permission-${permission.key}`;
                    return (
                      <div
                        key={permission.key}
                        className="flex min-h-11 items-start gap-3 rounded-lg px-1 py-2"
                      >
                        <Checkbox
                          id={id}
                          checked={selected.includes(permission.key)}
                          onCheckedChange={() =>
                            togglePermission(permission.key)
                          }
                        />
                        <label htmlFor={id} className="grid flex-1 gap-0.5">
                          {locale === "fa" && (
                            <span className="text-sm font-medium text-foreground">
                              {permission.title_fa ||
                                permissionLabel(permission.key, locale)}
                            </span>
                          )}
                          <span
                            dir="ltr"
                            className={
                              locale === "fa"
                                ? "text-start text-xs text-muted-foreground"
                                : "text-sm font-medium text-foreground"
                            }
                          >
                            {locale === "en" && permission.title_en
                              ? `${permission.title_en} (${permission.key})`
                              : permission.key}
                          </span>
                          <span className="text-xs text-muted-foreground">
                            {locale === "fa"
                              ? permission.description_fa ||
                                permissionDescription(
                                  permission.key,
                                  locale,
                                  permission.description,
                                )
                              : permission.description_en ||
                                permissionDescription(
                                  permission.key,
                                  locale,
                                  permission.description,
                                )}
                          </span>
                        </label>
                      </div>
                    );
                  })}
                </section>
              );
            })
          )}
        </fieldset>

        {selected.length === 0 && !catalog.isPending && (
          <p className="m-0 text-xs text-muted-foreground">
            {t("iamRoleNoPermissions")}
          </p>
        )}

        {saveError && (
          <FieldMessage appearance="callout">{saveError}</FieldMessage>
        )}
      </form>
    </ResponsiveSheet>
  );
}

/** Settings → Roles: the system and custom roles, with a custom-role editor. */
export function RolesPage() {
  const { locale, localizeDigits, t } = useI18n();
  const permissions = usePermissions();
  const canRead = permissions.has("iam.roles.read");
  const canManage = permissions.has("iam.roles.manage");
  const roles = useIamRoles(canRead);
  const { confirm } = useDialog();
  const deleteRole = useDeleteIamRole();
  const [query, setQuery] = useState("");
  const [editing, setEditing] = useState<EditorTarget | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const normalizedQuery = normalizeSearchText(query);
  const items = useMemo(() => {
    const all = roles.data ?? [];
    if (!normalizedQuery) return all;
    return all.filter((role) =>
      normalizeSearchText(`${role.name} ${role.key}`).includes(normalizedQuery),
    );
  }, [roles.data, normalizedQuery]);

  if (!canRead) return <NotAllowed />;

  const remove = async (role: IamRole) => {
    setActionError(null);
    const confirmed = await confirm({
      title: t("iamRoleDeleteTitle"),
      body: t("iamRoleDeleteBody"),
      confirmLabel: t("iamRoleDelete"),
      tone: "danger",
    });
    if (!confirmed) return;
    try {
      await deleteRole.mutateAsync(role.key);
    } catch (cause) {
      setActionError(t(iamErrorKey(cause)));
    }
  };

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
                localizeDigits(String(roles.data?.length ?? 0)),
              )
            : t("iamRoleSearchPlaceholder"),
        }}
        footer={
          <p className="m-0 text-sm text-muted-foreground">
            {t("iamRolesTierNote")}
          </p>
        }
      >
        {actionError && (
          <div className="border-b border-border p-3">
            <FieldMessage appearance="callout">{actionError}</FieldMessage>
          </div>
        )}
        <AdaptiveEntityTable
          colSpan={4}
          state={tableState}
          header={
            <TableHeader>
              <TableRow className="border-b border-border bg-muted/30">
                <TableHead className="px-4 py-2.5 text-xs font-semibold text-muted-foreground">
                  {t("iamRoleName")}
                </TableHead>
                <TableHead className="px-4 py-2.5 text-xs font-semibold text-muted-foreground">
                  {t("iamRoleKey")}
                </TableHead>
                <TableHead className="px-4 py-2.5 text-xs font-semibold text-muted-foreground">
                  {t("iamRolePermissions")}
                </TableHead>
                <TableHead className="px-4 py-2.5 text-end text-xs font-semibold text-muted-foreground">
                  {t("status")}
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
                    canManage && !role.system ? (
                      <div className="flex gap-1.5">
                        <Button
                          type="button"
                          variant="secondary"
                          className="touch-target px-2.5 text-xs"
                          onClick={() => setEditing({ mode: "edit", role })}
                        >
                          {t("edit")}
                        </Button>
                        <Button
                          type="button"
                          variant="outline"
                          className="touch-target px-2.5 text-xs text-destructive"
                          disabled={deleteRole.isPending}
                          onClick={() => void remove(role)}
                        >
                          {t("delete")}
                        </Button>
                      </div>
                    ) : undefined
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
            <TableRow
              key={role.key}
              className="border-b border-border last:border-b-0"
            >
              <TableCell className="px-4 py-3">
                <RoleName role={role} className="block truncate text-sm" />
              </TableCell>
              <TableCell
                dir="ltr"
                className="truncate px-4 py-3 text-xs text-muted-foreground"
              >
                {role.key}
              </TableCell>
              <TableCell className="px-4 py-3 text-xs tabular-nums text-muted-foreground">
                {formatNumber(role.permissions.length, locale)}
              </TableCell>
              <TableCell className="px-4 py-3">
                <div className="flex items-center justify-end gap-2">
                  <ToneBadge tone={role.system ? "neutral" : "success"}>
                    {role.system ? t("iamRoleSystem") : t("iamRoleCustom")}
                  </ToneBadge>
                  {canManage && !role.system && (
                    <>
                      <IconButton
                        icon="settings"
                        label={t("iamRoleEdit")}
                        className="touch-target"
                        onClick={() => setEditing({ mode: "edit", role })}
                      />
                      <IconButton
                        icon="waste"
                        label={t("iamRoleDelete")}
                        className="touch-target text-destructive"
                        disabled={deleteRole.isPending}
                        onClick={() => void remove(role)}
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
    </>
  );
}

export default RolesPage;
