"use client";

import { Breadcrumb, Button, cn, ShellHeader } from "@manovaspace/ui";
import { MobileTopBar } from "@manovaspace/ui/experimental";
import dynamic from "next/dynamic";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { type ReactNode, useCallback, useState } from "react";
import Icon from "../components/Icon";
import TenantLogo from "../components/TenantLogo";
import { useNotificationBadge } from "../features/notifications";
import { useBrandingImages } from "../features/org";
import {
  moduleEnabled,
  navigationFor,
  normalizePath,
  visibleSections,
} from "../lib/access";
import { useSessionBranding, useSessionPlan } from "../lib/auth";
import { tenantDisplayName } from "../lib/branding/document";
import { useTenantDocumentIdentity } from "../lib/branding/use-tenant-document";
import { useI18n } from "../lib/i18n";
import { allModulesSet } from "../lib/modules";
import { breadcrumbsFor, locatePage, pageLabelKey } from "../lib/navigation";
import type { Org } from "../lib/orgs";
import { planName } from "../lib/plan";
import { resolveShellTitle, useShellTitleOverride } from "../lib/shell-title";
import type { InventoryFilter, Store, User } from "../lib/store";
import { useOnline } from "../lib/use-online";
import { useCan } from "../shared/capabilities";
import { useIsDesktop } from "../shared/use-is-desktop";
import ActiveSiteSwitcher from "./ActiveSiteSwitcher";
import AppDrawer from "./AppDrawer";
import ModuleLauncher from "./ModuleLauncher";
import ModuleNavbar from "./ModuleNavbar";
import NotificationBell from "./NotificationBell";
import OrgWorkspaceSwitcher from "./org-workspace-switcher";
import ShellUserMenu from "./ShellUserMenu";
import { SubscriptionNotice } from "./SubscriptionNotice";

const NotificationsSheet = dynamic(() => import("./NotificationsSheet"), {
  ssr: false,
});
const DiscrepancyDetailSheet = dynamic(
  () =>
    import("../features/discrepancies").then((m) => m.DiscrepancyDetailSheet),
  { ssr: false },
);

