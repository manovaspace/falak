"use client";

import {
  cn,
  DirectionProvider,
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import type { NavGroup } from "../lib/access";
import { useI18n } from "../lib/i18n";
import type { ModuleManifest } from "../modules/types";
import Icon from "./Icon";

export type ModuleSwitcherProps = {
  currentModule: ModuleManifest | null;
  modules: readonly NavGroup[];
  organization?: NavGroup | null;
  className?: string;
  defaultOpen?: boolean;
};

export default function ModuleSwitcher({
  currentModule,
  modules,
  organization,
  className,
  defaultOpen = false,
}: ModuleSwitcherProps) {
  const { t, locale } = useI18n();
  const [open, setOpen] = useState(defaultOpen);

  const direction = locale === "fa" ? "rtl" : "ltr";
  const activeLabel = currentModule
    ? t(currentModule.labelKey)
    : t("workspace");
  const activeIcon = currentModule ? currentModule.icon : "home";

  return (
    <Popover open={open} onOpenChange={setOpen} modal={true}>
      <PopoverTrigger asChild>
        <button
          type="button"
          aria-expanded={open}
          aria-label={t("navModules")}
          className={cn(
            "pointer-events-auto relative z-20 inline-flex min-h-10 cursor-pointer items-center gap-2 rounded-lg border border-border bg-card px-2.5 py-1.5 text-xs font-semibold text-foreground shadow-xs transition-colors",
            "hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:text-sm sm:px-3",
            className,
          )}
        >
          <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
            <Icon name={activeIcon} className="size-3.5 sm:size-4" />
          </span>
          <span className="max-w-28 truncate sm:max-w-44">{activeLabel}</span>
          <Icon
            name="chevron"
            className={cn(
              "size-3.5 shrink-0 opacity-50 transition-transform sm:size-4",
              open ? "rotate-270" : "rotate-90",
            )}
          />
        </button>
      </PopoverTrigger>

      <PopoverContent
        align="start"
        className={cn(
          "w-64 max-h-[calc(100dvh-5rem)] overflow-y-auto overscroll-contain",
          "p-1.5 rounded-xl border border-border bg-card shadow-lg z-50 flex flex-col gap-1",
        )}
      >
        <DirectionProvider direction={direction}>
          {/* Workspace Home Link */}
          <Link
            href="/"
            onClick={() => setOpen(false)}
            aria-current={!currentModule ? "page" : undefined}
            className={cn(
              "flex min-h-11 items-center justify-between rounded-lg px-2.5 py-2 text-xs font-medium transition-colors sm:min-h-10 sm:text-sm",
              !currentModule
                ? "bg-primary/10 text-primary font-semibold"
                : "text-foreground hover:bg-muted",
            )}
          >
            <div className="flex items-center gap-2.5 min-w-0">
              <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                <Icon name="home" className="size-3.5" />
              </span>
              <span className="truncate">{t("workspace")}</span>
            </div>
            {!currentModule && (
              <Icon name="check" className="size-4 shrink-0 text-primary" />
            )}
          </Link>

          <div className="my-1 border-t border-border" />

          {/* Module group */}
          <div className="px-2.5 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {t("navModules")}
          </div>

          <div className="flex flex-col gap-0.5">
            {modules.map(({ manifest, sections }) => {
              const active = currentModule?.key === manifest.key;
              const target = sections[0]?.path ?? manifest.basePath;
              return (
                <Link
                  key={manifest.key}
                  href={target}
                  onClick={() => setOpen(false)}
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "flex min-h-11 items-center justify-between rounded-lg px-2.5 py-2 text-xs font-medium transition-colors sm:min-h-10 sm:text-sm",
                    active
                      ? "bg-primary/10 text-primary font-semibold"
                      : "text-foreground hover:bg-muted",
                  )}
                >
                  <div className="flex items-center gap-2.5 min-w-0">
                    <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                      <Icon name={manifest.icon} className="size-3.5" />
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
            <>
              <div className="my-1 border-t border-border" />
              <div className="px-2.5 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
                {t("orgTitle")}
              </div>
              {(() => {
                const active = currentModule?.key === organization.manifest.key;
                const target =
                  organization.sections[0]?.path ??
                  organization.manifest.basePath;
                return (
                  <Link
                    href={target}
                    onClick={() => setOpen(false)}
                    aria-current={active ? "page" : undefined}
                    className={cn(
                      "flex min-h-11 items-center justify-between rounded-lg px-2.5 py-2 text-xs font-medium transition-colors sm:min-h-10 sm:text-sm",
                      active
                        ? "bg-primary/10 text-primary font-semibold"
                        : "text-foreground hover:bg-muted",
                    )}
                  >
                    <div className="flex items-center gap-2.5 min-w-0">
                      <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-muted text-foreground">
                        <Icon
                          name={organization.manifest.icon}
                          className="size-3.5"
                        />
                      </span>
                      <span className="truncate">
                        {t(organization.manifest.labelKey)}
                      </span>
                    </div>
                    {active && (
                      <Icon
                        name="check"
                        className="size-4 shrink-0 text-primary"
                      />
                    )}
                  </Link>
                );
              })()}
            </>
          )}
        </DirectionProvider>
      </PopoverContent>
    </Popover>
  );
}
