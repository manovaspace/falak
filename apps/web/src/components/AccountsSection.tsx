"use client";

import type { RoleAssignment } from "@fryto/ops-core/api/generated";
import { Button, Checkbox, FieldMessage } from "@manovaspace/ui";
import { type FormEvent, useState } from "react";
import { usePermissions } from "../lib/auth";
import {
  ACCOUNT_ROLE_OPTIONS,
  type AccountRole,
  accountRoleErrorKey,
  accountRolePolicy,
  isAdminRole,
  useAccounts,
  useUpdateAccountName,
  useUpdateAccountRoles,
} from "../lib/data/accounts";
import { displayName } from "../lib/display-name";
import { useI18n } from "../lib/i18n";
import { ClocheEmptyState, TextField, ToneBadge } from "./ui";

/** Admin list of Fryto accounts, with inline editing of each account's name and roles. */
export function AccountsSection() {
  const { locale, t } = useI18n();
  const permissions = usePermissions();
  const accounts = useAccounts(true);
  const rename = useUpdateAccountName();
  const updateRoles = useUpdateAccountRoles();
  const [editing, setEditing] = useState<string | null>(null);
  const [draft, setDraft] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [editingRoles, setEditingRoles] = useState<string | null>(null);
  const [roleDraft, setRoleDraft] = useState<AccountRole[]>([]);
  const [roleError, setRoleError] = useState<string | null>(null);

  const startEditing = (subject: string, current: string) => {
    setEditing(subject);
    setDraft(current);
    setError(null);
  };

  const save = async (event: FormEvent, subject: string) => {
    event.preventDefault();
    const name = draft.trim();
    if (!name) {
      setError(t("profileNameRequired"));
      return;
    }
    try {
      await rename.mutateAsync({ subject, name });
      setEditing(null);
    } catch {
      setError(t("accountSaveFailed"));
    }
  };

  const startEditingRoles = (account: RoleAssignment) => {
    setEditingRoles(account.subject);
    setRoleDraft([...account.roles]);
    setRoleError(null);
  };

  const toggleRole = (role: AccountRole) => {
    setRoleDraft((current) =>
      current.includes(role)
        ? current.filter((entry) => entry !== role)
        : [...current, role],
    );
    setRoleError(null);
  };

  const saveRoles = async (subject: string) => {
    try {
      await updateRoles.mutateAsync({ subject, roles: roleDraft });
      setEditingRoles(null);
      setRoleError(null);
    } catch (cause) {
      setRoleError(t(accountRoleErrorKey(cause)));
    }
  };

  const items = accounts.data?.items ?? [];
  // Renaming follows the server rule: only a developer can rename Admin or Developer accounts.
  const canManageAdmins = permissions.has("users.admins.manage");
  // Role editing is a staff-management action; admin/developer options stay gated below.
  const canAssignRoles = permissions.has("users.staff.manage");

  return (
    <section className="settings-group" aria-labelledby="accounts-heading">
      <h2 id="accounts-heading" className="settings-group__title">
        {t("accounts")}
      </h2>
      <p className="m-0 text-xs text-muted-foreground">{t("accountsHint")}</p>
      {canAssignRoles && (
        <p className="m-0 text-xs text-muted-foreground">
          {t("accountRolesHint")}
        </p>
      )}
      {accounts.isPending ? (
        <p className="text-sm text-muted-foreground">{t("loading")}</p>
      ) : items.length === 0 ? (
        <ClocheEmptyState title={t("accountsEmpty")} />
      ) : (
        <ul className="m-0 grid list-none gap-2 p-0">
          {items.map((account) => {
            const isEditing = editing === account.subject;
            const isEditingRoles = editingRoles === account.subject;
            const named = displayName(account.display_name)[locale];
            const locked =
              !canManageAdmins &&
              account.roles.some(
                (role) => role === "admin" || role === "developer",
              );
            const rolePolicy = accountRolePolicy(permissions, account.roles);
            return (
              <li
                key={account.subject}
                className="grid gap-2 rounded-xl border border-border bg-card p-3"
              >
                {isEditing ? (
                  <form
                    onSubmit={(event) => save(event, account.subject)}
                    className="grid gap-2"
                  >
                    <TextField
                      label={t("name")}
                      value={draft}
                      maxLength={120}
                      placeholder={t("profileNamePlaceholder")}
                      error={error ?? undefined}
                      onChange={(event) => {
                        setDraft(event.target.value);
                        setError(null);
                      }}
                    />
                    <div className="flex gap-2">
                      <Button type="submit" disabled={rename.isPending}>
                        {t("save")}
                      </Button>
                      <Button
                        type="button"
                        variant="secondary"
                        onClick={() => setEditing(null)}
                      >
                        {t("cancel")}
                      </Button>
                    </div>
                  </form>
                ) : (
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="min-w-0">
                      <strong
                        className={
                          account.display_name
                            ? undefined
                            : "text-muted-foreground"
                        }
                      >
                        {named}
                      </strong>
                      <span
                        dir="ltr"
                        className="block truncate text-[11px] text-muted-foreground"
                      >
                        {account.subject}
                      </span>
                    </div>
                    <Button
                      type="button"
                      variant="secondary"
                      className="h-8 touch-target px-3 text-xs"
                      disabled={locked}
                      onClick={() =>
                        startEditing(
                          account.subject,
                          account.display_name ?? "",
                        )
                      }
                    >
                      {t("edit")}
                    </Button>
                  </div>
                )}
                <div className="grid gap-2 border-t border-border pt-2">
                  {isEditingRoles ? (
                    <>
                      <fieldset className="m-0 flex flex-wrap gap-x-4 gap-y-2 border-0 p-0">
                        <legend className="mb-1 p-0 text-xs font-semibold text-foreground">
                          {t("accountRoles")}
                        </legend>
                        {ACCOUNT_ROLE_OPTIONS.map((role) => {
                          const roleId = `account-role-${account.subject}-${role}`;
                          return (
                            <div key={role} className="flex items-center gap-2">
                              <Checkbox
                                id={roleId}
                                checked={roleDraft.includes(role)}
                                disabled={
                                  isAdminRole(role) &&
                                  !rolePolicy.canManageAdmins
                                }
                                onCheckedChange={() => toggleRole(role)}
                              />
                              <label
                                htmlFor={roleId}
                                className="text-sm text-foreground"
                              >
                                {t(role)}
                              </label>
                            </div>
                          );
                        })}
                      </fieldset>
                      {!rolePolicy.canManageAdmins && (
                        <p className="m-0 text-xs text-muted-foreground">
                          {t("accountRoleForbidden")}
                        </p>
                      )}
                      {roleDraft.length === 0 && (
                        <p className="m-0 text-xs text-muted-foreground">
                          {t("accountAwaitingRoleHint")}
                        </p>
                      )}
                      {roleError && <FieldMessage>{roleError}</FieldMessage>}
                      <div className="flex gap-2">
                        <Button
                          type="button"
                          disabled={updateRoles.isPending}
                          onClick={() => saveRoles(account.subject)}
                        >
                          {t("accountRolesSave")}
                        </Button>
                        <Button
                          type="button"
                          variant="secondary"
                          onClick={() => {
                            setEditingRoles(null);
                            setRoleError(null);
                          }}
                        >
                          {t("cancel")}
                        </Button>
                      </div>
                    </>
                  ) : (
                    <div className="grid gap-2">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-xs text-muted-foreground">
                            {t("accountRoles")}:
                          </span>
                          {account.roles.length === 0 ? (
                            <ToneBadge tone="warning">
                              {t("accountAwaitingRole")}
                            </ToneBadge>
                          ) : (
                            account.roles.map((role) => (
                              <ToneBadge key={role}>{t(role)}</ToneBadge>
                            ))
                          )}
                        </div>
                        {rolePolicy.canEdit && (
                          <Button
                            type="button"
                            variant="secondary"
                            className="h-8 touch-target px-3 text-xs"
                            onClick={() => startEditingRoles(account)}
                          >
                            {t("accountRolesEdit")}
                          </Button>
                        )}
                      </div>
                      {rolePolicy.adminTargetLocked && (
                        <p className="m-0 text-xs text-muted-foreground">
                          {t("accountRoleForbidden")}
                        </p>
                      )}
                    </div>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

export default AccountsSection;
