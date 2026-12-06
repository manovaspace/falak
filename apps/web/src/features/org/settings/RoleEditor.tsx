"use client";

import type { IamRole } from "@falak/core/api/generated";
import { Button, Checkbox, Field, FieldMessage, Input } from "@manovaspace/ui";
import { type FormEvent, useMemo, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import {
  permissionDescription,
  permissionLabel,
} from "../../../lib/permission-labels";
import {
  useCloneIamRole,
  useCreateIamRole,
  useIamPermissions,
  useUpdateIamRole,
} from "../api/iam";
import {
  groupPermissions,
  iamErrorKey,
  permissionModuleLabelKey,
  ROLE_KEY_PATTERN,
  samePermissions,
} from "../model/iam";

export type EditorTarget =
  | { mode: "create" }
  | { mode: "edit"; role: IamRole }
  | { mode: "clone"; source: IamRole };

export function RoleEditor({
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
