"use client";

import {
  ArrowsRightLeftIcon,
  ClipboardDocumentIcon,
  ClipboardDocumentListIcon,
  Cog6ToothIcon,
  HomeIcon,
  iconProps,
  MobileBottomTabBar,
  ScaleIcon,
} from "@manovaspace/ui";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ComponentType, SVGProps } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { NAV_TABS, type NavTabId } from "@/components/ops/nav-tabs";

type IconComponent = ComponentType<SVGProps<SVGSVGElement>>;

const ICONS: Record<NavTabId, IconComponent> = {
  home: HomeIcon,
  balance: ScaleIcon,
  move: ArrowsRightLeftIcon,
  audit: ClipboardDocumentListIcon,
  receipts: ClipboardDocumentIcon,
  settings: Cog6ToothIcon,
};

export function BottomTabBar() {
  const pathname = usePathname();
  const t = useT();
  const { session } = useAuth();
  const tabs = NAV_TABS.filter(
    (tab) =>
      tab.id !== "receipts" || session?.permissions.includes("receipts.read"),
  );
  const active = tabs.find((tab) => tab.match(pathname)) ?? tabs[0]!;

  return (
    <MobileBottomTabBar
      className="border-border bg-background text-muted-foreground [&_[aria-current=page]]:text-foreground [&_[data-slot=mobile-tab-indicator]]:!bg-foreground"
      aria-label={t("nav.primary")}
      activeId={active.id}
      linkComponent={Link}
      items={tabs.map((tab) => {
        const Icon = ICONS[tab.id];
        return {
          id: tab.id,
          href: tab.href,
          label: t(tab.labelKey),
          icon: (isActive: boolean) => (
            <Icon
              {...iconProps({
                size: "md",
                className: isActive
                  ? "text-foreground"
                  : "text-muted-foreground",
              })}
            />
          ),
        };
      })}
    />
  );
}
