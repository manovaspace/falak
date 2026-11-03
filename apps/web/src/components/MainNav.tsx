"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  NAV_ITEMS,
  type NavItem,
  type NavItemKey,
  navItemsFor,
} from "../lib/access";
import { useI18n } from "../lib/i18n";
import Icon, { type IconName } from "./Icon";

export type { NavItemKey };
export { NAV_ITEMS };

export type MainTab = "home" | "inventory" | "activity" | "receipts";

export type MainNavProps = {
  activeTab?: MainTab | null;
  operationsOpen: boolean;
  permissions: ReadonlySet<string>;
  /** Enabled product modules; omitted means every module. */
  modules?: ReadonlySet<string>;
  /** False when the role and modules leave no operation to run. */
  operationsAvailable?: boolean;
  onNavigate?: (tab: MainTab) => void;
  onOpenOperations: () => void;
};

function tabFor(item: NavItem): MainTab | null {
  switch (item.key) {
    case "home":
      return "home";
    case "balance":
      return "inventory";
    case "receipts":
      return "receipts";
    case "history":
      return "activity";
    default:
      return null;
  }
}

function isActive(
  item: NavItem,
  activeTab: MainTab | null | undefined,
  pathname: string,
): boolean {
  const tab = tabFor(item);
  if (activeTab !== undefined) return activeTab !== null && activeTab === tab;
  if (!item.path) return false;
  if (item.path === "/") return pathname === "/";
  return pathname === item.path || pathname.startsWith(`${item.path}/`);
}

export default function MainNav({
  activeTab,
  operationsOpen,
  permissions,
  modules,
  operationsAvailable = true,
  onNavigate,
  onOpenOperations,
}: MainNavProps) {
  const { t } = useI18n();
  const pathname = usePathname();
  // Management destinations live in the menu sheet; the mobile bar keeps the
  // primary destinations and the operations action.
  const items = navItemsFor(permissions, modules).filter(
    (item) =>
      item.section !== "management" &&
      (item.key !== "operations" || operationsAvailable),
  );

  return (
    <nav className="main-nav" aria-label={t("mainNavigation")}>
      {items.map((item) => {
        const active = isActive(item, activeTab, pathname);
        const tab = tabFor(item);

        if (item.section === "operations") {
          return (
            <button
              key={item.key}
              type="button"
              className={
                operationsOpen ? "main-nav__item is-active" : "main-nav__item"
              }
              aria-haspopup="dialog"
              aria-expanded={operationsOpen}
              onClick={onOpenOperations}
            >
              <Icon name={item.icon} />
              <span>{t(item.labelKey)}</span>
            </button>
          );
        }

        return (
          <NavTab
            key={item.key}
            href={item.path ?? "/"}
            icon={item.icon}
            label={t(item.labelKey)}
            active={active}
            onClick={(e) => {
              if (onNavigate && tab) {
                e?.preventDefault();
                onNavigate(tab);
              }
            }}
          />
        );
      })}
    </nav>
  );
}

function NavTab({
  href,
  icon,
  label,
  active,
  onClick,
}: {
  href: string;
  icon: IconName;
  label: string;
  active: boolean;
  onClick?: (e?: React.MouseEvent) => void;
}) {
  const className = active ? "main-nav__item is-active" : "main-nav__item";

  return (
    <Link
      href={href}
      className={className}
      aria-current={active ? "page" : undefined}
      onClick={onClick}
    >
      <Icon name={icon} />
      <span>{label}</span>
    </Link>
  );
}
