"use client";

import { cn } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { listStaffModuleRequests } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon, type IconName } from "../Icon";

export function MobileNav() {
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
    <nav className="fixed bottom-0 start-0 z-30 flex h-16 w-full items-center justify-around border-t border-border bg-card px-2 lg:hidden">
      {navItems.map((item) => (
        <Link
          key={item.href}
          href={item.href}
          className={cn(
            "relative flex min-h-[44px] min-w-[44px] flex-1 flex-col items-center justify-center gap-1 rounded-md py-1 text-[11px] font-medium transition-colors",
            item.active
              ? "text-primary font-semibold"
              : "text-muted-foreground hover:text-foreground",
          )}
        >
          <div className="relative">
            <Icon name={item.icon} className="size-5" />
            {item.badge && (
              <span className="absolute -top-1.5 -end-2 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-primary px-1 text-[9px] font-bold text-primary-foreground">
                {item.badge}
              </span>
            )}
          </div>
          <span>{item.label}</span>
        </Link>
      ))}
    </nav>
  );
}
