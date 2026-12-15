"use client";

import type { RoleAssignment } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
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
  Skeleton,
} from "@manovaspace/ui";
import { type FormEvent, useState } from "react";
import { useDialog } from "../../../components/Dialog";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { memberDisplayName } from "../../../lib/members";
import { useUpdateAccountName } from "../api/accounts";
import {
  useCreateIamAssignment,
  useDeleteIamAssignment,
  useIamAssignments,
  useSiteOptions,
} from "../api/iam";
import { isAdminRole } from "../model/accounts";
import {
  type AssignmentScopeChoice,
  assignmentInput,
  type IamRole,
  iamErrorKey,
  roleDisplayName,
  type SiteOption,
  scopeValidationKey,
  visibleTenantRoles,
} from "../model/iam";
import type { LocationOption } from "./location-options";
import { ScopePicker } from "./ScopePicker";

/**
 * The Falak role editor for one member: name, role grants and their scope.
 * Moved from the old Settings → Users screen; Members opens it from a row.
 */
export function AccountAccessSheet({
  account,
  roles,
  sites: sitesProp,
  locations,
  onClose,
}: {
  account: RoleAssignment;
  roles: readonly IamRole[];
  sites?: readonly SiteOption[];
  locations: readonly LocationOption[];
  onClose: () => void;
}) {
  const { locale, t } = useI18n();
  const permissions = usePermissions();
  const { confirm } = useDialog();
  const canReadRoles = permissions.has("iam.roles.read");
  const canReadSites = permissions.has("structure.sites.read");
  const canAssign = permissions.has("iam.assignments.manage");
  const canManageAdmins = permissions.has("users.admins.manage");
  const siteOptions = useSiteOptions(
    canReadRoles && canReadSites && sitesProp === undefined,
  );
  const sites = sitesProp ?? siteOptions.sites;
  const assignments = useIamAssignments(account.subject, canReadRoles);
  const rename = useUpdateAccountName();
  const createAssignment = useCreateIamAssignment();
  const deleteAssignment = useDeleteIamAssignment();
  const [name, setName] = useState(account.display_name ?? "");
  const [nameError, setNameError] = useState<string | null>(null);
  const [roleKey, setRoleKey] = useState("");
  const [scope, setScope] = useState<AssignmentScopeChoice>({
    kind: "organization",
  });
  const [grantError, setGrantError] = useState<string | null>(null);
  const [grantSaved, setGrantSaved] = useState(false);
  const locked =
    !canManageAdmins && account.roles.some((role) => isAdminRole(role));
  const named = memberDisplayName(account, locale);
  const locationName = (id: string) =>
    locations.find((location) => location.id === id)?.name[locale] ?? id;
  const siteLabel = (id: string) => {
    const match = sites.find((site) => site.id === id)?.name;
    return match
      ? `${t("iamAssignmentScopeSite")}: ${match}`
      : t("iamAssignmentScopeSite");
  };

  const saveName = async (event: FormEvent) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      setNameError(t("profileNameRequired"));
      return;
    }
    setNameError(null);
    try {
      await rename.mutateAsync({ subject: account.subject, name: trimmed });
    } catch (cause) {
      setNameError(t(iamErrorKey(cause)));
    }
  };

  const grant = async (event: FormEvent) => {
    event.preventDefault();
    setGrantSaved(false);
    if (!roleKey) {
      setGrantError(t("iamAssignmentRoleRequired"));
      return;
    }
    const scopeError = scopeValidationKey(scope);
    if (scopeError) {
      setGrantError(t(scopeError));
      return;
    }
    const input = assignmentInput(account.subject, roleKey, scope);
    if (!input) {
      setGrantError(t("iamAssignmentRoleRequired"));
      return;
    }
    setGrantError(null);
    try {
      await createAssignment.mutateAsync(input);
      setRoleKey("");
      setScope({ kind: "organization" });
      setGrantSaved(true);
    } catch (cause) {
      setGrantError(t(iamErrorKey(cause)));
    }
  };

  const revoke = async (id: string, label: string) => {
    setGrantSaved(false);
    const confirmed = await confirm({
      title: t("iamAssignmentRevokeTitle"),
      body: `${label} — ${t("iamAssignmentRevokeBody")}`,
      confirmLabel: t("iamAssignmentRevoke"),
      tone: "danger",
    });
    if (!confirmed) return;
    try {
      await deleteAssignment.mutateAsync(id);
      setGrantError(null);
    } catch (cause) {
      setGrantError(t(iamErrorKey(cause)));
    }
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={named}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="iam-name-form"
            size="touch"
            disabled={locked || rename.isPending}
          >
            {t("iamUserNameSave")}
          </Button>
        </>
      }
    >
      <div className="grid gap-6">
        <form id="iam-name-form" onSubmit={saveName} className="grid gap-3">
          <Field
            label={t("iamUserName")}
            htmlFor="iam-account-name"
            error={nameError ?? undefined}
          >
            <Input
              id="iam-account-name"
              size="touch"
              value={name}
              maxLength={120}
              disabled={locked}
              placeholder={t("profileNamePlaceholder")}
              onChange={(event) => {
                setName(event.target.value);
                setNameError(null);
              }}
            />
          </Field>
          {locked && (
            <p className="m-0 text-xs text-muted-foreground">
              {t("accountRoleForbidden")}
            </p>
          )}
        </form>

        <section aria-labelledby="iam-grants" className="grid gap-3">
          <div className="grid gap-1">
            <h3 id="iam-grants" className="m-0 text-sm font-semibold">
              {t("iamAssignments")}
            </h3>
            <p className="m-0 text-xs text-muted-foreground">
              {t("iamAssignmentsHint")}
            </p>
          </div>

          {!canReadRoles ? (
            <FieldMessage appearance="callout" variant="info">
              {t("iamAssignmentNeedsRoles")}
            </FieldMessage>
          ) : assignments.isPending ? (
            <RowList variant="inset" aria-busy="true">
              {["g1", "g2"].map((key) => (
                <Row key={key}>
                  <div className="grid gap-1 py-1">
                    <div className="flex h-4 w-36">
                      <Skeleton className="w-full" />
                    </div>
                    <div className="flex h-3 w-20">
                      <Skeleton className="w-full" />
                    </div>
                  </div>
                </Row>
              ))}
            </RowList>
          ) : assignments.isError ? (
            <InlineLoadError
              message={t("iamAssignmentsLoadFailed")}
              onRetry={() => void assignments.refetch()}
            />
          ) : (assignments.data ?? []).length === 0 ? (
            <EmptyState title={t("iamAssignmentsEmpty")} />
          ) : (
            <RowList variant="inset">
              {(assignments.data ?? []).map((entry) => {
                const label = roleDisplayName(roles, entry.role, t);
                const scopeLabel = !entry.scope
                  ? t("iamAssignmentScopeOrg")
                  : entry.scope.type === "site"
                    ? siteLabel(entry.scope.id)
                    : `${t("iamAssignmentScopeLocation")}: ${locationName(entry.scope.id)}`;
                const grantLocked = !canManageAdmins && isAdminRole(entry.role);
                return (
                  <Row
                    key={entry.id}
                    trailing={
                      <Button
                        type="button"
                        variant="outline"
                        size="touch"
                        className="px-3 text-xs text-destructive"
                        disabled={
                          !canAssign ||
                          deleteAssignment.isPending ||
                          grantLocked
                        }
                        onClick={() => void revoke(entry.id, label)}
                      >
                        {t("iamAssignmentRevoke")}
                      </Button>
                    }
                  >
                    <div className="grid gap-1">
                      <strong className="text-sm">{label}</strong>
                      <span className="text-xs text-muted-foreground">
                        {scopeLabel}
                      </span>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          )}

          {canAssign && canReadRoles && (
            <Card size="sm">
              <CardContent>
                <form onSubmit={grant} className="grid gap-3">
                  <h4 className="m-0 text-sm font-semibold text-foreground">
                    {t("iamAssignmentAdd")}
                  </h4>
                  <div className="grid gap-1.5">
                    <Label htmlFor="iam-assignment-role">
                      {t("iamAssignmentRole")}
                    </Label>
                    <Select
                      value={roleKey || undefined}
                      onValueChange={(next: string) => {
                        setRoleKey(next);
                        setGrantError(null);
                        setGrantSaved(false);
                      }}
                    >
                      <SelectTrigger id="iam-assignment-role" size="touch">
                        <SelectValue
                          placeholder={t("iamAssignmentChooseRole")}
                        />
                      </SelectTrigger>
                      <SelectContent className="max-h-60">
                        {visibleTenantRoles(roles).map((role) => (
                          <SelectItem key={role.key} value={role.key}>
                            {roleDisplayName(roles, role.key, t)}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  <ScopePicker
                    value={scope}
                    onChange={(next) => {
                      setScope(next);
                      setGrantError(null);
                      setGrantSaved(false);
                    }}
                    sites={sites}
                    locations={locations}
                    locale={locale}
                  />
                  {grantError && (
                    <FieldMessage appearance="callout" icon={false}>
                      {grantError}
                    </FieldMessage>
                  )}
                  {grantSaved && (
                    <FieldMessage variant="success">
                      {t("iamAssignmentAdded")}
                    </FieldMessage>
                  )}
                  <div className="justify-self-start">
                    <Button
                      type="submit"
                      size="touch"
                      disabled={createAssignment.isPending}
                    >
                      {t("iamAssignmentAdd")}
                    </Button>
                  </div>
                </form>
              </CardContent>
            </Card>
          )}

          {!canAssign && (
            <FieldMessage appearance="callout" variant="info">
              {t("iamAssignmentNoAccess")}
            </FieldMessage>
          )}
        </section>
      </div>
    </ResponsiveSheet>
  );
}
