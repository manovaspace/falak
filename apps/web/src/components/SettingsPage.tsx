"use client";

import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { usePermissions } from "../lib/auth";
import { useI18n } from "../lib/i18n";
import Icon, { type IconName } from "./Icon";

export default function SettingsPage() {
  const { locale, setLocale, t } = useI18n();
  const permissions = usePermissions();

  // Each administration screen is hidden until the session grants it.
  const administration: Array<{
    key: string;
    href: string;
    icon: IconName;
    title: string;
    description: string;
  }> = [];
  if (permissions.has("iam.roles.read")) {
    administration.push({
      key: "roles",
      href: "/settings/roles",
      icon: "settings",
      title: t("settingsRolesTitle"),
      description: t("settingsRolesDescription"),
    });
  }
  if (permissions.has("users.staff.manage")) {
    administration.push({
      key: "users",
      href: "/settings/users",
      icon: "users",
      title: t("settingsUsersTitle"),
      description: t("settingsUsersDescription"),
    });
  }
  if (permissions.has("iam.audit.read")) {
    administration.push({
      key: "activity",
      href: "/settings/activity",
      icon: "history",
      title: t("settingsAuditTitle"),
      description: t("settingsAuditDescription"),
    });
  }

  return (
    <div className="page grid gap-8">
      <section className="settings-group" aria-labelledby="language-heading">
        <h2 id="language-heading" className="settings-group__title">
          {t("language")}
        </h2>
        <div className="segmented-control">
          <button
            type="button"
            className={locale === "fa" ? "is-active" : ""}
            onClick={() => setLocale("fa")}
          >
            {t("languagePersian")}
          </button>
          <button
            type="button"
            className={locale === "en" ? "is-active" : ""}
            onClick={() => setLocale("en")}
            aria-describedby="language-hint"
          >
            {t("languageEnglishBeta")}
          </button>
        </div>
        <p id="language-hint" className="text-muted-foreground mt-2 text-xs">
          {t("languageHint")}
        </p>
      </section>

      {administration.length > 0 && (
        <section
          className="settings-group !max-w-none"
          aria-labelledby="administration-heading"
        >
          <h2 id="administration-heading" className="settings-group__title">
            {t("settingsAdministration")}
          </h2>
          <ul className="management-list m-0 list-none p-0">
            {administration.map((entry) => (
              <li key={entry.key}>
                <Link
                  href={entry.href}
                  className="management-row management-row--action"
                >
                  <span className="avatar">
                    <Icon name={entry.icon} />
                  </span>
                  <span>
                    <strong>{entry.title}</strong>
                    <small>{entry.description}</small>
                  </span>
                  <Icon name="chevron" />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      {permissions.has("settings.branding.manage") && (
        <section className="settings-group" aria-labelledby="brand-heading">
          <h2 id="brand-heading" className="settings-group__title">
            {t("brand")}
          </h2>
          <p className="m-0 text-xs text-muted-foreground">{t("brandHint")}</p>
          <Button asChild variant="secondary" className="min-h-11 w-fit">
            <Link href="/settings/brand">{t("brandSettingsOpen")}</Link>
          </Button>
        </section>
      )}
    </div>
  );
}

export { SettingsPage };
