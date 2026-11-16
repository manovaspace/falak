"use client";

import { Button } from "@manovaspace/ui";
import { AppVersionToast } from "@manovaspace/versioning";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { type ReactNode, Suspense, useCallback, useEffect } from "react";
import AppShell from "../../components/AppShell";
import AccessBlocked from "../../components/access-blocked";
import { DialogProvider } from "../../components/Dialog";
import HomePage from "../../components/HomePage";
import { BootScreen } from "../../components/loading/BootScreen";
import { ServerUnavailable } from "../../components/loading/ServerUnavailable";
import { ListPageSkeleton } from "../../components/loading/Skeletons";
import ModuleUnavailable from "../../components/ModuleUnavailable";
import NotAllowed from "../../components/NotAllowed";
import NotTenantMember from "../../components/NotTenantMember";
import { OrgPicker } from "../../components/org-picker";
import PendingAccess from "../../components/PendingAccess";
import { ShellOrgProvider } from "../../components/shell-org";
import {
  AdjustWizard,
  MovementWizard,
  ReceiptWizard,
} from "../../components/wizards";
import { canAccess, canUseModule, routeModuleFor } from "../../lib/access";
import {
  useAccessBlock,
  useAuthState,
  useCurrentUser,
  useModules,
  useOrgs,
  usePermissions,
} from "../../lib/auth";
import { retry, signOut, switchOrg } from "../../lib/auth-client";
import { clearBrandingImages } from "../../lib/branding/images";
import { clearCachedBranding } from "../../lib/branding/theme";
import { useTenantBrandingTheme } from "../../lib/branding/use-tenant-document";
import { queryClient } from "../../lib/data/query-client";
import { I18nProvider, messages, useI18n } from "../../lib/i18n";
import {
  OPERATION_PARAM,
  operationFromParam,
  withOperationParam,
} from "../../lib/operations";
import { OperationsContext } from "../../lib/operations-context";
import { completeOrgSwitch, useOrgSwitch } from "../../lib/org-switch";
import { type Org, orgPickerRequired } from "../../lib/orgs";
import { shellGate } from "../../lib/route-gate";
import { ShellTitleProvider } from "../../lib/shell-title";
import {
  type InventoryFilter,
  type OperationAction,
  useStore,
} from "../../lib/store";
import { tenantHostForSlug } from "../../lib/tenant/host";

const noop = () => {};

/**
 * The tenant host of the account's own organization, offered on the "not a
 * member" screen. Only when the account has exactly one organization with a
 * slug, so the link is never a guess.
 */
function ownOrganizationHref(orgs: readonly Org[]): string | null {
  const [only, ...rest] = orgs;
  if (!only?.slug || rest.length > 0 || typeof window === "undefined") {
    return null;
  }
  const host = tenantHostForSlug(window.location.host, only.slug);
  return host ? `${window.location.protocol}//${host}/` : null;
}

