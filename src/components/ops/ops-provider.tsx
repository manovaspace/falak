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

import type { OpsState } from "@/domain/types";
import { OPS_SCHEMA_VERSION } from "@/domain/types";
import { loadState, saveState } from "@/storage/repo";
import { ensureSeeded } from "@/storage/seed";

interface OpsContextValue {
  state: OpsState;
  ready: boolean;
  setState: (next: OpsState | ((prev: OpsState) => OpsState)) => void;
  refresh: () => void;
}

const emptyState = (): OpsState => ({
  schemaVersion: OPS_SCHEMA_VERSION,
  items: [],
  locations: [],
  movements: [],
  meta: { seededAt: "" },
});

const OpsContext = createContext<OpsContextValue | null>(null);

export function OpsProvider({ children }: { children: ReactNode }) {
  const [state, setStateInternal] = useState<OpsState>(emptyState);
  const [ready, setReady] = useState(false);

  const refresh = useCallback(() => {
    setStateInternal(loadState());
  }, []);

  useEffect(() => {
    const seeded = ensureSeeded();
    setStateInternal(seeded);
    setReady(true);
  }, []);

  const setState = useCallback(
    (next: OpsState | ((prev: OpsState) => OpsState)) => {
      setStateInternal((prev) => {
        const resolved = typeof next === "function" ? next(prev) : next;
        saveState(resolved);
        return resolved;
      });
    },
    [],
  );

  const value = useMemo(
    () => ({ state, ready, setState, refresh }),
    [state, ready, setState, refresh],
  );

  return <OpsContext.Provider value={value}>{children}</OpsContext.Provider>;
}

export function useOps(): OpsContextValue {
  const ctx = useContext(OpsContext);
  if (!ctx) {
    throw new Error("useOps must be used within OpsProvider");
  }
  return ctx;
}
