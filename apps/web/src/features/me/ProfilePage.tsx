"use client";

import { Button, EditFieldSheet } from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../components/Icon";
import { ToneBadge } from "../../components/ui";
import { useSessionRoles } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import { sessionRoleLabels } from "../../lib/members/access";
import type { User } from "../../lib/store";
import { formatPhone } from "../../shared/format";

export type ProfilePageProps = {
  user: User;
  /** The account's own name as saved; empty until it is set. */
  displayName: string;
  onSaveName: (name: string) => Promise<void>;
  onBack?: () => void;
};

export default function ProfilePage({
  user,
  displayName,
  onSaveName,
  onBack: _onBack,
}: ProfilePageProps) {
  const { locale, t } = useI18n();
  const sessionRoles = useSessionRoles();
  const roleDisplay = sessionRoleLabels(
    sessionRoles.length > 0 ? sessionRoles : [user.role],
    t,
  );
  const [sheetOpen, setSheetOpen] = useState(false);
  const [savedNotice, setSavedNotice] = useState<string | null>(null);

  const currentName = displayName.trim() || localizedName(user, locale).trim();
  const nameSet = currentName !== "";

  return (
    <section aria-labelledby="me-profile-heading" className="grid gap-2">
      <h2
        id="me-profile-heading"
        className="m-0 text-sm font-semibold text-foreground"
      >
        {t("profile")}
      </h2>
      <div className="mb-5 flex flex-wrap items-center gap-5 rounded-lg border border-border bg-card p-5 shadow-sm">
        <span className="grid size-16 shrink-0 place-items-center rounded-full bg-brand-soft text-2xl font-bold text-brand-dark">
          {nameSet ? (
            currentName.charAt(0)
          ) : (
            <Icon name="user" className="size-5" />
          )}
        </span>
        <div className="flex min-w-56 flex-1 flex-col gap-2">
          <dl className="m-0 grid min-w-56 flex-1 gap-3.5">
            <div className="flex items-center justify-between gap-4">
              <dt className="text-sm text-muted-foreground">{t("name")}</dt>
              <dd className="m-0 min-w-0 flex-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="touch"
                  onClick={() => {
                    setSheetOpen(true);
                    setSavedNotice(null);
                  }}
                  className="flex h-auto w-full min-h-11 items-center justify-between gap-3 px-2 -mx-2 hover:bg-muted/50"
                  aria-label={`${t("name")}, ${nameSet ? currentName : t("profileNameMissing")}`}
                >
                  <span
                    className={`whitespace-normal text-start font-semibold text-sm ${nameSet ? "text-foreground" : "text-muted-foreground"}`}
                  >
                    {nameSet ? currentName : t("profileNameMissing")}
                  </span>
                  <Icon
                    name="chevron"
                    className="size-4 text-muted-foreground shrink-0 rtl:-scale-x-100"
                  />
                </Button>
              </dd>
            </div>
            {user.phone.trim() !== "" && (
              <div className="flex items-center justify-between gap-4">
                <dt className="text-sm text-muted-foreground">{t("phone")}</dt>
                <dd
                  dir="ltr"
                  className="m-0 font-data text-sm font-semibold tabular-nums"
                >
                  {formatPhone(user.phone, locale)}
                </dd>
              </div>
            )}
            <div className="flex items-center justify-between gap-4">
              <dt className="text-sm text-muted-foreground">{t("role")}</dt>
              <dd className="m-0 text-sm font-semibold">{roleDisplay}</dd>
            </div>
            <div className="flex items-center justify-between gap-4">
              <dt className="text-sm text-muted-foreground">{t("status")}</dt>
              <dd className="m-0 text-sm font-semibold">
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
      </div>

      <EditFieldSheet
        open={sheetOpen}
        onOpenChange={setSheetOpen}
        title={t("editName")}
        label={t("name")}
        value={displayName || localizedName(user, locale)}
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
    </section>
  );
}

export { ProfilePage };
