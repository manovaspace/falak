"use client";

import type { PeopleState } from "@fryto/ops-people";
import {
  DEFAULT_PAY_DEFAULTS,
  ensurePeopleSeeded,
  loadPeopleState,
  PEOPLE_SCHEMA_VERSION,
  savePeopleState,
} from "@fryto/ops-people";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

interface PeopleContextValue {
  state: PeopleState;
  ready: boolean;
  setState: (next: PeopleState | ((prev: PeopleState) => PeopleState)) => void;
  refresh: () => void;
}

const emptyState = (): PeopleState => ({
  schemaVersion: PEOPLE_SCHEMA_VERSION,
  employees: [],
  kpiRubric: [],
  evaluations: [],
  payDefaults: {
    baseWageToman: DEFAULT_PAY_DEFAULTS.baseWageToman,
    insuranceDeductionToman: DEFAULT_PAY_DEFAULTS.insuranceDeductionToman,
    allowances: { ...DEFAULT_PAY_DEFAULTS.allowances },
  },
  meta: { seededAt: "" },
});

const PeopleContext = createContext<PeopleContextValue | null>(null);

export function PeopleProvider({ children }: { children: ReactNode }) {
  const [state, setStateInternal] = useState<PeopleState>(emptyState);
  const [ready, setReady] = useState(false);

  const refresh = useCallback(() => {
    setStateInternal(loadPeopleState());
  }, []);

  useEffect(() => {
    const seeded = ensurePeopleSeeded();
    setStateInternal(seeded);
    setReady(true);
  }, []);

  const setState = useCallback(
    (next: PeopleState | ((prev: PeopleState) => PeopleState)) => {
      setStateInternal((prev) => {
        const resolved = typeof next === "function" ? next(prev) : next;
        savePeopleState(resolved);
        return resolved;
      });
    },
    [],
  );

  const value = useMemo(
    () => ({ state, ready, setState, refresh }),
    [state, ready, setState, refresh],
  );

  return (
    <PeopleContext.Provider value={value}>{children}</PeopleContext.Provider>
  );
}

export function usePeople(): PeopleContextValue {
  const ctx = useContext(PeopleContext);
  if (!ctx) {
    throw new Error("usePeople must be used within PeopleProvider");
  }
  return ctx;
}
