"use client";

import { buttonVariants, cn } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../lib/i18n";
import type { ModuleSection } from "../modules/types";

/**
 * Phone and tablet section row under the top bar. It lists every page the
 * account may open in the module and scrolls sideways when they do not fit.
 */
export default function ModuleSectionTabs({
  label,
  sections,
  activeKey,
}: {
  label: string;
  sections: readonly ModuleSection[];
  /** Key of the section the pathname sits in, from the manifest match. */
  activeKey: string | null;
}) {
  const { t } = useI18n();

  return (
    <nav
      aria-label={label}
      className="sticky top-[calc(3.75rem+env(safe-area-inset-top,0px))] z-30 border-b border-border bg-background lg:hidden"
    >
      <ul className="m-0 flex list-none gap-1 overflow-x-auto px-4 py-2">
        {sections.map((section) => {
          const active = section.key === activeKey;
          return (
            <li key={section.key} className="shrink-0">
              <Link
                href={section.path}
                aria-current={active ? "page" : undefined}
                className={cn(
                  buttonVariants({ variant: "ghost", size: "default" }),
                  "min-h-11 whitespace-nowrap",
                  active
                    ? "bg-primary/10 text-primary"
                    : "text-muted-foreground",
                )}
              >
                {t(section.labelKey)}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
