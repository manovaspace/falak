"use client";

import type {
  Employee,
  EmployeeEvaluation,
  KpiScore,
  PeopleState,
} from "@falak/people";
import { createEmployee, findEvaluation } from "@falak/people";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { usePermissions } from "../../lib/auth";
import type { Locale } from "../../lib/i18n";
import { currentJalaliPeriodKey } from "../../lib/people/jalali-period";
import { canManagePeoplePermissions } from "../../lib/people-access";
import {
  type PeopleStoreState,
  PeopleSync,
  type PeopleSyncState,
  type PeopleSyncStatus,
} from "../../lib/people-sync";
import { opsApi } from "../../shared/api";

export type { PeopleStoreState, PeopleSyncState, PeopleSyncStatus };

type BasePeopleContextValue = {
  store: PeopleStoreState;
  period: string;
  setPeriod: (period: string) => void;
  setState: (next: PeopleState | ((prev: PeopleState) => PeopleState)) => void;
  evaluationFor: (
    employeeId: string,
    period?: string,
  ) => EmployeeEvaluation | undefined;
  setScore: (employeeId: string, metricId: string, score: KpiScore) => void;
  addEmployee: (input: Pick<Employee, "name"> & Partial<Employee>) => void;
  saveEmployee: (employee: Employee) => void;
  retry: () => void;
};

export type PeopleContextValue = BasePeopleContextValue &
  (
    | {
        status: "unauthorized";
        ready: false;
        loadFailed: false;
        state: null;
        syncStatus: "idle";
      }
    | {
        status: "loading";
        ready: false;
        loadFailed: false;
        state: null;
        syncStatus: "idle";
      }
    | {
        status: "load_failed";
        ready: false;
        loadFailed: true;
        state: null;
        syncStatus: "idle";
      }
    | {
        status: "ready";
        ready: true;
        loadFailed: false;
        state: PeopleState;
        syncStatus: PeopleSyncStatus;
      }
  );

const PeopleContext = createContext<PeopleContextValue | null>(null);

