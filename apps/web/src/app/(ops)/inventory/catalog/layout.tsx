"use client";

import { cn } from "@manovaspace/ui";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { CATALOG_KINDS } from "../../../../components/CatalogPage";
import Icon, { type IconName } from "../../../../components/Icon";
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
    <div className="space-y-6">
      <nav
        aria-label={t("catalog")}
        className="rounded-xl border border-border/70 bg-card/60 p-1.5 shadow-2xs backdrop-blur-xs"
      >
        <div className="flex flex-wrap items-center gap-1">
          {CATALOG_KINDS.map((kind) => {
            const isActive = active === kind;
            const icon = KIND_ICONS[kind];

            return (
              <Link
                key={kind}
                href={`/inventory/catalog/${kind}`}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "inline-flex min-h-11 items-center gap-2 rounded-lg px-3.5 py-2 text-xs font-medium transition-all sm:text-sm cursor-pointer",
                  isActive
                    ? "bg-primary text-primary-foreground font-semibold shadow-xs"
                    : "text-muted-foreground hover:bg-muted/70 hover:text-foreground",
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
