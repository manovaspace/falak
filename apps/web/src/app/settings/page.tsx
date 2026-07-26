"use client";

import { Button, ToggleGroup, ToggleGroupItem } from "@manovaspace/ui";
import Link from "next/link";

import { useAuth } from "@/components/auth/auth-provider";
import { useLocale } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import type { Locale } from "@/i18n";

const LANG_OPTIONS = [
  { id: "en" as Locale, labelKey: "settings.langEn" as const },
  { id: "fa" as Locale, labelKey: "settings.langFa" as const },
] as const;

const MANAGE_LINKS = [
  { href: "/catalog", labelKey: "settings.catalog" as const },
  { href: "/locations", labelKey: "settings.locations" as const },
  { href: "/people", labelKey: "settings.people" as const },
  { href: "/data", labelKey: "settings.data" as const },
] as const;

const chipClass = [
  "h-auto flex-1 px-4 py-3 text-base font-medium",
  "data-[state=on]:border-primary data-[state=on]:bg-primary data-[state=on]:text-primary-foreground",
  // Bind to CSS vars so hover works even if Tailwind color utilities lag theme overrides.
  "data-[state=on]:hover:border-primary data-[state=on]:hover:bg-[var(--primary-hover)] data-[state=on]:hover:text-[var(--primary-foreground)]",
].join(" ");

const rowClass =
  "h-auto w-full justify-start border-border px-4 py-3 text-base font-medium text-foreground";

export default function SettingsPage() {
  const { canManageCatalog, lock, session } = useAuth();
  const { t, locale, setLocale } = useLocale();

  return (
    <AppShell>
      <p className="text-base text-muted-foreground">
        {t("settings.signedIn", { label: session?.label ?? "" })}
      </p>

      <section className="space-y-2">
        <fieldset className="space-y-2 border-0 p-0">
          <legend className="text-lg font-semibold text-foreground">
            {t("settings.language")}
          </legend>
          <ToggleGroup
            type="single"
            value={locale}
            onValueChange={(value) => {
              if (value === "en" || value === "fa") setLocale(value);
            }}
            variant="outline"
            spacing={2}
            className="grid w-full grid-cols-2"
            aria-label={t("settings.language")}
          >
            {LANG_OPTIONS.map((opt) => (
              <ToggleGroupItem
                key={opt.id}
                value={opt.id}
                className={chipClass}
              >
                {t(opt.labelKey)}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </fieldset>
      </section>

      <section className="space-y-2">
        <h2 className="text-lg font-semibold text-foreground">
          {t("settings.stock")}
        </h2>
        <Button asChild variant="outline" className={rowClass}>
          <Link href="/alerts">{t("settings.alerts")}</Link>
        </Button>
      </section>

      {canManageCatalog ? (
        <section className="space-y-2">
          <h2 className="text-lg font-semibold text-foreground">
            {t("settings.manage")}
          </h2>
          <ul className="space-y-2">
            {MANAGE_LINKS.map((item) => (
              <li key={item.href}>
                <Button asChild variant="outline" className={rowClass}>
                  <Link href={item.href}>{t(item.labelKey)}</Link>
                </Button>
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      <section className="space-y-2">
        <h2 className="text-lg font-semibold text-foreground">
          {t("settings.session")}
        </h2>
        <Button
          type="button"
          variant="outline"
          className={`${rowClass} text-primary hover:text-primary`}
          onClick={lock}
        >
          {t("settings.lock")}
        </Button>
      </section>
    </AppShell>
  );
}
