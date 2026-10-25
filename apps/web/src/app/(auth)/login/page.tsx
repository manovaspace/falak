"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import LoginPage from "../../../components/LoginPage";
import { I18nProvider } from "../../../lib/i18n";
import { useStore } from "../../../lib/store";

function LoginRouteContent() {
  const router = useRouter();
  const { store } = useStore();
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
    try {
      const saved = localStorage.getItem("fryto-session");
      if (
        saved &&
        store.users.some(
          (candidate) => candidate.id === saved && candidate.active,
        )
      ) {
        router.replace("/");
      }
    } catch {}
  }, [router, store.users]);

  const handleLogin = (phone: string, pin: string): boolean => {
    const match = store.users.find(
      (candidate) =>
        candidate.phone === phone && candidate.pin === pin && candidate.active,
    );
    if (!match) return false;

    try {
      localStorage.setItem("fryto-session", match.id);
    } catch {}

    router.replace("/");
    return true;
  };

  if (!mounted) {
    return null;
  }

  return <LoginPage onLogin={handleLogin} />;
}

export default function LoginRoutePage() {
  return (
    <I18nProvider>
      <LoginRouteContent />
    </I18nProvider>
  );
}
