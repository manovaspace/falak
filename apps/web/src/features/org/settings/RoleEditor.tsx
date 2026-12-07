"use client";

import type { IamRole } from "@falak/core/api/generated";
import { Button, Checkbox, Input } from "@manovaspace/ui";
import { useMemo } from "react";
import { useWatch } from "react-hook-form";
import {
  FormControlField,
  FormKitField,
  FormRootError,
} from "../../../components/forms";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import {
  permissionDescription,
  permissionLabel,
} from "../../../lib/permission-labels";
import { applyServerErrors, useZodForm } from "../../../shared/forms";
import {
  useCloneIamRole,
  useCreateIamRole,
  useIamPermissions,
  useUpdateIamRole,
} from "../api/iam";
import {
  groupPermissions,
  IAM_ERROR_OPTIONS,
  permissionModuleLabelKey,
  samePermissions,
} from "../model/iam";
import {
  roleFormDefaults,
  roleFormSchema,
  toCloneRoleInput,
  toRoleInput,
} from "../model/role-form";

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
  const clonedName = cloning
    ? `${cloningLabel} (${t("iamRoleCopySuffix")})`
    : "";
  const schema = useMemo(() => roleFormSchema(Boolean(editing)), [editing]);
  const { form, submit } = useZodForm(schema, {
    defaultValues: roleFormDefaults({ editing, cloning, clonedName }),
    reValidateMode: "onSubmit",
  });
  const selected = useWatch({ control: form.control, name: "permissions" });
  const groups = useMemo(
    () => groupPermissions(catalog.data ?? []),
    [catalog.data],
  );
  const pending =
    createRole.isPending || cloneRole.isPending || updateRole.isPending;

  const save = submit(async (fields) => {
    form.clearErrors("root");
    try {
      if (editing) {
        await updateRole.mutateAsync({
          key: editing.key,
          input: toRoleInput(fields, editing.key),
        });
      } else if (cloning) {
        const cloneInput = toCloneRoleInput(fields);
        await cloneRole.mutateAsync({
          sourceKey: cloning.key,
          input: cloneInput,
        });
        const fullInput = toRoleInput(fields);
        if (!samePermissions(fullInput.permissions, cloning.permissions)) {
          await updateRole.mutateAsync({
            key: cloneInput.key,
            input: fullInput,
          });
        }
      } else {
        await createRole.mutateAsync(toRoleInput(fields));
      }
      onClose();
    } catch (cause) {
      applyServerErrors(form, cause, IAM_ERROR_OPTIONS);
    }
  });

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
            size="touch"
            className="flex-1"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="iam-role-form"
            size="touch"
            className="flex-2"
            disabled={pending}
          >
            {submitLabel}
          </Button>
        </>
      }
    >
      <form
        id="iam-role-form"
        onSubmit={(event) => {
          event.preventDefault();
          void save(event);
        }}
        noValidate
        className="grid gap-5"
      >
        <FormKitField
          control={form.control}
          name="name"
          label={t("iamRoleName")}
          htmlFor="iam-role-name"
        >
          {(field) => (
            <Input
              id="iam-role-name"
              size="touch"
              ref={field.ref}
              value={field.value}
              maxLength={120}
              autoFocus
              placeholder={t("iamRoleNamePlaceholder")}
              onChange={(event) => {
                field.onChange(event);
                form.clearErrors("name");
              }}
              onBlur={field.onBlur}
            />
          )}
        </FormKitField>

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
          </div>
        ) : (
          <FormKitField
            control={form.control}
            name="key"
            label={t("iamRoleKey")}
            htmlFor="iam-role-key"
            hint={t("iamRoleKeyHint")}
          >
            {(field) => (
              <Input
                id="iam-role-key"
                size="touch"
                ref={field.ref}
                value={field.value}
                dir="ltr"
                maxLength={64}
                placeholder="branch-accountant"
                onChange={(event) => {
                  field.onChange(event.target.value.toLowerCase());
                  form.clearErrors("key");
                }}
                onBlur={field.onBlur}
              />
            )}
          </FormKitField>
        )}

        <FormControlField control={form.control} name="permissions">
          {(field) => {
            const togglePermission = (permission: string) => {
              const next = field.value.includes(permission)
                ? field.value.filter((entry) => entry !== permission)
                : [...field.value, permission];
              field.onChange(next);
              form.clearErrors("root");
            };
            return (
              <fieldset className="m-0 grid gap-4 border-0 p-0">
                <legend className="mb-1 p-0 text-sm font-semibold text-foreground">
                  {t("iamRolePermissions")}
                </legend>
                <p className="m-0 text-xs text-muted-foreground">
                  {t("iamRolePermissionsHint")}
                </p>
                {catalog.isPending ? (
                  <p className="m-0 text-sm text-muted-foreground">
                    {t("loading")}
                  </p>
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
                                checked={field.value.includes(permission.key)}
                                onCheckedChange={() =>
                                  togglePermission(permission.key)
                                }
                              />
                              <label
                                htmlFor={id}
                                className="grid flex-1 gap-0.5"
                              >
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
            );
          }}
        </FormControlField>

        {selected.length === 0 && !catalog.isPending && (
          <p className="m-0 text-xs text-muted-foreground">
            {t("iamRoleNoPermissions")}
          </p>
        )}

        <FormRootError control={form.control} appearance="callout" />
      </form>
    </ResponsiveSheet>
  );
}
