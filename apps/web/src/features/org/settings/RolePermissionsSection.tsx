"use client";

import type { IamPermissionGroup } from "@falak/core/api/generated";
import { Checkbox } from "@manovaspace/ui";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import {
  permissionDescription,
  permissionLabel,
} from "../../../lib/permission-labels";
import { permissionModuleLabelKey } from "../model/iam";

/** Grouped permission list used by both the editable role form and read-only view. */
export function RolePermissionsSection({
  groups,
  selected,
  readOnly,
  isPending,
  isError,
  onRetry,
  onToggle,
}: {
  groups: readonly IamPermissionGroup[];
  selected: readonly string[];
  readOnly: boolean;
  isPending: boolean;
  isError: boolean;
  onRetry: () => void;
  onToggle: (permissionKey: string) => void;
}) {
  const { locale, t } = useI18n();

  return (
    <fieldset className="m-0 grid gap-4 border-0 p-0">
      <legend className="mb-1 p-0 text-sm font-semibold text-foreground">
        {t("iamRolePermissions")}
      </legend>
      {!readOnly && (
        <p className="m-0 text-xs text-muted-foreground">
          {t("iamRolePermissionsHint")}
        </p>
      )}
      {isPending ? (
        <p className="m-0 text-sm text-muted-foreground">{t("loading")}</p>
      ) : isError ? (
        <InlineLoadError message={t("iamRolesLoadFailed")} onRetry={onRetry} />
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
              <h3 className="m-0 text-xs font-bold text-muted-foreground">
                {labelKey ? t(labelKey) : group.module}
              </h3>
              {group.permissions.map((permission) => {
                const id = `iam-permission-${permission.key}`;
                const riskTone =
                  permission.risk === "critical"
                    ? "danger"
                    : permission.risk === "high"
                      ? "warning"
                      : null;
                return (
                  <div
                    key={permission.key}
                    className="flex min-h-11 items-start gap-3 rounded-lg px-1 py-2"
                  >
                    {!readOnly && (
                      <Checkbox
                        id={id}
                        checked={selected.includes(permission.key)}
                        onCheckedChange={() => onToggle(permission.key)}
                      />
                    )}
                    <label
                      htmlFor={readOnly ? undefined : id}
                      className="grid flex-1 gap-0.5"
                    >
                      <span className="flex flex-wrap items-center gap-2">
                        {locale === "fa" && (
                          <span className="text-sm font-medium text-foreground">
                            {permission.title_fa ||
                              permissionLabel(permission.key, locale)}
                          </span>
                        )}
                        {locale === "en" && permission.title_en && (
                          <span className="text-sm font-medium text-foreground">
                            {permission.title_en}
                          </span>
                        )}
                        {riskTone && (
                          <ToneBadge tone={riskTone}>
                            {permission.risk === "critical"
                              ? t("iamRiskCritical")
                              : t("iamRiskHigh")}
                          </ToneBadge>
                        )}
                      </span>
                      <span
                        dir="ltr"
                        className="text-start text-xs text-muted-foreground"
                      >
                        {permission.key}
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
}
