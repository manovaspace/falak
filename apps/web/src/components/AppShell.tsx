"use client";

import {
  Avatar,
  AvatarFallback,
  Breadcrumb,
  buttonVariants,
  cn,
  Popover,
  PopoverContent,
  PopoverTrigger,
  ShellHeader,
} from "@manovaspace/ui";
import { MobileTopBar } from "@manovaspace/ui/experimental";
import { usePathname, useRouter } from "next/navigation";
import type { ReactNode } from "react";
import { useCallback, useState } from "react";
import {
  moduleEnabled,
  navigationFor,
  normalizePath,
  visibleSections,
} from "../lib/access";
import {
  usePermissions,
  useSessionBranding,
  useSessionPlan,
} from "../lib/auth";
import { tenantDisplayName } from "../lib/branding/document";
import { useTenantDocumentIdentity } from "../lib/branding/use-tenant-document";
import { useBrandingImages } from "../lib/data/branding";
import { useStockAlerts } from "../lib/data/inventory-lookups";
import { hasDisplayName } from "../lib/display-name";
import { formatNumber } from "../lib/format";
import { useI18n } from "../lib/i18n";
import { allModulesSet } from "../lib/modules";
import { breadcrumbsFor, locatePage, pageLabelKey } from "../lib/navigation";
import type { Org } from "../lib/orgs";
import { planName } from "../lib/plan";
import { resolveShellTitle, useShellTitleOverride } from "../lib/shell-title";
import {
  type InventoryFilter,
  ROLE_LABEL_KEYS,
  type Store,
  type User,
} from "../lib/store";
import { useOnline } from "../lib/use-online";
import AlertsSheet from "./AlertsSheet";
import AppDrawer from "./AppDrawer";
import Icon from "./Icon";
import ModuleLauncher from "./ModuleLauncher";
import ModuleNavbar from "./ModuleNavbar";
import { SubscriptionNotice } from "./SubscriptionNotice";
import TenantLogo from "./TenantLogo";
import WorkspaceSwitcher from "./workspace-switcher";

export type AppShellProps = {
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
  onLogout?: () => void;
  /** In-flow notice rendered at the top of the content, above the subscription notice. */
  notice?: ReactNode;
  children: ReactNode;
};

