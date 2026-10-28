"use client";

import { Button } from "@manovaspace/ui";
import { type FormEvent, useState } from "react";
import { usePermissions } from "../lib/auth";
import { useAccounts, useUpdateAccountName } from "../lib/data/accounts";
import { displayName } from "../lib/display-name";
import { useI18n } from "../lib/i18n";
import { Badge, EmptyState, TextField } from "./ui";

/** Admin list of Fryto accounts, with inline editing of each account's name. */
export function AccountsSection() {
  const { locale, t } = useI18n();
  const permissions = usePermissions();
  const accounts = useAccounts(true);
  const rename = useUpdateAccountName();
  const [editing, setEditing] = useState<string | null>(null);
  const [draft, setDraft] = useState("");
  const [error, setError] = useState<string | null>(null);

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

  const items = accounts.data?.items ?? [];
  // Mirrors the server rule: only a developer can rename Admin or Developer accounts.
  const canManageAdmins = permissions.has("users.admins.manage");

  return (
    <section className="settings-group" aria-labelledby="accounts-heading">
      <h2 id="accounts-heading" className="settings-group__title">
        {t("accounts")}
      </h2>
      <p className="m-0 text-xs text-muted-foreground">{t("accountsHint")}</p>
      {accounts.isPending ? (
        <p className="text-sm text-muted-foreground">{t("loading")}</p>
      ) : items.length === 0 ? (
        <EmptyState title={t("accountsEmpty")} />
      ) : (
        <ul className="m-0 grid list-none gap-2 p-0">
          {items.map((account) => {
            const isEditing = editing === account.subject;
            const named = displayName(account.display_name)[locale];
            const locked =
              !canManageAdmins &&
              account.roles.some(
                (role) => role === "admin" || role === "developer",
              );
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
                    <div className="flex flex-wrap items-center gap-2">
                      {account.roles.length === 0 ? (
                        <Badge tone="warning">{t("accountAwaitingRole")}</Badge>
                      ) : (
                        account.roles.map((role) => (
                          <Badge key={role}>{t(role)}</Badge>
                        ))
                      )}
                      <Button
                        type="button"
                        variant="secondary"
                        className="h-8 px-3 text-xs"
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
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

export default AccountsSection;
