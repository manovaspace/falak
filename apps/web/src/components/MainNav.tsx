"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useI18n } from "../lib/i18n";
import type { Role, User } from "../lib/store";
import Icon, { type IconName } from "./Icon";

export type MainTab = "home" | "inventory" | "activity" | "receipts";

export type NavItemKey =
  | "home"
  | "balance"
  | "operations"
  | "receipts"
  | "history";

export type NavItemConfig = {
  key: NavItemKey;
  icon: IconName;
  labelKey: "home" | "balance" | "operations" | "receipts" | "history";
};

// NAV_ITEMS defines the testable schema for navigation order and icon pairings.
// Inline JSX in MainNav preserves explicit, type-safe bindings for distinct handlers and ARIA attributes.
export const NAV_ITEMS: readonly NavItemConfig[] = [
  { key: "home", icon: "home", labelKey: "home" },
  { key: "balance", icon: "box", labelKey: "balance" },
  { key: "operations", icon: "plus", labelKey: "operations" },
  { key: "receipts", icon: "receipt", labelKey: "receipts" },
  { key: "history", icon: "history", labelKey: "history" },
] as const;

export function getNavItemsForRole(role?: Role): readonly NavItemConfig[] {
  if (role === "staff") {
    return NAV_ITEMS.filter(
      (item) => item.key !== "balance" && item.key !== "receipts",
    );
  }
  return NAV_ITEMS;
}

export type MainNavProps = {
  activeTab?: MainTab | null;
  operationsOpen: boolean;
  onNavigate?: (tab: MainTab) => void;
  onOpenOperations: () => void;
  onOpenAdjust?: () => void;
  user?: Pick<User, "role">;
  userRole?: Role;
};

export default function MainNav({
  activeTab,
  operationsOpen,
  onNavigate,
  onOpenOperations,
  user,
  userRole,
}: MainNavProps) {
  const { t } = useI18n();
  const pathname = usePathname();
  const effectiveRole = user?.role ?? userRole;
  const isStaff = effectiveRole === "staff";

  const resolvedActiveTab: MainTab | null =
    activeTab !== undefined
      ? activeTab
      : pathname === "/"
        ? "home"
        : pathname?.startsWith("/inventory")
          ? "inventory"
          : pathname?.startsWith("/activity")
            ? "activity"
            : pathname?.startsWith("/receipts")
              ? "receipts"
              : null;

  return (
    <nav className="main-nav" aria-label={t("mainNavigation")}>
      <NavTab
        href="/"
        icon="home"
        label={t("home")}
        active={resolvedActiveTab === "home"}
        onClick={(e) => {
          if (onNavigate) {
            e?.preventDefault();
            onNavigate("home");
          }
        }}
      />
      {!isStaff && (
        <NavTab
          href="/inventory"
          icon="box"
          label={t("balance")}
          active={resolvedActiveTab === "inventory"}
          onClick={(e) => {
            if (onNavigate) {
              e?.preventDefault();
              onNavigate("inventory");
            }
          }}
        />
      )}
      <button
        type="button"
        className={
          operationsOpen ? "main-nav__item is-active" : "main-nav__item"
        }
        aria-haspopup="dialog"
        aria-expanded={operationsOpen}
        onClick={onOpenOperations}
      >
        <Icon name="plus" />
        <span>{t("operations")}</span>
      </button>
      {!isStaff && (
        <NavTab
          href="/receipts"
          icon="receipt"
          label={t("receipts")}
          active={resolvedActiveTab === "receipts"}
          onClick={(e) => {
            if (onNavigate) {
              e?.preventDefault();
              onNavigate("receipts");
            }
          }}
        />
      )}
      <NavTab
        href="/activity"
        icon="history"
        label={t("history")}
        active={resolvedActiveTab === "activity"}
        onClick={(e) => {
          if (onNavigate) {
            e?.preventDefault();
            onNavigate("activity");
          }
        }}
      />
    </nav>
  );
}

function NavTab({
  href,
  icon,
  label,
  active,
  ariaHasPopup,
  onClick,
}: {
  href?: string;
  icon: IconName;
  label: string;
  active: boolean;
  ariaHasPopup?: "dialog";
  onClick?: (e?: React.MouseEvent) => void;
}) {
  const className = active ? "main-nav__item is-active" : "main-nav__item";

  if (href) {
    return (
      <Link
        href={href}
        className={className}
        aria-current={active ? "page" : undefined}
        aria-haspopup={ariaHasPopup}
        onClick={onClick}
      >
        <Icon name={icon} />
        <span>{label}</span>
      </Link>
    );
  }

  return (
    <button
      type="button"
      className={className}
      aria-current={active ? "page" : undefined}
      aria-haspopup={ariaHasPopup}
      onClick={onClick}
    >
      <Icon name={icon} />
      <span>{label}</span>
    </button>
  );
}
