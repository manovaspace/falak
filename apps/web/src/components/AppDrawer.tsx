"use client";

import { Button, DirectionProvider, NavMobileSheet } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import Link from "next/link";
import type { ReactNode } from "react";
import webPackage from "../../package.json";
import type { NavGroup } from "../lib/access";
import { useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import { systemVersionLabels } from "../lib/system-version";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import Icon from "./Icon";

export type AppDrawerProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: User;
  currentModule: ModuleManifest | null;
  modules: readonly NavGroup[];
  sections: readonly ModuleSection[];
  onOpenLauncher: () => void;
  tenant?: { name: string; logo: ReactNode };
  organization?: NavGroup | null;
  onLogout?: () => void;
};

export default function AppDrawer({
  open,
  onOpenChange,
  user,
  currentModule,
  modules,
  sections,
  tenant,
  organization,
  onLogout,
}: AppDrawerProps) {
  const { t, locale, localizeDigits } = useI18n();
  const direction = locale === "fa" ? "rtl" : "ltr";
  const initial = user.name[locale]?.trim().charAt(0);
  const manifest = currentModule;

  const headerTitle = manifest ? (
    <div className="flex items-center gap-2.5 min-w-0">
      <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
        <Icon name={manifest.icon} className="size-4" />
      </span>
      <span className="truncate text-base font-semibold text-foreground">
        {t(manifest.labelKey)}
      </span>
    </div>
  ) : (
    <div className="flex items-center gap-2.5 min-w-0">
      {tenant?.logo ? (
        <span className="shrink-0">{tenant.logo}</span>
      ) : (
        <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
          <Icon name="home" className="size-4" />
        </span>
      )}
      <span className="truncate text-base font-semibold text-foreground">
        {tenant?.name ?? t("workspace")}
      </span>
    </div>
  );

  return (
    <DirectionProvider direction={direction}>
      <NavMobileSheet
        open={open}
        onOpenChange={onOpenChange}
        title={headerTitle}
        className="bg-card text-foreground"
        userCard={
          <Link
            href="/me"
            onClick={() => onOpenChange(false)}
            className="flex items-center gap-3 rounded-xl border border-border bg-muted/40 p-3 text-start transition-colors hover:bg-muted"
          >
            <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary">
              {initial || <Icon name="user" className="size-4" />}
            </span>
            <div className="min-w-0 flex-1">
              <div className="truncate text-sm font-semibold text-foreground">
                {user.name[locale]}
              </div>
              <div className="truncate text-xs text-muted-foreground capitalize">
                {t(user.role)}
              </div>
            </div>
            <Icon
              name="chevron"
              className="size-4 opacity-40 rtl:-scale-x-100"
            />
          </Link>
        }
        footer={
          <div className="w-full space-y-3 p-4 border-t border-border">
            {onLogout && (
              <Button
                type="button"
                variant="outline"
                className="w-full gap-2 text-destructive hover:bg-destructive/10 hover:text-destructive min-h-11"
                onClick={() => {
                  onOpenChange(false);
                  onLogout();
                }}
              >
                <Icon name="logout" className="size-4" />
                <span>{t("logout")}</span>
              </Button>
            )}
            <SystemVersion
              placement="inline"
              fetchOnOpen
              labels={systemVersionLabels(t)}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              persianDigits={locale === "fa"}
              packageVersion={webPackage.version}
            />
          </div>
        }
      >
        <nav className="flex flex-col gap-1 p-3" aria-label={t("menu")}>
          {/* Current module visible sections */}
          {currentModule && sections.length > 0 && (
            <div className="flex flex-col gap-1">
              {sections.map((section) => (
                <Link
                  key={section.key}
                  href={section.path}
                  onClick={() => onOpenChange(false)}
                  className="flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-foreground transition-colors hover:bg-muted min-h-11"
                >
                  {section.icon && (
                    <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                      <Icon name={section.icon} className="size-4" />
                    </span>
                  )}
                  <span className="truncate">{t(section.labelKey)}</span>
                </Link>
              ))}
            </div>
          )}

          {currentModule && sections.length > 0 && (
            <div className="my-2 border-t border-border" />
          )}

          {/* All modules row */}
          <Link
            href="/"
            onClick={() => onOpenChange(false)}
            className="flex w-full items-center justify-between rounded-lg px-3 py-2.5 text-sm font-medium text-foreground transition-colors hover:bg-muted min-h-11 text-start"
          >
            <div className="flex items-center gap-3 min-w-0">
              <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                <Icon name="apps" className="size-4" />
              </span>
              <span className="truncate font-medium">{t("allModules")}</span>
            </div>
            <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-muted px-1.5 text-xs font-semibold tabular-nums text-muted-foreground">
              {localizeDigits(String(modules.length))}
            </span>
          </Link>

          <Link
            href="/me"
            onClick={() => onOpenChange(false)}
            className="flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-foreground transition-colors hover:bg-muted min-h-11 text-start"
          >
            <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
              <Icon name="user" className="size-4" />
            </span>
            <span className="truncate font-medium">{t("me")}</span>
          </Link>

          {/* Organization group if available */}
          {organization && (
            <div className="mt-2 space-y-1">
              <div className="my-2 border-t border-border" />
              <div className="px-3 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
                {t("orgTitle")}
              </div>
              {organization.sections.map((section) => (
                <Link
                  key={section.key}
                  href={section.path}
                  onClick={() => onOpenChange(false)}
                  className="flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-foreground transition-colors hover:bg-muted min-h-11"
                >
                  {section.icon && (
                    <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                      <Icon name={section.icon} className="size-4" />
                    </span>
                  )}
                  <span className="truncate">{t(section.labelKey)}</span>
                </Link>
              ))}
            </div>
          )}
        </nav>
      </NavMobileSheet>
    </DirectionProvider>
  );
}
