"use client";

import {
  cn,
  MobileBottomTabBar,
  type MobileBottomTabItem,
  type MobileBottomTabLinkProps,
} from "@manovaspace/ui";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { navigationFor, normalizePath } from "../lib/access";
import { type MessageKey, useI18n } from "../lib/i18n";
import { locatePage } from "../lib/navigation";
import Icon, { type IconName } from "./Icon";

/** Product modules the phone dock shows; more are reached from the Workspace. */
export const DOCK_MODULE_LIMIT = 3;

export type DockItem = {
  id: string;
  href: string;
  labelKey: MessageKey;
  icon: IconName;
};

/**
 * The phone dock: the Workspace, then the enabled product modules in catalog
 * order (at most three), then Me. The organization area is reached from the
 * Workspace, so it never takes a dock slot.
 */
export function dockItemsFor(
  permissions: ReadonlySet<string>,
  modules?: ReadonlySet<string>,
): DockItem[] {
  const moduleItems = navigationFor(permissions, modules).modules.flatMap(
    ({ manifest, sections }) => {
      const first = sections[0];
      return first
        ? [
            {
              id: manifest.key,
              href: first.path,
              labelKey: manifest.labelKey,
              icon: manifest.icon,
            },
          ]
        : [];
    },
  );
  return [
    { id: "workspace", href: "/", labelKey: "workspace", icon: "home" },
    ...moduleItems.slice(0, DOCK_MODULE_LIMIT),
    { id: "me", href: "/me", labelKey: "me", icon: "user" },
  ];
}

/** The dock item the pathname belongs to; pages without one count as the Workspace. */
export function activeDockId(pathname: string, items: readonly DockItem[]) {
  const path = normalizePath(pathname);
  if (path === "/me") return "me";
  const { module } = locatePage(path);
  const moduleItem = module
    ? items.find((item) => item.id === module.key)
    : undefined;
  return moduleItem?.id ?? "workspace";
}

function DockLink({
  href,
  className,
  children,
  "aria-current": ariaCurrent,
}: MobileBottomTabLinkProps) {
  return (
    <Link
      href={href}
      className={cn(className, ariaCurrent ? "text-primary" : undefined)}
      aria-current={ariaCurrent}
    >
      {children}
    </Link>
  );
}

export default function MainNav({
  permissions,
  modules,
}: {
  permissions: ReadonlySet<string>;
  /** Enabled product modules; omitted means every module. */
  modules?: ReadonlySet<string>;
}) {
  const pathname = usePathname();
  const { t } = useI18n();
  const items = dockItemsFor(permissions, modules);
  const tabs: MobileBottomTabItem[] = items.map((item) => ({
    id: item.id,
    href: item.href,
    label: t(item.labelKey),
    icon: <Icon name={item.icon} className="size-5" />,
  }));

  return (
    <MobileBottomTabBar
      aria-label={t("mainNavigation")}
      items={tabs}
      activeId={activeDockId(pathname, items)}
      linkComponent={DockLink}
      className="inset-x-4 bottom-4 min-h-16 rounded-2xl border border-border bg-card shadow-md lg:hidden [&_[data-slot=mobile-tab-indicator]]:bg-primary"
    />
  );
}
