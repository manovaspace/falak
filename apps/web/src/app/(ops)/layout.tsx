"use client";

import { AppVersionToast } from "@manovaspace/versioning";
import { usePathname, useRouter } from "next/navigation";
import { type ReactNode, useCallback, useEffect, useState } from "react";
import AppShell from "../../components/AppShell";
import { DialogProvider } from "../../components/Dialog";
import PendingAccess from "../../components/PendingAccess";
import {
  AdjustWizard,
  MovementWizard,
  ReceiptWizard,
} from "../../components/wizards";
import { useAuthState, useCurrentUser } from "../../lib/auth";
import { signOut } from "../../lib/auth-client";
import { I18nProvider, useI18n } from "../../lib/i18n";
import { OperationsContext } from "../../lib/operations-context";
import {
  type InventoryFilter,
  type OperationAction,
  useStore,
} from "../../lib/store";

function OpsLayoutContent({ children }: { children: ReactNode }) {
  const router = useRouter();
  const { locale } = useI18n();
  const { store, update, addTransaction, setActualBalance, addReceipt } =
    useStore();
  const pathname = usePathname();
  const { status } = useAuthState();
  const user = useCurrentUser();
  const [activeAction, setActiveAction] = useState<OperationAction | null>(
    null,
  );

  useEffect(() => {
    if (status === "anonymous") router.replace("/login");
  }, [status, router]);

  // Staff never see these screens in the navigation; keep them off the URL too.
  // The API enforces the same limits, so this only avoids dead-end screens.
  useEffect(() => {
    if (
      user?.role === "staff" &&
      (pathname.startsWith("/catalog") || pathname.startsWith("/team"))
    ) {
      router.replace("/");
    }
  }, [user?.role, pathname, router]);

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
    router.replace("/login");
  };

  const handleOpenInventory = (filter: InventoryFilter) => {
    router.push(`/inventory?filter=${filter}`);
  };

  const handleAction = useCallback(
    (action: OperationAction) => {
      if (
        user?.role === "staff" &&
        (action === "adjust" || action === "receipt")
      ) {
        return;
      }
      setActiveAction(action);
    },
    [user?.role],
  );

  const closeAction = useCallback(() => {
    setActiveAction(null);
  }, []);

  if (status === "authenticated" && !user) {
    return <PendingAccess onLogout={handleLogout} />;
  }
  if (!user) {
    return null;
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
            onSubmit={(userId, itemId, locationId, actual, reason) => {
              setActualBalance(userId, itemId, locationId, actual, reason);
              setActiveAction(null);
            }}
            onClose={closeAction}
          />
        ) : activeAction === "receipt" ? (
          <ReceiptWizard
            store={store}
            user={user}
            onSubmit={(receipt) => {
              addReceipt(receipt);
              setActiveAction(null);
            }}
            onClose={closeAction}
          />
        ) : (
          <MovementWizard
            type={activeAction}
            store={store}
            user={user}
            onSubmit={(transaction) => {
              addTransaction(transaction);
              setActiveAction(null);
            }}
            onClose={closeAction}
          />
        ))}
    </OperationsContext.Provider>
  );
}

export default function OpsLayout({ children }: { children: ReactNode }) {
  return (
    <I18nProvider>
      <DialogProvider>
        <OpsLayoutContent>{children}</OpsLayoutContent>
      </DialogProvider>
    </I18nProvider>
  );
}
