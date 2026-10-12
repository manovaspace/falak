"use client";

import {
  ArrowsRightLeftIcon,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  ClipboardDocumentIcon,
  ClipboardDocumentListIcon,
  Cog6ToothIcon,
  HomeIcon,
  iconProps,
  NavMobileSheet,
  NavRail,
  ScaleIcon,
  ShellHeader,
} from "@manovaspace/ui";
import { SystemVersion } from "@orbit/versioning";
import Image from "next/image";
import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  type ComponentType,
  type ReactNode,
  type SVGProps,
  useState,
} from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { BottomTabBar } from "@/components/ops/bottom-tab-bar";
import { NAV_TABS, type NavTabId } from "@/components/ops/nav-tabs";
import { OpsHeader } from "@/components/ops/ops-header";
import { useOps } from "@/components/ops/ops-provider";
import { localeDir } from "@/i18n";

type IconComponent = ComponentType<SVGProps<SVGSVGElement>>;

const ICONS: Record<NavTabId, IconComponent> = {
  home: HomeIcon,
  balance: ScaleIcon,
  move: ArrowsRightLeftIcon,
  audit: ClipboardDocumentListIcon,
  receipts: ClipboardDocumentIcon,
  settings: Cog6ToothIcon,
};

function BrandMark() {
  return (
    <Link
      href="/"
      className="flex h-9 shrink-0 items-center gap-1.5"
      aria-label="Fryto Ops"
    >
      <Image
        src="/brand/fryto-mark.webp"
        alt=""
        width={36}
        height={36}
        className="size-9 object-contain"
        priority
      />
      <span className="fryto-ops-mark-word" aria-hidden>
        ops
      </span>
    </Link>
  );
}

function DesktopNavItems({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = usePathname();
  const t = useT();
  const { session } = useAuth();
  return (
    <nav className="flex flex-col gap-0.5">
      {NAV_TABS.filter(
        (tab) =>
          tab.id !== "receipts" ||
          session?.permissions.includes("receipts.read"),
      ).map((tab) => {
        const Icon = ICONS[tab.id];
        const isActive = tab.match(pathname);
        return (
          <Link
            key={tab.id}
            href={tab.href}
            onClick={onNavigate}
            className={[
              "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors",
              isActive
                ? "bg-sidebar-accent text-sidebar-accent-foreground"
                : "text-sidebar-foreground hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground",
            ].join(" ")}
          >
            <Icon {...iconProps({ size: "md" })} />
            {t(tab.labelKey)}
          </Link>
        );
      })}
    </nav>
  );
}

export function AppShell({ children }: { children: ReactNode }) {
  const { locale, t } = useLocale();
  const { error: inventoryError, refresh } = useOps();
  const { authenticated, session, lock } = useAuth();
  const [menuOpen, setMenuOpen] = useState(false);
  const systemVersionLabels = {
    version: t("systemVersion.version"),
    openDetails: t("systemVersion.openDetails"),
    dialogTitle: t("systemVersion.dialogTitle"),
    webFrontend: t("systemVersion.webFrontend"),
    apiBackend: t("systemVersion.apiBackend"),
    versionField: t("systemVersion.versionField"),
    buildIdField: t("systemVersion.buildIdField"),
    builtAtField: t("systemVersion.builtAtField"),
    contractVersionField: t("systemVersion.contractVersionField"),
    apiUnavailable: t("systemVersion.apiUnavailable"),
    copySystemInfo: t("systemVersion.copySystemInfo"),
    copied: t("systemVersion.copied"),
    copyFailed: t("systemVersion.copyFailed"),
    close: t("systemVersion.close"),
  };
  const systemVersionProps = {
    fetchOnOpen: true,
    packageVersion: "0.1.0",
    locale: locale === "fa" ? "fa-IR" : "en-US",
    dir: localeDir(locale),
    labels: systemVersionLabels,
  };

  if (authenticated && session && session.roles.length === 0) {
    return (
      <main
        className="grid min-h-dvh place-items-center bg-background p-4 text-foreground"
        dir={localeDir(locale)}
      >
        <Card className="w-full max-w-xl">
          <CardHeader>
            <CardTitle>{t("accessPending.title")}</CardTitle>
            <CardDescription>{t("accessPending.description")}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <p className="text-sm text-muted-foreground">
              {t("accessPending.instruction")}
            </p>
            <div className="rounded-md border border-border bg-muted/40 p-3">
              <p className="mb-1 text-xs text-muted-foreground">
                {t("accessPending.accountId")}
              </p>
              <code className="break-all text-sm">{session.subject}</code>
            </div>
            <Button type="button" variant="outline" onClick={lock}>
              {t("accessPending.signOut")}
            </Button>
          </CardContent>
        </Card>
      </main>
    );
  }

  return (
    <div className="fryto-ops flex h-dvh flex-col overflow-hidden bg-background text-foreground">
      {/* Desktop top header — hidden on mobile */}
      <ShellHeader
        className="hidden md:block"
        variant="default"
        title="Fryto Ops"
        brandMark={<BrandMark />}
        openMenuLabel={t("nav.primary")}
        menuOpen={menuOpen}
        onMenuOpenChange={setMenuOpen}
        menuSheetId="ops-mobile-menu"
        menuSheet={
          <NavMobileSheet
            id="ops-mobile-menu"
            open={menuOpen}
            onOpenChange={setMenuOpen}
            title="Fryto Ops"
          >
            <div className="p-3">
              <DesktopNavItems onNavigate={() => setMenuOpen(false)} />
              <div className="mt-4 flex justify-center border-t border-border pt-3">
                <SystemVersion placement="rail" {...systemVersionProps} />
              </div>
            </div>
          </NavMobileSheet>
        }
      />
      {/* Mobile top header — hidden on desktop */}
      <div className="md:hidden">
        <OpsHeader />
      </div>

      <div className="flex min-h-0 flex-1">
        {/* Desktop sidebar — hidden on mobile */}
        <NavRail
          brand={<BrandMark />}
          footer={
            <div className="flex justify-center p-2">
              <SystemVersion placement="rail" {...systemVersionProps} />
            </div>
          }
        >
          <DesktopNavItems />
        </NavRail>

        {/* Main scrollable content area */}
        <div className="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain">
          <div className="mx-auto max-w-7xl px-4 py-4 pb-[calc(4.5rem+env(safe-area-inset-bottom,0px))] md:px-6 md:pb-6">
            {inventoryError ? (
              <div
                className="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm"
                role="alert"
              >
                <span>
                  {t("inventory.loadFailed", { error: inventoryError })}
                </span>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => void refresh().catch(() => undefined)}
                >
                  {t("inventory.retry")}
                </Button>
              </div>
            ) : null}
            {children}
          </div>
        </div>
      </div>

      {/* Mobile bottom nav — hidden on desktop */}
      <div className="md:hidden">
        <BottomTabBar />
      </div>
    </div>
  );
}
