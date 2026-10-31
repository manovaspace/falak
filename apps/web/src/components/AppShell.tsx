"use client";

import { NavRail, ShellHeader } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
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
import { useOnline } from "../lib/use-online";
import AlertsSheet from "./AlertsSheet";
import BrandMark from "./BrandMark";
import Icon from "./Icon";
import MainNav, { type MainTab } from "./MainNav";
import MenuSheet, {
  CATALOG_SECTIONS,
  type CatalogSection,
  type MenuTarget,
} from "./MenuSheet";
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
  | "reports"
  | "people";

export type AppShellProps = {
  page?: Page;
  setPage?: (page: Page) => void;
  user: User;
  store: Store;
  onOpenInventory?: (filter: InventoryFilter) => void;
  onAction?: (action: OperationAction) => void;
  onLogout?: () => void;
  children: ReactNode;
};

function formatNumber(value: number, locale: string) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

function getPageFromPath(pathname: string | null): Page | null {
  if (!pathname) return null;
  if (pathname === "/") return "home";
  if (pathname.startsWith("/inventory")) return "inventory";
  if (pathname.startsWith("/activity")) return "activity";
  if (pathname.startsWith("/receipts")) return "receipts";
  if (pathname.startsWith("/catalog")) return "catalog";
  if (pathname.startsWith("/reports")) return "reports";
  if (pathname.startsWith("/team")) return "team";
  if (pathname.startsWith("/people")) return "people";
  if (pathname.startsWith("/settings")) return "settings";
  if (pathname.startsWith("/profile")) return "profile";
  return null;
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
  const router = useRouter();
  const pathname = usePathname();
  const { locale, setLocale, t } = useI18n();
  const online = useOnline();
  const [operationsOpen, setOperationsOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [alertsOpen, setAlertsOpen] = useState(false);

  const closeOperations = useCallback(() => setOperationsOpen(false), []);
  const closeAlerts = useCallback(() => setAlertsOpen(false), []);

  const alerts = stockAlerts(store);
  const alertCount = alerts.out.length + alerts.low.length;

  const activePage: Page = page ?? getPageFromPath(pathname) ?? "home";

  const mainTab: MainTab | null =
    activePage === "home" ||
    activePage === "inventory" ||
    activePage === "activity" ||
    activePage === "receipts"
      ? activePage
      : null;

  const catalogSection =
    CATALOG_SECTIONS.find((section) =>
      pathname?.startsWith(`/catalog/${section}`),
    ) ?? null;

  const pageTitle =
    activePage === "catalog" && catalogSection
      ? t(catalogSection)
      : activePage === "home"
        ? t("home")
        : activePage === "inventory"
          ? t("balance")
          : activePage === "activity"
            ? t("history")
            : activePage === "receipts"
              ? t("receipts")
              : activePage === "reports"
                ? t("reports")
                : activePage === "catalog"
                  ? t("catalog")
                  : activePage === "team"
                    ? t("team")
                    : activePage === "settings"
                      ? t("settings")
                      : activePage === "profile"
                        ? t("profile")
                        : activePage === "people"
                          ? t("peopleTitle")
                          : t("appName");

  const navButtonClass = (active: boolean) =>
    [
      "flex items-center gap-3 w-full px-3 py-2 rounded-lg text-sm font-medium transition-colors text-start",
      active
        ? "bg-primary text-primary-foreground font-semibold shadow-xs"
        : "text-sidebar-foreground hover:bg-muted text-muted-foreground hover:text-foreground",
    ].join(" ");

  const handleNavClick = (targetPage: Page) => (e: React.MouseEvent) => {
    if (setPage) {
      e.preventDefault();
      setPage(targetPage);
    }
  };

  const handleMenuSelect = (target: MenuTarget) => {
    if (setPage) {
      setPage(target);
    } else {
      router.push(`/${target}`);
    }
  };

  const handleCatalogSelect = (section: CatalogSection) => {
    router.push(`/catalog/${section}`);
  };

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col md:flex-row">
      {/* Desktop NavRail (hidden on mobile, visible on md:flex) */}
      <NavRail
        brand={
          <div className="flex items-center gap-3 px-1 py-1">
            <BrandMark className="size-9" />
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
            <Link
              href="/profile"
              onClick={handleNavClick("profile")}
              className={[
                "flex items-center gap-2.5 w-full p-2 rounded-lg text-start transition-colors",
                activePage === "profile"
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
            </Link>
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
              fetchOnOpen
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              persianDigits={locale === "fa"}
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
          <Link
            href="/"
            onClick={handleNavClick("home")}
            className={navButtonClass(activePage === "home")}
          >
            <Icon name="home" />
            <span>{t("home")}</span>
          </Link>
          {user.role !== "staff" && (
            <Link
              href="/inventory"
              onClick={handleNavClick("inventory")}
              className={navButtonClass(activePage === "inventory")}
            >
              <Icon name="box" />
              <span>{t("balance")}</span>
            </Link>
          )}
          {user.role !== "staff" && (
            <Link
              href="/receipts"
              onClick={handleNavClick("receipts")}
              className={navButtonClass(activePage === "receipts")}
            >
              <Icon name="receipt" />
              <span>{t("receipts")}</span>
            </Link>
          )}
          <Link
            href="/activity"
            onClick={handleNavClick("activity")}
            className={navButtonClass(activePage === "activity")}
          >
            <Icon name="history" />
            <span>{t("history")}</span>
          </Link>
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
        </div>

        {/* Management Section */}
        <div className="mt-4 space-y-1">
          <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {locale === "fa" ? "مدیریت" : "Management"}
          </div>
          {(user.role === "admin" || user.role === "developer") && (
            <Link
              href="/reports"
              onClick={handleNavClick("reports")}
              className={navButtonClass(activePage === "reports")}
            >
              <Icon name="chart" />
              <span>{t("reports")}</span>
            </Link>
          )}
          {(user.role === "admin" || user.role === "developer") && (
            <>
              <div>
                <div className="flex items-center gap-3 w-full px-3 py-2 text-sm font-medium text-muted-foreground">
                  <Icon name="list" />
                  <span>{t("catalog")}</span>
                </div>
                <div className="ms-6 space-y-0.5 border-s border-sidebar-border ps-2">
                  {CATALOG_SECTIONS.map((section) => (
                    <Link
                      key={section}
                      href={`/catalog/${section}`}
                      className={navButtonClass(catalogSection === section)}
                    >
                      <span>{t(section)}</span>
                    </Link>
                  ))}
                </div>
              </div>
              <Link
                href="/team"
                onClick={handleNavClick("team")}
                className={navButtonClass(activePage === "team")}
              >
                <Icon name="users" />
                <span>{t("team")}</span>
              </Link>
              <Link
                href="/people"
                onClick={handleNavClick("people")}
                className={navButtonClass(activePage === "people")}
              >
                <Icon name="users" />
                <span>{t("peopleTitle")}</span>
              </Link>
            </>
          )}
          <Link
            href="/settings"
            onClick={handleNavClick("settings")}
            className={navButtonClass(activePage === "settings")}
          >
            <Icon name="settings" />
            <span>{t("settings")}</span>
          </Link>
        </div>
      </NavRail>

      {/* Main Content Area + ShellHeader */}
      <div className="flex-1 flex flex-col min-w-0">
        <ShellHeader
          variant="default"
          title={pageTitle}
          label={t("appName")}
          brandMark={<BrandMark className="size-8 md:hidden" />}
          headerActions={
            <div className="flex items-center gap-1.5 sm:gap-2">
              {store.balancesVisible && (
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
              )}
            </div>
          }
          openMenuLabel={t("menu")}
          menuOpen={menuOpen}
          onMenuOpenChange={setMenuOpen}
          className="sticky top-0 z-20 backdrop-blur-md"
        />

        {/* Connectivity status. The row is always reserved so going offline
            never shifts the page; the region auto-clears on `online`. */}
        <div
          role="status"
          aria-live="polite"
          className="h-8 shrink-0 overflow-hidden"
        >
          {!online && (
            <div className="flex h-full items-center justify-center gap-2 border-b border-status-warning/30 bg-status-warning/10 px-4 text-xs font-medium text-status-warning">
              <Icon name="warning" />
              <span>{t("offlineBanner")}</span>
            </div>
          )}
        </div>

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
            onAction?.(action);
          }}
          onClose={closeOperations}
        />
      )}
      <MenuSheet
        open={menuOpen}
        onOpenChange={setMenuOpen}
        user={user}
        onSelect={handleMenuSelect}
        onSelectCatalog={handleCatalogSelect}
        activeCatalogSection={catalogSection}
        onLogout={onLogout}
      />
      {alertsOpen && (
        <AlertsSheet
          store={store}
          onOpenInventory={(filter) => {
            setAlertsOpen(false);
            if (onOpenInventory) {
              onOpenInventory(filter);
            } else {
              router.push(`/inventory?filter=${filter}`);
            }
          }}
          onClose={closeAlerts}
        />
      )}
    </div>
  );
}
