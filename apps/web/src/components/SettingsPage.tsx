"use client";

import { useI18n } from "../lib/i18n";
import { PageTitle } from "./ui";

export default function SettingsPage() {
  const { locale, setLocale, t } = useI18n();

  return (
    <div className="page">
      <PageTitle title={t("settings")} />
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
            فارسی
          </button>
          <button
            type="button"
            className={locale === "en" ? "is-active" : ""}
            onClick={() => setLocale("en")}
          >
            English
          </button>
        </div>
      </section>
    </div>
  );
}

export { SettingsPage };
