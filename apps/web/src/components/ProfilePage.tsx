"use client";

import { Button } from "@manovaspace/ui";
import { type FormEvent, useState } from "react";
import { formatPhone } from "../lib/format";
import { type Locale, useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import Icon from "./Icon";
import { TextField, ToneBadge } from "./ui";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

export type ProfilePageProps = {
  user: User;
  /** The account's own name as saved; empty until it is set. */
  displayName: string;
  onSaveName: (name: string) => Promise<void>;
  onBack?: () => void;
  onLogout: () => void;
};

export default function ProfilePage({
  user,
  displayName,
  onSaveName,
  onBack: _onBack,
  onLogout,
}: ProfilePageProps) {
  const { locale, t } = useI18n();
  const [editingName, setEditingName] = useState(false);
  const [nameDraft, setNameDraft] = useState("");
  const [nameError, setNameError] = useState<string | null>(null);
  const [savingName, setSavingName] = useState(false);
  const nameSet = displayName.trim() !== "";
  const startEditingName = () => {
    setNameDraft(displayName);
    setNameError(null);
    setEditingName(true);
  };

  const saveName = async (event: FormEvent) => {
    event.preventDefault();
    const name = nameDraft.trim();
    if (!name) {
      setNameError(t("profileNameRequired"));
      return;
    }
    setSavingName(true);
    try {
      await onSaveName(name);
      setEditingName(false);
    } catch {
      setNameError(t("profileNameSaveFailed"));
    } finally {
      setSavingName(false);
    }
  };

  return (
    <div className="page">
      <section className="profile-card">
        <span className="avatar profile-card__avatar">
          {nameSet ? (
            localized(user, locale).slice(0, 1)
          ) : (
            <Icon name="user" className="size-5" />
          )}
        </span>
        <dl className="profile-card__facts">
          <div>
            <dt>{t("name")}</dt>
            <dd>
              {editingName ? (
                <form onSubmit={saveName} className="grid gap-2">
                  <TextField
                    label={t("name")}
                    value={nameDraft}
                    autoComplete="name"
                    maxLength={120}
                    placeholder={t("profileNamePlaceholder")}
                    error={nameError ?? undefined}
                    onChange={(event) => {
                      setNameDraft(event.target.value);
                      setNameError(null);
                    }}
                  />
                  <div className="flex gap-2">
                    <Button
                      type="submit"
                      disabled={savingName}
                      aria-busy={savingName || undefined}
                    >
                      {t("save")}
                    </Button>
                    <Button
                      type="button"
                      variant="secondary"
                      onClick={() => setEditingName(false)}
                    >
                      {t("cancel")}
                    </Button>
                  </div>
                </form>
              ) : (
                <span className="flex flex-wrap items-center gap-2">
                  <span
                    className={nameSet ? undefined : "text-muted-foreground"}
                  >
                    {nameSet
                      ? localized(user, locale)
                      : t("profileNameMissing")}
                  </span>
                  <Button
                    type="button"
                    variant="secondary"
                    className="min-h-11 touch-target px-3 text-xs"
                    onClick={startEditingName}
                  >
                    {t("edit")}
                  </Button>
                </span>
              )}
              {!editingName && (
                <small className="mt-1 block text-xs text-muted-foreground">
                  {t("profileNameHint")}
                </small>
              )}
            </dd>
          </div>
          <div>
            <dt>{t("phone")}</dt>
            <dd dir="ltr" className="font-data tabular-nums">
              {formatPhone(user.phone, locale)}
            </dd>
          </div>
          <div>
            <dt>{t("role")}</dt>
            <dd>{t(user.role)}</dd>
          </div>
          <div>
            <dt>{t("status")}</dt>
            <dd>
              <ToneBadge tone={user.active ? "success" : "neutral"}>
                {user.active ? t("active") : "—"}
              </ToneBadge>
            </dd>
          </div>
        </dl>
      </section>
      <Button variant="secondary" className="button--wide" onClick={onLogout}>
        {t("logout")}
      </Button>
    </div>
  );
}

export { ProfilePage };
