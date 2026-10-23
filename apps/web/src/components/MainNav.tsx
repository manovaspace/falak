"use client";

import { useI18n } from "../lib/i18n";
import Icon, { type IconName } from "./Icon";

export type MainTab = "home" | "inventory" | "activity";

export type NavItemKey =
  | "home"
  | "balance"
  | "operations"
  | "adjust"
  | "history";

export type NavItemConfig = {
  key: NavItemKey;
  icon: IconName;
  labelKey: "home" | "balance" | "operations" | "adjustNav" | "history";
};

// NAV_ITEMS defines the testable schema for navigation order and icon pairings.
// Inline JSX in MainNav preserves explicit, type-safe bindings for distinct handlers and ARIA attributes.
export const NAV_ITEMS: readonly NavItemConfig[] = [
  { key: "home", icon: "home", labelKey: "home" },
  { key: "balance", icon: "box", labelKey: "balance" },
  { key: "operations", icon: "plus", labelKey: "operations" },
  { key: "adjust", icon: "adjust", labelKey: "adjustNav" },
  { key: "history", icon: "history", labelKey: "history" },
] as const;

export type MainNavProps = {
  activeTab: MainTab | null;
  operationsOpen: boolean;
  onNavigate: (tab: MainTab) => void;
  onOpenOperations: () => void;
  onOpenAdjust: () => void;
};

export default function MainNav({
  activeTab,
  operationsOpen,
  onNavigate,
  onOpenOperations,
  onOpenAdjust,
}: MainNavProps) {
  const { t } = useI18n();

  return (
    <nav className="main-nav" aria-label={t("mainNavigation")}>
      <NavTab
        icon="home"
        label={t("home")}
        active={activeTab === "home"}
        onClick={() => onNavigate("home")}
      />
      <NavTab
        icon="box"
        label={t("balance")}
        active={activeTab === "inventory"}
        onClick={() => onNavigate("inventory")}
      />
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
      <NavTab
        icon="adjust"
        label={t("adjustNav")}
        active={false}
        ariaHasPopup="dialog"
        onClick={onOpenAdjust}
      />
      <NavTab
        icon="history"
        label={t("history")}
        active={activeTab === "activity"}
        onClick={() => onNavigate("activity")}
      />
    </nav>
  );
}

function NavTab({
  icon,
  label,
  active,
  ariaHasPopup,
  onClick,
}: {
  icon: IconName;
  label: string;
  active: boolean;
  ariaHasPopup?: "dialog";
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      className={active ? "main-nav__item is-active" : "main-nav__item"}
      aria-current={active ? "page" : undefined}
      aria-haspopup={ariaHasPopup}
      onClick={onClick}
    >
      <Icon name={icon} />
      <span>{label}</span>
    </button>
  );
}