function OpsLayoutContent({ children }: { children: ReactNode }) {
  const router = useRouter();
  const { locale, t } = useI18n();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const auth = useAuthState();
  const authStatus = auth.status;
  const accessBlock = useAccessBlock();
  const directory = useOrgs();
  const user = useCurrentUser();
  const permissions = usePermissions();
  const modules = useModules();

  const session = authStatus === "authenticated" ? auth.session : null;
  useTenantBrandingTheme(
    session?.branding ?? null,
    session?.org?.id ?? null,
    session !== null,
  );
  const sessionOrg = session?.org ?? null;
  const sessionOrgs = session?.orgs ?? [];
  const orgs = sessionOrgs.length > 0 ? sessionOrgs : directory.orgs;
  const orgsLoaded = session ? session.orgsLoaded : directory.loaded;
  const activeOrgId = sessionOrg?.id ?? directory.activeOrgId;
  const needsOrgPicker = session
    ? orgPickerRequired(session.org, session.orgs)
    : false;
  const hostMismatch = session?.hostMismatch ?? null;
  const block = authStatus === "blocked" ? auth.block : accessBlock;
  const moduleAllowed = canUseModule(pathname, modules);
  const permitted = canAccess(pathname, permissions);

  const gate = shellGate({
    accessBlock: block,
    authStatus,
    hasUser: Boolean(user),
    orgsLoaded,
    hostMismatch: hostMismatch !== null,
    needsOrgPicker,
    moduleAllowed,
    permitted,
  });

  // Nothing reads inventory until the organization is settled and the route's
  // module is enabled, so the picker and disabled routes make no data calls.
  const dataEnabled =
    Boolean(user) &&
    session !== null &&
    orgsLoaded &&
    hostMismatch === null &&
    moduleAllowed &&
    (sessionOrg !== null || sessionOrgs.length <= 1);

  const {
    store,
    status,
    refetch,
    addTransaction,
    setActualBalance,
    createReceipt,
  } = useStore(dataEnabled);

  const activeAction = operationFromParam(
    searchParams.get(OPERATION_PARAM),
    user?.role,
    modules,
  );

  useEffect(() => {
    if (gate === "anonymous") router.replace("/login");
  }, [gate, router]);

  const handleLogout = useCallback(() => {
    void signOut();
    queryClient.clear();
    clearBrandingImages();
    clearCachedBranding();
    router.replace("/login");
  }, [router]);

  const handleOpenInventory = (filter: InventoryFilter) => {
    router.push(`/inventory/items?filter=${filter}`);
  };

  const handleAction = useCallback(
    (action: OperationAction) => {
      if (operationFromParam(action, user?.role, modules) !== action) return;
      router.push(
        withOperationParam(
          pathname,
          new URLSearchParams(searchParams.toString()),
          action,
        ),
        { scroll: false },
      );
    },
    [user?.role, modules, pathname, searchParams, router],
  );

  const closeAction = useCallback(() => {
    router.replace(
      withOperationParam(
        pathname,
        new URLSearchParams(searchParams.toString()),
        null,
      ),
      { scroll: false },
    );
  }, [pathname, searchParams, router]);

  // One organization switch: adopt the token, drop cached data, go home.
  const runSwitch = useCallback(
    (orgId: string): Promise<boolean> =>
      completeOrgSwitch(orgId, {
        switchOrg,
        clearCache: () => {
          queryClient.clear();
          clearBrandingImages();
        },
        goHome: () => router.replace("/"),
      }),
    [router],
  );

  // The full-screen pickers (blocked and org-picker) share this one state, so
  // a failure is shown only on the screen that started it.
  const pickerSwitch = useOrgSwitch(async (orgId) => {
    if (!(await runSwitch(orgId))) {
      throw new Error("organization switch failed");
    }
  });
  const pickerScreen = gate === "blocked" || gate === "org-picker";
  const pickerSwitchFailed = pickerSwitch.state.kind === "failed";
  const dismissPickerSwitch = pickerSwitch.dismiss;

  // A failure must not survive the picker screen that showed it.
  useEffect(() => {
    if (!pickerScreen && pickerSwitchFailed) dismissPickerSwitch();
  }, [pickerScreen, pickerSwitchFailed, dismissPickerSwitch]);

  if (gate === "blocked") {
    return (
      <AccessBlocked
        block={block ?? { kind: "org" }}
        orgs={orgs}
        activeOrgId={activeOrgId}
        onSwitch={pickerSwitch.switchTo}
        onRetry={() => void retry()}
        onLogout={handleLogout}
        switchState={pickerSwitch.state}
      />
    );
  }
  if (gate === "unavailable" && auth.status === "unavailable") {
    return <ServerUnavailable reason={auth.reason} />;
  }
  if (gate === "anonymous") {
    return <BootScreen />;
  }
  if (gate === "pending") {
    return <PendingAccess onLogout={handleLogout} />;
  }
  if (gate === "loading") {
    return <BootScreen />;
  }
  if (gate === "not-a-member" && hostMismatch) {
    return (
      <NotTenantMember
        tenantName={hostMismatch.name}
        ownOrgHref={ownOrganizationHref(orgs)}
        onLogout={handleLogout}
      />
    );
  }
  if (gate === "org-picker") {
    return (
      <OrgPicker
        orgs={orgs}
        activeOrgId={activeOrgId}
        onSelect={pickerSwitch.switchTo}
        onLogout={handleLogout}
        switchState={pickerSwitch.state}
      />
    );
  }

  // Every state below needs a signed-in account and its session.
  if (!user || !session) {
    return <BootScreen />;
  }

  // One manifest decides every route; the API enforces the same permissions.
  // A disabled module renders its own empty state before any screen mounts.
  if (gate === "module-disabled") {
    return (
      <AppShell
        title={t("orgUnavailableTitle")}
        user={user}
        store={store}
        modules={modules}
        org={sessionOrg}
        orgs={orgs}
        onSwitchOrg={runSwitch}
        onOpenInventory={handleOpenInventory}
        onLogout={handleLogout}
      >
        <ModuleUnavailable module={routeModuleFor(pathname)} />
      </AppShell>
    );
  }

  if (gate === "forbidden") {
    return (
      <AppShell
        title={t("accessTitle")}
        user={user}
        store={store}
        modules={modules}
        org={sessionOrg}
        orgs={orgs}
        onSwitchOrg={runSwitch}
        onOpenInventory={handleOpenInventory}
        onLogout={handleLogout}
      >
        <NotAllowed />
      </AppShell>
    );
  }

  if (status === "loading") {
    // Keep the shell in place and fill the content area, so nothing jumps
    // when the inventory arrives.
    return (
      <AppShell
        user={user}
        store={store}
        modules={modules}
        org={sessionOrg}
        orgs={orgs}
        onSwitchOrg={runSwitch}
        onOpenInventory={handleOpenInventory}
        onLogout={handleLogout}
      >
        {pathname === "/inventory" ? (
          <HomePage
            pending
            store={store}
            user={user}
            onAction={handleAction}
            onViewActivity={noop}
            onOpenTransaction={noop}
          />
        ) : pathname === "/" ? (
          children
        ) : (
          <ListPageSkeleton rows={8} />
        )}
      </AppShell>
    );
  }
  if (status === "error") {
    return (
      <div className="page flex flex-col items-center gap-3 py-10 text-center">
        <p role="alert" className="font-medium text-destructive">
          {t("loadFailed")}
        </p>
        <Button variant="secondary" onClick={refetch}>
          {t("retry")}
        </Button>
      </div>
    );
  }

  return (
    <ShellOrgProvider org={sessionOrg} orgs={orgs} onSwitchOrg={runSwitch}>
      <OperationsContext.Provider
        value={{
          openAction: handleAction,
          closeAction,
          activeAction,
        }}
      >
        <AppVersionToast locale={locale} />
        <AppShell
          user={user}
          store={store}
          modules={modules}
          org={sessionOrg}
          orgs={orgs}
          onSwitchOrg={runSwitch}
          onOpenInventory={handleOpenInventory}
          onLogout={handleLogout}
        >
          {children}
        </AppShell>
        {activeAction &&
          (activeAction === "adjust" ? (
            <AdjustWizard
              store={store}
              user={user}
              onSubmit={setActualBalance}
              onClose={closeAction}
            />
          ) : activeAction === "receipt" ? (
            <ReceiptWizard
              userId={user.id}
              onSubmit={async (draft) => {
                await createReceipt(draft);
              }}
              onClose={closeAction}
            />
          ) : (
            <MovementWizard
              type={activeAction}
              store={store}
              user={user}
              onSubmit={addTransaction}
              onClose={closeAction}
            />
          ))}
      </OperationsContext.Provider>
    </ShellOrgProvider>
  );
}

/**
 * Server-rendered, JS-free fallback for the suspense boundary. If the client
 * bundle never loads, this stays on screen with a plain retry link.
 */
function StaticBootFallback() {
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-3 bg-background px-6 text-center">
      <p className="text-[15px] font-bold tracking-tight text-primary">
        Falak · {messages.fa.appName}
      </p>
      <p className="text-sm text-muted-foreground">
        {messages.en.loading} · {messages.fa.loading}
      </p>
      <a
        href="/"
        className="text-sm font-medium text-primary underline underline-offset-4"
      >
        {messages.en.retry} · {messages.fa.retry}
      </a>
    </main>
  );
}

export default function OpsLayout({ children }: { children: ReactNode }) {
  return (
    <I18nProvider>
      <DialogProvider>
        <ShellTitleProvider>
          <Suspense fallback={<StaticBootFallback />}>
            <OpsLayoutContent>{children}</OpsLayoutContent>
          </Suspense>
        </ShellTitleProvider>
      </DialogProvider>
    </I18nProvider>
  );
}
