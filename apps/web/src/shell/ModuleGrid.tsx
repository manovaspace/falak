"use client";

import { cn } from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../components/Icon";
import { useI18n } from "../lib/i18n";
import type { LauncherTile } from "./ModuleLauncher";

export type ModuleGridProps = {
  tiles: readonly LauncherTile[];
  onTileClick?: (tile: LauncherTile) => void;
  className?: string;
};

export function ModuleGrid({ tiles, onTileClick, className }: ModuleGridProps) {
  const { t } = useI18n();

  if (tiles.length === 0) {
    return (
      <div className="py-12 text-center text-sm text-muted-foreground">
        {t("noModulesYet")}
      </div>
    );
  }

  return (
    <ul
      className={cn(
        "m-0 grid list-none grid-cols-2 gap-3 p-0 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5",
        className,
      )}
    >
      {tiles.map((tile) => (
        <li key={tile.key} className="flex">
          <Link
            href={tile.href}
            onClick={() => onTileClick?.(tile)}
            aria-current={tile.active ? "page" : undefined}
            className={cn(
              "group flex flex-1 flex-col items-center justify-center p-4 text-center rounded-2xl transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring min-h-24",
              tile.active
                ? "bg-primary/10 ring-2 ring-primary text-primary font-semibold"
                : "hover:bg-muted/60 active:bg-muted text-foreground",
            )}
          >
            <div
              className={cn(
                "size-14 rounded-2xl flex items-center justify-center transition-transform group-hover:scale-105 group-active:scale-95",
                tile.active
                  ? "bg-primary text-primary-foreground"
                  : "bg-primary/10 text-primary",
              )}
            >
              <Icon name={tile.icon} className="size-7" />
            </div>
            <span className="mt-2.5 text-xs sm:text-sm font-medium line-clamp-2">
              {tile.title}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

export default ModuleGrid;
