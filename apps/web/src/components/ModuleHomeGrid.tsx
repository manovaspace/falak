"use client";

import { cn } from "@manovaspace/ui";
import Link from "next/link";
import type { ReactNode } from "react";
import { visibleSections } from "../lib/access";
import type { Can } from "../lib/capabilities";
import { useI18n } from "../lib/i18n";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import { useCan } from "../shared/capabilities";
import Icon from "./Icon";

export type ModuleHomeGridProps = {
  manifest: ModuleManifest;
  sections?: readonly ModuleSection[];
  can?: Can;
  className?: string;
};

/**
 * The one module home frame: list-page padding and content width, an optional
 * leading section (the inventory quick actions), then the section grid. Every
 * module home and the workspace root render through it.
 */
export function ModuleHome({
  leading,
  children,
}: {
  leading?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="pt-1 pb-28 lg:pb-6 mx-auto max-w-5xl space-y-6">
      {leading}
      {children}
    </div>
  );
}

export default function ModuleHomeGrid({
  manifest,
  sections: explicitSections,
  can: explicitCan,
  className,
}: ModuleHomeGridProps) {
  const { t } = useI18n();
  const authCan = useCan();
  const can = explicitCan ?? authCan;

  const candidateSections =
    explicitSections !== undefined
      ? explicitCan !== undefined
        ? explicitSections.filter(
            (section) =>
              section.permission === null || explicitCan(section.permission),
          )
        : explicitSections
      : visibleSections(manifest, can);

  const displaySections = candidateSections.filter(
    (section) => section.key !== "overview" && !section.hidden,
  );

  return (
    <div
      className={cn(
        "grid grid-cols-3 sm:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4",
        className,
      )}
    >
      {displaySections.map((section) => (
        <Link
          key={section.key}
          href={section.path}
          className="flex flex-col items-center text-center group min-w-0 p-2 rounded-xl transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <div className="size-14 sm:size-16 rounded-2xl bg-primary/10 flex items-center justify-center text-primary transition-transform group-hover:scale-105 group-active:scale-95">
            <Icon name={section.icon ?? "box"} className="size-7 sm:size-8" />
          </div>
          <span className="mt-2 text-xs sm:text-sm font-medium text-foreground line-clamp-2">
            {t(section.labelKey)}
          </span>
        </Link>
      ))}
    </div>
  );
}

export { ModuleHomeGrid };
