"use client";

import { cn } from "@manovaspace/ui";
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

  if (sections.length === 0) {
    return null;
  }

  return (
    <nav
      aria-label={t(module.labelKey)}
      className="sticky top-0 z-10 w-full border-b border-border/50 bg-background/95 backdrop-blur-md"
    >
      <div className="mx-auto flex max-w-7xl items-center justify-between px-4 sm:px-6">
        {/* Module Section Links */}
        <div className="flex items-center gap-1.5 overflow-x-auto py-1.5 scrollbar-none sm:gap-2">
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
                  "inline-flex min-h-11 items-center gap-2 rounded-lg px-3 py-2 text-xs font-medium transition-colors sm:text-sm whitespace-nowrap",
                  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-1",
                  active
                    ? "bg-primary/10 text-primary font-semibold shadow-2xs"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground",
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

        {/* Optional trailing actions in the module bar */}
        {(actions || bellButton) && (
          <div className="hidden items-center gap-1.5 sm:flex">
            {actions}
            {bellButton}
          </div>
        )}
      </div>
    </nav>
  );
}