export function PeopleProvider({ children }: { children: ReactNode }) {
  const canManagePeople = useCanManagePeople();
  const retry = useCallback(() => {
    setStore({ status: "loading" });
  }, []);

  const [store, setStore] = useState<PeopleStoreState>(() =>
    canManagePeople ? { status: "loading" } : { status: "unauthorized" },
  );
  const syncRef = useRef<PeopleSync | null>(null);
  const [period, setPeriod] = useState(() => currentJalaliPeriodKey());

  useEffect(() => {
    if (!canManagePeople) {
      setStore({ status: "unauthorized" });
      syncRef.current = null;
      return;
    }

    if (store.status !== "loading") {
      if (store.status === "unauthorized") {
        setStore({ status: "loading" });
      }
      return;
    }

    let cancelled = false;
    const sync = new PeopleSync(opsApi, {
      onSync: (syncState) => {
        if (cancelled) return;
        setStore((prev) => {
          if (prev.status !== "ready") return prev;
          if (syncState.state === "conflict") {
            return {
              ...prev,
              data: syncState.reloadedState,
              sync: syncState,
            };
          }
          return { ...prev, sync: syncState };
        });
      },
      onRemoteState: (remote) => {
        if (cancelled) return;
        setStore((prev) => {
          if (prev.status !== "ready") return prev;
          return { ...prev, data: remote };
        });
      },
    });
    syncRef.current = sync;

    sync
      .load()
      .then((loaded) => {
        if (cancelled) return;
        setStore({
          status: "ready",
          data: loaded,
          sync: { state: "idle" },
        });
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setStore({
          status: "load_failed",
          error,
          retry,
        });
      });

    return () => {
      cancelled = true;
      if (syncRef.current === sync) syncRef.current = null;
    };
  }, [canManagePeople, retry, store.status]);

  const setState = useCallback(
    (next: PeopleState | ((prev: PeopleState) => PeopleState)) => {
      if (!canManagePeople) return;
      setStore((prev) => {
        if (prev.status !== "ready") return prev;
        const resolved = typeof next === "function" ? next(prev.data) : next;
        syncRef.current?.save(resolved);
        return {
          ...prev,
          data: resolved,
        };
      });
    },
    [canManagePeople],
  );

  const evaluationFor = useCallback(
    (employeeId: string, selectedPeriod = period) =>
      store.status === "ready"
        ? findEvaluation(store.data, employeeId, selectedPeriod)
        : undefined,
    [period, store],
  );

  const setScore = useCallback(
    (employeeId: string, metricId: string, score: KpiScore) => {
      setState((previous) => {
        const evaluations = [...previous.evaluations];
        const index = evaluations.findIndex(
          (entry) => entry.employeeId === employeeId && entry.period === period,
        );
        const evaluation =
          index >= 0
            ? {
                ...evaluations[index]!,
                scores: { ...evaluations[index]!.scores, [metricId]: score },
              }
            : { employeeId, period, scores: { [metricId]: score } };
        if (index >= 0) evaluations[index] = evaluation;
        else evaluations.push(evaluation);
        return { ...previous, evaluations };
      });
    },
    [period, setState],
  );

  const addEmployee = useCallback(
    (input: Pick<Employee, "name"> & Partial<Employee>) => {
      const employee = createEmployee(input);
      setState((previous) => ({
        ...previous,
        employees: [...previous.employees, employee],
      }));
    },
    [setState],
  );

  const saveEmployee = useCallback(
    (employee: Employee) => {
      setState((previous) => ({
        ...previous,
        employees: previous.employees.map((row) =>
          row.id === employee.id ? employee : row,
        ),
      }));
    },
    [setState],
  );

  const value = useMemo<PeopleContextValue>(() => {
    const base: BasePeopleContextValue = {
      store,
      retry,
      period,
      setPeriod,
      setState,
      evaluationFor,
      setScore,
      addEmployee,
      saveEmployee,
    };

    switch (store.status) {
      case "ready":
        return {
          ...base,
          status: "ready",
          ready: true,
          loadFailed: false,
          state: store.data,
          syncStatus: store.sync.state,
        };
      case "load_failed":
        return {
          ...base,
          status: "load_failed",
          ready: false,
          loadFailed: true,
          state: null,
          syncStatus: "idle",
        };
      case "unauthorized":
        return {
          ...base,
          status: "unauthorized",
          ready: false,
          loadFailed: false,
          state: null,
          syncStatus: "idle",
        };
      default:
        return {
          ...base,
          status: "loading",
          ready: false,
          loadFailed: false,
          state: null,
          syncStatus: "idle",
        };
    }
  }, [
    store,
    retry,
    period,
    setState,
    evaluationFor,
    setScore,
    addEmployee,
    saveEmployee,
  ]);

  return (
    <PeopleContext.Provider value={value}>{children}</PeopleContext.Provider>
  );
}

export function usePeople(): PeopleContextValue {
  const context = useContext(PeopleContext);
  if (!context) throw new Error("usePeople must be used within PeopleProvider");
  return context;
}

export function usePeopleStore(): PeopleStoreState;
export function usePeopleStore<T>(selector: (state: PeopleStoreState) => T): T;
export function usePeopleStore<T>(
  selector?: (state: PeopleStoreState) => T,
): PeopleStoreState | T {
  const context = useContext(PeopleContext);
  if (!context)
    throw new Error("usePeopleStore must be used within PeopleProvider");
  return selector ? selector(context.store) : context.store;
}

/** Only holders of people.manage and people.payroll.read read or change People data. */
export function useCanManagePeople(): boolean {
  return canManagePeoplePermissions(usePermissions());
}

/** BCP 47 tag for number and date formatting in the current locale. */
export function localeTag(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}
