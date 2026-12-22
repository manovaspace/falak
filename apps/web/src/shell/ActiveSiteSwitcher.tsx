"use client";

import {
  Button,
  cn,
  DirectionProvider,
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@manovaspace/ui";
import { type ReactNode, useState } from "react";
import Icon from "../components/Icon";
import { useSiteOptions } from "../features/org";
import { ActiveSiteProvider, useActiveSite } from "../lib/active-site";
import { useI18n } from "../lib/i18n";
import { useCapabilities } from "../shared/capabilities";

export function ShellActiveSiteProvider({
  orgId,
  subject,
  enabled,
  children,
}: {
  orgId: string | null;
  subject: string | null;
  enabled: boolean;
  children: ReactNode;
}) {
  const { manifest, can } = useCapabilities();
  const canReadSites = can("structure.sites.read");
  const { sites } = useSiteOptions(enabled && canReadSites);
  return (
    <ActiveSiteProvider
      orgId={orgId}
      subject={subject}
      sites={sites}
      manifest={manifest}
      canReadSites={canReadSites}
    >
      {children}
    </ActiveSiteProvider>
  );
}

export type ActiveSiteSwitcherProps = {
  /** Expands to fill its container (e.g. inside the mobile drawer). */
  fullWidth?: boolean;
  /** Called after the user chooses a site or whole-organization scope. */
  onSelected?: () => void;
};

/**
 * Shell-wide active site selector. Renders nothing for single-site tenants or
 * users whose permissions cover at most one active site.
 */
export default function ActiveSiteSwitcher({
  fullWidth = false,
  onSelected,
}: ActiveSiteSwitcherProps) {
  const { t, locale } = useI18n();
  const { activeSiteId, activeSite, sites, setActiveSiteId } = useActiveSite();
  const [open, setOpen] = useState(false);

  if (sites.length <= 1) return null;

  const currentLabel = activeSite?.name ?? t("transactionSiteWholeOrg");

  function choose(siteId: string) {
    setActiveSiteId(siteId);
    setOpen(false);
    onSelected?.();
  }

  return (
    <DirectionProvider direction={locale === "fa" ? "rtl" : "ltr"}>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            size="touch"
            aria-label={`${t("activeSiteSwitchAria")}: ${currentLabel}`}
            className={cn(
              "gap-1.5",
              fullWidth
                ? "w-full justify-between"
                : "max-w-36 justify-between sm:max-w-44",
            )}
          >
            <span className="flex min-w-0 items-center gap-1.5">
              <Icon
                name="location"
                className="size-4 shrink-0 text-muted-foreground"
              />
              <span className="truncate">{currentLabel}</span>
            </span>
            <Icon
              name="switch"
              className="size-4 shrink-0 text-muted-foreground"
            />
          </Button>
        </PopoverTrigger>
        <PopoverContent align={fullWidth ? "start" : "end"} className="w-60">
          <div className="px-2 py-1 text-xs font-medium text-muted-foreground">
            {t("activeSiteLabel")}
          </div>
          <div
            role="listbox"
            aria-label={t("activeSiteLabel")}
            className="flex flex-col gap-0.5"
          >
            <Button
              type="button"
              variant={activeSiteId === "" ? "secondary" : "ghost"}
              size="touch"
              role="option"
              aria-selected={activeSiteId === ""}
              onClick={() => choose("")}
              className="w-full justify-between"
            >
              <span className="truncate">{t("transactionSiteWholeOrg")}</span>
              {activeSiteId === "" && (
                <Icon name="check" className="size-4 shrink-0" />
              )}
            </Button>
            {sites.map((site) => {
              const selected = activeSiteId === site.id;
              return (
                <Button
                  key={site.id}
                  type="button"
                  variant={selected ? "secondary" : "ghost"}
                  size="touch"
                  role="option"
                  aria-selected={selected}
                  onClick={() => choose(site.id)}
                  className="w-full justify-between"
                >
                  <span className="truncate">{site.name}</span>
                  {selected && (
                    <Icon name="check" className="size-4 shrink-0" />
                  )}
                </Button>
              );
            })}
          </div>
        </PopoverContent>
      </Popover>
    </DirectionProvider>
  );
}
