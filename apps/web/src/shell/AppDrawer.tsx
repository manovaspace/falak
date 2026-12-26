"use client";

import { Button, DirectionProvider, NavMobileSheet } from "@manovaspace/ui";
import Link from "next/link";
import type { ReactNode } from "react";
import Icon from "../components/Icon";
import type { NavGroup } from "../lib/access";
import { useSessionRoles } from "../lib/auth";
import { useI18n } from "../lib/i18n";
import { sessionRoleLabels } from "../lib/members/access";
import type { User } from "../lib/store";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import ActiveSiteSwitcher from "./ActiveSiteSwitcher";

export type AppDrawerProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: User;
  currentModule: ModuleManifest | null;
  sections: readonly ModuleSection[];
  modules?: readonly NavGroup[];
  organization?: NavGroup | null;
  onOpenLauncher: () => void;
  tenant?: { name: string; logo?: ReactNode };
  onLogout?: () => void;
};

export default function AppDrawer({
  open,
  onOpenChange,
  user,
  currentModule,
  sections,
  modules = [],
  organization = null,
  onOpenLauncher,
  tenant,
  onLogout,
}: AppDrawerProps) {
  const { t, locale } = useI18n();
  const sessionRoles = useSessionRoles();
  const roleDisplay = sessionRoleLabels(
    sessionRoles.length > 0 ? sessionRoles : [user.role],
    t,
  );
  const direction = locale === "fa" ? "rtl" : "ltr";
  const initial = user.name[locale]?.trim().charAt(0);
  const manifest = currentModule;

  const headerIdentity = manifest ? (
    <>
      <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
        <Icon name={manifest.icon} className="size-4" />
      </span>
      <span className="truncate text-base font-semibold text-foreground">
        {t(manifest.labelKey)}
      </span>
    </>
  ) : (
    <>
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
    </>
  );

  const headerTitle = manifest ? (
    <Button
      type="button"
      variant="ghost"
      size="touch"
      aria-haspopup="dialog"
      onClick={() => {
        onOpenChange(false);
        onOpenLauncher();
      }}
      className="min-w-0 max-w-full justify-start"
    >
      {headerIdentity}
      <span className="sr-only">{t("switchModule")}</span>
      <Icon name="switch" className="size-4 text-muted-foreground shrink-0" />
    </Button>
  ) : (
    <div className="flex min-w-0 max-w-full items-center gap-2 px-1 py-1.5">
      {headerIdentity}
    </div>
  );

  return (
    <DirectionProvider direction={direction}>
      <NavMobileSheet
        open={open}
        onOpenChange={onOpenChange}
        title={headerTitle}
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
                {roleDisplay}
              </div>
            </div>
            <Icon
              name="chevron"
              className="size-4 opacity-40 rtl:-scale-x-100"
            />
          </Link>
        }
        footer={
          <div className="flex w-full items-center gap-2 border-t border-border p-4">
            {onLogout && (
              <Button
                type="button"
                variant="outline"
                size="touch"
                className="flex-1 text-destructive hover:bg-destructive/10 hover:text-destructive"
                onClick={() => {
                  onOpenChange(false);
                  onLogout();
                }}
              >
                <Icon name="logout" className="size-4" />
                <span>{t("logout")}</span>
              </Button>
            )}
            <Button
              asChild
              variant="outline"
              size="icon-touch"
              className="ms-auto shrink-0"
            >
              <Link
                href="/me"
                aria-label={t("settings")}
                title={t("settings")}
                onClick={() => onOpenChange(false)}
              >
                <Icon name="settings" className="size-5" />
              </Link>
            </Button>
          </div>
        }
      >
        <nav className="flex flex-col gap-1 p-3" aria-label={t("menu")}>
          <div className="mb-2 empty:hidden">
            <ActiveSiteSwitcher
              fullWidth
              onSelected={() => onOpenChange(false)}
            />
          </div>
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
          {!currentModule && modules.length > 0 && (
            <div className="flex flex-col gap-1">
              {modules.map((group) => {
                const target =
                  group.sections[0]?.path ?? group.manifest.basePath;
                return (
                  <Link
                    key={group.manifest.key}
                    href={target}
                    onClick={() => onOpenChange(false)}
                    className="flex min-h-11 items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-foreground transition-colors hover:bg-muted"
                  >
                    <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                      <Icon name={group.manifest.icon} className="size-4" />
                    </span>
                    <span className="truncate">
                      {t(group.manifest.labelKey)}
                    </span>
                  </Link>
                );
              })}
            </div>
          )}
          {!currentModule && organization && (
            <div
              className={
                modules.length > 0 ? "mt-1 border-t border-border pt-2" : ""
              }
            >
              <Link
                href={
                  organization.sections[0]?.path ??
                  organization.manifest.basePath
                }
                onClick={() => onOpenChange(false)}
                className="flex min-h-11 items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-foreground transition-colors hover:bg-muted"
              >
                <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                  <Icon name={organization.manifest.icon} className="size-4" />
                </span>
                <span className="truncate">
                  {t(organization.manifest.labelKey)}
                </span>
              </Link>
            </div>
          )}
        </nav>
      </NavMobileSheet>
    </DirectionProvider>
  );
}
