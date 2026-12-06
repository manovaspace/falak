"use client";

import { cn } from "@manovaspace/ui";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import Icon, { type IconName } from "../../../../components/Icon";
import { CATALOG_KINDS } from "../../../../features/inventory/CatalogPage";
import { useI18n } from "../../../../lib/i18n";
import type { CatalogKind } from "../../../../lib/store";

const KIND_ICONS: Record<CatalogKind, IconName> = {
  items: "box",
  locations: "location",
  categories: "list",
  reasons: "tag",
};

/**
 * Master Data Subnav: Replaces the awkward SegmentedControl tabs with a clean,
 * dedicated master definitions sub-navigation for items, locations, categories, and reasons.
 */
export default function CatalogLayout({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const { t } = useI18n();
  const active: CatalogKind =
    CATALOG_KINDS.find((kind) =>
      pathname.startsWith(`/inventory/catalog/${kind}`),
    ) ?? "items";

  return (
    <div className="space-y-3">
      <nav aria-label={t("catalog")} className="w-full">
        <div className="flex flex-wrap items-center gap-1.5">
          {CATALOG_KINDS.map((kind) => {
            const isActive = active === kind;
            const icon = KIND_ICONS[kind];

            return (
              <Link
                key={kind}
                href={`/inventory/catalog/${kind}`}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "inline-flex min-h-11 items-center gap-2 rounded-lg px-2.5 text-xs font-medium whitespace-nowrap transition-colors sm:text-sm focus-visible:outline-2 focus-visible:outline-primary",
                  isActive
                    ? "bg-primary/10 text-primary font-semibold shadow-2xs"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground",
                )}
              >
                <Icon name={icon} className="size-4 shrink-0" />
                <span>{t(kind)}</span>
              </Link>
            );
          })}
        </div>
      </nav>
      {children}
    </div>
  );
}
