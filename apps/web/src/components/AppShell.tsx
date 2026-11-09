"use client";

import {
  Avatar,
  AvatarFallback,
  Breadcrumb,
  buttonVariants,
  cn,
  type IconProps,
  type NavItemConfig,
  NavRail,
  NavTree,
  ShellHeader,
} from "@manovaspace/ui";
import { MobileTopBar } from "@manovaspace/ui/experimental";
import { SystemVersion } from "@manovaspace/versioning";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import type { ComponentType, ReactNode } from "react";
import { useCallback, useState } from "react";
import webPackage from "../../package.json";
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
import { formatNumber } from "../lib/format";
import { useI18n } from "../lib/i18n";
import { allModulesSet } from "../lib/modules";
import {
  breadcrumbsFor,
  locatePage,
  pageLabelKey,
  parentHref,
} from "../lib/navigation";
import type { Org } from "../lib/orgs";
import { planName } from "../lib/plan";
import {
  type InventoryFilter,
  type Store,
  stockAlerts,
  type User,
} from "../lib/store";
import { useOnline } from "../lib/use-online";
import AlertsSheet from "./AlertsSheet";
import Icon, { type IconName } from "./Icon";
import MainNav from "./MainNav";
import ModuleSectionTabs from "./ModuleSectionTabs";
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
  children: ReactNode;
};

/** Kit navigation takes an icon component, so each icon the rail uses gets one at module scope. */
const RAIL_ICON_CLASS = "size-5 shrink-0";
const RailHomeIcon = ({ className }: IconProps) => (
  <Icon name="home" className={cn(RAIL_ICON_CLASS, className)} />
);
const RailBoxIcon = ({ className }: IconProps) => (
  <Icon name="box" className={cn(RAIL_ICON_CLASS, className)} />
);
const RailReceiptIcon = ({ className }: IconProps) => (
  <Icon name="receipt" className={cn(RAIL_ICON_CLASS, className)} />
);
const RailUsersIcon = ({ className }: IconProps) => (
  <Icon name="users" className={cn(RAIL_ICON_CLASS, className)} />
);
const RailSettingsIcon = ({ className }: IconProps) => (
  <Icon name="settings" className={cn(RAIL_ICON_CLASS, className)} />
);

const RAIL_ICONS: Partial<Record<IconName, ComponentType<IconProps>>> = {
  home: RailHomeIcon,
  box: RailBoxIcon,
  receipt: RailReceiptIcon,
  users: RailUsersIcon,
  settings: RailSettingsIcon,
};

/** Link adapter for the kit navigation, so entries route through Next. */
function NavLink({
  href,
  className,
  children,
  onClick,
  "aria-current": ariaCurrent,
}: {
  href: string;
  className?: string;
  children: ReactNode;
  onClick?: () => void;
  "aria-current"?: "page" | undefined;
}) {
  return (
    <Link
      href={href}
      className={className}
      onClick={onClick}
      aria-current={ariaCurrent}
    >
      {children}
    </Link>
  );
}

