"use client";

import { cn } from "@manovaspace/ui";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import Icon from "../components/Icon";
import { normalizePath, pathWithin } from "../lib/access";
import { useI18n } from "../lib/i18n";
import type { ModuleManifest, ModuleSection } from "../modules/types";

export type ModuleNavbarProps = {
  module: ModuleManifest;
  sections: readonly ModuleSection[];
  activeKey: string | null;
  actions?: ReactNode;
  bellButton?: ReactNode;
};

export default function ModuleNavbar({
  module,
  sections,
  activeKey,
  actions,
  bellButton,
}: ModuleNavbarProps) {
  const { t } = useI18n();
  const pathname = usePathname();
  const path = normalizePath(pathname ?? "/");

  const pinnedSections = sections
    .filter((s) => s.pinned !== undefined)
    .sort((a, b) => (a.pinned ?? 0) - (b.pinned ?? 0));

  if (pinnedSections.length < 3) {
    return null;
  }

  const isSectionActive = (section: ModuleSection) =>
    section.key === activeKey ||
    (section.scope ? pathWithin(path, section.scope) : path === section.path);

  return (
    <>
      {/* Phone bottom bar */}
      <nav
        aria-label={t(module.labelKey)}
        className="fixed inset-x-0 bottom-0 z-30 w-full border-t border-border bg-background/95 pb-[env(safe-area-inset-bottom,0px)] backdrop-blur-md lg:hidden"
      >
        <div className="grid grid-flow-col auto-cols-fr h-14">
          {pinnedSections.map((section) => {
            const active = isSectionActive(section);

            return (
              <Link
                key={section.key}
                href={section.path}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "relative flex flex-col items-center justify-center min-w-0 h-14 px-1 text-center transition-colors",
                  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
                  active
                    ? "text-primary font-semibold"
                    : "text-muted-foreground hover:text-foreground",
                )}
              >
                {active && (
                  <span
                    className="absolute inset-x-2 top-0 h-0.5 rounded-full bg-primary"
                    aria-hidden="true"
                  />
                )}
                <Icon
                  name={section.icon ?? "box"}
                  className="size-5.5 shrink-0"
                />
                <span className="mt-0.5 max-w-full truncate text-xs leading-tight">
                  {t(section.labelKey)}
                </span>
              </Link>
            );
          })}
        </div>
      </nav>

      {/* Desktop compact top bar */}
      <nav
        aria-label={t(module.labelKey)}
        className="module-navbar-desktop sticky top-0 z-10 hidden w-full border-b border-border/50 bg-background/95 backdrop-blur-md lg:block"
      >
        <div className="mx-auto flex h-11 max-w-7xl items-center justify-between px-4 sm:px-6">
          <div className="flex items-center gap-1.5 sm:gap-2">
            {pinnedSections.map((section) => {
              const active = isSectionActive(section);

              return (
                <Link
                  key={section.key}
                  href={section.path}
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "inline-flex min-h-11 items-center gap-2 rounded-lg px-2.5 text-xs font-medium transition-colors sm:text-sm whitespace-nowrap",
                    "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1",
                    active
                      ? "bg-primary/10 text-primary font-semibold shadow-2xs"
                      : "text-muted-foreground hover:bg-muted hover:text-foreground",
                  )}
                >
                  <Icon
                    name={section.icon ?? "box"}
                    className="size-4 shrink-0"
                  />
                  <span>{t(section.labelKey)}</span>
                </Link>
              );
            })}
          </div>

          {(actions || bellButton) && (
            <div className="flex items-center gap-1.5 sm:gap-2">
              {actions}
              {bellButton}
            </div>
          )}
        </div>
      </nav>
    </>
  );
}
