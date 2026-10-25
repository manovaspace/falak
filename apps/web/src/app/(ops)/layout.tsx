"use client";

import { AppVersionToast } from "@manovaspace/versioning";
import { useRouter } from "next/navigation";
import { type ReactNode, useEffect, useState } from "react";
import AppShell from "../../components/AppShell";
import { DialogProvider } from "../../components/Dialog";
import { I18nProvider, useI18n } from "../../lib/i18n";
import {
  type ActionType,
  type InventoryFilter,
  type User,
  useStore,
} from "../../lib/store";

function OpsLayoutContent({ children }: { children: ReactNode }) {
  const router = useRouter();
  const { locale } = useI18n();
  const { store } = useStore();
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [mounted, setMounted] = useState(false);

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

  const handleAction = (_action: ActionType) => {
    // Action handling can be extended by modals/wizards
  };

  if (!mounted || !user) {
    return null;
  }

  return (
    <>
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
    </>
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
