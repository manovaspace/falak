"use client";

import { cn, DirectionProvider, SearchInput } from "@manovaspace/ui";
import Link from "next/link";
import {
  useEffect,
  useId,
  useMemo,
  useState,
  useSyncExternalStore,
} from "react";
import Icon, { type IconName } from "../components/Icon";
import ResponsiveSheet from "../components/Sheet";
import type { NavGroup } from "../lib/access";
import type { MessageKey } from "../lib/i18n";
import { useI18n } from "../lib/i18n";
import type { ModuleManifest } from "../modules/types";
import { useCan } from "../shared/capabilities";

export type ModuleLauncherProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  currentModule: ModuleManifest | null;
  modules: readonly NavGroup[];
  organization?: NavGroup | null;
};

export type LauncherTile = {
  key: string;
  title: string;
  href: string;
  icon: IconName;
  active: boolean;
};

export function buildLauncherTiles({
  currentModule,
  modules,
  organization,
  t,
}: {
  currentModule: ModuleManifest | null;
  modules: readonly NavGroup[];
  organization?: NavGroup | null;
  t: (key: MessageKey) => string;
}): LauncherTile[] {
  const tiles: LauncherTile[] = [];

  // 1. Permitted modules
  for (const group of modules) {
    const target = group.sections[0]?.path ?? group.manifest.basePath;
    tiles.push({
      key: group.manifest.key,
      title: t(group.manifest.labelKey),
      href: target,
      icon: group.manifest.icon,
      active: currentModule?.key === group.manifest.key,
    });
  }

  // 2. Organization
  if (organization) {
    const target =
      organization.sections[0]?.path ?? organization.manifest.basePath;
    tiles.push({
      key: organization.manifest.key,
      title: t(organization.manifest.labelKey),
      href: target,
      icon: organization.manifest.icon,
      active: currentModule?.key === organization.manifest.key,
    });
  }

  return tiles;
}

export function filterLauncherTiles(
  tiles: readonly LauncherTile[],
  searchQuery: string,
): LauncherTile[] {
  const query = searchQuery.trim().toLowerCase();
  if (!query) return [...tiles];
  return tiles.filter((tile) => tile.title.toLowerCase().includes(query));
}

function subscribe(onStoreChange: () => void) {
  if (typeof window === "undefined" || !window.matchMedia) return () => {};
  const media = window.matchMedia("(min-width: 1024px)");
  media.addEventListener("change", onStoreChange);
  return () => media.removeEventListener("change", onStoreChange);
}

function getSnapshot() {
  return (
    typeof window !== "undefined" &&
    window.matchMedia?.("(min-width: 1024px)").matches
  );
}

function getServerSnapshot() {
  return false;
}

export default function ModuleLauncher({
  open,
  onOpenChange,
  currentModule,
  modules,
  organization,
}: ModuleLauncherProps) {
  const { t, locale } = useI18n();
  const can = useCan();
  const canReadDiscrepancies = can("discrepancies.read");
  const [search, setSearch] = useState("");
  const isDesktop = useSyncExternalStore(
    subscribe,
    getSnapshot,
    getServerSnapshot,
  );
  const searchInputId = useId();

  useEffect(() => {
    if (!open) {
      setSearch("");
    }
  }, [open]);

  const direction = locale === "fa" ? "rtl" : "ltr";

  const allTiles = useMemo(() => {
    const base = buildLauncherTiles({
      currentModule,
      modules,
      organization,
      t,
    });
    if (canReadDiscrepancies) {
      base.push({
        key: "discrepancies",
        title: t("discrepancyNavTitle"),
        href: "/discrepancies",
        icon: "list",
        active: false,
      });
    }
    return base;
  }, [canReadDiscrepancies, currentModule, modules, organization, t]);

  const visibleTiles = useMemo(
    () => filterLauncherTiles(allTiles, search),
    [allTiles, search],
  );

  const handleNavigate = () => {
    onOpenChange(false);
  };

  return (
    <DirectionProvider direction={direction}>
      <ResponsiveSheet
        open={open}
        onClose={() => onOpenChange(false)}
        title={t("allModules")}
        variant={isDesktop ? "modal" : "full"}
      >
        <div className="flex flex-col gap-4 pt-1 pb-4">
          <div>
            <label htmlFor={searchInputId} className="sr-only">
              {t("searchModules")}
            </label>
            <SearchInput
              id={searchInputId}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Escape" && search) {
                  e.preventDefault();
                  e.stopPropagation();
                  setSearch("");
                }
              }}
              placeholder={t("searchModules")}
              autoFocus={isDesktop}
              autoComplete="off"
              className="w-full"
            />
          </div>

          <p role="status" aria-live="polite" className="sr-only">
            {visibleTiles.length > 0
              ? `${visibleTiles.length} ${t("allModules")}`
              : t("noModulesMatch")}
          </p>

          {visibleTiles.length > 0 ? (
            <nav aria-label={t("allModules")}>
              <ul className="grid grid-cols-3 sm:grid-cols-4 gap-3 sm:gap-4 list-none p-0 m-0">
                {visibleTiles.map((tile) => (
                  <li key={tile.key} className="flex">
                    <Link
                      href={tile.href}
                      onClick={handleNavigate}
                      aria-current={tile.active ? "page" : undefined}
                      className={cn(
                        "group flex flex-1 flex-col items-center justify-center text-center min-w-11 min-h-11 p-3 rounded-2xl transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                        tile.active
                          ? "bg-primary/10 ring-2 ring-primary text-primary font-semibold"
                          : "hover:bg-muted/60 active:bg-muted text-foreground",
                      )}
                    >
                      <div
                        className={cn(
                          "size-14 sm:size-16 rounded-2xl flex items-center justify-center transition-transform group-hover:scale-105 group-active:scale-95",
                          tile.active
                            ? "bg-primary text-primary-foreground"
                            : "bg-primary/10 text-primary",
                        )}
                      >
                        <Icon name={tile.icon} className="size-7 sm:size-8" />
                      </div>
                      <span className="mt-2 text-xs sm:text-sm font-medium line-clamp-2">
                        {tile.title}
                      </span>
                    </Link>
                  </li>
                ))}
              </ul>
            </nav>
          ) : (
            <div
              role="status"
              className="flex flex-col items-center justify-center py-10 px-4 text-center"
            >
              <div className="size-12 rounded-full bg-muted flex items-center justify-center text-muted-foreground mb-3">
                <Icon name="search" className="size-6" />
              </div>
              <p className="text-sm font-semibold text-foreground">
                {t("noModulesMatch")}
              </p>
              <p className="mt-1 text-xs text-muted-foreground max-w-xs">
                {t("noModulesMatchHint")}
              </p>
            </div>
          )}
        </div>
      </ResponsiveSheet>
    </DirectionProvider>
  );
}

export { ModuleLauncher };
