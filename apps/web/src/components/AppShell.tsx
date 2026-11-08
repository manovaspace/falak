"use client";

import { NavRail, ShellHeader } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import type { ReactNode } from "react";
import { useCallback, useState } from "react";
import webPackage from "../../package.json";
import { type NavItem, type NavItemKey, navItemsFor } from "../lib/access";
import { usePermissions, useSessionBranding } from "../lib/auth";
import { tenantDisplayName } from "../lib/branding/document";
import { useTenantDocumentIdentity } from "../lib/branding/use-tenant-document";
import { useBrandingImages } from "../lib/data/branding";
import { formatNumber } from "../lib/format";
import { useI18n } from "../lib/i18n";
import { allModulesSet } from "../lib/modules";
import { operationsForRole } from "../lib/operations";
import type { Org } from "../lib/orgs";
import {
  type InventoryFilter,
  type OperationAction,
  type Store,
  stockAlerts,
  type User,
} from "../lib/store";
import { useOnline } from "../lib/use-online";
import AlertsSheet from "./AlertsSheet";
import Icon from "./Icon";
import MainNav, { type MainTab } from "./MainNav";
import MenuSheet, {
  CATALOG_SECTIONS,
  type CatalogSection,
  type MenuTarget,
} from "./MenuSheet";
import OperationsSheet from "./OperationsSheet";
import TenantLogo from "./TenantLogo";
import WorkspaceSwitcher from "./workspace-switcher";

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
  | "people"
  | "brand";

export type AppShellProps = {
  page?: Page;
  setPage?: (page: Page) => void;
  /** Overrides the route-derived page title, e.g. when access is denied. */
  title?: string;
  user: User;
  store: Store;
  /** Enabled product modules; omitted means every module. */
  modules?: ReadonlySet<string>;
  /** Active organization and the list the header may switch between. */
  org?: Org | null;
  orgs?: readonly Org[];
  onSwitchOrg?: (
    orgId: string,
  ) => boolean | undefined | Promise<boolean | undefined>;
  onOpenInventory?: (filter: InventoryFilter) => void;
  onAction?: (action: OperationAction) => void;
  onLogout?: () => void;
  children: ReactNode;
};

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
  if (pathname.startsWith("/settings/brand")) return "brand";
  if (pathname.startsWith("/settings")) return "settings";
  if (pathname.startsWith("/profile")) return "profile";
  return null;
}

const pageForNav: Partial<Record<NavItemKey, Page>> = {
  home: "home",
  balance: "inventory",
  receipts: "receipts",
  history: "activity",
  reports: "reports",
  catalog: "catalog",
  team: "team",
  people: "people",
  settings: "settings",
  brand: "brand",
};

function navPage(item: NavItem): Page | null {
  return pageForNav[item.key] ?? null;
}

