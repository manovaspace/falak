"use client";

import { NavRail, ShellHeader } from "@manovaspace/ui";
import { SystemVersion } from "@orbit/versioning";
import type { ReactNode } from "react";
import { useCallback, useState } from "react";
import { useI18n } from "../lib/i18n";
import { operationsForRole } from "../lib/operations";
import {
  type InventoryFilter,
  type OperationAction,
  type Store,
  stockAlerts,
  type User,
} from "../lib/store";
import AlertsSheet from "./AlertsSheet";
import Icon from "./Icon";
import MainNav, { type MainTab } from "./MainNav";
import MenuSheet from "./MenuSheet";
import OperationsSheet from "./OperationsSheet";

export type Page =
  | "home"
  | "inventory"
  | "activity"
  | "receipts"
  | "settings"
  | "profile"
  | "catalog"
  | "team"
  | "reports";

export type AppShellProps = {
  page: Page;
  setPage: (page: Page) => void;
  user: User;
  store: Store;
  onOpenInventory: (filter: InventoryFilter) => void;
  onAction: (action: OperationAction) => void;
  onLogout?: () => void;
  children: ReactNode;
};

function formatNumber(value: number, locale: string) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

export default function AppShell({
  page,
  setPage,
  user,
  store,
  onOpenInventory,
  onAction,
  onLogout,
  children,
}: AppShellProps) {
  const { locale, setLocale, t } = useI18n();
  const [operationsOpen, setOperationsOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [alertsOpen, setAlertsOpen] = useState(false);

  const closeOperations = useCallback(() => setOperationsOpen(false), []);
  const closeAlerts = useCallback(() => setAlertsOpen(false), []);

  const alerts = stockAlerts(store);
  const alertCount = alerts.out.length + alerts.low.length;

  const mainTab: MainTab | null =
    page === "home" ||
    page === "inventory" ||
    page === "activity" ||
    page === "receipts"
      ? page
      : null;

  const pageTitle =
    page === "home"
      ? t("home")
      : page === "inventory"
        ? t("balance")
        : page === "activity"
          ? t("history")
          : page === "receipts"
            ? t("receipts")
            : page === "reports"
              ? t("reports")
              : page === "catalog"
                ? t("catalog")
                : page === "team"
                  ? t("team")
                  : page === "settings"
                    ? t("settings")
                    : page === "profile"
                      ? t("profile")
                      : t("appName");

  const navButtonClass = (active: boolean) =>
    [
      "flex items-center gap-3 w-full px-3 py-2 rounded-lg text-sm font-medium transition-colors text-start",
      active
        ? "bg-primary text-primary-foreground font-semibold shadow-xs"
        : "text-sidebar-foreground hover:bg-muted text-muted-foreground hover:text-foreground",
    ].join(" ");

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col md:flex-row">
      {/* Desktop NavRail (hidden on mobile, visible on md:flex) */}
      <NavRail
        brand={
          <div className="flex items-center gap-3 px-1 py-1">
            <span className="flex size-9 items-center justify-center rounded-xl bg-primary text-primary-foreground font-bold shadow-xs">
              <Icon name="box" />
            </span>
            <div className="min-w-0">
              <span className="font-bold text-base tracking-tight text-sidebar-foreground block truncate">
                {t("appName")}
              </span>
              <span className="text-[11px] text-muted-foreground block truncate">
                {t("appTagline")}
              </span>
            </div>
          </div>
        }
        footer={
          <div className="space-y-1.5 pt-2 border-t border-sidebar-border">
            <button
              type="button"
              onClick={() => setPage("profile")}
              className={[
                "flex items-center gap-2.5 w-full p-2 rounded-lg text-start transition-colors",
                page === "profile"
                  ? "bg-primary text-primary-foreground font-medium"
                  : "hover:bg-muted text-sidebar-foreground",
              ].join(" ")}
            >
              <span className="flex size-7 items-center justify-center rounded-full bg-primary/10 text-primary font-semibold text-xs shrink-0">
                <Icon name="user" />
              </span>
              <div className="min-w-0 flex-1">
                <div className="text-xs font-semibold truncate">
                  {user.name[locale]}
                </div>
                <div className="text-[10px] text-muted-foreground truncate capitalize">
                  {t(user.role)}
                </div>
              </div>
            </button>
            <button
              type="button"
              onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
              className="flex items-center gap-2 w-full px-2.5 py-1.5 text-xs text-muted-foreground hover:text-foreground hover:bg-muted rounded-md transition-colors"
            >
              <Icon name="language" />
              <span>{locale === "fa" ? "English" : "فارسی"}</span>
            </button>
            {onLogout && (
              <button
                type="button"
                onClick={onLogout}
                className="flex items-center gap-2 w-full px-2.5 py-1.5 text-xs text-destructive hover:bg-destructive/10 rounded-md transition-colors text-start"
              >
                <Icon name="logout" />
                <span>{t("logout")}</span>
              </button>
            )}
            <SystemVersion
              placement="rail"
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              packageVersion="0.1.0"
            />
          </div>
        }
      >
        {/* Navigation Section */}
        <div className="space-y-1">
          <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {locale === "fa" ? "ناوبری اصلی" : "Navigation"}
          </div>
          <button
            type="button"
            onClick={() => setPage("home")}
            className={navButtonClass(page === "home")}
          >
            <Icon name="home" />
            <span>{t("home")}</span>
          </button>
          {user.role !== "staff" && (
            <button
              type="button"
              onClick={() => setPage("inventory")}
              className={navButtonClass(page === "inventory")}
            >
              <Icon name="box" />
              <span>{t("balance")}</span>
            </button>
          )}
          {user.role !== "staff" && (
            <button
              type="button"
              onClick={() => setPage("receipts")}
              className={navButtonClass(page === "receipts")}
            >
              <Icon name="receipt" />
              <span>{t("receipts")}</span>
            </button>
          )}
          <button
            type="button"
            onClick={() => setPage("activity")}
            className={navButtonClass(page === "activity")}
          >
            <Icon name="history" />
            <span>{t("history")}</span>
          </button>
        </div>

        {/* Quick Actions Section */}
        <div className="mt-4 space-y-1">
          <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {locale === "fa" ? "عملیات سریع" : "Quick Actions"}
          </div>
          <button
            type="button"
            onClick={() => setOperationsOpen(true)}
            className={navButtonClass(operationsOpen)}
          >
            <Icon name="plus" />
            <span>{t("operations")}</span>
          </button>
          {user.role !== "staff" && (
            <button
              type="button"
              onClick={() => onAction("adjust")}
              className={navButtonClass(false)}
            >
              <Icon name="adjust" />
              <span>{t("adjustNav")}</span>
            </button>
          )}
        </div>

        {/* Management Section */}
        <div className="mt-4 space-y-1">
          <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {locale === "fa" ? "مدیریت" : "Management"}
          </div>
          {(user.role === "admin" || user.role === "developer") && (
            <button
              type="button"
              onClick={() => setPage("reports")}
              className={navButtonClass(page === "reports")}
            >
              <Icon name="chart" />
              <span>{t("reports")}</span>
            </button>
          )}
          {(user.role === "admin" || user.role === "developer") && (
            <>
              <button
                type="button"
                onClick={() => setPage("catalog")}
                className={navButtonClass(page === "catalog")}
              >
                <Icon name="list" />
                <span>{t("catalog")}</span>
              </button>
              <button
                type="button"
                onClick={() => setPage("team")}
                className={navButtonClass(page === "team")}
              >
                <Icon name="users" />
                <span>{t("team")}</span>
              </button>
            </>
          )}
          <button
            type="button"
            onClick={() => setPage("settings")}
            className={navButtonClass(page === "settings")}
          >
            <Icon name="settings" />
            <span>{t("settings")}</span>
          </button>
        </div>
      </NavRail>

      {/* Main Content Area + ShellHeader */}
      <div className="flex-1 flex flex-col min-w-0">
        <ShellHeader
          variant="default"
          title={pageTitle}
          label={page === "home" ? t("appTagline") : t("appName")}
          brandMark={
            <span className="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground font-bold md:hidden">
              <Icon name="box" />
            </span>
          }
          headerActions={
            <div className="flex items-center gap-1.5 sm:gap-2">
              <button
                type="button"
                className="relative p-2 rounded-lg text-foreground hover:bg-muted transition-colors"
                aria-label={t("alerts")}
                title={t("alerts")}
                aria-haspopup="dialog"
                aria-expanded={alertsOpen}
                onClick={() => setAlertsOpen(true)}
              >
                <Icon name="bell" />
                {alertCount > 0 && (
                  <span className="absolute -top-1 -right-1 min-w-5 h-5 px-1 rounded-full bg-destructive text-destructive-foreground text-[10px] font-bold flex items-center justify-center shadow-xs">
                    {formatNumber(alertCount, locale)}
                  </span>
                )}
              </button>
              <button
                type="button"
                className="p-1.5 px-2.5 rounded-lg text-xs font-semibold text-foreground hover:bg-muted transition-colors md:hidden"
                onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
              >
                {locale === "fa" ? "EN" : "فا"}
              </button>
            </div>
          }
          openMenuLabel={t("menu")}
          menuOpen={menuOpen}
          onMenuOpenChange={setMenuOpen}
          className="sticky top-0 z-20 backdrop-blur-md"
        />

        <main className="app-content flex-1 max-w-7xl w-full mx-auto p-4 sm:p-6 pb-24 md:pb-8">
          {children}
        </main>

        {/* Mobile Bottom Navigation (only on < md screens) */}
        <div className="md:hidden">
          <MainNav
            activeTab={mainTab}
            operationsOpen={operationsOpen}
            onNavigate={setPage}
            onOpenOperations={() => setOperationsOpen(true)}
            user={user}
          />
        </div>
      </div>

      {/* Modal Sheets */}
      {operationsOpen && (
        <OperationsSheet
          actions={operationsForRole(user.role)}
          onSelect={(action) => {
            setOperationsOpen(false);
            onAction(action);
          }}
          onClose={closeOperations}
        />
      )}
      <MenuSheet
        open={menuOpen}
        onOpenChange={setMenuOpen}
        user={user}
        onSelect={setPage}
        onLogout={onLogout}
      />
      {alertsOpen && (
        <AlertsSheet
          store={store}
          onOpenInventory={(filter) => {
            setAlertsOpen(false);
            onOpenInventory(filter);
          }}
          onClose={closeAlerts}
        />
      )}
    </div>
  );
}
