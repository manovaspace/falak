"use client";

import {
  BuildingOffice2Icon,
  ClipboardDocumentListIcon,
  Cog6ToothIcon,
  HistoryIcon,
  NavRail as KitNavRail,
  type NavItemConfig,
  NavTree,
  UserIcon,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { listStaffModuleRequests } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

function NextNavLink({
  href,
  className,
  children,
  onClick,
  "aria-current": ariaCurrent,
}: {
  href: string;
  className?: string;
  children: ReactNode;
  onClick?: () => void;
  "aria-current"?: "page" | undefined;
}) {
  return (
    <Link
      href={href}
      className={className}
      onClick={onClick}
      aria-current={ariaCurrent}
    >
      {children}
    </Link>
  );
}

export function useConsoleNavItems(): NavItemConfig[] {
  const { t, localizeDigits } = useI18n();

  const { data: requestsData } = useQuery({
    queryKey: ["staff", "requests", "open-count"],
    queryFn: async () => {
      const res = await listStaffModuleRequests({
        query: { status: "open" },
      });
      return res.data;
    },
    refetchInterval: 30_000,
  });

  const openCount = requestsData?.items?.length ?? 0;

  return [
    {
      key: "tenants",
      href: "/tenants",
      label: t("nav_tenants"),
      icon: BuildingOffice2Icon,
    },
    {
      key: "users",
      href: "/users",
      label: t("nav_users"),
      icon: UserIcon,
    },
    {
      key: "requests",
      href: "/requests",
      label: t("nav_requests"),
      icon: ClipboardDocumentListIcon,
      badge: openCount > 0 ? localizeDigits(openCount) : undefined,
    },
    {
      key: "plans",
      href: "/plans",
      label: t("nav_plans"),
      icon: Cog6ToothIcon,
    },
    {
      key: "audit",
      href: "/audit",
      label: t("nav_audit"),
      icon: HistoryIcon,
    },
  ];
}

export function ConsoleNavTree({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = usePathname();
  const items = useConsoleNavItems();

  return (
    <NavTree
      items={items}
      currentPath={pathname}
      asLink={NextNavLink}
      onNavigate={onNavigate}
    />
  );
}

export function NavRail() {
  return (
    <KitNavRail className="w-60">
      <ConsoleNavTree />
    </KitNavRail>
  );
}
