"use client";

import { buttonVariants, cn } from "@manovaspace/ui";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { normalizePath, pathWithin } from "../lib/access";
import { useI18n } from "../lib/i18n";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import Icon from "./Icon";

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
  const path = normalizePath(pathname);

  return (
    <header className="sticky top-0 z-30 w-full border-b border-border bg-background/95 backdrop-blur-md">
      {/* Module Brand & Context Bar */}
      <div className="border-b border-border/50 px-4 py-2 sm:px-6">
        <div className="mx-auto flex max-w-7xl items-center justify-between gap-3">
          <div className="flex min-w-0 items-center gap-2 sm:gap-3">
            {/* Back to Workspace button */}
            <Link
              href="/"
              className={cn(
                buttonVariants({ variant: "ghost", size: "sm" }),
                "min-h-11 gap-1.5 px-2.5 text-xs font-medium text-muted-foreground hover:text-foreground",
              )}
              title={t("workspace")}
            >
              <Icon name="back" className="size-4 rtl:-scale-x-100" />
              <span className="hidden sm:inline">{t("workspace")}</span>
            </Link>

            <span className="h-4 w-px bg-border/60" aria-hidden="true" />

            {/* Module Title */}
            <div className="flex items-center gap-2">
              <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <Icon name={module.icon} className="size-4" />
              </span>
              <h1 className="text-sm font-bold tracking-tight text-foreground sm:text-base">
                {t(module.labelKey)}
              </h1>
            </div>
          </div>

          {/* Module Action & Alerts */}
          <div className="flex items-center gap-1.5 sm:gap-2">
            {actions}
            {bellButton}
          </div>
        </div>
      </div>

      {/* Module Navbar Links */}
      {sections.length > 0 && (
        <nav aria-label={t(module.labelKey)} className="px-4 sm:px-6">
          <div className="mx-auto flex max-w-7xl items-center gap-1 overflow-x-auto py-1 sm:gap-2">
            {sections.map((section) => {
              const active =
                section.key === activeKey ||
                (section.scope
                  ? pathWithin(path, section.scope)
                  : path === section.path);

              return (
                <Link
                  key={section.key}
                  href={section.path}
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "inline-flex min-h-11 items-center gap-2 rounded-lg px-3 py-2 text-xs font-medium transition-colors sm:text-sm whitespace-nowrap focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                    active
                      ? "bg-primary/10 text-primary font-semibold"
                      : "text-muted-foreground hover:bg-muted/50 hover:text-foreground",
                  )}
                >
                  {section.icon && (
                    <Icon name={section.icon} className="size-4 shrink-0" />
                  )}
                  <span>{t(section.labelKey)}</span>
                </Link>
              );
            })}
          </div>
        </nav>
      )}
    </header>
  );
}
