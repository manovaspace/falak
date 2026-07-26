"use client";

import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

import type { SessionRole } from "@/domain/enums";
import {
  clearSession,
  loadSession,
  type OpsSession,
  saveSession,
} from "@/domain/session";

/** Demo-only PINs — not real security. */
export const DEMO_PINS: Record<string, SessionRole> = {
  "1111": "manager",
  "2222": "staff",
};

interface AuthContextValue {
  session: OpsSession | null;
  ready: boolean;
  unlock: (pin: string) => boolean;
  lock: () => void;
  canManageCatalog: boolean;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<OpsSession | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    setSession(loadSession());
    setReady(true);
  }, []);

  const unlock = useCallback((pin: string) => {
    const role = DEMO_PINS[pin.trim()];
    if (!role) return false;
    setSession(saveSession(role));
    return true;
  }, []);

  const lock = useCallback(() => {
    clearSession();
    setSession(null);
  }, []);

  const value = useMemo(
    () => ({
      session,
      ready,
      unlock,
      lock,
      canManageCatalog: session?.role === "manager",
    }),
    [session, ready, unlock, lock],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return ctx;
}
