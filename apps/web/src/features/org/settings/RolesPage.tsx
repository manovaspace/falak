"use client";

import { apiErrorCode } from "@falak/core";
import type { IamRole } from "@falak/core/api/generated";
import {
  Button,
  Checkbox,
  EmptyState,
  Field,
  FieldMessage,
  Input,
  Label,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { type FormEvent, useMemo, useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton, ToneBadge } from "../../../components/ui";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import {
  permissionDescription,
  permissionLabel,
} from "../../../lib/permission-labels";
import { normalizeSearchText } from "../../../lib/search-text";
import { formatNumber } from "../../../shared/format";
import {
  useCloneIamRole,
  useCreateIamRole,
  useDeleteIamRole,
  useIamPermissions,
  useIamRoles,
  useUpdateIamRole,
} from "../api/iam";
import {
  groupPermissions,
  iamErrorKey,
  permissionModuleLabelKey,
} from "../model/iam";

/** Role keys follow the API's identifier rule: a letter, then a-z, 0-9, dot, dash, underscore. */
export const ROLE_KEY_PATTERN = /^[a-z][a-z0-9_.-]*$/;

type EditorTarget =
  | { mode: "create" }
  | { mode: "edit"; role: IamRole }
  | { mode: "clone"; source: IamRole };

/** Filters out the Manova-only developer role from tenant role views. */
export function visibleTenantRoles(roles: readonly IamRole[]): IamRole[] {
  return roles.filter((role) => role.key !== "developer");
}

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

function samePermissions(left: readonly string[], right: readonly string[]) {
  const a = [...new Set(left)].sort();
  const b = [...new Set(right)].sort();
  return a.length === b.length && a.every((value, index) => value === b[index]);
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
  const cloneRole = useCloneIamRole();
  const updateRole = useUpdateIamRole();
  const editing = target.mode === "edit" ? target.role : null;
  const cloning = target.mode === "clone" ? target.source : null;
  const cloningLabelKey = cloning ? systemRoleLabelKey(cloning.key) : null;
  const cloningLabel = cloning
    ? cloningLabelKey
      ? t(cloningLabelKey)
      : cloning.name
    : "";
  const [name, setName] = useState(
    editing?.name ??
      (cloning ? `${cloningLabel} (${t("iamRoleCopySuffix")})` : ""),
  );
  const [key, setKey] = useState(
    editing?.key ?? (cloning ? `${cloning.key}_copy` : ""),
  );
  const [selected, setSelected] = useState<string[]>(
    editing
      ? [...editing.permissions]
      : cloning
        ? [...cloning.permissions]
        : [],
  );
  const [nameError, setNameError] = useState<string | null>(null);
  const [keyError, setKeyError] = useState<string | null>(null);
  const [saveError, setSaveError] = useState<string | null>(null);
  const groups = useMemo(
    () => groupPermissions(catalog.data ?? []),
    [catalog.data],
  );
  const pending =
    createRole.isPending || cloneRole.isPending || updateRole.isPending;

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
      } else if (cloning) {
        await cloneRole.mutateAsync({
          sourceKey: cloning.key,
          input: { key: trimmedKey, name: trimmedName },
        });
        if (!samePermissions(permissions, cloning.permissions)) {
          await updateRole.mutateAsync({
            key: trimmedKey,
            input: { key: trimmedKey, name: trimmedName, permissions },
          });
        }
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

  const sheetTitle = editing
    ? t("iamRoleEdit")
    : cloning
      ? t("iamRoleCloneTitle")
      : t("iamRoleCreate");
  const sheetSubtitle = editing
    ? editing.key
    : cloning
      ? cloning.key
      : t("iamRolesHint");
  const submitLabel = editing
    ? t("save")
    : cloning
      ? t("iamRoleCloneCreate")
      : t("iamRoleCreate");

  return (
    <ResponsiveSheet
      variant="full"
      title={sheetTitle}
      subtitle={sheetSubtitle}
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
            {submitLabel}
          </Button>
        </>
      }
    >
      <form id="iam-role-form" onSubmit={save} className="grid gap-5">
        <Field
          label={t("iamRoleName")}
          htmlFor="iam-role-name"
          error={nameError ?? undefined}
        >
          <Input
            id="iam-role-name"
            size="touch"
            value={name}
            maxLength={120}
            autoFocus
            placeholder={t("iamRoleNamePlaceholder")}
            onChange={(event) => {
              setName(event.target.value);
              setNameError(null);
            }}
          />
        </Field>

        {editing ? (
          <div className="grid gap-1.5">
            <span className="text-sm font-medium leading-none text-foreground">
              {t("iamRoleKey")}
            </span>
            <p
              id="iam-role-key"
              dir="ltr"
              className="m-0 rounded-lg border border-border bg-surface-sunken px-3 py-2 text-sm text-muted-foreground"
            >
              {editing.key}
            </p>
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
        ) : (
          <Field
            label={t("iamRoleKey")}
            htmlFor="iam-role-key"
            hint={t("iamRoleKeyHint")}
            error={keyError ?? undefined}
          >
            <Input
              id="iam-role-key"
              size="touch"
              value={key}
              dir="ltr"
              maxLength={64}
              placeholder="branch-accountant"
              onChange={(event) => {
                setKey(event.target.value.toLowerCase());
                setKeyError(null);
              }}
            />
          </Field>
        )}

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

function DeleteRoleSheet({
  role,
  replacementRoles,
  onClose,
}: {
  role: IamRole;
  replacementRoles: readonly IamRole[];
  onClose: () => void;
}) {
  const { t } = useI18n();
  const deleteRole = useDeleteIamRole();
  const [needsMove, setNeedsMove] = useState(false);
  const [moveTo, setMoveTo] = useState("");
  const [error, setError] = useState<string | null>(null);

  const confirmDelete = async () => {
    setError(null);
    if (needsMove && !moveTo) {
      setError(t("iamRoleMoveRequired"));
      return;
    }
    try {
      await deleteRole.mutateAsync({
        key: role.key,
        moveTo: needsMove ? moveTo : undefined,
      });
      onClose();
    } catch (cause) {
      if (!needsMove && apiErrorCode(cause) === "role_in_use") {
        setNeedsMove(true);
        return;
      }
      setError(t(iamErrorKey(cause)));
    }
  };

  return (
    <ResponsiveSheet
      variant="bottom"
      title={t("iamRoleDeleteTitle")}
      subtitle={role.name}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            className="flex-1"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            variant="destructive"
            size="touch"
            className="flex-2"
            disabled={deleteRole.isPending}
            onClick={() => void confirmDelete()}
          >
            {needsMove ? t("iamRoleMoveAndDelete") : t("iamRoleDelete")}
          </Button>
        </>
      }
    >
      <div className="grid gap-4">
        <p className="m-0 text-sm text-foreground">
          {needsMove ? t("iamRoleInUseMoveHint") : t("iamRoleDeleteBody")}
        </p>
        {needsMove && (
          <div className="grid gap-1.5">
            <Label htmlFor="iam-role-move-to">{t("iamRoleMoveTo")}</Label>
            <Select
              value={moveTo || undefined}
              onValueChange={(next: string) => {
                setMoveTo(next);
                setError(null);
              }}
            >
              <SelectTrigger
                id="iam-role-move-to"
                size="touch"
                className="w-full"
              >
                <SelectValue placeholder={t("iamRoleMoveToPlaceholder")} />
              </SelectTrigger>
              <SelectContent>
                {replacementRoles.map((candidate) => {
                  const labelKey = systemRoleLabelKey(candidate.key);
                  return (
                    <SelectItem key={candidate.key} value={candidate.key}>
                      {labelKey ? t(labelKey) : candidate.name}
                    </SelectItem>
                  );
                })}
              </SelectContent>
            </Select>
          </div>
        )}
        {error && <FieldMessage appearance="callout">{error}</FieldMessage>}
      </div>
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
          <p className="m-0 text-sm text-muted-foreground">
            {t("iamRolesTierNote")}
          </p>
        }
      >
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
                    canManage ? (
                      <div className="flex flex-wrap gap-1.5">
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
                        {!role.system && (
                          <>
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
                              onClick={() => setDeleting(role)}
                            >
                              {t("delete")}
                            </Button>
                          </>
                        )}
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
                        className="touch-target"
                        onClick={() => setEditing({ mode: "edit", role })}
                      />
                      <IconButton
                        icon="waste"
                        label={t("iamRoleDelete")}
                        className="touch-target text-destructive"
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
