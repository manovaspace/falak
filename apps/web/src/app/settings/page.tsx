"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  ToggleGroup,
  ToggleGroupItem,
} from "@manovaspace/ui";
import Link from "next/link";
import { UserRoleManager } from "@/components/admin/user-role-manager";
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

export default function SettingsPage() {
  const { canManageCatalog, lock, session } = useAuth();
  const { t, locale, setLocale } = useLocale();

  return (
    <AppShell>
      <div className="max-w-4xl mx-auto space-y-6">
        {/* Section 1: Account & Operator session info */}
        <Card>
          <CardHeader>
            <CardTitle>{t("settings.session")}</CardTitle>
            <CardDescription>
              {t("settings.signedIn", { label: session?.label ?? "" })}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
              <div className="space-y-1">
                <p className="text-base font-semibold text-foreground">
                  {session?.label ?? t("audit.defaultActor")}
                </p>
                <p className="text-xs text-muted-foreground">
                  {session?.role === "admin"
                    ? t("roles.admin")
                    : session?.role === "manager"
                      ? t("roles.manager")
                      : t("roles.staff")}
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <Button asChild variant="outline" size="sm">
                  <Link href="/alerts">{t("settings.alerts")}</Link>
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                  onClick={lock}
                >
                  {t("settings.lock")}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Section 2: Language preference (Persian / English) toggle group */}
        <Card>
          <CardHeader>
            <CardTitle>{t("settings.language")}</CardTitle>
            <CardDescription>
              {locale === "fa" ? t("shell.localeFa") : t("shell.localeEn")}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ToggleGroup
              type="single"
              value={locale}
              onValueChange={(value: string) => {
                if (value === "en" || value === "fa") setLocale(value);
              }}
              variant="outline"
              className="grid w-full grid-cols-2 gap-2"
              aria-label={t("settings.language")}
            >
              {LANG_OPTIONS.map((opt) => (
                <ToggleGroupItem
                  key={opt.id}
                  value={opt.id}
                  className="h-11 px-4 text-base font-medium data-[state=on]:border-primary data-[state=on]:bg-primary data-[state=on]:text-primary-foreground"
                >
                  {t(opt.labelKey)}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          </CardContent>
        </Card>

        {/* Section 3: Administrative management shortcuts (Catalog, Locations, Data) */}
        {canManageCatalog ? (
          <Card>
            <CardHeader>
              <CardTitle>{t("settings.manage")}</CardTitle>
              <CardDescription>
                {t("settings.catalog")} · {t("settings.locations")} ·{" "}
                {t("settings.data")}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid gap-3 sm:grid-cols-2">
                {MANAGE_LINKS.map((item) => (
                  <Button
                    key={item.href}
                    asChild
                    variant="outline"
                    className="h-auto w-full justify-start p-4 text-base font-medium hover:border-primary/50 transition-colors"
                  >
                    <Link href={item.href}>{t(item.labelKey)}</Link>
                  </Button>
                ))}
              </div>
            </CardContent>
          </Card>
        ) : null}
        {canManageCatalog ? (
          <Card>
            <CardHeader>
              <CardTitle>{t("rolesAdmin.title")}</CardTitle>
              <CardDescription>{t("rolesAdmin.description")}</CardDescription>
            </CardHeader>
            <CardContent>
              <UserRoleManager />
            </CardContent>
          </Card>
        ) : null}
      </div>
    </AppShell>
  );
}
