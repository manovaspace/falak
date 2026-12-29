"use client";

import { apiErrorCode } from "@falak/core";
import type { IamRole } from "@falak/core/api/generated";
import { Button, Input } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useMemo, useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import {
  FormControlField,
  FormKitField,
  FormRootError,
} from "../../../components/forms";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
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
  permissionsRequireAuditReason,
  samePermissions,
} from "../model/iam";
import {
  roleFormDefaults,
  roleFormSchema,
  toCloneRoleInput,
  toRoleInput,
} from "../model/role-form";
import { RolePermissionsSection } from "./RolePermissionsSection";

export type EditorTarget =
  | { mode: "create" }
  | { mode: "edit"; role: IamRole }
  | { mode: "clone"; source: IamRole }
  | { mode: "view"; role: IamRole };

export function RoleEditor({
  target,
  onClose,
}: {
  target: EditorTarget;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const catalog = useIamPermissions();
  const createRole = useCreateIamRole();
  const cloneRole = useCloneIamRole();
  const updateRole = useUpdateIamRole();
  const [serverRequiresReason, setServerRequiresReason] = useState(false);

  const viewing = target.mode === "view" ? target.role : null;
  const editing = target.mode === "edit" ? target.role : null;
  const cloning = target.mode === "clone" ? target.source : null;
  const readOnly = Boolean(viewing);

  const cloningLabelKey = cloning ? systemRoleLabelKey(cloning.key) : null;
  const cloningLabel = cloning
    ? cloningLabelKey
      ? t(cloningLabelKey)
      : cloning.name
    : "";
  const clonedName = cloning
    ? `${cloningLabel} (${t("iamRoleCopySuffix")})`
    : "";
  const viewingLabelKey = viewing ? systemRoleLabelKey(viewing.key) : null;
  const viewingLabel = viewing
    ? viewingLabelKey
      ? t(viewingLabelKey)
      : viewing.name
    : "";

  const groups = useMemo(
    () => groupPermissions(catalog.data ?? []),
    [catalog.data],
  );
  const allPermissions = useMemo(
    () => groups.flatMap((group) => group.permissions),
    [groups],
  );
  const permissionsRef = useRef(allPermissions);
  permissionsRef.current = allPermissions;
  const serverReasonRef = useRef(serverRequiresReason);
  serverReasonRef.current = serverRequiresReason;

  const displayedGroups = useMemo(() => {
    if (!viewing) return groups;
    const granted = new Set(viewing.permissions);
    return groups
      .map((group) => ({
        ...group,
        permissions: group.permissions.filter((permission) =>
          granted.has(permission.key),
        ),
      }))
      .filter((group) => group.permissions.length > 0);
  }, [groups, viewing]);

  const schema = useMemo(
    () =>
      roleFormSchema(Boolean(editing || viewing), (perms) => {
        if (readOnly) return false;
        if (serverReasonRef.current) return true;
        const catalogList = permissionsRef.current;
        if (permissionsRequireAuditReason(perms, catalogList)) return true;
        if (
          editing &&
          permissionsRequireAuditReason(editing.permissions, catalogList)
        ) {
          return true;
        }
        return false;
      }),
    [editing, viewing, readOnly],
  );
  const { form, submit } = useZodForm(schema, {
    defaultValues: roleFormDefaults({
      editing: editing ?? viewing,
      cloning,
      clonedName,
    }),
    reValidateMode: "onSubmit",
  });
  const selected = useWatch({ control: form.control, name: "permissions" });
  const needsReason =
    !readOnly &&
    (serverRequiresReason ||
      permissionsRequireAuditReason(selected, allPermissions) ||
      Boolean(
        editing &&
          permissionsRequireAuditReason(editing.permissions, allPermissions),
      ));
  const pending =
    createRole.isPending || cloneRole.isPending || updateRole.isPending;

  const save = submit(async (fields) => {
    if (readOnly) return;
    form.clearErrors("root");
    try {
      if (editing) {
        await updateRole.mutateAsync({
          key: editing.key,
          input: toRoleInput(fields, editing.key),
        });
      } else if (cloning) {
        const fullInput = toRoleInput(fields);
        if (samePermissions(fullInput.permissions, cloning.permissions)) {
          await cloneRole.mutateAsync({
            sourceKey: cloning.key,
            input: toCloneRoleInput(fields),
          });
        } else {
          // Create directly with the edited set so unchecked privileged or
          // high-risk permissions do not fail on the unmodified source template.
          await createRole.mutateAsync(fullInput);
        }
      } else {
        await createRole.mutateAsync(toRoleInput(fields));
      }
      onClose();
    } catch (cause) {
      if (apiErrorCode(cause) === "reason_required") {
        setServerRequiresReason(true);
        form.setError("reason", {
          type: "server",
          message: "iamRoleReasonRequired",
        });
        return;
      }
      applyServerErrors(form, cause, IAM_ERROR_OPTIONS);
    }
  });

  const sheetTitle = viewing
    ? viewingLabel
    : editing
      ? t("iamRoleEdit")
      : cloning
        ? t("iamRoleCloneTitle")
        : t("iamRoleCreate");
  const sheetSubtitle = viewing
    ? viewing.key
    : editing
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
        readOnly ? (
          <Button
            type="button"
            variant="secondary"
            size="touch"
            className="w-full"
            onClick={onClose}
          >
            {t("close")}
          </Button>
        ) : (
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
        )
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
        {!readOnly && (
          <>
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
          </>
        )}

        <FormControlField control={form.control} name="permissions">
          {(field) => (
            <RolePermissionsSection
              groups={displayedGroups}
              selected={field.value}
              readOnly={readOnly}
              isPending={catalog.isPending}
              isError={catalog.isError}
              onRetry={() => void catalog.refetch()}
              onToggle={(permission) => {
                if (readOnly) return;
                const next = field.value.includes(permission)
                  ? field.value.filter((entry) => entry !== permission)
                  : [...field.value, permission];
                field.onChange(next);
                form.clearErrors("root");
              }}
            />
          )}
        </FormControlField>

        {!readOnly && selected.length === 0 && !catalog.isPending && (
          <p className="m-0 text-xs text-muted-foreground">
            {t("iamRoleNoPermissions")}
          </p>
        )}

        {needsReason && (
          <FormKitField
            control={form.control}
            name="reason"
            label={t("iamRoleReason")}
            htmlFor="iam-role-reason"
            hint={t("iamRoleReasonHint")}
          >
            {(field) => (
              <Textarea
                id="iam-role-reason"
                ref={field.ref}
                value={field.value}
                maxLength={500}
                rows={3}
                placeholder={t("iamRoleReasonPlaceholder")}
                onChange={(event) => {
                  field.onChange(event);
                  form.clearErrors("reason");
                }}
                onBlur={field.onBlur}
              />
            )}
          </FormKitField>
        )}

        <FormRootError control={form.control} appearance="callout" />
      </form>
    </ResponsiveSheet>
  );
}
