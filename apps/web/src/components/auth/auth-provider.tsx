"use client";

import {
  clearSession,
  findPersona,
  loadSession,
  type OpsSession,
  saveSession,
} from "@fryto/ops-core";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

interface AuthContextValue {
  session: OpsSession | null;
  ready: boolean;
  unlockPersona: (personaId: string) => boolean;
  lock: () => void;
  canManageCatalog: boolean;
  canManagePeople: boolean;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<OpsSession | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let s = loadSession();
    if (!s) {
      const defaultPersona = findPersona("mgr-alireza");
      if (defaultPersona) {
        s = saveSession(defaultPersona);
      }
    }
    setSession(s);
    setReady(true);
  }, []);

  const unlockPersona = useCallback((personaId: string) => {
    const persona = findPersona(personaId);
    if (!persona) return false;
    setSession(saveSession(persona));
    return true;
  }, []);

  const lock = useCallback(() => {
    clearSession();
    setSession(null);
  }, []);

  const isManager = session?.role === "manager";
  const value = useMemo(
    () => ({
      session,
      ready,
      unlockPersona,
      lock,
      canManageCatalog: isManager,
      canManagePeople: isManager,
    }),
    [session, ready, unlockPersona, lock, isManager],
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