const RAIL_GROUP_CLASS =
  "px-2 py-1 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground";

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
  children,
}: AppShellProps) {
  const router = useRouter();
  const pathname = usePathname();
  const { locale, setLocale, t } = useI18n();
  const permissions = usePermissions();
  const branding = useSessionBranding();
  const plan = useSessionPlan();
  const brandingImages = useBrandingImages(branding, org?.id ?? null);
  const tenantName = tenantDisplayName(branding, t("appName"));
  const planLabel = planName(plan, locale);
  useTenantDocumentIdentity(tenantName, t("appTagline"), brandingImages.icon);
  const online = useOnline();
  const [alertsOpen, setAlertsOpen] = useState(false);
  const closeAlerts = useCallback(() => setAlertsOpen(false), []);

  const alerts = stockAlerts(store);
  const alertCount = alerts.out.length + alerts.low.length;

  const path = normalizePath(pathname);
  const location = locatePage(path);
  const moduleOn =
    location.module === null || moduleEnabled(location.module, modules);
  const pageTitle = title ?? t(pageLabelKey(path));
  const onWorkspace = path === "/";
  const onMe = path === "/me";
  const navigation = navigationFor(permissions, modules);
  const sectionTabs =
    location.module && moduleOn
      ? visibleSections(location.module, permissions)
      : [];
  const crumbs = moduleOn ? breadcrumbsFor(path) : null;
  const initial = user.name[locale].trim().charAt(0);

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

  const railItems: NavItemConfig[] = [
    {
      key: "workspace",
      href: "/",
      label: t("workspace"),
      icon: RailHomeIcon,
    },
  ];
  const railModules = navigation.modules;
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
    <div className="flex min-h-screen flex-col bg-background text-foreground lg:flex-row">
      {/* Desktop rail (hidden through tablet, visible from lg). */}
      <NavRail
        className="md:hidden lg:flex w-62 [&_a]:min-h-11 [&_button]:min-h-11"
        brand={
          <div className="flex min-w-0 items-center gap-3 px-1 py-1">
            <TenantLogo
              logoUrl={brandingImages.logo}
              displayName={branding?.display_name}
              className="size-9 shrink-0"
            />
            <div className="min-w-0">
              <span className="block truncate text-base font-bold tracking-tight text-sidebar-foreground">
                {tenantName}
              </span>
              {planLabel && (
                <span className="block truncate text-[11px] text-muted-foreground">
                  {planLabel}
                </span>
              )}
            </div>
          </div>
        }
        footer={
          <div className="space-y-1.5 border-t border-sidebar-border pt-2">
            <Link
              href="/me"
              className={cn(
                "flex min-h-11 w-full min-w-0 items-center gap-2.5 rounded-lg p-2 text-start transition-colors",
                "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-sidebar",
                onMe
                  ? "bg-primary/10 font-medium text-primary"
                  : "text-sidebar-foreground hover:bg-muted",
              )}
              aria-current={onMe ? "page" : undefined}
            >
              <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary">
                <Icon name="user" />
              </span>
              <div className="min-w-0 flex-1">
                <div className="truncate text-xs font-semibold">
                  {user.name[locale]}
                </div>
                <div className="truncate text-[10px] text-muted-foreground capitalize">
                  {t(user.role)}
                </div>
              </div>
            </Link>
            <button
              type="button"
              onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
              className="flex min-h-11 w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-xs text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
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
                className="flex min-h-11 w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-start text-xs text-destructive transition-colors hover:bg-destructive/10"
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
        <div className="space-y-1">
          <NavTree items={railItems} currentPath={path} asLink={NavLink} />
        </div>

        {railModules.length > 0 && (
          <div className="mt-4 space-y-1">
            <div className={RAIL_GROUP_CLASS}>{t("navModules")}</div>
            {railModules.map(({ manifest, sections }) => {
              const current = location.module?.key === manifest.key;
              const overview = sections.find(
                (section) => section.path === manifest.basePath,
              );
              const rest = sections.filter((section) => section !== overview);
              const first = sections[0]?.path ?? manifest.basePath;
              if (!current) {
                return (
                  <NavTree
                    key={manifest.key}
                    items={[
                      {
                        key: manifest.key,
                        href: first,
                        label: t(manifest.labelKey),
                        icon: RAIL_ICONS[manifest.icon],
                      },
                    ]}
                    currentPath={path}
                    asLink={NavLink}
                  />
                );
              }
              // The overview sits at the module's base path, which prefixes every
              // section, so it is matched exactly; the sections match by prefix.
              return (
                <div key={manifest.key} className="space-y-1">
                  {overview && (
                    <NavTree
                      items={[
                        {
                          key: overview.key,
                          href: overview.path,
                          label: t(manifest.labelKey),
                          icon: RAIL_ICONS[manifest.icon],
                        },
                      ]}
                      currentPath={path === overview.path ? path : undefined}
                      asLink={NavLink}
                    />
                  )}
                  <NavTree
                    items={rest.map((section) => ({
                      key: section.key,
                      href: section.path,
                      label: t(section.labelKey),
                    }))}
                    currentPath={path}
                    asLink={NavLink}
                    className="ps-9"
                  />
                </div>
              );
            })}
          </div>
        )}

        {navigation.organization && (
          <div className="mt-4 space-y-1">
            <div className={RAIL_GROUP_CLASS}>{t("orgTitle")}</div>
            <NavTree
              items={navigation.organization.sections.map((section) => ({
                key: section.key,
                href: section.path,
                label: t(section.labelKey),
              }))}
              currentPath={path}
              asLink={NavLink}
            />
          </div>
        )}
      </NavRail>

      {/* Content column: the fixed phone bars reserve their height here. */}
      <div className="flex min-w-0 flex-1 flex-col pt-[calc(3.75rem+env(safe-area-inset-top,0px))] lg:pt-0">
        <div className="sticky top-0 z-20 hidden backdrop-blur-md lg:block">
          {crumbs && (
            <Breadcrumb
              items={crumbs.map((crumb) => ({
                label: t(crumb.labelKey),
                href: crumb.href,
              }))}
              className="px-4 pt-3 sm:px-6"
            />
          )}
          <ShellHeader
            variant="default"
            title={pageTitle}
            label={tenantName}
            headerActions={
              <div className="flex items-center gap-1.5 sm:gap-2">
                <WorkspaceSwitcher
                  org={org}
                  orgs={orgs}
                  activeOrgId={org?.id ?? null}
                  onSwitch={onSwitchOrg}
                />
                {bellButton}
              </div>
            }
            className="app-shell-header"
          />
        </div>

        {/* Connectivity status. The region stays in place with no height while
            online; the banner only takes space while the device is offline. */}
        <div role="status" aria-live="polite" className="shrink-0">
          {!online && (
            <div className="flex items-center justify-center gap-2 border-b border-status-warning/30 bg-status-warning/10 px-4 py-2 text-xs font-medium text-status-warning">
              <Icon name="warning" />
              <span>{t("offlineBanner")}</span>
            </div>
          )}
        </div>

        {location.module && sectionTabs.length > 0 && (
          <ModuleSectionTabs
            label={t(location.module.labelKey)}
            sections={sectionTabs}
            activeKey={location.section?.key ?? null}
          />
        )}

        <main className="app-content flex-1 max-w-7xl w-full mx-auto p-4 pb-[calc(6rem+env(safe-area-inset-bottom,0px))] sm:p-6 lg:pb-8">
          {children}
        </main>
      </div>

      {/* Phone top bar: the Workspace shows the tenant, other pages a back button. */}
      <MobileTopBar
        className="lg:hidden"
        contentClassName="h-15"
        start={
          onWorkspace ? (
            <TenantLogo
              logoUrl={brandingImages.logo}
              displayName={branding?.display_name}
              className="size-9"
            />
          ) : (
            <Link
              href={parentHref(path, moduleOn)}
              aria-label={t("back")}
              className={cn(
                buttonVariants({ variant: "ghost", size: "icon" }),
                "min-h-11 min-w-11",
              )}
            >
              <Icon name="back" className="size-5 rtl:-scale-x-100" />
            </Link>
          )
        }
        title={onWorkspace ? tenantTitle : pageTitle}
        end={
          onWorkspace ? (
            <div className="flex items-center gap-1">
              {bellButton}
              <Link
                href="/me"
                aria-label={t("me")}
                className="inline-flex size-11 items-center justify-center rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <Avatar className="size-9">
                  <AvatarFallback className="bg-primary/10 text-sm font-semibold text-primary">
                    {initial}
                  </AvatarFallback>
                </Avatar>
              </Link>
            </div>
          ) : undefined
        }
      />

      <MainNav permissions={permissions} modules={modules} />

      {alertsOpen && (
        <AlertsSheet
          store={store}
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
