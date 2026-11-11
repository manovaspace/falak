"use client";

import { Button, cn, DirectionProvider, NavMobileSheet } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import Link from "next/link";
import webPackage from "../../package.json";
import type { NavGroup } from "../lib/access";
import { useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import type { ModuleManifest } from "../modules/types";
import Icon from "./Icon";

export type AppDrawerProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: User;
  currentModule: ModuleManifest | null;
  modules: readonly NavGroup[];
  organization?: NavGroup | null;
  onLogout?: () => void;
};

export default function AppDrawer({
  open,
  onOpenChange,
  user,
  currentModule,
  modules,
  organization,
  onLogout,
}: AppDrawerProps) {
  const { t, locale } = useI18n();
  const direction = locale === "fa" ? "rtl" : "ltr";
  const initial = user.name[locale]?.trim().charAt(0);

  return (
    <DirectionProvider direction={direction}>
      <NavMobileSheet
        open={open}
        onOpenChange={onOpenChange}
        title={t("menu")}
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
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              persianDigits={locale === "fa"}
              packageVersion={webPackage.version}
            />
          </div>
        }
      >
        <nav className="flex flex-col gap-1 p-3" aria-label={t("menu")}>
          {/* Workspace Home Link */}
          <Link
            href="/"
            onClick={() => onOpenChange(false)}
            aria-current={!currentModule ? "page" : undefined}
            className={cn(
              "flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors min-h-11",
              !currentModule
                ? "bg-primary/10 text-primary font-semibold"
                : "text-foreground hover:bg-muted",
            )}
          >
            <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
              <Icon name="home" className="size-4" />
            </span>
            <span className="truncate">{t("workspace")}</span>
          </Link>

          <div className="my-2 border-t border-border" />

          {/* Module group */}
          <div className="px-3 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {t("navModules")}
          </div>

          <div className="flex flex-col gap-1">
            {modules.map(({ manifest, sections }) => {
              const active = currentModule?.key === manifest.key;
              const target = sections[0]?.path ?? manifest.basePath;
              return (
                <Link
                  key={manifest.key}
                  href={target}
                  onClick={() => onOpenChange(false)}
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "flex items-center justify-between rounded-lg px-3 py-2.5 text-sm font-medium transition-colors min-h-11",
                    active
                      ? "bg-primary/10 text-primary font-semibold"
                      : "text-foreground hover:bg-muted",
                  )}
                >
                  <div className="flex items-center gap-3 min-w-0">
                    <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                      <Icon name={manifest.icon} className="size-4" />
                    </span>
                    <span className="truncate">{t(manifest.labelKey)}</span>
                  </div>
                  {active && (
                    <Icon
                      name="check"
                      className="size-4 shrink-0 text-primary"
                    />
                  )}
                </Link>
              );
            })}
          </div>

          {/* Organization group if available */}
          {organization && (
            <div className="mt-3 space-y-1">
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
