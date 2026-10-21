"use client";

import { useI18n } from "../lib/i18n";
import Icon, { type IconName } from "./Icon";

export type MainTab = "home" | "inventory" | "activity";

type MainNavProps = {
  activeTab: MainTab | null;
  operationsOpen: boolean;
  onNavigate: (tab: MainTab) => void;
  onOpenOperations: () => void;
};

export default function MainNav({
  activeTab,
  operationsOpen,
  onNavigate,
  onOpenOperations,
}: MainNavProps) {
  const { t } = useI18n();

  return (
    <nav className="main-nav" aria-label={t("mainNavigation")}>
      <NavTab
        icon="history"
        label={t("activity")}
        active={activeTab === "activity"}
        onClick={() => onNavigate("activity")}
      />
      <NavTab
        icon="box"
        label={t("inventory")}
        active={activeTab === "inventory"}
        onClick={() => onNavigate("inventory")}
      />
      <button
        type="button"
        className="main-nav__item main-nav__item--primary"
        aria-haspopup="dialog"
        aria-expanded={operationsOpen}
        onClick={onOpenOperations}
      >
        <span className="main-nav__fab">
          <Icon name="plus" />
        </span>
        <span>{t("operations")}</span>
      </button>
      <NavTab
        icon="home"
        label={t("home")}
        active={activeTab === "home"}
        onClick={() => onNavigate("home")}
      />
    </nav>
  );
}

function NavTab({
  icon,
  label,
  active,
  onClick,
}: {
  icon: IconName;
  label: string;
  active: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      className={active ? "main-nav__item is-active" : "main-nav__item"}
      aria-current={active ? "page" : undefined}
      onClick={onClick}
    >
      <Icon name={icon} />
      <span>{label}</span>
    </button>
  );
}