export default function AppShell({
  page,
  setPage,
  title,
  user,
  store,
  modules = allModulesSet(),
  org = null,
  orgs = [],
  onSwitchOrg,
  onOpenInventory,
  onAction,
  onLogout,
  children,
}: AppShellProps) {
  const router = useRouter();
  const pathname = usePathname();
  const { locale, setLocale, t } = useI18n();
  const permissions = usePermissions();
  const branding = useSessionBranding();
  const brandingImages = useBrandingImages(branding, org?.id ?? null);
  const tenantName = tenantDisplayName(branding, t("appName"));
  useTenantDocumentIdentity(tenantName, t("appTagline"), brandingImages.icon);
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

  const navItems = navItemsFor(permissions, modules);
  const primaryNav = navItems.filter((item) => item.section === "primary");
  const managementNav = navItems.filter(
    (item) => item.section === "management",
  );
  const operations = operationsForRole(user.role, modules);
  const operationsItem =
    operations.length > 0
      ? navItems.find((item) => item.section === "operations")
      : undefined;

  const pageTitle =
    title ??
    (activePage === "catalog" && catalogSection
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
                      : activePage === "brand"
                        ? t("brand")
                        : activePage === "profile"
                          ? t("profile")
                          : activePage === "people"
                            ? t("peopleTitle")
                            : t("appName"));

  const navButtonClass = (active: boolean) =>
    [
      "flex min-h-11 w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors text-start",
      "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-sidebar",
      active
        ? "bg-primary/10 text-primary font-semibold"
        : "text-sidebar-foreground hover:bg-muted hover:text-foreground",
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
      router.push(target === "brand" ? "/settings/brand" : `/${target}`);
    }
  };

  const handleCatalogSelect = (section: CatalogSection) => {
    router.push(`/catalog/${section}`);
  };

  return (
    <div className="min-h-screen bg-background text-foreground flex flex-col lg:flex-row">
      {/* Desktop NavRail (hidden through tablet, visible from lg:flex) */}
      <NavRail
        className="md:hidden lg:flex"
        brand={
          <div className="flex items-center gap-3 px-1 py-1">
            <TenantLogo
              logoUrl={brandingImages.logo}
              displayName={branding?.display_name}
              className="size-9 shrink-0"
            />
            <div className="min-w-0">
              <span className="font-bold text-base tracking-tight text-sidebar-foreground block truncate">
                {tenantName}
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
                "flex min-h-11 items-center gap-2.5 w-full p-2 rounded-lg text-start transition-colors",
                "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-sidebar",
                activePage === "profile"
                  ? "bg-primary/10 text-primary font-medium"
                  : "hover:bg-muted text-sidebar-foreground",
              ].join(" ")}
              aria-current={activePage === "profile" ? "page" : undefined}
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
              className="flex min-h-11 items-center gap-2 w-full px-2.5 py-1.5 text-xs text-muted-foreground hover:text-foreground hover:bg-muted rounded-md transition-colors"
            >
              <Icon name="language" />
              <span>
                {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
              </span>
            </button>
            {onLogout && (
              <button
                type="button"
                onClick={onLogout}
                className="flex min-h-11 items-center gap-2 w-full px-2.5 py-1.5 text-xs text-destructive hover:bg-destructive/10 rounded-md transition-colors text-start"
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
              packageVersion={webPackage.version}
              className="[&_button]:min-h-11"
            />
          </div>
        }
      >
        {/* Primary destinations */}
        <div className="space-y-1">
          <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {t("navPrimary")}
          </div>
          {primaryNav.map((item) => {
            const page = navPage(item);
            const active = page !== null && activePage === page;
            return (
              <Link
                key={item.key}
                href={item.path ?? "/"}
                onClick={page ? handleNavClick(page) : undefined}
                className={navButtonClass(active)}
                aria-current={active ? "page" : undefined}
              >
                <Icon name={item.icon} className="size-5 shrink-0" />
                <span>{t(item.labelKey)}</span>
              </Link>
            );
          })}
        </div>

        {/* Operations */}
        {operationsItem && (
          <div className="mt-4 space-y-1">
            <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
              {t("operations")}
            </div>
            <button
              type="button"
              onClick={() => setOperationsOpen(true)}
              className={navButtonClass(operationsOpen)}
              aria-haspopup="dialog"
              aria-expanded={operationsOpen}
            >
              <Icon name={operationsItem.icon} className="size-5 shrink-0" />
              <span>{t(operationsItem.labelKey)}</span>
            </button>
          </div>
        )}

        {/* Management */}
        <div className="mt-4 space-y-1">
          <div className="px-2 py-1 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            {t("navManagement")}
          </div>
          {managementNav.map((item) => {
            if (item.key === "catalog") {
              return (
                <div key={item.key}>
                  <div className="flex min-h-11 items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-muted-foreground">
                    <Icon name={item.icon} className="size-5 shrink-0" />
                    <span>{t(item.labelKey)}</span>
                  </div>
                  <div className="ms-6 space-y-0.5 border-s border-sidebar-border ps-2">
                    {CATALOG_SECTIONS.map((section) => {
                      const active = catalogSection === section;
                      return (
                        <Link
                          key={section}
                          href={`/catalog/${section}`}
                          className={navButtonClass(active)}
                          aria-current={active ? "page" : undefined}
                        >
                          <span>{t(section)}</span>
                        </Link>
                      );
                    })}
                  </div>
                </div>
              );
            }

            const page = navPage(item);
            const active = page !== null && activePage === page;
            return (
              <Link
                key={item.key}
                href={item.path ?? "/"}
                onClick={page ? handleNavClick(page) : undefined}
                className={navButtonClass(active)}
                aria-current={active ? "page" : undefined}
              >
                <Icon name={item.icon} className="size-5 shrink-0" />
                <span>{t(item.labelKey)}</span>
              </Link>
            );
          })}
        </div>
      </NavRail>

      {/* Main Content Area + ShellHeader */}
      <div className="flex-1 flex flex-col min-w-0">
        <ShellHeader
          variant="default"
          title={pageTitle}
          label={tenantName}
          brandMark={
            <TenantLogo
              logoUrl={brandingImages.logo}
              displayName={branding?.display_name}
              className="size-8 lg:hidden"
            />
          }
          headerActions={
            <div className="flex items-center gap-1.5 sm:gap-2">
              <WorkspaceSwitcher
                org={org}
                orgs={orgs}
                activeOrgId={org?.id ?? null}
                onSwitch={onSwitchOrg}
              />
              {store.balancesVisible && (
                <button
                  type="button"
                  className="relative inline-flex size-11 items-center justify-center rounded-lg text-foreground hover:bg-muted transition-colors"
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
          className="app-shell-header sticky top-0 z-20 backdrop-blur-md"
          menuSheetId="app-menu"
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

        <main className="app-content flex-1 max-w-7xl w-full mx-auto p-4 sm:p-6 pb-24 lg:pb-8">
          {children}
        </main>

        {/* Mobile Bottom Navigation (only below the lg rail) */}
        <div className="lg:hidden">
          <MainNav
            activeTab={mainTab}
            operationsOpen={operationsOpen}
            permissions={permissions}
            modules={modules}
            operationsAvailable={operations.length > 0}
            onNavigate={setPage}
            onOpenOperations={() => setOperationsOpen(true)}
          />
        </div>
      </div>

      {/* Modal Sheets */}
      {operationsOpen && (
        <OperationsSheet
          actions={operations}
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
        permissions={permissions}
        modules={modules}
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