export type AppShellProps = {
  /** Overrides the route-derived page title, e.g. when access is denied. */
  title?: string;
  user: User;
  store?: Store;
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
  const can = useCan();
  const branding = useSessionBranding();
  const plan = useSessionPlan();
  const brandingImages = useBrandingImages(branding, org?.id ?? null);
  const tenantName = tenantDisplayName(branding, t("appName"));
  const planLabel = planName(plan, locale);
  const online = useOnline();
  const [notificationsOpen, setNotificationsOpen] = useState(false);
  const [openDiscrepancyId, setOpenDiscrepancyId] = useState<string | null>(
    null,
  );
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [launcherOpen, setLauncherOpen] = useState(false);
  const closeNotifications = useCallback(() => setNotificationsOpen(false), []);
  // The bell is shown to every member; stock alerts need inventory and its read permission.
  const stockEnabled =
    modules.has("inventory") && can("inventory.balance.read");
  const badgeCount = useNotificationBadge(org?.id ?? null, stockEnabled);
  const isDesktop = useIsDesktop();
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
  const navigation = navigationFor(can, modules);
  const sectionTabs =
    location.module && moduleOn ? visibleSections(location.module, can) : [];
  const hasMobileModuleBar =
    location.module !== null &&
    moduleOn &&
    sectionTabs.filter((s) => s.pinned !== undefined).length >= 3;
  const crumbs = moduleOn ? breadcrumbsFor(path) : null;
  const bellButton = (
    <NotificationBell
      count={badgeCount}
      open={notificationsOpen}
      onOpen={() => setNotificationsOpen(true)}
    />
  );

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

  const hasDesktopModuleBar = Boolean(
    location.module && sectionTabs.length > 0,
  );

  return (
    <div className="flex min-h-dvh flex-col bg-background text-foreground">
      {/* Content column */}
      <div
        data-has-module-bar={hasDesktopModuleBar ? "true" : undefined}
        className={cn(
          "flex min-w-0 flex-1 flex-col pt-[calc(3.75rem+env(safe-area-inset-top,0px))] lg:pt-0 [--entity-browser-sticky-top:calc(3.75rem+env(safe-area-inset-top,0px))] lg:[--entity-browser-sticky-top:4.5625rem]",
          hasMobileModuleBar
            ? "[--fab-bottom-offset:4rem]"
            : "[--fab-bottom-offset:0px]",
        )}
      >
        <div className="sticky top-0 z-20 hidden backdrop-blur-md lg:block">
          {crumbs && (
            <div className="px-4 pt-3 sm:px-6">
              <Breadcrumb
                items={crumbs.map((crumb) => ({
                  label: t(crumb.labelKey),
                  href: crumb.href,
                }))}
                aria-label={t("breadcrumbNav")}
              />
            </div>
          )}
          <ShellHeader
            variant="default"
            title={pageTitle}
            label={tenantName}
            openMenuLabel={t("openMenu")}
            headerActions={
              <div className="flex items-center gap-1.5 sm:gap-2">
                {!onWorkspaceRoot && (
                  <Button
                    asChild
                    variant="ghost"
                    size="icon-touch"
                    aria-label={t("home")}
                  >
                    <Link href="/">
                      <Icon name="home" className="size-5" />
                    </Link>
                  </Button>
                )}
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-touch"
                  aria-label={t("allModules")}
                  onClick={() => setLauncherOpen(true)}
                >
                  <Icon name="apps" className="size-5" />
                </Button>
                <OrgWorkspaceSwitcher
                  org={org}
                  orgs={orgs}
                  activeOrgId={org?.id ?? null}
                  onSwitch={onSwitchOrg}
                />
                <ActiveSiteSwitcher />
                {bellButton}
                <ShellUserMenu user={user} onLogout={onLogout} />
              </div>
            }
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
            "flex-1 max-w-7xl w-full mx-auto p-4 sm:p-6 lg:pb-8",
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
          <div className="flex items-center gap-1">
            <Button
              type="button"
              variant="ghost"
              size="icon-touch"
              aria-label={t("menu")}
              onClick={() => setDrawerOpen(true)}
            >
              <Icon name="menu" className="size-5" />
            </Button>
            {!onWorkspaceRoot && (
              <Button
                asChild
                variant="ghost"
                size="icon-touch"
                aria-label={t("home")}
              >
                <Link href="/">
                  <Icon name="home" className="size-5" />
                </Link>
              </Button>
            )}
            {!location.module && brandingImages.logo ? (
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
            <span className="block px-11 text-sm font-semibold leading-tight text-foreground sm:px-0 sm:text-base">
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
        modules={navigation.modules}
        organization={navigation.organization}
        onOpenLauncher={() => setLauncherOpen(true)}
        tenant={{
          name: tenantName,
          logo:
            brandingImages.logo || branding?.display_name?.trim() ? (
              <TenantLogo
                logoUrl={brandingImages.logo}
                displayName={branding?.display_name}
                className="size-7"
              />
            ) : undefined,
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

      {notificationsOpen && (
        <NotificationsSheet
          orgId={org?.id ?? null}
          variant={isDesktop ? "drawer" : "bottom"}
          stockEnabled={stockEnabled}
          onOpenInventory={(filter) => {
            setNotificationsOpen(false);
            if (onOpenInventory) {
              onOpenInventory(filter);
            } else {
              router.push(`/inventory/items?filter=${filter}`);
            }
          }}
          onOpenDiscrepancy={(id) => setOpenDiscrepancyId(id)}
          onNavigate={(href) => router.push(href)}
          onClose={closeNotifications}
        />
      )}

      {openDiscrepancyId !== null && (
        <DiscrepancyDetailSheet
          id={openDiscrepancyId}
          queueIds={[openDiscrepancyId]}
          onOpen={(id) => setOpenDiscrepancyId(id)}
          onClose={() => setOpenDiscrepancyId(null)}
        />
      )}
    </div>
  );
}
