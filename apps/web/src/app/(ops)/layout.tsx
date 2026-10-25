"use client";

import { AppVersionToast } from "@manovaspace/versioning";
import { useRouter } from "next/navigation";
import { type ReactNode, useCallback, useEffect, useState } from "react";
import AppShell from "../../components/AppShell";
import { DialogProvider } from "../../components/Dialog";
import ReceiptWizard from "../../components/ReceiptWizard";
import { AdjustWizard, MovementWizard } from "../../components/wizards";
import { I18nProvider, useI18n } from "../../lib/i18n";
import { OperationsContext } from "../../lib/operations-context";
import {
  type InventoryFilter,
  type OperationAction,
  type User,
  useStore,
} from "../../lib/store";

function OpsLayoutContent({ children }: { children: ReactNode }) {
  const router = useRouter();
  const { locale } = useI18n();
  const { store, addTransaction, setActualBalance, addReceipt } = useStore();
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [mounted, setMounted] = useState(false);
  const [activeAction, setActiveAction] = useState<OperationAction | null>(
    null,
  );

  useEffect(() => {
    setMounted(true);
    try {
      const saved = localStorage.getItem("fryto-session");
      if (saved) {
        setSessionId(saved);
      } else {
        router.replace("/login");
      }
    } catch {
      router.replace("/login");
    }
  }, [router]);

  const user: User | undefined = store.users.find(
    (candidate) => candidate.id === sessionId && candidate.active,
  );

  useEffect(() => {
    if (mounted && sessionId && !user) {
      router.replace("/login");
    }
  }, [mounted, sessionId, user, router]);

  const handleLogout = () => {
    try {
      localStorage.removeItem("fryto-session");
    } catch {}
    setSessionId(null);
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

  if (!mounted || !user) {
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
