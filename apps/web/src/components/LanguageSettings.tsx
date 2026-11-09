"use client";

import { SegmentedControl } from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";

/** Interface language. Lives on the Me page; the rail footer keeps its own toggle. */
export default function LanguageSettings() {
  const { locale, setLocale, t } = useI18n();

  return (
    <section aria-labelledby="language-heading" className="space-y-2">
      <h2 id="language-heading" className="text-base font-semibold">
        {t("language")}
      </h2>
      <SegmentedControl
        aria-label={t("language")}
        options={[
          { value: "fa", label: t("languagePersian") },
          { value: "en", label: t("languageEnglishBeta") },
        ]}
        value={locale}
        onChange={(value) => setLocale(value === "en" ? "en" : "fa")}
      />
      <p className="text-xs text-muted-foreground">{t("languageHint")}</p>
    </section>
  );
}
