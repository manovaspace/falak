"use client";

import { Badge, cn } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { listStaffModuleRequests } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon, type IconName } from "../Icon";

export function NavRail() {
  const pathname = usePathname();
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

  const navItems: Array<{
    href: string;
    label: string;
    icon: IconName;
    active: boolean;
    badge?: string;
  }> = [
    {
      href: "/tenants",
      label: t("nav_tenants"),
      icon: "building",
      active: pathname.startsWith("/tenants"),
    },
    {
      href: "/users",
      label: t("nav_users"),
      icon: "user",
      active: pathname.startsWith("/users"),
    },
    {
      href: "/requests",
      label: t("nav_requests"),
      icon: "requests",
      active: pathname.startsWith("/requests"),
      badge: openCount > 0 ? localizeDigits(openCount) : undefined,
    },
    {
      href: "/plans",
      label: t("nav_plans"),
      icon: "sliders",
      active: pathname.startsWith("/plans"),
    },
    {
      href: "/audit",
      label: t("nav_audit"),
      icon: "history",
      active: pathname.startsWith("/audit"),
    },
  ];

  return (
    <aside className="hidden lg:flex w-64 flex-col border-e border-border bg-card p-4">
      <nav className="flex flex-col gap-1">
        {navItems.map((item) => (
          <Link
            key={item.href}
            href={item.href}
            className={cn(
              "flex h-11 items-center justify-between rounded-md px-3 text-sm font-medium transition-colors",
              item.active
                ? "bg-primary text-primary-foreground font-semibold"
                : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
          >
            <div className="flex items-center gap-3">
              <Icon name={item.icon} className="size-5 shrink-0" />
              <span>{item.label}</span>
            </div>
            {item.badge && (
              <Badge
                variant={item.active ? "secondary" : "default"}
                className="px-1.5 py-0.5 text-xs font-bold"
              >
                {item.badge}
              </Badge>
            )}
          </Link>
        ))}
      </nav>
    </aside>
  );
}
