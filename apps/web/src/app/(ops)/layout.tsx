"use client";

import { Button } from "@manovaspace/ui";
import { AppVersionToast } from "@manovaspace/versioning";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { type ReactNode, Suspense, useCallback, useEffect } from "react";
import AppShell from "../../components/AppShell";
import ClocheMascot from "../../components/ClocheMascot";
import { DialogProvider } from "../../components/Dialog";
import HomePage from "../../components/HomePage";
import { BootScreen } from "../../components/loading/BootScreen";
import { ServerUnavailable } from "../../components/loading/ServerUnavailable";
import { ListPageSkeleton } from "../../components/loading/Skeletons";
import NotAllowed from "../../components/NotAllowed";
import PendingAccess from "../../components/PendingAccess";
import {
  AdjustWizard,
  MovementWizard,
  ReceiptWizard,
} from "../../components/wizards";
import { canAccess } from "../../lib/access";
import { useAuthState, useCurrentUser, usePermissions } from "../../lib/auth";
import { signOut } from "../../lib/auth-client";
import { queryClient } from "../../lib/data/query-client";
import { I18nProvider, messages, useI18n } from "../../lib/i18n";
import {
  OPERATION_PARAM,
  operationFromParam,
  withOperationParam,
} from "../../lib/operations";
import { OperationsContext } from "../../lib/operations-context";
import {
  type InventoryFilter,
  type OperationAction,
  useStore,
} from "../../lib/store";

const noop = () => {};

function OpsLayoutContent({ children }: { children: ReactNode }) {
  const router = useRouter();
  const { locale, t } = useI18n();
  const {
    store,
    status,
    refetch,
    update,
    addTransaction,
    setActualBalance,
    createReceipt,
  } = useStore();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const auth = useAuthState();
  const authStatus = auth.status;
  const user = useCurrentUser();
  const permissions = usePermissions();
  const activeAction = operationFromParam(
    searchParams.get(OPERATION_PARAM),
    user?.role,
  );

  useEffect(() => {
    if (authStatus === "anonymous") router.replace("/login");
  }, [authStatus, router]);

  // Interim: screens still read people from the local demo store. Keep the
  // signed-in account in it until those screens load users from the API.
  useEffect(() => {
    if (!user) return;
    update((current) =>
      current.users.some((candidate) => candidate.id === user.id)
        ? current
        : { ...current, users: [...current.users, user] },
    );
  }, [user, update]);

  const handleLogout = () => {
    void signOut();
    queryClient.clear();
    router.replace("/login");
  };

  const handleOpenInventory = (filter: InventoryFilter) => {
    router.push(`/inventory?filter=${filter}`);
  };

  const handleAction = useCallback(
    (action: OperationAction) => {
      if (operationFromParam(action, user?.role) !== action) return;
      router.push(
        withOperationParam(
          pathname,
          new URLSearchParams(searchParams.toString()),
          action,
        ),
        { scroll: false },
      );
    },
    [user?.role, pathname, searchParams, router],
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

  if (auth.status === "unavailable") {
    return <ServerUnavailable reason={auth.reason} />;
  }
  if (authStatus === "authenticated" && !user) {
    return <PendingAccess onLogout={handleLogout} />;
  }
  if (!user) {
    return <BootScreen />;
  }
  // One manifest decides every route; the API enforces the same permissions.
  // Denials render in place so the shell and navigation stay usable.
  if (!canAccess(pathname, permissions)) {
    return (
      <AppShell
        title={t("accessTitle")}
        user={user}
        store={store}
        onOpenInventory={handleOpenInventory}
        onAction={handleAction}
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
        onOpenInventory={handleOpenInventory}
        onAction={handleAction}
        onLogout={handleLogout}
      >
        {pathname === "/" ? (
          <HomePage
            pending
            store={store}
            user={user}
            onAction={handleAction}
            onViewActivity={noop}
            onOpenTransaction={noop}
          />
        ) : (
          <ListPageSkeleton rows={8} />
        )}
      </AppShell>
    );
  }
  if (status === "error") {
    return (
      <div className="page flex flex-col items-center gap-3 py-10 text-center">
        <ClocheMascot mood="sad" className="size-20 text-destructive" />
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
        onOpenInventory={handleOpenInventory}
        onAction={handleAction}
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
        Fryto · {messages.fa.appName}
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
        <Suspense fallback={<StaticBootFallback />}>
          <OpsLayoutContent>{children}</OpsLayoutContent>
        </Suspense>
      </DialogProvider>
    </I18nProvider>
  );
}
