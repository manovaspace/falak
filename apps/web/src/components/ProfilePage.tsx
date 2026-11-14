"use client";

import { Button, EditFieldSheet } from "@manovaspace/ui";
import { useState } from "react";
import { formatPhone } from "../lib/format";
import { type Locale, useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import Icon from "./Icon";
import { ToneBadge } from "./ui";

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
  const [sheetOpen, setSheetOpen] = useState(false);
  const [savedNotice, setSavedNotice] = useState<string | null>(null);

  const currentName = displayName.trim() || localized(user, locale).trim();
  const nameSet = currentName !== "";

  return (
    <div className="page">
      <section className="profile-card">
        <span className="avatar profile-card__avatar">
          {nameSet ? (
            currentName.charAt(0)
          ) : (
            <Icon name="user" className="size-5" />
          )}
        </span>
        <div className="flex min-w-56 flex-1 flex-col gap-2">
          <dl className="profile-card__facts">
            <div>
              <dt className="text-sm text-muted-foreground">{t("name")}</dt>
              <dd className="m-0 min-w-0 flex-1">
                <button
                  type="button"
                  onClick={() => {
                    setSheetOpen(true);
                    setSavedNotice(null);
                  }}
                  className="flex w-full min-h-11 touch-target items-center justify-between gap-3 text-start rounded-md hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring px-2 -mx-2 transition-colors cursor-pointer"
                  aria-label={`${t("name")}, ${nameSet ? currentName : t("profileNameMissing")}`}
                >
                  <span
                    className={`font-semibold text-sm ${nameSet ? "text-foreground" : "text-muted-foreground"}`}
                  >
                    {nameSet ? currentName : t("profileNameMissing")}
                  </span>
                  <Icon
                    name="chevron"
                    className="size-4 text-muted-foreground shrink-0 rtl:-scale-x-100"
                  />
                </button>
              </dd>
            </div>
            {user.phone.trim() !== "" && (
              <div>
                <dt>{t("phone")}</dt>
                <dd dir="ltr" className="font-data tabular-nums">
                  {formatPhone(user.phone, locale)}
                </dd>
              </div>
            )}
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
          {savedNotice && (
            <p
              role="status"
              aria-live="polite"
              className="text-xs font-medium text-status-success -mt-1"
            >
              <span className="inline-flex items-center gap-1">
                <Icon name="check" className="size-3.5" />
                {savedNotice}
              </span>
            </p>
          )}
        </div>
      </section>

      <EditFieldSheet
        open={sheetOpen}
        onOpenChange={setSheetOpen}
        title={t("editName")}
        label={t("name")}
        value={displayName || localized(user, locale)}
        helper={t("profileNameHint")}
        maxLength={120}
        required
        requiredMessage={t("profileNameRequired")}
        saveFailedMessage={t("profileNameSaveFailed")}
        onSave={async (next) => {
          await onSaveName(next);
          setSavedNotice(t("profileNameSaved"));
        }}
        saveLabel={t("save")}
        cancelLabel={t("cancel")}
        closeLabel={t("close")}
        autoComplete="name"
        dir={locale === "fa" ? "rtl" : "ltr"}
      />

      <Button
        variant="secondary"
        className="button--wide min-h-11"
        onClick={onLogout}
      >
        {t("logout")}
      </Button>
    </div>
  );
}

export { ProfilePage };