export default function AppShell({
  title,
  user,
  store,
  modules = allModulesSet(),
  org = null,
  orgs = [],
  onSwitchOrg,
  onOpenInventory,
  onLogout,
  notice,
  children,
}: AppShellProps) {
  const router = useRouter();
  const pathname = usePathname();
  const { locale, t } = useI18n();
  const pageOverride = useShellTitleOverride();
  const permissions = usePermissions();
  const branding = useSessionBranding();
  const plan = useSessionPlan();
  const brandingImages = useBrandingImages(branding, org?.id ?? null);
  const tenantName = tenantDisplayName(branding, t("appName"));
  const planLabel = planName(plan, locale);
  const online = useOnline();
  const [alertsOpen, setAlertsOpen] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [launcherOpen, setLauncherOpen] = useState(false);
  const closeAlerts = useCallback(() => setAlertsOpen(false), []);

  // Counts come from the server and only while balances are readable; no badge
  // while loading or after a failed read.
  const alerts = useStockAlerts(store.balancesVisible);
  const alertCount = alerts.status === "ready" ? alerts.total : 0;

  const path = normalizePath(pathname);
  const location = locatePage(path);
  const moduleOn =
    location.module === null || moduleEnabled(location.module, modules);
  const pageTitle = resolveShellTitle(
    title,
    pageOverride,
    t(pageLabelKey(path)),
  );
  // The Workspace root keeps the tenant block in the phone bar; every other page shows its title.
  const onWorkspaceRoot = path === "/";
  // The document title names the page, then the tenant; the root shows the tenant alone.
  useTenantDocumentIdentity(
    tenantName,
    onWorkspaceRoot ? null : pageTitle,
    brandingImages.icon,
  );
  const navigation = navigationFor(permissions, modules);
  const sectionTabs =
    location.module && moduleOn
      ? visibleSections(location.module, permissions)
      : [];
  const hasMobileModuleBar =
    location.module !== null &&
    moduleOn &&
    sectionTabs.filter((s) => s.pinned !== undefined).length >= 3;
  const crumbs = moduleOn ? breadcrumbsFor(path) : null;
  const initial = user.name[locale].trim().charAt(0);
  const named = hasDisplayName(user.name);

  const bellButton = store.balancesVisible ? (
    <button
      type="button"
      className="relative inline-flex size-11 items-center justify-center rounded-lg text-foreground transition-colors hover:bg-muted"
      aria-label={t("alerts")}
      title={t("alerts")}
      aria-haspopup="dialog"
      aria-expanded={alertsOpen}
      onClick={() => setAlertsOpen(true)}
    >
      <Icon name="bell" />
      {alertCount > 0 && (
        <span className="absolute -top-1 -end-1 flex h-5 min-w-5 items-center justify-center rounded-full bg-destructive px-1 text-[10px] font-bold text-destructive-foreground shadow-xs">
          {formatNumber(alertCount, locale)}
        </span>
      )}
    </button>
  ) : null;

  const tenantTitle = (
    <span className="block truncate">
      {tenantName}
      {planLabel && (
        <span className="block truncate text-xs font-normal text-muted-foreground">
          {planLabel}
        </span>
      )}
    </span>
  );

  return (
    <div className="flex min-h-screen flex-col bg-background text-foreground">
      {/* Content column */}
      <div
        className={cn(
          "flex min-w-0 flex-1 flex-col pt-[calc(3.75rem+env(safe-area-inset-top,0px))] lg:pt-0 [--entity-browser-sticky-top:calc(3.75rem+env(safe-area-inset-top,0px))] lg:[--entity-browser-sticky-top:4.5625rem]",
          hasMobileModuleBar
            ? "[--fab-bottom-offset:4rem]"
            : "[--fab-bottom-offset:0px]",
        )}
      >
        <div className="sticky top-0 z-20 hidden backdrop-blur-md lg:block">
          {crumbs && (
            <Breadcrumb
              items={crumbs.map((crumb) => ({
                label: t(crumb.labelKey),
                href: crumb.href,
              }))}
              aria-label={t("breadcrumbNav")}
              className="px-4 pt-3 sm:px-6"
            />
          )}
          <ShellHeader
            variant="default"
            title={pageTitle}
            label={tenantName}
            openMenuLabel={t("openMenu")}
            headerActions={
              <div className="flex items-center gap-1.5 sm:gap-2">
                <button
                  type="button"
                  aria-label={t("allModules")}
                  onClick={() => setLauncherOpen(true)}
                  className={cn(
                    buttonVariants({ variant: "ghost", size: "icon" }),
                    "size-11 rounded-lg text-foreground transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                  )}
                >
                  <Icon name="apps" className="size-5" />
                </button>
                <WorkspaceSwitcher
                  org={org}
                  orgs={orgs}
                  activeOrgId={org?.id ?? null}
                  onSwitch={onSwitchOrg}
                />
                {bellButton}
                <Popover>
                  <PopoverTrigger asChild>
                    <button
                      type="button"
                      aria-label={t("me")}
                      className="inline-flex size-11 items-center justify-center rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring cursor-pointer"
                    >
                      <Avatar className="size-9">
                        <AvatarFallback className="bg-primary/10 text-sm font-semibold text-primary">
                          {named ? (
                            initial
                          ) : (
                            <Icon name="user" className="size-4" />
                          )}
                        </AvatarFallback>
                      </Avatar>
                    </button>
                  </PopoverTrigger>
                  <PopoverContent align="end" className="w-56 p-1.5">
                    <div className="px-3 py-2 border-b border-border mb-1">
                      <div className="font-semibold text-sm truncate text-foreground">
                        {user.name[locale]}
                      </div>
                      <div className="text-xs text-muted-foreground capitalize truncate">
                        {t(ROLE_LABEL_KEYS[user.role])}
                      </div>
                    </div>
                    <button
                      type="button"
                      onClick={() => router.push("/me")}
                      className="flex w-full items-center gap-2.5 px-3 py-2 text-sm rounded-lg hover:bg-muted text-foreground transition-colors cursor-pointer text-start"
                    >
                      <Icon
                        name="user"
                        className="size-4 text-muted-foreground"
                      />
                      <span>{t("me")}</span>
                    </button>
                    {onLogout && (
                      <button
                        type="button"
                        onClick={onLogout}
                        className="flex w-full items-center gap-2.5 px-3 py-2 text-sm rounded-lg hover:bg-destructive/10 text-destructive transition-colors cursor-pointer text-start"
                      >
                        <Icon name="logout" className="size-4" />
                        <span>{t("logout")}</span>
                      </button>
                    )}
                  </PopoverContent>
                </Popover>
              </div>
            }
            className="app-shell-header"
          />
        </div>

        {/* Connectivity status */}
        <div role="status" aria-live="polite" className="shrink-0">
          {!online && (
            <div className="flex items-center justify-center gap-2 border-b border-status-warning/30 bg-status-warning/10 px-4 py-2 text-xs font-medium text-status-warning">
              <Icon name="warning" />
              <span>{t("offlineBanner")}</span>
            </div>
          )}
        </div>

        {/* Module-scoped navigation bar */}
        {location.module && sectionTabs.length > 0 && (
          <ModuleNavbar
            module={location.module}
            sections={sectionTabs}
            activeKey={location.section?.key ?? null}
          />
        )}

        <main
          className={cn(
            "app-content flex-1 max-w-7xl w-full mx-auto p-4 sm:p-6 lg:pb-8",
            hasMobileModuleBar
              ? "pb-[calc(4.5rem+env(safe-area-inset-bottom,0px))]"
              : "pb-[calc(2.5rem+env(safe-area-inset-bottom,0px))]",
          )}
        >
          {notice}
          <SubscriptionNotice />
          {children}
        </main>
      </div>

      {/* Phone top bar */}
      <MobileTopBar
        className="lg:hidden"
        contentClassName="h-15"
        start={
          <div className="flex items-center gap-2">
            <button
              type="button"
              aria-label={t("menu")}
              onClick={() => setDrawerOpen(true)}
              className={cn(
                buttonVariants({ variant: "ghost", size: "icon" }),
                "min-h-11 min-w-11",
              )}
            >
              <Icon name="menu" className="size-5" />
            </button>
            {location.module ? (
              <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <Icon name={location.module.icon} className="size-4" />
              </span>
            ) : brandingImages.logo ? (
              <TenantLogo
                logoUrl={brandingImages.logo}
                displayName={branding?.display_name}
                className="size-8"
              />
            ) : null}
          </div>
        }
        title={
          onWorkspaceRoot ? (
            tenantTitle
          ) : (
            <span className="block truncate text-base font-semibold text-foreground">
              {pageTitle}
            </span>
          )
        }
        end={<div className="flex items-center gap-1">{bellButton}</div>}
      />

      {/* Mobile drawer opened by hamburger */}
      <AppDrawer
        open={drawerOpen}
        onOpenChange={setDrawerOpen}
        user={user}
        currentModule={location.module}
        sections={sectionTabs}
        onOpenLauncher={() => setLauncherOpen(true)}
        tenant={{
          name: tenantName,
          logo: (
            <TenantLogo
              logoUrl={brandingImages.logo}
              displayName={branding?.display_name}
              className="size-7"
            />
          ),
        }}
        onLogout={onLogout}
      />

      {/* Module launcher opened from drawer or desktop header */}
      <ModuleLauncher
        open={launcherOpen}
        onOpenChange={setLauncherOpen}
        currentModule={location.module}
        modules={navigation.modules}
        organization={navigation.organization}
      />

      {alertsOpen && (
        <AlertsSheet
          onOpenInventory={(filter) => {
            setAlertsOpen(false);
            if (onOpenInventory) {
              onOpenInventory(filter);
            } else {
              router.push(`/inventory/items?filter=${filter}`);
            }
          }}
          onClose={closeAlerts}
        />
      )}
    </div>
  );
}
